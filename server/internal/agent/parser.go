package agent

import (
	"fmt"
	"strings"
)

type thoughtBoard struct {
	order   []string
	text    map[string]string
	pending map[string]string
}

func newThoughtBoard() *thoughtBoard {
	return &thoughtBoard{
		text:    map[string]string{},
		pending: map[string]string{},
	}
}

func (b *thoughtBoard) set(id, text string, pending bool) string {
	if id == "" {
		id = "thought"
	}
	if _, ok := b.text[id]; !ok {
		b.order = append(b.order, id)
	}
	b.text[id] = text
	if pending {
		b.pending[id] = text
	}
	return b.joined()
}

func (b *thoughtBoard) dropMatching(final string) string {
	final = strings.TrimSpace(final)
	for id, text := range b.pending {
		if strings.TrimSpace(text) == final {
			delete(b.text, id)
			delete(b.pending, id)
		}
	}
	return b.joined()
}

func (b *thoughtBoard) joined() string {
	var parts []string
	for _, id := range b.order {
		text := strings.TrimSpace(b.text[id])
		if text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, "\n\n")
}

func sessionIDFromEvent(obj map[string]any) string {
	if id := stringField(obj, "session_id", "sessionId", "conversation_id", "conversationId", "thread_id"); id != "" {
		return id
	}
	if step, ok := obj["step_update"].(map[string]any); ok {
		if id := stringField(step, "conversation_id", "conversationId"); id != "" {
			return id
		}
	}
	return ""
}

func stringField(obj map[string]any, keys ...string) string {
	for _, key := range keys {
		if s, ok := obj[key].(string); ok && strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

func eventText(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case []any:
		var parts []string
		for _, part := range t {
			if s, ok := part.(string); ok && s != "" {
				parts = append(parts, s)
				continue
			}
			if text := eventText(part); text != "" {
				parts = append(parts, text)
			}
		}
		return strings.Join(parts, "\n")
	case map[string]any:
		for _, key := range []string{"text", "content", "output", "message", "summary"} {
			if s, ok := t[key].(string); ok && s != "" {
				return s
			}
		}
		for _, key := range []string{"text", "content", "output", "summary"} {
			if text := eventText(t[key]); text != "" {
				return text
			}
		}
		return ""
	default:
		return ""
	}
}

func toolDetail(v any) string {
	if s, ok := v.(string); ok {
		return strings.TrimSpace(s)
	}
	m, ok := v.(map[string]any)
	if !ok {
		return ""
	}
	for _, key := range []string{"command", "cmd", "CommandLine", "query", "Query", "path", "Path", "file_path", "target_file", "pattern", "description", "toolSummary", "prompt", "Prompt"} {
		if s, ok := m[key].(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func codexItemID(item map[string]any, fallback string) string {
	if id, _ := item["id"].(string); id != "" {
		return id
	}
	return fallback
}

// ParseStreamJSONEvent normalizes JSONL output from agy, claude, grok, and codex CLIs.
func ParseStreamJSONEvent(obj map[string]any, onEvent func(kind, content string)) {
	evType, _ := obj["type"].(string)
	if evType == "" {
		evType, _ = obj["event"].(string)
	}

	switch evType {
	case "text":
		if data, ok := obj["data"].(string); ok && data != "" {
			onEvent("text", data)
			return
		}
	case "thought":
		if data, ok := obj["data"].(string); ok && data != "" {
			onEvent("thinking", data)
			return
		}
	case "message":
		if role, _ := obj["role"].(string); role == "assistant" {
			if content, _ := obj["content"].(string); content != "" {
				onEvent("text", content)
				return
			}
		}
	case "tool_use":
		name := stringField(obj, "tool_name", "name", "toolName")
		if name == "" {
			name = "tool"
		}
		detail := toolDetail(obj["parameters"])
		if detail == "" {
			detail = toolDetail(obj["input"])
		}
		line := "Using tool: " + name
		if detail != "" {
			line += " — " + detail
		}
		onEvent("tool", line)
		onEvent("log", line+"\n")
		return
	case "tool_result":
		if out := eventText(obj["output"]); out != "" {
			onEvent("tool_output", out)
		}
		return
	case "tool_call":
		name := stringField(obj, "toolName", "title", "name")
		if name == "" {
			name = "tool"
		}
		detail := toolDetail(obj["rawInput"])
		line := "Executing: " + name
		if detail != "" {
			line += " — " + detail
		}
		onEvent("tool", line)
		onEvent("log", line+"\n")
		return
	case "tool_call_update":
		out := eventText(obj["rawOutput"])
		if out == "" {
			out = eventText(obj["content"])
		}
		if out != "" {
			onEvent("tool_output", out)
		}
		return
	case "error":
		msg, _ := obj["message"].(string)
		if msg == "" {
			msg = eventText(obj["error"])
		}
		if msg != "" {
			onEvent("log", "error: "+msg+"\n")
			onEvent("error", msg)
		}
		return
	case "end", "turn.completed", "thread.started", "turn.started", "init":
		onEvent("log", evType+"\n")
		return
	case "stream_event":
		if inner, ok := obj["event"].(map[string]any); ok {
			ParseStreamJSONEvent(inner, onEvent)
		}
		return
	case "content_block_start":
		if block, ok := obj["content_block"].(map[string]any); ok {
			if kind, _ := block["type"].(string); kind == "tool_use" {
				name, _ := block["name"].(string)
				if name == "" {
					name = "tool"
				}
				onEvent("tool", "Using tool: "+name)
				onEvent("log", "tool "+name+"\n")
			}
		}
		return
	}

	// Antigravity stream-json step_update
	if evType == "step_update" {
		step, _ := obj["step_update"].(map[string]any)
		if step == nil {
			return
		}
		stepType, _ := step["step_type"].(string)
		switch stepType {
		case "agent_response":
			if d, _ := step["text_delta"].(string); d != "" {
				onEvent("text", d)
			}
			if d, _ := step["thinking_delta"].(string); d != "" {
				onEvent("thinking", d)
			} else if t := eventText(step["thinking"]); t != "" {
				onEvent("thinking", t+"\n\n")
			} else if t := eventText(step["thought"]); t != "" {
				onEvent("thinking", t+"\n\n")
			}
		case "tool":
			name, _ := step["tool_name"].(string)
			if name == "" {
				name = "tool"
			}
			info, _ := step["tool_info"].(map[string]any)
			var detail string
			if info != nil {
				detail = toolDetail(info["parameters"])
			}
			state, _ := step["state"].(string)
			line := name
			if state != "" {
				line += " (" + state + ")"
			}
			if detail != "" {
				line += " — " + detail
			}
			onEvent("tool", line)
			onEvent("log", "tool "+line+"\n")
			if info != nil {
				if out := eventText(info["output"]); out != "" {
					onEvent("tool_output", out)
				}
			}
		}
		return
	}

	if evType == "result" {
		if res, ok := obj["result"].(map[string]any); ok {
			if resp, _ := res["response"].(string); resp != "" {
				onEvent("replace_text", resp)
			}
			if status, _ := res["status"].(string); status != "" && status != "SUCCESS" {
				errText, _ := res["error"].(string)
				if errText == "" {
					errText = status
				}
				onEvent("error", errText)
			}
			onEvent("log", "agent finished\n")
			return
		}
		if res, ok := obj["result"].(string); ok && res != "" {
			onEvent("replace_text", res)
			return
		}
	}

	if th, ok := obj["thinking"].(string); ok && th != "" {
		onEvent("thinking", th+"\n\n")
	}
	if th, ok := obj["thought"].(string); ok && th != "" {
		onEvent("thinking", th+"\n\n")
	}

	// Claude assistant & delta events
	if evType == "assistant" {
		if msg, ok := obj["message"].(map[string]any); ok {
			if parts, ok := msg["content"].([]any); ok {
				for _, p := range parts {
					pm, _ := p.(map[string]any)
					pt, _ := pm["type"].(string)
					switch pt {
					case "thinking":
						if t, _ := pm["thinking"].(string); t != "" {
							onEvent("thinking", t+"\n\n")
						}
					case "tool_use":
						name, _ := pm["name"].(string)
						onEvent("tool", fmt.Sprintf("Using tool: %s", name))
					case "text":
						if t, _ := pm["text"].(string); t != "" {
							onEvent("text", t)
						}
					}
				}
				return
			}
		}
	}

	if evType == "content_block_delta" {
		if delta, ok := obj["delta"].(map[string]any); ok {
			dt, _ := delta["type"].(string)
			if dt == "thinking_delta" {
				if t, _ := delta["thinking"].(string); t != "" {
					onEvent("thinking", t)
				}
				return
			}
			if dt == "text_delta" {
				if t, _ := delta["text"].(string); t != "" {
					onEvent("text", t)
				}
				return
			}
		}
	}

	// Codex item.* JSONL events
	if item, ok := obj["item"].(map[string]any); ok {
		it, _ := item["type"].(string)
		text := eventText(item["text"])
		if text == "" {
			text = eventText(item["content"])
		}
		if text == "" {
			text = eventText(item["summary"])
		}
		phase := stringField(item, "phase", "channel")
		if phase == "" {
			phase = stringField(obj, "phase", "channel")
		}
		switch it {
		case "reasoning", "agent_reasoning":
			if text != "" {
				onEvent("thinking_item", codexItemID(item, "reasoning")+"\n"+text)
			}
			return
		case "agent_message":
			if text == "" {
				return
			}
			if phase == "final_answer" || phase == "final" {
				onEvent("replace_text", text)
				return
			}
			onEvent("pending_message", codexItemID(item, "message")+"\n"+text)
			return
		case "todo_list":
			var lines []string
			if items, ok := item["items"].([]any); ok {
				for _, todo := range items {
					m, _ := todo.(map[string]any)
					if m == nil {
						continue
					}
					mark := " "
					if done, _ := m["completed"].(bool); done {
						mark = "x"
					}
					t, _ := m["text"].(string)
					lines = append(lines, "- ["+mark+"] "+t)
				}
			}
			if len(lines) > 0 {
				onEvent("tool", strings.Join(lines, "\n"))
			}
			return
		case "command_execution", "exec_command", "tool_call", "function_call", "mcp_tool_call", "web_search", "file_change", "collab_tool_call":
			detail := eventText(item["command"])
			if detail == "" {
				detail = eventText(item["query"])
			}
			if detail == "" {
				detail = toolDetail(item["arguments"])
			}
			if detail == "" {
				detail = toolDetail(item["input"])
			}
			if detail == "" {
				detail = it
			}
			onEvent("tool", it+": "+detail)
			out := eventText(item["aggregated_output"])
			if out == "" {
				out = eventText(item["output"])
			}
			if out != "" {
				onEvent("tool_output", out)
			}
			onEvent("log", it+" "+detail+"\n")
			return
		}
	}

	if t, ok := obj["text"].(string); ok && t != "" {
		onEvent("text", t)
	} else if c, ok := obj["content"].(string); ok && c != "" {
		onEvent("text", c)
	}
}
