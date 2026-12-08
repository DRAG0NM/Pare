package advisor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type ToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}
type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	Reasoning  string     `json:"-"`
}
type ToolSpec struct {
	Type     string `json:"type"`
	Function struct {
		Name        string          `json:"name"`
		Description string          `json:"description"`
		Parameters  json.RawMessage `json:"parameters"`
	} `json:"function"`
}
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
}

type Client struct {
	BaseURL, Model, APIKey, Protocol string
	NoKey, InsecureSkipVerify        bool
	TimeoutSeconds                   int
	HeaderTimeout                    time.Duration
	IdleTimeout                      time.Duration
	HTTP                             *http.Client
	OnRetry                          RetryNotice
	OnAttempt                        func(AttemptLog)
}

func NewClient(s Settings) Client {
	protocol := s.Protocol
	if protocol == "" {
		protocol = ProtocolOpenAIChat
	}
	seconds := s.TimeoutSeconds
	if seconds <= 0 {
		seconds = 180
	}
	key := s.APIKey
	if s.NoKey {
		key = ""
	}
	idle := 60 * time.Second
	header := 90 * time.Second
	if s.TimeoutSeconds > 0 {
		idle = time.Duration(s.TimeoutSeconds) * time.Second
		header = idle
	} else if s.IsLocal() {
		idle = 120 * time.Second
		header = idle
	}
	return Client{
		BaseURL:            s.BaseURL,
		Model:              s.Model,
		APIKey:             key,
		Protocol:           protocol,
		NoKey:              s.NoKey || (key == "" && !s.RequiresAPIKey()),
		InsecureSkipVerify: s.InsecureSkipVerify,
		TimeoutSeconds:     seconds,
		HeaderTimeout:      header,
		IdleTimeout:        idle,
		HTTP:               newHTTPClient(header, s.InsecureSkipVerify),
	}
}

var ErrNotConfigured = errors.New("AI 尚未配置：请在设置里填写接口地址和模型（云端服务还需填写 API Key）")

func (c Client) Chat(ctx context.Context, messages []Message, tools []ToolSpec) (Message, Usage, error) {
	if c.BaseURL == "" || c.Model == "" || (c.APIKey == "" && !c.NoKey) {
		return Message{}, Usage{}, ErrNotConfigured
	}
	endpoint, err := ResolveEndpoint(c.BaseURL, c.Protocol)
	if err != nil {
		return Message{}, Usage{}, err
	}
	headerTimeout := c.HeaderTimeout
	if headerTimeout <= 0 {
		headerTimeout = 90 * time.Second
	}
	client := c.HTTP
	if client == nil {
		client = newHTTPClient(headerTimeout, c.InsecureSkipVerify)
	}
	if c.IdleTimeout <= 0 {
		c.IdleTimeout = 60 * time.Second
	}
	stepTimeout := 10 * time.Minute
	if c.TimeoutSeconds > 0 && time.Duration(c.TimeoutSeconds)*3*time.Second > stepTimeout {
		stepTimeout = time.Duration(c.TimeoutSeconds) * 3 * time.Second
	}
	stepCtx, cancel := context.WithTimeout(ctx, stepTimeout)
	defer cancel()
	var last error
	forceHTTP1 := false
	isOpenAIChat := c.Protocol == "" || c.Protocol == ProtocolOpenAIChat
	for attempt := 1; attempt <= 4; attempt++ {
		activeClient := client
		if forceHTTP1 {
			activeClient = newHTTP1Client(headerTimeout, c.InsecureSkipVerify)
		}
		msg, usage, status, retryAfter, err := c.request(stepCtx, activeClient, endpoint, messages, tools, true, attempt)
		if isOpenAIChat && status == http.StatusBadRequest && err != nil {
			detail := strings.ToLower(err.Error())
			if strings.Contains(detail, "stream_options") || strings.Contains(detail, "extra inputs are not permitted") {
				msg, usage, status, retryAfter, err = c.request(stepCtx, activeClient, endpoint, messages, tools, false, attempt)
			}
		}
		if err == nil {
			return msg, usage, nil
		}
		last = err
		if stepCtx.Err() != nil {
			return Message{}, Usage{}, stepCtx.Err()
		}
		if !isTransientError(err, status) || attempt == 4 {
			return Message{}, Usage{}, err
		}
		lowErr := strings.ToLower(err.Error())
		if strings.Contains(lowErr, "eof") || strings.Contains(lowErr, "stream error") || strings.Contains(lowErr, "connection reset") || strings.Contains(lowErr, "goaway") {
			forceHTTP1 = true
		}
		wait := retryWait(attempt)
		if retryAfter > wait && retryAfter <= 15*time.Second {
			wait = retryAfter
		}
		if c.OnRetry != nil {
			c.OnRetry(attempt, 3, err.Error(), wait)
		}
		if err := waitRetry(stepCtx, wait); err != nil {
			return Message{}, Usage{}, err
		}
	}
	return Message{}, Usage{}, last
}

func (c Client) request(ctx context.Context, hc *http.Client, endpoint string, messages []Message, tools []ToolSpec, streamOptions bool, attempt int) (message Message, usage Usage, status int, retryAfter time.Duration, retErr error) {
	started := time.Now()
	requestBytes := 0
	requestID := ""
	defer func() {
		if c.OnAttempt != nil {
			transient := isTransientError(retErr, status)
			class := "fatal"
			if retErr == nil {
				class = "success"
			} else if transient {
				class = "transient"
			}
			c.OnAttempt(AttemptLog{Attempt: attempt, Protocol: c.Protocol, RequestBytes: requestBytes, RequestID: requestID, Duration: time.Since(started), Status: status, Transient: transient, Err: class})
		}
	}()
	body := c.requestBody(messages, tools)
	if body == nil {
		return Message{}, Usage{}, 0, 0, fmt.Errorf("无法构造 %s 请求", c.Protocol)
	}
	body["stream"] = true
	if streamOptions && (c.Protocol == "" || c.Protocol == ProtocolOpenAIChat) {
		body["stream_options"] = map[string]bool{"include_usage": true}
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return Message{}, Usage{}, 0, 0, err
	}
	requestBytes = len(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return Message{}, Usage{}, 0, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream, application/json")
	if c.Protocol == ProtocolAnthropic {
		req.Header.Set("anthropic-version", "2023-06-01")
		if c.APIKey != "" {
			req.Header.Set("x-api-key", c.APIKey)
		}
	} else if c.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
	}
	if tr, ok := hc.Transport.(*http.Transport); ok && tr.DisableKeepAlives {
		req.Close = true
	}
	resp, err := hc.Do(req)
	if err != nil {
		retErr = fmt.Errorf("请求 %s 失败：%w", endpoint, err)
		return Message{}, Usage{}, 0, 0, retErr
	}
	defer resp.Body.Close()
	status = resp.StatusCode
	requestID = resp.Header.Get("x-request-id")
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		d := time.Duration(0)
		if n, e := strconv.Atoi(resp.Header.Get("Retry-After")); e == nil {
			d = time.Duration(n) * time.Second
		}
		return Message{}, Usage{}, resp.StatusCode, d, fmt.Errorf("接口返回 %d：%s", resp.StatusCode, clip(string(data), 400))
	}
	bodyReader := &idleTimeoutReader{body: resp.Body, timeout: c.IdleTimeout}
	if strings.Contains(strings.ToLower(resp.Header.Get("Content-Type")), "text/event-stream") {
		m, u, e := ParseSSE(c.Protocol, bodyReader)
		return m, u, resp.StatusCode, 0, e
	}
	data, err := io.ReadAll(io.LimitReader(bodyReader, 8<<20))
	if err != nil {
		return Message{}, Usage{}, resp.StatusCode, 0, err
	}
	m, u, err := parseJSONResponse(c.Protocol, data)
	return m, u, resp.StatusCode, 0, err
}

func (c Client) requestBody(messages []Message, tools []ToolSpec) map[string]any {
	switch c.Protocol {
	case "", ProtocolOpenAIChat:
		b := map[string]any{"model": c.Model, "messages": messages, "temperature": 0.2}
		if len(tools) > 0 {
			b["tools"] = tools
			b["tool_choice"] = "auto"
		}
		return b
	case ProtocolOpenAIResponses:
		var instructions string
		input := make([]map[string]any, 0, len(messages))
		for _, m := range messages {
			switch m.Role {
			case "system":
				instructions += m.Content
			case "tool":
				input = append(input, map[string]any{"type": "function_call_output", "call_id": m.ToolCallID, "output": m.Content})
			case "user", "assistant":
				if m.Content != "" || len(m.ToolCalls) == 0 {
					input = append(input, map[string]any{"type": "message", "role": m.Role, "content": m.Content})
				}
				for _, t := range m.ToolCalls {
					args := t.Function.Arguments
					if args == "" {
						args = "{}"
					}
					input = append(input, map[string]any{"type": "function_call", "call_id": t.ID, "name": t.Function.Name, "arguments": args})
				}
			}
		}
		b := map[string]any{"model": c.Model, "instructions": instructions, "input": input}
		if len(tools) > 0 {
			fs := make([]map[string]any, 0, len(tools))
			for _, t := range tools {
				fs = append(fs, map[string]any{"type": "function", "name": t.Function.Name, "description": t.Function.Description, "parameters": t.Function.Parameters})
			}
			b["tools"] = fs
			b["tool_choice"] = "auto"
		}
		return b
	case ProtocolAnthropic:
		var system string
		out := make([]map[string]any, 0, len(messages))
		for i := 0; i < len(messages); i++ {
			m := messages[i]
			if m.Role == "system" {
				system += m.Content
				continue
			}
			if m.Role == "tool" {
				content := []map[string]any{}
				for i < len(messages) && messages[i].Role == "tool" {
					content = append(content, map[string]any{"type": "tool_result", "tool_use_id": messages[i].ToolCallID, "content": messages[i].Content})
					i++
				}
				i--
				out = append(out, map[string]any{"role": "user", "content": content})
				continue
			}
			content := make([]map[string]any, 0, len(m.ToolCalls)+1)
			if m.Content != "" || len(m.ToolCalls) == 0 {
				content = append(content, map[string]any{"type": "text", "text": m.Content})
			}
			for _, t := range m.ToolCalls {
				var args map[string]any
				if err := json.Unmarshal([]byte(t.Function.Arguments), &args); err != nil || args == nil {
					args = map[string]any{}
				}
				content = append(content, map[string]any{"type": "tool_use", "id": t.ID, "name": t.Function.Name, "input": args})
			}
			role := m.Role
			if len(out) > 0 && out[len(out)-1]["role"] == role {
				prev := out[len(out)-1]["content"].([]map[string]any)
				out[len(out)-1]["content"] = append(prev, content...)
			} else {
				out = append(out, map[string]any{"role": role, "content": content})
			}
		}
		b := map[string]any{"model": c.Model, "max_tokens": 8192, "messages": out}
		if system != "" {
			b["system"] = system
		}
		if len(tools) > 0 {
			fs := []map[string]any{}
			for _, t := range tools {
				fs = append(fs, map[string]any{"name": t.Function.Name, "description": t.Function.Description, "input_schema": t.Function.Parameters})
			}
			b["tools"] = fs
		}
		return b
	default:
		return nil
	}
}

func parseJSONResponse(protocol string, data []byte) (Message, Usage, error) {
	if protocol == ProtocolAnthropic {
		var x struct {
			Content []struct {
				Type, Text, ID, Name string
				Input                json.RawMessage
			} `json:"content"`
			Usage struct {
				Input, Output int `json:"-"`
				InputTokens   int `json:"input_tokens"`
				OutputTokens  int `json:"output_tokens"`
			} `json:"usage"`
		}
		if e := json.Unmarshal(data, &x); e != nil {
			return Message{}, Usage{}, fmt.Errorf("无法解析接口返回：%w；内容：%s", e, clip(string(data), 200))
		}
		m := Message{Role: "assistant"}
		for _, b := range x.Content {
			if b.Type == "text" {
				m.Content += b.Text
			}
			if b.Type == "tool_use" {
				var t ToolCall
				t.ID = b.ID
				t.Type = "function"
				t.Function.Name = b.Name
				t.Function.Arguments = string(b.Input)
				m.ToolCalls = append(m.ToolCalls, t)
			}
		}
		return m, Usage{x.Usage.InputTokens, x.Usage.OutputTokens}, nil
	}
	if protocol == ProtocolOpenAIResponses {
		var x struct {
			Output []json.RawMessage `json:"output"`
			Usage  struct {
				Input  int `json:"input_tokens"`
				Output int `json:"output_tokens"`
			} `json:"usage"`
		}
		if e := json.Unmarshal(data, &x); e != nil {
			return Message{}, Usage{}, fmt.Errorf("无法解析接口返回：%w；内容：%s", e, clip(string(data), 200))
		}
		m := Message{Role: "assistant"}
		for _, raw := range x.Output {
			var it struct {
				Type, ID, CallID, Name, Arguments string
				Content                           []struct {
					Text string `json:"text"`
				} `json:"content"`
			}
			_ = json.Unmarshal(raw, &it)
			if it.Type == "function_call" {
				var t ToolCall
				t.ID = it.CallID
				t.Type = "function"
				t.Function.Name = it.Name
				t.Function.Arguments = it.Arguments
				m.ToolCalls = append(m.ToolCalls, t)
			}
			for _, c := range it.Content {
				m.Content += c.Text
			}
		}
		return m, Usage{x.Usage.Input, x.Usage.Output}, nil
	}
	var x struct {
		Choices []struct {
			Message Message `json:"message"`
		} `json:"choices"`
		Usage Usage `json:"usage"`
	}
	if e := json.Unmarshal(data, &x); e != nil {
		return Message{}, Usage{}, fmt.Errorf("无法解析接口返回：%w；内容：%s", e, clip(string(data), 200))
	}
	if len(x.Choices) == 0 {
		return Message{}, Usage{}, fmt.Errorf("接口没有返回结果：%s", clip(string(data), 200))
	}
	m := x.Choices[0].Message
	m.Role = "assistant"
	return m, x.Usage, nil
}

func clip(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit]) + "…"
}
