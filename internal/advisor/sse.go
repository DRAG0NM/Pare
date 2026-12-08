package advisor

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// ParseSSE consumes one complete SSE response. It intentionally returns an error on an
// incomplete stream so the caller can retry the whole idempotent request.
func ParseSSE(protocol string, r io.Reader) (Message, Usage, error) {
	s := bufio.NewScanner(r)
	s.Buffer(make([]byte, 4096), 8<<20)
	var data strings.Builder
	var event string
	var out Message
	out.Role = "assistant"
	var usage Usage
	calls := map[string]int{}
	saw := false
	completed := false
	flush := func() error {
		raw := strings.TrimSpace(data.String())
		data.Reset()
		if raw == "" {
			return nil
		}
		if raw == "[DONE]" {
			saw = true
			completed = true
			return nil
		}
		saw = true
		var v map[string]any
		if err := json.Unmarshal([]byte(raw), &v); err != nil {
			return fmt.Errorf("无法解析 SSE 事件：%w", err)
		}
		if protocol == ProtocolAnthropic {
			switch event {
			case "content_block_start":
				i := intValue(v["index"])
				b, _ := v["content_block"].(map[string]any)
				typ, _ := b["type"].(string)
				if typ == "tool_use" {
					id, _ := b["id"].(string)
					name, _ := b["name"].(string)
					out.ToolCalls = append(out.ToolCalls, ToolCall{ID: id, Type: "function", Function: struct {
						Name      string `json:"name"`
						Arguments string `json:"arguments"`
					}{Name: name}})
					calls[fmt.Sprint(i)] = len(out.ToolCalls) - 1
				} else if typ == "thinking" {
					out.Reasoning += str(b["thinking"])
				} else {
					out.Content += str(b["text"])
				}
			case "content_block_delta":
				i := intValue(v["index"])
				d, _ := v["delta"].(map[string]any)
				switch d["type"] {
				case "text_delta":
					out.Content += str(d["text"])
				case "thinking_delta":
					out.Reasoning += str(d["thinking"])
				case "input_json_delta":
					n, ok := calls[fmt.Sprint(i)]
					if ok {
						out.ToolCalls[n].Function.Arguments += str(d["partial_json"])
					}
				}
			case "message_start":
				m, _ := v["message"].(map[string]any)
				if u, ok := m["usage"].(map[string]any); ok {
					usage.PromptTokens = intValue(u["input_tokens"])
				}
			case "message_delta":
				if u, ok := v["usage"].(map[string]any); ok {
					usage.CompletionTokens = intValue(u["output_tokens"])
				}
			case "message_stop":
				completed = true
			case "error":
				return fmt.Errorf("Anthropic 接口流返回错误：%s", raw)
			}
			return nil
		}
		if protocol == ProtocolOpenAIResponses {
			switch event {
			case "response.output_item.added", "response.output_item.done":
				i := intValue(v["output_index"])
				item, _ := v["item"].(map[string]any)
				typ := str(item["type"])
				if typ == "function_call" {
					key := fmt.Sprint(i)
					n, ok := calls[key]
					if !ok {
						out.ToolCalls = append(out.ToolCalls, ToolCall{Type: "function"})
						n = len(out.ToolCalls) - 1
						calls[key] = n
					}
					call := &out.ToolCalls[n]
					if call.ID == "" {
						call.ID = str(item["call_id"])
					}
					if call.Function.Name == "" {
						call.Function.Name = str(item["name"])
					}
					if args := str(item["arguments"]); args != "" {
						call.Function.Arguments = args
					}
				} else if typ == "message" && out.Content == "" {
					c, _ := item["content"].([]any)
					for _, x := range c {
						b, _ := x.(map[string]any)
						out.Content += str(b["text"])
					}
				}
			case "response.output_text.delta":
				out.Content += str(v["delta"])
			case "response.reasoning_text.delta", "response.reasoning_summary_text.delta":
				out.Reasoning += str(v["delta"])
			case "response.function_call_arguments.delta":
				key := fmt.Sprint(intValue(v["output_index"]))
				if n, ok := calls[key]; ok {
					out.ToolCalls[n].Function.Arguments += str(v["delta"])
				}
			case "response.completed", "response.incomplete":
				completed = true
				r, _ := v["response"].(map[string]any)
				if u, ok := r["usage"].(map[string]any); ok {
					usage.PromptTokens = intValue(u["input_tokens"])
					usage.CompletionTokens = intValue(u["output_tokens"])
				}
			case "response.failed", "error":
				return fmt.Errorf("Responses 接口流返回错误：%s", raw)
			}
			return nil
		}
		typ := str(v["object"])
		if typ == "error" || v["error"] != nil {
			return fmt.Errorf("接口流返回错误：%s", raw)
		}
		choices, _ := v["choices"].([]any)
		if u, ok := v["usage"].(map[string]any); ok {
			usage.PromptTokens = intValue(u["prompt_tokens"])
			usage.CompletionTokens = intValue(u["completion_tokens"])
		}
		if len(choices) > 0 {
			ch, _ := choices[0].(map[string]any)
			d, _ := ch["delta"].(map[string]any)
			out.Content += str(d["content"])
			reasoning := str(d["reasoning_content"])
			if reasoning == "" {
				reasoning = str(d["reasoning"])
			}
			out.Reasoning += reasoning
			tc, _ := d["tool_calls"].([]any)
			for _, x := range tc {
				t, _ := x.(map[string]any)
				idx := intValue(t["index"])
				key := fmt.Sprint(idx)
				n, ok := calls[key]
				if !ok {
					out.ToolCalls = append(out.ToolCalls, ToolCall{Type: "function"})
					n = len(out.ToolCalls) - 1
					calls[key] = n
				}
				f, _ := t["function"].(map[string]any)
				if out.ToolCalls[n].ID == "" {
					out.ToolCalls[n].ID = str(t["id"])
				}
				if name := str(f["name"]); name != "" {
					if current := out.ToolCalls[n].Function.Name; current == "" {
						out.ToolCalls[n].Function.Name = name
					} else if name != current {
						out.ToolCalls[n].Function.Name += name
					}
				}
				out.ToolCalls[n].Function.Arguments += str(f["arguments"])
			}
			if fin := str(ch["finish_reason"]); fin != "" {
				completed = true
			}
		}
		return nil
	}
	for s.Scan() {
		line := s.Text()
		if line == "" {
			if err := flush(); err != nil {
				return Message{}, Usage{}, err
			}
			event = ""
			continue
		}
		if strings.HasPrefix(line, ":") {
			continue
		}
		if strings.HasPrefix(line, "event:") {
			event = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		}
		if strings.HasPrefix(line, "data:") {
			if data.Len() > 0 {
				data.WriteByte('\n')
			}
			data.WriteString(strings.TrimSpace(strings.TrimPrefix(line, "data:")))
		}
	}
	if err := s.Err(); err != nil {
		return Message{}, Usage{}, err
	}
	if data.Len() > 0 {
		if err := flush(); err != nil {
			return Message{}, Usage{}, err
		}
	}
	if !saw {
		return Message{}, Usage{}, fmt.Errorf("SSE 流没有返回有效事件")
	}
	if !completed {
		return Message{}, Usage{}, io.ErrUnexpectedEOF
	}
	return out, usage, nil
}
func str(v any) string   { s, _ := v.(string); return s }
func intValue(v any) int { f, _ := v.(float64); return int(f) }
