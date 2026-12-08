package advisor

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"testing/iotest"
	"time"
)

type scriptedModel struct {
	replies []Message
	seen    [][]Message
}

func (m *scriptedModel) Chat(_ context.Context, messages []Message, _ []ToolSpec) (Message, Usage, error) {
	m.seen = append(m.seen, append([]Message(nil), messages...))
	reply := m.replies[0]
	m.replies = m.replies[1:]
	return reply, Usage{PromptTokens: 10, CompletionTokens: 5}, nil
}

func toolCall(id, name, args string) ToolCall {
	var call ToolCall
	call.ID, call.Type = id, "function"
	call.Function.Name, call.Function.Arguments = name, args
	return call
}

func TestAgentRunsToolsAndCollectsFindings(t *testing.T) {
	model := &scriptedModel{replies: []Message{
		{Role: "assistant", ToolCalls: []ToolCall{toolCall("c1", "echo", `{"text":"hi"}`), toolCall("c2", "missing", `{}`)}},
		{Role: "assistant", ToolCalls: []ToolCall{toolCall("c3", "report_finding", `{"title":"T","summary":"S","cause":"C","bytes":42,"risk":"weird","confidence":"high","evidence":["e"],"actions":[{"kind":"quarantine","label":"L","explain":"X","paths":["C:\\a"]},{"kind":"format-disk","label":"bad","explain":"no"}]}`)}},
		{Role: "assistant", Content: "完成"},
	}}
	var events []Event
	agent := Agent{
		Client: model,
		Tools: []Tool{{Name: "echo", Parameters: `{"type":"object"}`, Run: func(_ context.Context, args json.RawMessage) (string, error) {
			return "echo:" + string(args), nil
		}}},
		Emit: func(e Event) { events = append(events, e) },
	}

	findings, err := agent.Run(context.Background(), "sys", "user")

	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 1 || findings[0].ID != "f1" || findings[0].Bytes != 42 {
		t.Fatalf("findings = %+v", findings)
	}
	if findings[0].Risk != "careful" || len(findings[0].Actions) != 1 {
		t.Errorf("normalize: risk %q, actions %+v; want unknown risk -> careful and unknown action kinds dropped", findings[0].Risk, findings[0].Actions)
	}
	second := model.seen[1]
	if got := second[len(second)-2].Content; got != `echo:{"text":"hi"}` {
		t.Errorf("tool result sent back = %q", got)
	}
	if got := second[len(second)-1].Content; !strings.Contains(got, "没有这个工具") {
		t.Errorf("unknown tool result = %q", got)
	}
	if last := events[len(events)-1]; last.Kind != EventDone || last.Tokens != 45 {
		t.Errorf("last event = %+v", last)
	}
}

// specModel records which tools each request offered.
type specModel struct {
	scriptedModel
	offered [][]string
}

func (m *specModel) Chat(ctx context.Context, messages []Message, tools []ToolSpec) (Message, Usage, error) {
	var names []string
	for _, tool := range tools {
		names = append(names, tool.Function.Name)
	}
	m.offered = append(m.offered, names)
	return m.scriptedModel.Chat(ctx, messages, tools)
}

func TestAgentNudgesSamplingAndWrapsUpWhenStepsRunOut(t *testing.T) {
	head := func(id, file string) ToolCall {
		return toolCall(id, "file_head", `{"path":"C:/data/`+file+`"}`)
	}
	model := &specModel{scriptedModel: scriptedModel{replies: []Message{
		{Role: "assistant", ToolCalls: []ToolCall{head("1", "a"), head("2", "b"), head("3", "c")}},
		{Role: "assistant", ToolCalls: []ToolCall{head("4", "d"), head("5", "e")}},
		{Role: "assistant", ToolCalls: []ToolCall{head("6", "f")}},
		// Wrap-up phase: a stray investigation call is refused, a report is accepted.
		{Role: "assistant", ToolCalls: []ToolCall{head("7", "g"), toolCall("8", "report_finding", `{"title":"T","summary":"S","cause":"C","bytes":1,"risk":"safe","confidence":"low","evidence":[],"actions":[]}`)}},
		{Role: "assistant", Content: "总结"},
	}}}
	agent := Agent{
		Client:   model,
		MaxSteps: 3,
		Tools: []Tool{{Name: "file_head", Parameters: `{"type":"object"}`, Run: func(context.Context, json.RawMessage) (string, error) {
			return "bytes", nil
		}}},
	}

	findings, err := agent.Run(context.Background(), "sys", "user")

	if err != nil || len(findings) != 1 {
		t.Fatalf("findings = %+v, %v; want the wrap-up report kept", findings, err)
	}
	second := model.seen[2]
	var fifth, nudge string
	for _, m := range second {
		if m.ToolCallID == "5" {
			fifth = m.Content
		}
		if m.Role == "user" && strings.Contains(m.Content, "还没有报告任何发现") {
			nudge = m.Content
		}
	}
	if !strings.Contains(fifth, "样本已经足够") {
		t.Errorf("fifth read of one directory = %q, want a sampling note", fifth)
	}
	if nudge == "" {
		t.Error("no nudge after 60% of the steps without findings")
	}
	if got := model.offered[3]; len(got) != 1 || got[0] != "report_finding" {
		t.Errorf("tools offered in wrap-up = %v, want only report_finding", got)
	}
	wrap := model.seen[4]
	if refused := wrap[len(wrap)-2].Content; !strings.Contains(refused, "只能调用 report_finding") {
		t.Errorf("investigation call during wrap-up got %q", refused)
	}
}

func TestCompactShortensOnlyOldToolResults(t *testing.T) {
	long := strings.Repeat("x", 2000)
	messages := []Message{{Role: "system", Content: long}, {Role: "tool", Content: long}, {Role: "assistant", Content: long}, {Role: "tool", Content: long}}

	mark := compact(messages, 0, 3)

	if mark != 3 || !strings.Contains(messages[1].Content, "已压缩") || len([]rune(messages[1].Content)) > 700 {
		t.Errorf("old tool result = %d runes, mark %d", len([]rune(messages[1].Content)), mark)
	}
	if messages[0].Content != long || messages[2].Content != long || messages[3].Content != long {
		t.Error("compact touched system, assistant or recent tool messages")
	}
}

func TestClientSendsToolsAndParsesToolCalls(t *testing.T) {
	var request map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer sk-test" {
			http.Error(w, "bad request "+r.URL.Path, http.StatusUnauthorized)
			return
		}
		body, _ := io.ReadAll(r.Body)
		json.Unmarshal(body, &request)
		io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"","tool_calls":[{"id":"x","type":"function","function":{"name":"scan_overview","arguments":"{}"}}]}}],"usage":{"prompt_tokens":3,"completion_tokens":2}}`)
	}))
	defer server.Close()

	client := NewClient(Settings{BaseURL: server.URL + "/v1/", Model: "m", APIKey: "sk-test"})
	var spec ToolSpec
	spec.Type, spec.Function.Name, spec.Function.Parameters = "function", "scan_overview", json.RawMessage(`{"type":"object"}`)
	reply, usage, err := client.Chat(context.Background(), []Message{{Role: "user", Content: "hi"}}, []ToolSpec{spec})

	if err != nil {
		t.Fatal(err)
	}
	if len(reply.ToolCalls) != 1 || reply.ToolCalls[0].Function.Name != "scan_overview" || usage.PromptTokens != 3 {
		t.Fatalf("reply = %+v usage = %+v", reply, usage)
	}
	if request["model"] != "m" || request["tool_choice"] != "auto" || len(request["tools"].([]any)) != 1 {
		t.Fatalf("request = %v", request)
	}

	_, _, err = NewClient(Settings{BaseURL: server.URL, Model: "m", APIKey: "sk-wrong"}).Chat(context.Background(), nil, nil)
	if err == nil || !strings.Contains(err.Error(), "401") || strings.Contains(err.Error(), "sk-wrong") {
		t.Fatalf("auth error = %v; want status shown and key not leaked", err)
	}
}

func TestIsSensitive(t *testing.T) {
	for path, want := range map[string]bool{
		`C:\Users\me\.ssh\config`:        true,
		`C:\Users\me\project\.env`:       true,
		`C:\Users\me\project\.env.local`: true,
		`D:\certs\server.PEM`:            true,
		`C:\Users\me\AppData\Local\Google\Chrome\User Data\Default\Login Data`: true,
		`C:\Users\me\AppData\Roaming\Microsoft\Credentials\ABC`:                true,
		`C:\Users\me\.wslconfig`:                         false,
		`C:\Windows\SystemTemp\fff2-e083`:                false,
		`C:\Users\me\AppData\Local\Temp\environment.log`: false,
	} {
		if got := IsSensitive(path); got != want {
			t.Errorf("IsSensitive(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestSettingsEncryptKeyOnDisk(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("DPAPI is Windows only")
	}
	path := filepath.Join(t.TempDir(), "advisor.json")
	if err := Save(path, Settings{Provider: "deepseek", BaseURL: "https://api.deepseek.com", Model: "deepseek-chat", APIKey: "sk-secret-123"}); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	if strings.Contains(string(raw), "sk-secret-123") {
		t.Fatalf("API key stored in plain text: %s", raw)
	}
	loaded, err := Load(path)
	if err != nil || loaded.APIKey != "sk-secret-123" || !loaded.Configured() {
		t.Fatalf("Load = %+v, %v", loaded, err)
	}
	if fresh, err := Load(filepath.Join(t.TempDir(), "none.json")); err != nil || fresh.Provider != "deepseek" || fresh.Configured() {
		t.Fatalf("defaults = %+v, %v", fresh, err)
	}
}

func TestResolveEndpoint(t *testing.T) {
	for _, tt := range []struct{ base, protocol, want string }{
		{"https://api.example/v1", ProtocolOpenAIChat, "https://api.example/v1/chat/completions"},
		{"https://api.example/responses", ProtocolOpenAIResponses, "https://api.example/responses"},
		{"https://api.example/anthropic", ProtocolAnthropic, "https://api.example/anthropic/v1/messages"},
		{"https://api.example/v1", ProtocolAnthropic, "https://api.example/v1/messages"},
	} {
		got, err := ResolveEndpoint(tt.base, tt.protocol)
		if err != nil || got != tt.want {
			t.Errorf("ResolveEndpoint(%q,%q)=%q,%v want %q", tt.base, tt.protocol, got, err, tt.want)
		}
	}
	if _, err := ResolveEndpoint("localhost:11434/v1", ProtocolOpenAIChat); err == nil {
		t.Fatal("expected scheme validation")
	}
}

func TestProtocolSSEAndJSONFallback(t *testing.T) {
	cases := []struct {
		name, protocol, contentType, body string
		want                              string
		calls                             int
	}{
		{"chat-sse", ProtocolOpenAIChat, "text/event-stream", "data: {\"choices\":[{\"delta\":{\"content\":\"hi\"},\"finish_reason\":null}]}\n\ndata: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n", "hi", 0},
		{"responses-sse", ProtocolOpenAIResponses, "text/event-stream", "event: response.output_text.delta\ndata: {\"delta\":\"hello\"}\n\nevent: response.completed\ndata: {\"response\":{\"usage\":{\"input_tokens\":2,\"output_tokens\":3}}}\n\n", "hello", 0},
		{"anthropic-sse", ProtocolAnthropic, "text/event-stream", "event: content_block_start\ndata: {\"index\":0,\"content_block\":{\"type\":\"text\"}}\n\nevent: content_block_delta\ndata: {\"index\":0,\"delta\":{\"type\":\"text_delta\",\"text\":\"hello\"}}\n\nevent: message_stop\ndata: {}\n\n", "hello", 0},
		{"chat-json", ProtocolOpenAIChat, "application/json", `{"choices":[{"message":{"content":"ok"}}]}`, "ok", 0},
		{"responses-json", ProtocolOpenAIResponses, "application/json", `{"output":[{"type":"message","content":[{"text":"ok"}]}]}`, "ok", 0},
		{"anthropic-json", ProtocolAnthropic, "application/json", `{"content":[{"type":"text","text":"ok"}]}`, "ok", 0},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", tt.contentType)
				io.WriteString(w, tt.body)
			}))
			defer server.Close()
			c := NewClient(Settings{Provider: "custom", Protocol: tt.protocol, BaseURL: server.URL, Model: "m", NoKey: true})
			m, _, err := c.Chat(context.Background(), []Message{{Role: "user", Content: "hi"}}, nil)
			if err != nil || m.Content != tt.want {
				t.Fatalf("Chat=%+v, %v", m, err)
			}
		})
	}
}

func TestProtocolRequestShapesAndNoKeyHeaders(t *testing.T) {
	for _, protocol := range []string{ProtocolOpenAIChat, ProtocolOpenAIResponses, ProtocolAnthropic} {
		t.Run(protocol, func(t *testing.T) {
			var body map[string]any
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "" || r.Header.Get("x-api-key") != "" {
					t.Error("NoKey request sent an authorization header")
				}
				if protocol == ProtocolAnthropic && r.Header.Get("anthropic-version") != "2023-06-01" {
					t.Errorf("anthropic-version = %q", r.Header.Get("anthropic-version"))
				}
				_ = json.NewDecoder(r.Body).Decode(&body)
				w.Header().Set("Content-Type", "application/json")
				if protocol == ProtocolAnthropic {
					io.WriteString(w, `{"content":[{"type":"text","text":"ok"}]}`)
				} else if protocol == ProtocolOpenAIResponses {
					io.WriteString(w, `{"output":[{"type":"message","content":[{"text":"ok"}]}]}`)
				} else {
					io.WriteString(w, `{"choices":[{"message":{"content":"ok"}}]}`)
				}
			}))
			defer server.Close()
			c := NewClient(Settings{Provider: "custom", Protocol: protocol, BaseURL: server.URL, Model: "m", NoKey: true})
			_, _, err := c.Chat(context.Background(), []Message{{Role: "system", Content: "rules"}, {Role: "user", Content: "question"}}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if protocol == ProtocolOpenAIResponses {
				if _, ok := body["messages"]; ok {
					t.Error("Responses body included messages")
				}
				if _, ok := body["store"]; ok {
					t.Error("Responses body included store")
				}
				if body["instructions"] != "rules" {
					t.Errorf("instructions=%v", body["instructions"])
				}
			}
			if protocol == ProtocolAnthropic && body["max_tokens"] != float64(8192) {
				t.Errorf("Anthropic max_tokens=%v", body["max_tokens"])
			}
		})
	}
}

func TestRetryTransientAndNeverRetryUnauthorized(t *testing.T) {
	tries := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tries++
		if tries == 1 {
			http.Error(w, "busy", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"choices":[{"message":{"content":"ok"}}]}`)
	}))
	defer server.Close()
	c := NewClient(Settings{Provider: "custom", BaseURL: server.URL, Model: "m", NoKey: true})
	c.OnRetry = func(int, int, string, time.Duration) {}
	m, _, err := c.Chat(context.Background(), nil, nil)
	if err != nil || m.Content != "ok" || tries != 2 {
		t.Fatalf("retry result=%+v err=%v tries=%d", m, err, tries)
	}
	tries = 0
	unauth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { tries++; http.Error(w, "no", http.StatusUnauthorized) }))
	defer unauth.Close()
	c = NewClient(Settings{Provider: "custom", BaseURL: unauth.URL, Model: "m", NoKey: true})
	c.OnRetry = func(int, int, string, time.Duration) { t.Error("401 must not retry") }
	_, _, err = c.Chat(context.Background(), nil, nil)
	if err == nil || tries != 1 {
		t.Fatalf("401 error=%v tries=%d", err, tries)
	}
}

func TestStreamOptionsFallback(t *testing.T) {
	tests := []struct {
		name, protocol, rejection string
		wantRequests              int32
	}{
		{"default Chat stream_options", "", "Unexpected field STREAM_OPTIONS", 2},
		{"explicit Chat extra inputs", ProtocolOpenAIChat, "Extra inputs are not permitted", 2},
		{"unrelated Chat bad request", ProtocolOpenAIChat, "invalid model", 1},
		{"Responses extra inputs", ProtocolOpenAIResponses, "Extra inputs are not permitted", 1},
		{"Anthropic stream_options", ProtocolAnthropic, "Unexpected field stream_options", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var tries atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				attempt := tries.Add(1)
				var body map[string]any
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
				_, hasStreamOptions := body["stream_options"]
				wantStreamOptions := attempt == 1 && (tt.protocol == "" || tt.protocol == ProtocolOpenAIChat)
				if hasStreamOptions != wantStreamOptions || body["stream"] != true {
					t.Errorf("attempt %d body = %v, want stream and stream_options present = %v", attempt, body, wantStreamOptions)
				}
				if attempt == 1 {
					http.Error(w, tt.rejection, http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				io.WriteString(w, `{"choices":[{"message":{"content":"ok"}}]}`)
			}))
			defer server.Close()

			c := Client{BaseURL: server.URL, Model: "m", Protocol: tt.protocol, NoKey: true}
			reply, _, err := c.Chat(context.Background(), nil, nil)
			if tries.Load() != tt.wantRequests {
				t.Errorf("requests = %d, want %d", tries.Load(), tt.wantRequests)
			}
			if tt.wantRequests == 2 {
				if err != nil || reply.Content != "ok" {
					t.Errorf("fallback reply = %+v, err = %v", reply, err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tt.rejection) {
				t.Errorf("err = %v, want bad request with %q", err, tt.rejection)
			}
		})
	}
}

func TestRetryHonorsCancellation(t *testing.T) {
	tries := 0
	busy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tries++
		http.Error(w, "busy", http.StatusTooManyRequests)
	}))
	defer busy.Close()
	ctx, cancel := context.WithCancel(context.Background())
	c := NewClient(Settings{Provider: "custom", BaseURL: busy.URL, Model: "m", NoKey: true})
	c.OnRetry = func(int, int, string, time.Duration) { cancel() }
	_, _, err := c.Chat(ctx, nil, nil)
	if !errors.Is(err, context.Canceled) || tries != 1 {
		t.Fatalf("cancelled retry err=%v tries=%d", err, tries)
	}
}

func TestUnexpectedEOFRetriesWholeSSEResponse(t *testing.T) {
	tries := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tries++
		w.Header().Set("Content-Type", "text/event-stream")
		if tries == 1 {
			io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"partial\"}}]}\n\n")
			return
		}
		io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"complete\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
	}))
	defer server.Close()
	c := NewClient(Settings{Provider: "custom", Protocol: ProtocolOpenAIChat, BaseURL: server.URL, Model: "m", NoKey: true})
	c.OnRetry = func(int, int, string, time.Duration) {}
	m, _, err := c.Chat(context.Background(), nil, nil)
	if err != nil || m.Content != "complete" || tries != 2 {
		t.Fatalf("full stream retry returned %+v, err=%v, tries=%d", m, err, tries)
	}
}

func TestSettingsKeyRulesAndLegacyMigration(t *testing.T) {
	if (Settings{Provider: "ollama", BaseURL: "http://localhost:11434/v1", Model: "m"}).Configured() == false {
		t.Fatal("local no-key settings should be configured when model is present")
	}
	if (Settings{Provider: "ollama", BaseURL: "http://localhost:11434/v1", Model: "m"}).RequiresAPIKey() {
		t.Fatal("local provider must not require key")
	}
	if !(Settings{Provider: "deepseek", BaseURL: "https://api.deepseek.com", Model: "m"}).RequiresAPIKey() {
		t.Fatal("cloud provider must require key")
	}
	p := filepath.Join(t.TempDir(), "advisor.json")
	if err := os.WriteFile(p, []byte(`{"baseUrl":"https://proxy/v1","model":"m"}`), 0600); err != nil {
		t.Fatal(err)
	}
	s, err := Load(p)
	if err != nil || s.Provider != "custom" || s.Protocol != ProtocolOpenAIChat {
		t.Fatalf("legacy load=%+v err=%v", s, err)
	}
	fresh, err := Load(filepath.Join(t.TempDir(), "missing.json"))
	if err != nil || fresh.Protocol != ProtocolOpenAIResponses || fresh.Model != "deepseek-flash" {
		t.Fatalf("fresh=%+v err=%v", fresh, err)
	}
}

func TestRunSessionCarriesPriorVisitedAndTotals(t *testing.T) {
	model := &scriptedModel{replies: []Message{{Role: "assistant", Content: "done"}}}
	var event Event
	out, err := (Agent{Client: model, MaxSteps: 2, RunNumber: 2, Depth: "deep", PriorVisited: []string{"C:/old"}, PriorSteps: 4, PriorTokens: 7, PriorElapsedMs: 100, Emit: func(e Event) {
		if e.Kind == EventDone {
			event = e
		}
	}, Coverage: func(v []string) []string {
		if len(v) != 1 || v[0] != "C:/old" {
			t.Errorf("visited=%v", v)
		}
		return nil
	}}).RunSession(context.Background(), "sys", "user")
	if err != nil || out.Steps != 1 || out.Tokens != 15 || event.Run != 2 || event.TotalSteps != 5 || event.TotalTokens != 22 || event.TotalElapsedMs < 100 {
		t.Fatalf("out=%+v event=%+v err=%v", out, event, err)
	}
}

func TestStreamingToolCallsAndUsage(t *testing.T) {
	const arguments = `{"path":"sample"}`
	tests := []struct {
		protocol  string
		stream    string
		calls     []ToolCall
		reasoning string
	}{
		{
			protocol: ProtocolOpenAIChat,
			stream: `data: {"choices":[{"delta":{"reasoning_content":"first ","reasoning":"first ","tool_calls":[{"index":0,"id":"c1","function":{"name":"lookup","arguments":"{\"path\":"}}]}}],"usage":{"prompt_tokens":11,"completion_tokens":7}}

data: {"choices":[{"delta":{"reasoning":"second","tool_calls":[{"index":0,"id":"c1","function":{"name":"lookup","arguments":"\"sample\"}"}}]},"finish_reason":"tool_calls"}],"usage":null}

data: [DONE]

`,
			calls:     []ToolCall{toolCall("c1", "lookup", arguments)},
			reasoning: "first second",
		},
		{
			protocol: ProtocolOpenAIResponses,
			stream: `event: response.output_item.added
data: {"output_index":0,"item":{"type":"function_call","call_id":"call_1","name":"lookup","arguments":""}}

event: response.output_item.added
data: {"output_index":1,"item":{"type":"function_call"}}

event: response.function_call_arguments.delta
data: {"output_index":0,"delta":"{\"path\":"}

event: response.function_call_arguments.delta
data: {"output_index":1,"delta":"{}"}

event: response.function_call_arguments.delta
data: {"output_index":0,"delta":"\"sample\"}"}

event: response.output_item.done
data: {"output_index":0,"item":{"type":"function_call","arguments":""}}

event: response.output_item.done
data: {"output_index":1,"item":{"type":"function_call","call_id":"call_2","name":"count","arguments":"{\"limit\":2}"}}

event: response.completed
data: {"response":{"usage":{"input_tokens":11,"output_tokens":7}}}

`,
			calls: []ToolCall{toolCall("call_1", "lookup", arguments), toolCall("call_2", "count", `{"limit":2}`)},
		},
		{
			protocol: ProtocolAnthropic,
			stream: `event: message_start
data: {"message":{"usage":{"input_tokens":11}}}

event: content_block_start
data: {"index":0,"content_block":{"type":"tool_use","id":"call_1","name":"lookup","input":{}}}

event: content_block_delta
data: {"index":0,"delta":{"type":"input_json_delta","partial_json":"{\"path\":"}}

event: content_block_delta
data: {"index":0,"delta":{"type":"input_json_delta","partial_json":"\"sample\"}"}}

event: message_delta
data: {"usage":{"output_tokens":7}}

event: message_delta
data: {"delta":{"stop_reason":"tool_use"}}

event: message_stop
data: {}

`,
			calls: []ToolCall{toolCall("call_1", "lookup", arguments)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.protocol, func(t *testing.T) {
			reply, usage, err := ParseSSE(tt.protocol, strings.NewReader(tt.stream))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(reply.ToolCalls, tt.calls) {
				t.Errorf("tool calls = %+v, want %+v", reply.ToolCalls, tt.calls)
			}
			if tt.protocol == ProtocolOpenAIChat {
				if len(reply.ToolCalls) != 1 || reply.ToolCalls[0].ID != "c1" || reply.ToolCalls[0].Function.Name != "lookup" || reply.ToolCalls[0].Function.Arguments != arguments {
					t.Errorf("Chat tool call = %+v, want ID c1, name lookup, and arguments %q", reply.ToolCalls, arguments)
				}
			}
			if usage != (Usage{PromptTokens: 11, CompletionTokens: 7}) {
				t.Errorf("usage = %+v, want 11 input tokens and 7 output tokens", usage)
			}
			if reply.Reasoning != tt.reasoning {
				t.Errorf("reasoning = %q, want %q", reply.Reasoning, tt.reasoning)
			}
		})
	}
}

func TestMultiTurnToolRequestBodies(t *testing.T) {
	messages := []Message{
		{Role: "system"},
		{Role: "user", Content: "question"},
		{Role: "assistant", ToolCalls: []ToolCall{toolCall("call_1", "count", "")}},
		{Role: "tool", ToolCallID: "call_1", Content: "3"},
		{Role: "assistant", Content: "checking", ToolCalls: []ToolCall{toolCall("call_2", "lookup", `{"path":"sample"}`)}},
		{Role: "tool", ToolCallID: "call_2", Content: "found"},
	}
	tests := []struct {
		protocol string
		wantJSON string
	}{
		{
			protocol: ProtocolOpenAIResponses,
			wantJSON: `{"model":"m","instructions":"","input":[
				{"type":"message","role":"user","content":"question"},
				{"type":"function_call","call_id":"call_1","name":"count","arguments":"{}"},
				{"type":"function_call_output","call_id":"call_1","output":"3"},
				{"type":"message","role":"assistant","content":"checking"},
				{"type":"function_call","call_id":"call_2","name":"lookup","arguments":"{\"path\":\"sample\"}"},
				{"type":"function_call_output","call_id":"call_2","output":"found"}
			]}`,
		},
		{
			protocol: ProtocolAnthropic,
			wantJSON: `{"model":"m","max_tokens":8192,"messages":[
				{"role":"user","content":[{"type":"text","text":"question"}]},
				{"role":"assistant","content":[{"type":"tool_use","id":"call_1","name":"count","input":{}}]},
				{"role":"user","content":[{"type":"tool_result","tool_use_id":"call_1","content":"3"}]},
				{"role":"assistant","content":[{"type":"text","text":"checking"},{"type":"tool_use","id":"call_2","name":"lookup","input":{"path":"sample"}}]},
				{"role":"user","content":[{"type":"tool_result","tool_use_id":"call_2","content":"found"}]}
			]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.protocol, func(t *testing.T) {
			c := Client{Protocol: tt.protocol, Model: "m"}
			payload, err := json.Marshal(c.requestBody(messages, nil))
			if err != nil {
				t.Fatal(err)
			}
			var got, want map[string]any
			if err := json.Unmarshal(payload, &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(tt.wantJSON), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("request = %s, want %s", payload, tt.wantJSON)
			}
		})
	}
}

func TestAnthropicInvalidToolInputsBecomeEmptyObjects(t *testing.T) {
	c := Client{Protocol: ProtocolAnthropic, Model: "m"}
	for _, input := range []string{"null", "[]", "42", "{} {}", "{broken"} {
		t.Run(input, func(t *testing.T) {
			body := c.requestBody([]Message{{Role: "assistant", ToolCalls: []ToolCall{toolCall("call_1", "count", input)}}}, nil)
			messages := body["messages"].([]map[string]any)
			blocks := messages[0]["content"].([]map[string]any)
			if len(blocks) != 1 || !reflect.DeepEqual(blocks[0]["input"], map[string]any{}) {
				t.Errorf("content = %v, want one tool_use with empty object input", blocks)
			}
		})
	}
}

func TestNewClientTimeouts(t *testing.T) {
	tests := []struct {
		name           string
		baseURL        string
		timeoutSeconds int
		header, idle   time.Duration
	}{
		{"localhost", "http://localhost:1234/v1", 0, 120 * time.Second, 120 * time.Second},
		{"loopback", "http://127.0.0.1:1234/v1", 0, 120 * time.Second, 120 * time.Second},
		{"remote", "https://example.com/v1", 0, 90 * time.Second, 60 * time.Second},
		{"explicit override", "http://localhost:1234/v1", 23, 23 * time.Second, 23 * time.Second},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewClient(Settings{Provider: "custom", BaseURL: tt.baseURL, TimeoutSeconds: tt.timeoutSeconds})
			tr := c.HTTP.Transport.(*http.Transport)
			if c.HeaderTimeout != tt.header || tr.ResponseHeaderTimeout != tt.header || c.IdleTimeout != tt.idle {
				t.Errorf("header = %v, transport header = %v, idle = %v, want header %v and idle %v",
					c.HeaderTimeout, tr.ResponseHeaderTimeout, c.IdleTimeout, tt.header, tt.idle)
			}
		})
	}
	tr := newHTTP1Client(23*time.Second, true).Transport.(*http.Transport)
	if tr.ResponseHeaderTimeout != 23*time.Second || tr.ExpectContinueTimeout != 2*time.Second ||
		!tr.DisableKeepAlives || !tr.TLSClientConfig.InsecureSkipVerify {
		t.Errorf("unexpected HTTP/1.1 fallback transport: %+v", tr)
	}
}

func TestIdleReadTimeoutRetriesWholeStream(t *testing.T) {
	var tries atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		if tries.Add(1) == 1 {
			io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"partial\"}}]}\n\n")
			w.(http.Flusher).Flush()
			<-r.Context().Done()
			return
		}
		io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"complete\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var attempts []AttemptLog
	c := NewClient(Settings{Provider: "custom", BaseURL: server.URL, Model: "m", NoKey: true})
	c.IdleTimeout = 100 * time.Millisecond
	c.OnAttempt = func(attempt AttemptLog) { attempts = append(attempts, attempt) }
	c.OnRetry = func(attempt, max int, reason string, wait time.Duration) {
		if attempt != 1 || max != 3 || reason != context.DeadlineExceeded.Error() || wait <= 0 {
			t.Errorf("retry = attempt %d/%d, reason %q, wait %v", attempt, max, reason, wait)
		}
	}
	reply, _, err := c.Chat(ctx, nil, nil)
	if err != nil || reply.Content != "complete" || tries.Load() != 2 {
		t.Fatalf("reply = %+v, err = %v, requests = %d", reply, err, tries.Load())
	}
	if len(attempts) != 2 || !attempts[0].Transient || attempts[0].Status != http.StatusOK || attempts[1].Err != "success" {
		t.Errorf("attempts = %+v, want a transient timeout followed by success", attempts)
	}
}

func TestIdleTimeoutReaderWithoutTimeout(t *testing.T) {
	reader := idleTimeoutReader{body: io.NopCloser(iotest.ErrReader(http.ErrBodyReadAfterClose))}
	_, err := reader.Read(make([]byte, 1))
	if !errors.Is(err, http.ErrBodyReadAfterClose) || isTransientError(err, http.StatusOK) {
		t.Errorf("ordinary closed body error = %v, want the original non-transient error", err)
	}
}
