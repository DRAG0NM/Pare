package advisor

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Tool is something the model may call. Every tool is read-only.
type Tool struct {
	Name        string
	Description string
	Parameters  string // JSON schema
	Run         func(ctx context.Context, args json.RawMessage) (string, error)
}

// Event kinds sent to the UI while an investigation runs.
const (
	EventThinking = "thinking"
	EventTool     = "tool"
	EventResult   = "result"
	EventFinding  = "finding"
	EventMessage  = "message"
	EventError    = "error"
	EventDone     = "done"
	EventRunStart = "run_start"
	EventRetry    = "retry"
)

type Event struct {
	Kind           string   `json:"kind"`
	Run            int      `json:"run,omitempty"`
	Depth          string   `json:"depth,omitempty"`
	Step           int      `json:"step"`
	MaxSteps       int      `json:"maxSteps,omitempty"`
	TotalSteps     int      `json:"totalSteps,omitempty"`
	Phase          string   `json:"phase,omitempty"`
	Tool           string   `json:"tool,omitempty"`
	Args           string   `json:"args,omitempty"`
	Text           string   `json:"text,omitempty"`
	Finding        *Finding `json:"finding,omitempty"`
	Tokens         int      `json:"tokens,omitempty"`
	TotalTokens    int      `json:"totalTokens,omitempty"`
	ElapsedMs      int64    `json:"elapsedMs,omitempty"`
	TotalElapsedMs int64    `json:"totalElapsedMs,omitempty"`
}

type chatter interface {
	Chat(ctx context.Context, messages []Message, tools []ToolSpec) (Message, Usage, error)
}

type Agent struct {
	// IDPrefix keeps finding IDs unique when a later run continues an earlier one.
	IDPrefix       string
	RunNumber      int
	Depth          string
	PriorVisited   []string
	PriorSteps     int
	PriorTokens    int
	PriorElapsedMs int64
	Client         chatter
	Tools          []Tool
	MaxSteps       int
	// ResultLimit bounds how much of one tool result goes back to the model.
	ResultLimit   int
	CompactEvery  int
	CompactLength int
	Emit          func(Event)
	// Coverage, when set, lists large directories no tool call has touched yet. The agent
	// shows them to the model once, at two thirds of the budget or when it stops early.
	Coverage func(visited []string) []string
}

type SessionOutcome struct {
	Findings []Finding
	Visited  []string
	Steps    int
	MaxSteps int
	Tokens   int
	Duration time.Duration
}

const reportFindingSchema = `{
  "type": "object",
  "properties": {
    "title": {"type": "string", "description": "一句话标题，例如“罗技 G HUB 更新包残留 35.8 GB”"},
    "summary": {"type": "string", "description": "这是什么、在哪里"},
    "cause": {"type": "string", "description": "为什么会产生，根因是什么"},
    "paths": {"type": "array", "items": {"type": "string"}, "description": "涉及的完整路径"},
    "bytes": {"type": "integer", "description": "处理后预计可回收的字节数"},
    "risk": {"type": "string", "enum": ["safe", "rebuildable", "careful", "system"], "description": "safe=纯垃圾；rebuildable=缓存可重建；careful=可能含用户数据或仍在使用；system=系统或驱动组件"},
    "confidence": {"type": "string", "enum": ["high", "medium", "low"]},
    "regrowth": {"type": "string", "description": "清理后会不会再长出来，怎么防止"},
    "prevention": {
      "type": "array",
      "description": "防止再次长出来的具体动作（可选），例如给日志设上限、关闭自动下载；kind 只能是 template、command、config、manual",
      "items": {
        "type": "object",
        "properties": {
          "kind": {"type": "string", "enum": ["template", "command", "config", "manual"]},
          "label": {"type": "string"},
          "explain": {"type": "string", "description": "做了会怎样、怎么恢复"},
          "template": {"type": "string"},
          "params": {"type": "object", "additionalProperties": {"type": "string"}},
          "command": {"type": "string"}
        },
        "required": ["kind", "label", "explain"]
      }
    },
    "evidence": {"type": "array", "items": {"type": "string"}, "description": "支撑结论的具体事实，每条一句，来自工具结果"},
    "actions": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "kind": {"type": "string", "enum": ["quarantine", "template", "command", "config", "manual"]},
          "label": {"type": "string"},
          "explain": {"type": "string", "description": "做了会怎样、有什么风险"},
          "bytes": {"type": "integer"},
          "paths": {"type": "array", "items": {"type": "string"}, "description": "kind=quarantine 时要移入隔离区的路径"},
          "template": {"type": "string", "description": "kind=template 时的模板 ID"},
          "params": {"type": "object", "additionalProperties": {"type": "string"}},
          "command": {"type": "string", "description": "kind=command 时的完整命令，原样展示给用户"}
        },
        "required": ["kind", "label", "explain"]
      }
    }
  },
  "required": ["title", "summary", "cause", "bytes", "risk", "confidence", "evidence", "actions"]
}`

// Run drives the conversation until the model stops calling tools or MaxSteps is reached.
// It returns the findings reported along the way.
func (a Agent) Run(ctx context.Context, system, user string) ([]Finding, error) {
	out, err := a.RunSession(ctx, system, user)
	return out.Findings, err
}

func (a Agent) RunSession(ctx context.Context, system, user string) (SessionOutcome, error) {
	started := time.Now()
	emit := a.Emit
	if emit == nil {
		emit = func(Event) {}
	}
	maxSteps := a.MaxSteps
	if maxSteps <= 0 {
		maxSteps = 40
	}
	run := a.RunNumber
	if run <= 0 {
		run = 1
	}
	limit := a.ResultLimit
	if limit <= 0 {
		limit = 8000
	}

	tools := map[string]Tool{}
	specs := make([]ToolSpec, 0, len(a.Tools)+1)
	for _, tool := range append(a.Tools, Tool{Name: "report_finding", Description: "报告一条发现。每个独立问题调用一次；没有证据的猜测不要报告。", Parameters: reportFindingSchema}) {
		tools[tool.Name] = tool
		var spec ToolSpec
		spec.Type = "function"
		spec.Function.Name = tool.Name
		spec.Function.Description = tool.Description
		spec.Function.Parameters = json.RawMessage(tool.Parameters)
		specs = append(specs, spec)
	}

	messages := []Message{{Role: "system", Content: system}, {Role: "user", Content: user}}
	var findings []Finding
	tokens := 0
	nudged, wrapping := false, false
	samples := map[string]int{}
	stepStart := map[int]int{}
	compacted := 0
	compactInterval := a.CompactEvery
	if compactInterval <= 0 {
		compactInterval = compactEvery
	}
	compactLength := a.CompactLength
	if compactLength <= 0 {
		compactLength = compactedLength
	}
	visited := append([]string(nil), a.PriorVisited...)
	currentStep := 0
	emitEvent := func(e Event) {
		e.Run = run
		e.Depth = a.Depth
		e.MaxSteps = maxSteps
		e.TotalSteps = a.PriorSteps + currentStep
		e.TotalTokens = a.PriorTokens + tokens
		e.ElapsedMs = time.Since(started).Milliseconds()
		e.TotalElapsedMs = a.PriorElapsedMs + e.ElapsedMs
		if e.Tokens == 0 {
			e.Tokens = tokens
		}
		emit(e)
	}
	covered := a.Coverage == nil
	remind := func() bool {
		if covered {
			return false
		}
		covered = true
		blind := a.Coverage(visited)
		if len(blind) == 0 {
			return false
		}
		messages = append(messages, Message{Role: "user", Content: fmt.Sprintf(coveragePrompt, "- "+strings.Join(blind, "\n- "))})
		return true
	}
	for step := 1; step <= maxSteps+wrapUpSteps; step++ {
		currentStep = step
		if err := ctx.Err(); err != nil {
			return SessionOutcome{Findings: findings, Visited: visited, Steps: min(step-1, maxSteps), MaxSteps: maxSteps, Tokens: tokens, Duration: time.Since(started)}, err
		}
		stepStart[step] = len(messages)
		if step > compactInterval && step%compactInterval == 1 {
			compacted = compactTo(messages, compacted, stepStart[step-compactInterval], compactLength)
		}
		if step == maxSteps+1 {
			// Out of investigation steps: let the model report what it already knows
			// instead of losing the whole run.
			wrapping = true
			messages = append(messages, Message{Role: "user", Content: wrapUpPrompt})
			emitEvent(Event{Kind: EventMessage, Step: step, Phase: "wrapping", Text: fmt.Sprintf("已用完 %d 步调查，正在整理已确认的问题…", maxSteps)})
		}
		available := specs
		if wrapping {
			available = specs[len(specs)-1:]
		}
		emitEvent(Event{Kind: EventThinking, Step: step, Tokens: tokens, Phase: func() string {
			if wrapping {
				return "wrapping"
			}
			return "investigating"
		}()})
		chatClient := a.Client
		if client, ok := chatClient.(Client); ok {
			previous := client.OnRetry
			client.OnRetry = func(attempt, maximum int, reason string, wait time.Duration) {
				if previous != nil {
					previous(attempt, maximum, reason, wait)
				}
				emitEvent(Event{Kind: EventRetry, Step: step, Phase: "retrying", Text: fmt.Sprintf("瞬时错误，%d/%d 次重试将在 %.1f 秒后进行：%s", attempt, maximum, wait.Seconds(), reason)})
			}
			chatClient = client
		}
		reply, usage, err := chatClient.Chat(ctx, messages, available)
		if err != nil {
			emitEvent(Event{Kind: EventError, Step: step, Text: err.Error()})
			return SessionOutcome{Findings: findings, Visited: visited, Steps: min(step, maxSteps), MaxSteps: maxSteps, Tokens: tokens, Duration: time.Since(started)}, err
		}
		tokens += usage.PromptTokens + usage.CompletionTokens
		messages = append(messages, reply)

		if len(reply.ToolCalls) == 0 {
			// Stopping with budget left: check the blind spots before accepting.
			if !wrapping && step < maxSteps-coverageReserve && remind() {
				continue
			}
			text := reply.Content
			if strings.TrimSpace(text) == "" {
				if strings.TrimSpace(reply.Reasoning) != "" {
					text = "模型仅返回了思考过程，未给出最终总结：" + clip(reply.Reasoning, 1200)
				} else {
					text = "模型返回了空内容，未给出有效结论。"
				}
			}
			emitEvent(Event{Kind: EventMessage, Step: step, Text: text, Tokens: tokens})
			emitEvent(Event{Kind: EventDone, Step: step, Tokens: tokens})
			return SessionOutcome{Findings: findings, Visited: visited, Steps: min(step, maxSteps), MaxSteps: maxSteps, Tokens: tokens, Duration: time.Since(started)}, nil
		}
		if reply.Content != "" {
			emitEvent(Event{Kind: EventMessage, Step: step, Text: reply.Content})
		}
		for _, call := range reply.ToolCalls {
			name, args := call.Function.Name, call.Function.Arguments
			var result string
			if name == "report_finding" {
				var finding Finding
				if err := json.Unmarshal([]byte(args), &finding); err != nil {
					result = "参数不是合法的 JSON：" + err.Error()
				} else {
					finding.normalize()
					visited = append(visited, finding.Paths...)
					finding.ID = a.IDPrefix + "f" + strconv.Itoa(len(findings)+1)
					findings = append(findings, finding)
					emitEvent(Event{Kind: EventFinding, Step: step, Finding: &finding})
					result = "已记录 " + finding.ID
				}
			} else if wrapping {
				result = "调查步数已用完，现在只能调用 report_finding。"
			} else {
				emitEvent(Event{Kind: EventTool, Step: step, Tool: name, Args: args})
				if path := visitedPath(args); path != "" {
					visited = append(visited, path)
				}
				result = a.call(ctx, tools, name, args) + samplingNote(samples, name, args)
				emitEvent(Event{Kind: EventResult, Step: step, Tool: name, Text: clip(result, 2000)})
			}
			messages = append(messages, Message{Role: "tool", ToolCallID: call.ID, Content: clip(result, limit)})
		}
		if !wrapping && step == maxSteps*2/3 {
			remind()
		}
		if !nudged && !wrapping && len(findings) == 0 && step >= maxSteps*6/10 {
			nudged = true
			messages = append(messages, Message{Role: "user", Content: fmt.Sprintf(nudgePrompt, step, maxSteps)})
		}
	}
	currentStep = maxSteps + wrapUpSteps
	emitEvent(Event{Kind: EventMessage, Step: currentStep, Text: "调查结束（步数用完）。", Tokens: tokens})
	emitEvent(Event{Kind: EventDone, Step: currentStep, Tokens: tokens})
	return SessionOutcome{Findings: findings, Visited: visited, Steps: maxSteps, MaxSteps: maxSteps, Tokens: tokens, Duration: time.Since(started)}, nil
}

// coverageReserve is the least budget left for an early-stop coverage check to be worth it.
const coverageReserve = 5

// wrapUpSteps are extra rounds after MaxSteps in which only report_finding is offered.
const wrapUpSteps = 6

// Every compactEvery steps, tool results older than that many steps are shortened. Doing
// it in batches rather than every step keeps the request prefix stable in between, so
// providers with prompt caching (DeepSeek) can still reuse it.
const (
	compactEvery    = 10
	compactedLength = 600
)

// compact shortens tool results in messages[from:until] and returns the new watermark.
func compact(messages []Message, from, until int) int {
	return compactTo(messages, from, until, compactedLength)
}

func compactTo(messages []Message, from, until, limit int) int {
	for i := from; i < until; i++ {
		if messages[i].Role == "tool" && len([]rune(messages[i].Content)) > limit {
			messages[i].Content = clip(messages[i].Content, limit) + "（较早的工具结果已压缩；需要细节请重新查询）"
		}
	}
	return max(from, until)
}

const nudgePrompt = `（系统提醒）你已经用了 %d/%d 步，还没有报告任何发现。请先用 report_finding 报告已经有证据的问题，再决定是否继续调查；剩余步数请优先用在占用最大的位置。`

const wrapUpPrompt = `（系统提醒）调查步数已经用完。请根据目前已经掌握的证据，用 report_finding 逐条报告所有已确认或基本确认的问题（证据不足的把 confidence 设为 low），全部报告完后用一段话总结。不要再调用其他工具。`

// samplingNote warns the model after it reads many files of one directory one by one.
func samplingNote(samples map[string]int, name, args string) string {
	if name != "file_head" && name != "read_text" {
		return ""
	}
	var parsed struct {
		Path string `json:"path"`
	}
	if json.Unmarshal([]byte(args), &parsed) != nil || parsed.Path == "" {
		return ""
	}
	key := filepath.Dir(parsed.Path)
	samples[key]++
	if samples[key] <= 4 {
		return ""
	}
	return fmt.Sprintf("\n（提示：你已经在 %s 里逐个读了 %d 个文件，样本已经足够。请根据已有证据下结论，或换到占用更大的位置。）", key, samples[key])
}

func (a Agent) call(ctx context.Context, tools map[string]Tool, name, args string) string {
	tool, ok := tools[name]
	if !ok || tool.Run == nil {
		return "没有这个工具：" + name
	}
	if args == "" {
		args = "{}"
	}
	callCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	result, err := tool.Run(callCtx, json.RawMessage(args))
	if err != nil {
		return "工具出错：" + err.Error()
	}
	return result
}
