package agent

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

// agyLiveState tracks the Antigravity conversation ID and any spawned subagents
// so the live watcher can poll their SQLite DBs & transcripts for real-time
// thinking monologues and tool calls.
type agyLiveState struct {
	mu     sync.Mutex
	main   string
	resume string
	floor  int
	subs   map[string]string
}

func (s *agyLiveState) note(obj map[string]any) {
	if s == nil || obj == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.main == "" {
		s.main = sessionIDFromEvent(obj)
	}
	step, _ := obj["step_update"].(map[string]any)
	if step == nil {
		return
	}
	info, _ := step["subagent_info"].(map[string]any)
	if info == nil {
		return
	}
	id := stringField(info, "conversation_id", "conversationId")
	if id == "" || id == s.main {
		return
	}
	label := stringField(info, "role", "type_name")
	if label == "" {
		label = "subagent"
	}
	if s.subs == nil {
		s.subs = map[string]string{}
	}
	s.subs[id] = label
}

func (s *agyLiveState) snapshot() (main, resume string, floor int, subs map[string]string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	main, resume, floor = s.main, s.resume, s.floor
	if len(s.subs) > 0 {
		subs = make(map[string]string, len(s.subs))
		for id, label := range s.subs {
			subs[id] = label
		}
	}
	return main, resume, floor, subs
}

// watchAgyLive polls Antigravity's conversation database and transcript while a turn is running.
func watchAgyLive(ctx context.Context, state *agyLiveState, onEvent func(kind, content string)) {
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	lastThinking := ""
	lastTool := ""
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			main, resume, floor, subs := state.snapshot()
			main = strings.TrimSpace(main)
			if main == "" && len(subs) == 0 {
				continue
			}
			dirs := agyDataDirs()
			var thoughts []string
			tool := ""
			if main != "" {
				start := 0
				if main == resume {
					start = floor
				}
				thoughts, tool = agyThoughts(main, dirs, start, "")
			}
			ids := make([]string, 0, len(subs))
			for id := range subs {
				ids = append(ids, id)
			}
			sort.Strings(ids)
			for _, id := range ids {
				extra, subTool := agyThoughts(id, dirs, 0, subs[id])
				thoughts = append(thoughts, extra...)
				if subTool != "" {
					tool = subTool
				}
			}
			joined := strings.Join(thoughts, "\n\n")
			if joined != "" && joined != lastThinking {
				lastThinking = joined
				onEvent("replace_thinking", joined)
			}
			if tool != "" && tool != lastTool {
				lastTool = tool
				onEvent("tool", tool)
				onEvent("log", "tool "+tool+"\n")
			}
		}
	}
}

func agyThoughts(id string, dirs []string, floor int, label string) (thoughts []string, tool string) {
	steps := mergeAgySteps(readAgyDBSteps(id, dirs, floor), readAgyTranscript(id, dirs, floor))
	prefix := ""
	if label != "" {
		prefix = "[" + label + "]\n"
	}
	for _, step := range steps {
		if step.Thinking != "" {
			thoughts = append(thoughts, prefix+step.Thinking)
		}
		if step.Tool != "" {
			if label != "" {
				tool = "[" + label + "] " + step.Tool
			} else {
				tool = step.Tool
			}
		}
	}
	return thoughts, tool
}

func agyDataDirs() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	return []string{
		filepath.Join(home, ".gemini", "antigravity-cli"),
		filepath.Join(home, ".gemini", "antigravity"),
	}
}

type agyStep struct {
	Index    int
	Thinking string
	Tool     string
}

func readAgyTranscript(conversationID string, dirs []string, minIndex int) []agyStep {
	if conversationID == "" || strings.ContainsAny(conversationID, `/\`) {
		return nil
	}
	var path string
	for _, base := range dirs {
		logs := filepath.Join(base, "brain", conversationID, ".system_generated", "logs")
		for _, name := range []string{"transcript_full.jsonl", "transcript.jsonl"} {
			candidate := filepath.Join(logs, name)
			if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
				path = candidate
				break
			}
		}
		if path != "" {
			break
		}
	}
	if path == "" {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var steps []agyStep
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	for sc.Scan() {
		var obj map[string]any
		if json.Unmarshal(sc.Bytes(), &obj) != nil {
			continue
		}
		if obj["type"] != "PLANNER_RESPONSE" {
			continue
		}
		idx, _ := obj["step_index"].(float64)
		if int(idx) < minIndex {
			continue
		}
		thinking, _ := obj["thinking"].(string)
		if thinking == "" {
			thinking, _ = obj["thought"].(string)
		}
		tool := ""
		if calls, ok := obj["tool_calls"].([]any); ok && len(calls) > 0 {
			if call, ok := calls[0].(map[string]any); ok {
				name, _ := call["name"].(string)
				detail := toolDetail(call["args"])
				tool = strings.TrimSpace(name)
				if detail != "" {
					if tool != "" {
						tool += " — "
					}
					tool += detail
				}
			}
		}
		content, _ := obj["content"].(string)
		if strings.TrimSpace(thinking) == "" && tool != "" {
			thinking = content
		}
		if strings.TrimSpace(thinking) == "" && tool == "" {
			continue
		}
		steps = append(steps, agyStep{Index: int(idx), Thinking: strings.TrimSpace(thinking), Tool: tool})
	}
	return steps
}

type agyTool struct {
	Name string
	Args string
}

func findAgyDB(conversationID string, dirs []string) string {
	if conversationID == "" || strings.ContainsAny(conversationID, `/\`) {
		return ""
	}
	var best string
	var bestTime time.Time
	for _, base := range dirs {
		path := filepath.Join(base, "conversations", conversationID+".db")
		st, err := os.Stat(path)
		if err != nil || st.IsDir() {
			continue
		}
		if best == "" || st.ModTime().After(bestTime) {
			best = path
			bestTime = st.ModTime()
		}
	}
	return best
}

func readAgyDBSteps(conversationID string, dirs []string, minIndex int) []agyStep {
	path := findAgyDB(conversationID, dirs)
	if path == "" {
		return nil
	}
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?mode=ro")
	if err != nil {
		return nil
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	rows, err := db.QueryContext(ctx, `SELECT idx, step_payload FROM steps WHERE step_type = 15 AND idx >= ? ORDER BY idx`, minIndex)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var steps []agyStep
	for rows.Next() {
		var idx int
		var blob []byte
		if rows.Scan(&idx, &blob) != nil {
			continue
		}
		thinking, response, tools := parsePlannerPayload(blob)
		tool := formatAgyTools(tools)
		if thinking == "" && response != "" && tool != "" {
			thinking = response
		}
		if thinking == "" && tool == "" {
			continue
		}
		steps = append(steps, agyStep{Index: idx, Thinking: thinking, Tool: tool})
	}
	return steps
}

func maxAgyStepIndex(conversationID string, dirs []string) int {
	maxIdx := -1
	if path := findAgyDB(conversationID, dirs); path != "" {
		db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?mode=ro")
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
			var idx sql.NullInt64
			_ = db.QueryRowContext(ctx, `SELECT MAX(idx) FROM steps`).Scan(&idx)
			cancel()
			db.Close()
			if idx.Valid && int(idx.Int64) > maxIdx {
				maxIdx = int(idx.Int64)
			}
		}
	}
	for _, step := range readAgyTranscript(conversationID, dirs, 0) {
		if step.Index > maxIdx {
			maxIdx = step.Index
		}
	}
	return maxIdx
}

func mergeAgySteps(dbSteps, jsonSteps []agyStep) []agyStep {
	by := map[int]agyStep{}
	var order []int
	put := func(step agyStep, fromJSON bool) {
		existing, ok := by[step.Index]
		if !ok {
			by[step.Index] = step
			order = append(order, step.Index)
			return
		}
		if fromJSON && len(step.Thinking) > len(existing.Thinking) {
			existing.Thinking = step.Thinking
		} else if existing.Thinking == "" {
			existing.Thinking = step.Thinking
		}
		if existing.Tool == "" {
			existing.Tool = step.Tool
		}
		by[step.Index] = existing
	}
	for _, step := range dbSteps {
		put(step, false)
	}
	for _, step := range jsonSteps {
		put(step, true)
	}
	sort.Ints(order)
	out := make([]agyStep, 0, len(order))
	for _, idx := range order {
		out = append(out, by[idx])
	}
	return out
}

func formatAgyTools(tools []agyTool) string {
	var parts []string
	for _, tool := range tools {
		name := strings.TrimSpace(tool.Name)
		if name == "" {
			continue
		}
		line := name
		if detail := toolArgsDetail(tool.Args); detail != "" {
			line += " — " + detail
		}
		parts = append(parts, line)
		if len(parts) == 3 {
			break
		}
	}
	return strings.Join(parts, "; ")
}

func toolArgsDetail(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if strings.HasPrefix(raw, "{") {
		var obj map[string]any
		if json.Unmarshal([]byte(raw), &obj) == nil {
			if detail := toolDetail(obj); detail != "" {
				return detail
			}
		}
	}
	return raw
}

type protoLen struct {
	num int
	val []byte
}

func iterLenFields(buf []byte) []protoLen {
	var out []protoLen
	pos := 0
	for pos < len(buf) {
		key, ok := readVarint(buf, &pos)
		if !ok {
			break
		}
		field := int(key >> 3)
		switch key & 7 {
		case 0:
			if _, ok = readVarint(buf, &pos); !ok {
				return out
			}
		case 1:
			if pos+8 > len(buf) {
				return out
			}
			pos += 8
		case 5:
			if pos+4 > len(buf) {
				return out
			}
			pos += 4
		case 2:
			n, ok := readVarint(buf, &pos)
			if !ok || n < 0 || pos+int(n) > len(buf) {
				return out
			}
			out = append(out, protoLen{num: field, val: buf[pos : pos+int(n)]})
			pos += int(n)
		default:
			return out
		}
	}
	return out
}

func readVarint(buf []byte, pos *int) (uint64, bool) {
	var val uint64
	for shift := uint(0); shift < 64; shift += 7 {
		if *pos >= len(buf) {
			return 0, false
		}
		b := buf[*pos]
		*pos++
		val |= uint64(b&0x7f) << shift
		if b&0x80 == 0 {
			return val, true
		}
	}
	return 0, false
}

func parsePlannerPayload(blob []byte) (thinking, response string, tools []agyTool) {
	var thoughts, replies []string
	for _, field := range iterLenFields(blob) {
		if field.num != 20 {
			continue
		}
		for _, part := range iterLenFields(field.val) {
			text := strings.TrimSpace(string(part.val))
			switch part.num {
			case 3:
				if text != "" {
					thoughts = append(thoughts, text)
				}
			case 1:
				if text != "" {
					replies = append(replies, text)
				}
			case 7:
				name, args := "", ""
				for _, toolField := range iterLenFields(part.val) {
					switch toolField.num {
					case 2:
						name = strings.TrimSpace(string(toolField.val))
					case 3:
						args = strings.TrimSpace(string(toolField.val))
					}
				}
				if name != "" {
					tools = append(tools, agyTool{Name: name, Args: args})
				}
			}
		}
	}
	return strings.Join(thoughts, "\n\n"), strings.Join(replies, "\n\n"), tools
}
