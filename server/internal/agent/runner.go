package agent

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"remote-agent-server/internal/config"
)

type activeRun struct {
	cancel context.CancelFunc
	cmd    *exec.Cmd
}

// Runner manages workspace+tab-scoped agent sessions and active CLI process groups.
// Keying by (workspaceID, tabID) lets users run multiple concurrent conversations
// against the same server and workspace without cancelling each other.
type Runner struct {
	mu       sync.Mutex
	sessions map[string]string     // key: workspaceID + ":" + tabID + ":" + backend
	runs     map[string]*activeRun // key: workspaceID + ":" + tabID
}

// NewRunner creates a new Runner.
func NewRunner() *Runner {
	return &Runner{
		sessions: map[string]string{},
		runs:     map[string]*activeRun{},
	}
}

func normalizeTabID(tabID string) string {
	t := strings.TrimSpace(tabID)
	if t == "" {
		return "default"
	}
	return t
}

func runKey(wsID, tabID string) string {
	return wsID + ":" + normalizeTabID(tabID)
}

func sessionKey(wsID, tabID, backend string) string {
	return wsID + ":" + normalizeTabID(tabID) + ":" + backend
}

func (r *Runner) getSession(wsID, tabID, backend string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.sessions[sessionKey(wsID, tabID, backend)]
}

func (r *Runner) setSession(wsID, tabID, backend, sid string) {
	if sid == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sessions[sessionKey(wsID, tabID, backend)] = sid
}

// ClearSession forgets the persisted CLI session for a workspace, tab, and backend.
func (r *Runner) ClearSession(wsID, tabID, backend string) {
	id, err := NormalizeBackend(backend)
	if err != nil {
		id = backend
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.sessions, sessionKey(wsID, tabID, id))
}

// Cancel stops the active agent process group for (wsID, tabID).
// If tabID is empty, cancels all active runs in wsID.
func (r *Runner) Cancel(wsID, tabID string) {
	var toStop []*activeRun
	r.mu.Lock()
	if strings.TrimSpace(tabID) == "" {
		prefix := wsID + ":"
		for k, run := range r.runs {
			if strings.HasPrefix(k, prefix) {
				toStop = append(toStop, run)
				delete(r.runs, k)
			}
		}
	} else {
		k := runKey(wsID, tabID)
		if run, ok := r.runs[k]; ok {
			toStop = append(toStop, run)
			delete(r.runs, k)
		}
	}
	r.mu.Unlock()
	for _, run := range toStop {
		if run.cmd != nil {
			killProcessGroup(run.cmd)
		}
		if run.cancel != nil {
			run.cancel()
		}
	}
}

// CancelAll stops all active agent process groups across all workspaces and tabs.
func (r *Runner) CancelAll() {
	r.mu.Lock()
	toStop := make([]*activeRun, 0, len(r.runs))
	for k, run := range r.runs {
		toStop = append(toStop, run)
		delete(r.runs, k)
	}
	r.mu.Unlock()
	for _, run := range toStop {
		if run.cmd != nil {
			killProcessGroup(run.cmd)
		}
		if run.cancel != nil {
			run.cancel()
		}
	}
}

// Stream runs one turn of a CLI agent in the target workspace & tab and streams normalized events.
func (r *Runner) Stream(parentCtx context.Context, ws *config.WorkspaceConfig, tabID, backend, prompt, persona, skill string, onEvent func(kind, content string)) error {
	id, err := NormalizeBackend(backend)
	if err != nil {
		return err
	}
	bin := LookupCLI(id)
	if bin == "" {
		return fmt.Errorf("%s CLI (%s) was not found on this server. Install it, sign in, and try again", backendLabel(id), id)
	}

	tabID = normalizeTabID(tabID)
	rk := runKey(ws.ID, tabID)

	// Cancel any previous turn in this specific tab only (other tabs keep running).
	r.Cancel(ws.ID, tabID)
	ctx, cancel := context.WithCancel(parentCtx)
	run := &activeRun{cancel: cancel}
	r.mu.Lock()
	r.runs[rk] = run
	r.mu.Unlock()
	defer func() {
		cancel()
		r.mu.Lock()
		if r.runs[rk] == run {
			delete(r.runs, rk)
		}
		r.mu.Unlock()
	}()

	launchPrompt := ComposePrompt(ws, id, persona, skill, prompt)
	rules := ""
	if id == "grok" || id == "claude" {
		rules = BuildInstructions(ws, id, persona, skill)
		launchPrompt = prompt
	}

	promptFile := ""
	if id == "grok" {
		f, ferr := os.CreateTemp("", "agent-server-grok-*.txt")
		if ferr != nil {
			return ferr
		}
		if _, ferr = f.WriteString(launchPrompt); ferr != nil {
			f.Close()
			os.Remove(f.Name())
			return ferr
		}
		f.Close()
		promptFile = f.Name()
		defer os.Remove(promptFile)
	}

	args, stdin, err := PlanLaunch(id, ws.Path, launchPrompt, r.getSession(ws.ID, tabID, id), promptFile, rules)
	if err != nil {
		return err
	}

	finalPath := ""
	if id == "codex" {
		dir, derr := os.MkdirTemp("", "agent-server-codex-final-")
		if derr != nil {
			return derr
		}
		defer os.RemoveAll(dir)
		finalPath = filepath.Join(dir, "final-message.md")
		args = insertCodexOutput(args, finalPath)
	}

	cmd := exec.CommandContext(ctx, bin, args...)
	configureProcessGroup(cmd)
	cmd.Dir = ws.Path
	cmd.Env = agentCommandEnv()
	if id == "grok" {
		cmd.Env = append(cmd.Env, "GROK_DISABLE_AUTOUPDATER=1")
	}
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		return err
	}

	r.mu.Lock()
	run.cmd = cmd
	r.mu.Unlock()

	// Ensure if parentCtx (e.g. client HTTP request) is aborted, the entire process group is killed.
	stopWatch := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			killProcessGroup(cmd)
		case <-stopWatch:
		}
	}()
	defer close(stopWatch)

	onEvent("log", "starting "+id+" in "+ws.Name+"\n")

	var agyState *agyLiveState
	if id == "agy" {
		resumeID := r.getSession(ws.ID, tabID, id)
		floor := 0
		if resumeID != "" {
			if maxIdx := maxAgyStepIndex(resumeID, agyDataDirs()); maxIdx >= 0 {
				floor = maxIdx + 1
			}
		}
		agyState = &agyLiveState{resume: resumeID, floor: floor}
		go watchAgyLive(ctx, agyState, onEvent)
	}

	board := newThoughtBoard()
	emit := func(kind, content string) {
		switch kind {
		case "thinking_item":
			itemID, text, _ := strings.Cut(content, "\n")
			onEvent("replace_thinking", board.set(itemID, text, false))
		case "pending_message":
			itemID, text, _ := strings.Cut(content, "\n")
			onEvent("replace_thinking", board.set(itemID, text, true))
		default:
			onEvent(kind, content)
		}
	}

	if stderr != nil {
		go func() {
			sc := bufio.NewScanner(stderr)
			for sc.Scan() {
				line := strings.TrimSpace(sc.Text())
				if line != "" {
					emit("log", line+"\n")
				}
			}
		}()
	}

	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 0, 128*1024), 4*1024*1024)
	sawStream := false
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, "{") {
			emit("text", line+"\n")
			continue
		}
		var obj map[string]any
		if json.Unmarshal([]byte(line), &obj) != nil {
			emit("text", line+"\n")
			continue
		}
		if sid := sessionIDFromEvent(obj); sid != "" {
			r.setSession(ws.ID, tabID, id, sid)
			if agyState != nil {
				agyState.note(obj)
			}
		} else if agyState != nil {
			agyState.note(obj)
		}
		evType, _ := obj["type"].(string)
		if evType == "assistant" && sawStream {
			continue
		}
		if evType == "stream_event" {
			sawStream = true
		}
		ParseStreamJSONEvent(obj, emit)
	}

	err = cmd.Wait()
	if finalPath != "" {
		if raw, rerr := os.ReadFile(finalPath); rerr == nil {
			final := strings.TrimSpace(string(raw))
			if final != "" {
				if left := board.dropMatching(final); left != "" {
					onEvent("replace_thinking", left)
				} else {
					onEvent("replace_thinking", "")
				}
				onEvent("replace_text", final)
			}
		}
	}
	return err
}

func insertCodexOutput(args []string, path string) []string {
	out := make([]string, 0, len(args)+2)
	for i, arg := range args {
		if arg == "-" && i == len(args)-1 {
			out = append(out, "-o", path, "-")
			return out
		}
		out = append(out, arg)
	}
	return append(args, "-o", path)
}
