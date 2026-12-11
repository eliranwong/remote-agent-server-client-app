package server

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"remote-agent-server/internal/agent"
	"remote-agent-server/internal/config"
	"remote-agent-server/internal/webui"
	"remote-agent-server/internal/workspace"
)

const Version = "0.1.0"

// Server serves the Remote Agent HTTP API, WebSocket event hub, and optional Web UI.
type Server struct {
	Cfg      *config.Config
	Runner   *agent.Runner
	BoundURL string
	Addr     string

	ln  net.Listener
	srv *http.Server

	hubMu sync.RWMutex
	subs  map[int]func(event string, payload any)
	next  int
}

// WorkspaceSummary is returned in GET /api/server so the client can build the Left Drawer switcher.
type WorkspaceSummary struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Description    string   `json:"description,omitempty"`
	Icon           string   `json:"icon"`
	Color          string   `json:"color"`
	DefaultBackend string   `json:"defaultBackend,omitempty"`
	ReadOnly       bool     `json:"readOnly"`
	WildcardRoots  bool     `json:"wildcardRoots"`
	Roots          []string `json:"roots"`
}

// ServerInfo is returned by GET /api/server.
type ServerInfo struct {
	Name       string             `json:"name"`
	Version    string             `json:"version"`
	Backends   []agent.Backend    `json:"backends"`
	Workspaces []WorkspaceSummary `json:"workspaces"`
}

// Start binds the TCP listener (with optional auto-port fallback) and starts serving.
func Start(cfg *config.Config) (*Server, error) {
	ln, err := listenWithFallback(cfg.Server.Listen, cfg.Server.AutoPort)
	if err != nil {
		return nil, err
	}
	s := &Server{
		Cfg:      cfg,
		Runner:   agent.NewRunner(),
		Addr:     ln.Addr().String(),
		BoundURL: "http://" + ln.Addr().String(),
		ln:       ln,
		subs:     map[int]func(event string, payload any){},
	}
	s.srv = &http.Server{
		Handler:           s.routes(),
		ReadHeaderTimeout: 15 * time.Second,
	}
	go func() {
		_ = s.srv.Serve(ln)
	}()
	return s, nil
}

// Stop gracefully shuts down the HTTP server and cancels active agent processes.
func (s *Server) Stop(ctx context.Context) error {
	if s.Runner != nil {
		s.Runner.CancelAll()
	}
	if s.srv != nil {
		return s.srv.Shutdown(ctx)
	}
	return nil
}

func listenWithFallback(addr string, autoPort bool) (net.Listener, error) {
	ln, err := net.Listen("tcp", addr)
	if err == nil {
		return ln, nil
	}
	if !autoPort {
		return nil, fmt.Errorf("failed to bind %s (%w) — port may already be in use; pick another with --port <port> or enable --auto-port", addr, err)
	}
	host, portStr, splitErr := net.SplitHostPort(addr)
	if splitErr != nil {
		return nil, err
	}
	basePort, convErr := strconv.Atoi(portStr)
	if convErr != nil || basePort <= 0 {
		return net.Listen("tcp", net.JoinHostPort(host, "0"))
	}
	for offset := 1; offset <= 50; offset++ {
		candidate := net.JoinHostPort(host, strconv.Itoa(basePort+offset))
		if nextLn, nextErr := net.Listen("tcp", candidate); nextErr == nil {
			return nextLn, nil
		}
	}
	return nil, fmt.Errorf("failed to bind %s or any of the next 50 ports: %w", addr, err)
}

func (s *Server) subscribe(fn func(event string, payload any)) func() {
	s.hubMu.Lock()
	id := s.next
	s.next++
	s.subs[id] = fn
	s.hubMu.Unlock()
	return func() {
		s.hubMu.Lock()
		delete(s.subs, id)
		s.hubMu.Unlock()
	}
}

func (s *Server) emit(event string, payload any) {
	s.hubMu.RLock()
	fns := make([]func(string, any), 0, len(s.subs))
	for _, fn := range s.subs {
		fns = append(fns, fn)
	}
	s.hubMu.RUnlock()
	for _, fn := range fns {
		fn(event, payload)
	}
}

func (s *Server) isAuthorized(r *http.Request) bool {
	tok := strings.TrimSpace(s.Cfg.Server.Token)
	if tok == "" {
		return true
	}
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(auth, "Bearer ") {
		got := strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
		if subtle.ConstantTimeCompare([]byte(got), []byte(tok)) == 1 {
			return true
		}
	}
	if q := strings.TrimSpace(r.URL.Query().Get("token")); q != "" {
		if subtle.ConstantTimeCompare([]byte(q), []byte(tok)) == 1 {
			return true
		}
	}
	return false
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) routes() http.Handler {
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}
	return withCORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path

		// Public health endpoint
		if p == "/health" {
			writeJSON(w, http.StatusOK, map[string]any{
				"ok":           true,
				"name":         s.Cfg.Server.Name,
				"version":      Version,
				"authRequired": strings.TrimSpace(s.Cfg.Server.Token) != "",
			})
			return
		}

		// API & WebSocket require authentication when token is configured
		if strings.HasPrefix(p, "/api/") || p == "/events" {
			if !s.isAuthorized(r) {
				writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized"})
				return
			}
		}

		switch {
		case p == "/events":
			s.handleEventsWS(w, r, &upgrader)
		case p == "/api/server":
			s.handleServerInfo(w, r)
		case strings.HasPrefix(p, "/api/workspaces/"):
			s.handleWorkspaceRoute(w, r, strings.TrimPrefix(p, "/api/workspaces/"))
		default:
			if s.serveWebUI(w, r, p) {
				return
			}
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "not found"})
		}
	}))
}

func (s *Server) handleEventsWS(w http.ResponseWriter, r *http.Request, upgrader *websocket.Upgrader) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	var writeMu sync.Mutex
	unsub := s.subscribe(func(event string, payload any) {
		raw, err := json.Marshal(map[string]any{
			"event":   event,
			"payload": payload,
		})
		if err != nil {
			return
		}
		writeMu.Lock()
		_ = conn.WriteMessage(websocket.TextMessage, raw)
		writeMu.Unlock()
	})
	defer unsub()
	defer conn.Close()

	// Keep-alive ping loop
	done := make(chan struct{})
	go func() {
		ticker := time.NewTicker(25 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				writeMu.Lock()
				_ = conn.WriteMessage(websocket.PingMessage, nil)
				writeMu.Unlock()
			}
		}
	}()
	defer close(done)

	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			break
		}
	}
}

func (s *Server) handleServerInfo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "GET required"})
		return
	}
	summaries := make([]WorkspaceSummary, 0, len(s.Cfg.Workspaces))
	for i := range s.Cfg.Workspaces {
		ws := &s.Cfg.Workspaces[i]
		roots := make([]string, 0, len(ws.Files.Roots))
		for _, r := range ws.Files.Roots {
			if r.Path != "" {
				roots = append(roots, r.Path)
			}
		}
		summaries = append(summaries, WorkspaceSummary{
			ID:             ws.ID,
			Name:           ws.Name,
			Description:    ws.Description,
			Icon:           ws.Icon,
			Color:          ws.Color,
			DefaultBackend: ws.DefaultBackend,
			ReadOnly:       ws.Files.ReadOnly,
			WildcardRoots:  ws.Files.IsWildcardRoots(),
			Roots:          roots,
		})
	}
	writeJSON(w, http.StatusOK, ServerInfo{
		Name:       s.Cfg.Server.Name,
		Version:    Version,
		Backends:   agent.Backends(),
		Workspaces: summaries,
	})
}

func (s *Server) handleWorkspaceRoute(w http.ResponseWriter, r *http.Request, tail string) {
	wsID, rest, ok := strings.Cut(tail, "/")
	if !ok || wsID == "" {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "workspace route not found"})
		return
	}
	ws, found := s.Cfg.FindWorkspace(wsID)
	if !found {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "workspace not found: " + wsID})
		return
	}

	switch rest {
	case "backends":
		writeJSON(w, http.StatusOK, agent.Backends())
	case "catalog":
		backend := r.URL.Query().Get("backend")
		if backend == "" {
			backend = ws.DefaultBackend
		}
		writeJSON(w, http.StatusOK, agent.LoadCatalog(ws.Path, backend))
	case "files":
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "GET required"})
			return
		}
		writeJSON(w, http.StatusOK, workspace.ListTree(ws))
	case "file":
		s.handleWorkspaceFile(w, r, ws)
	case "file/rename":
		s.handleWorkspaceFileRename(w, r, ws)
	case "raw":
		s.handleWorkspaceRaw(w, r, ws)
	case "chat/stream":
		s.handleChatStream(w, r, ws)
	case "chat/cancel":
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST required"})
			return
		}
		var req struct {
			TabID string `json:"tabId"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		s.Runner.Cancel(ws.ID, req.TabID)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	case "chat/clear":
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST required"})
			return
		}
		var req struct {
			TabID   string `json:"tabId"`
			Backend string `json:"backend"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		s.Runner.ClearSession(ws.ID, req.TabID, req.Backend)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	default:
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "unknown workspace endpoint: " + rest})
	}
}

func (s *Server) handleWorkspaceFile(w http.ResponseWriter, r *http.Request, ws *config.WorkspaceConfig) {
	switch r.Method {
	case http.MethodGet:
		rel := r.URL.Query().Get("path")
		doc, err := workspace.ReadFile(ws, rel)
		if err != nil {
			status := http.StatusBadRequest
			if errors.Is(err, workspace.ErrPathForbidden) {
				status = http.StatusForbidden
			} else if errors.Is(err, workspace.ErrFileTooLarge) {
				status = http.StatusRequestEntityTooLarge
			} else if strings.Contains(err.Error(), "not found") {
				status = http.StatusNotFound
			}
			writeJSON(w, status, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, doc)
	case http.MethodPut:
		var req struct {
			Path            string `json:"path"`
			Content         string `json:"content"`
			ExpectedModTime int64  `json:"expectedModTime"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json body"})
			return
		}
		clean, modTime, err := workspace.SaveFileChecked(ws, req.Path, req.Content, req.ExpectedModTime)
		if err != nil {
			status := http.StatusBadRequest
			if errors.Is(err, workspace.ErrConflict) {
				status = http.StatusConflict
			} else if errors.Is(err, workspace.ErrPathForbidden) || errors.Is(err, workspace.ErrReadOnly) {
				status = http.StatusForbidden
			}
			writeJSON(w, status, map[string]any{"error": err.Error(), "modTime": modTime})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "path": clean, "modTime": modTime})
	case http.MethodDelete:
		rel := r.URL.Query().Get("path")
		if err := workspace.DeleteFile(ws, rel); err != nil {
			status := http.StatusBadRequest
			if errors.Is(err, workspace.ErrPathForbidden) || errors.Is(err, workspace.ErrReadOnly) {
				status = http.StatusForbidden
			}
			writeJSON(w, status, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
	}
}

func (s *Server) handleWorkspaceFileRename(w http.ResponseWriter, r *http.Request, ws *config.WorkspaceConfig) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST required"})
		return
	}
	var req struct {
		OldPath string `json:"oldPath"`
		NewPath string `json:"newPath"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json body"})
		return
	}
	next, err := workspace.RenameFile(ws, req.OldPath, req.NewPath)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, workspace.ErrPathForbidden) || errors.Is(err, workspace.ErrReadOnly) {
			status = http.StatusForbidden
		}
		writeJSON(w, status, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "path": next})
}

func (s *Server) handleWorkspaceRaw(w http.ResponseWriter, r *http.Request, ws *config.WorkspaceConfig) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "GET required"})
		return
	}
	rel := r.URL.Query().Get("path")
	clean, full, _, err := workspace.ResolvePath(ws, rel, false)
	if err != nil {
		status := http.StatusForbidden
		if !errors.Is(err, workspace.ErrPathForbidden) {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, map[string]any{"error": err.Error()})
		return
	}
	info, err := os.Stat(full)
	if err != nil || info.IsDir() {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "file not found"})
		return
	}
	if r.URL.Query().Get("download") == "1" {
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filepath.Base(clean)))
	}
	http.ServeFile(w, r, full)
}

func (s *Server) handleChatStream(w http.ResponseWriter, r *http.Request, ws *config.WorkspaceConfig) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST required"})
		return
	}
	var req struct {
		StreamID string `json:"streamId"`
		TabID    string `json:"tabId"`
		Backend  string `json:"backend"`
		Prompt   string `json:"prompt"`
		Persona  string `json:"persona"`
		Skill    string `json:"skill"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json body"})
		return
	}
	if strings.TrimSpace(req.StreamID) == "" {
		req.StreamID = fmt.Sprintf("stream-%d", time.Now().UnixNano())
	}
	if strings.TrimSpace(req.TabID) == "" {
		req.TabID = "default"
	}
	if strings.TrimSpace(req.Backend) == "" {
		req.Backend = ws.DefaultBackend
	}

	err := s.Runner.Stream(r.Context(), ws, req.TabID, req.Backend, req.Prompt, req.Persona, req.Skill, func(kind, content string) {
		s.emit("workspace:event", map[string]string{
			"workspaceId": ws.ID,
			"tabId":       req.TabID,
			"streamId":    req.StreamID,
			"kind":        kind,
			"content":     content,
		})
	})

	errStr := ""
	if err != nil {
		errStr = err.Error()
	}
	s.emit("workspace:event", map[string]string{
		"workspaceId": ws.ID,
		"tabId":       req.TabID,
		"streamId":    req.StreamID,
		"kind":        "done",
		"content":     errStr,
	})
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": errStr, "streamId": req.StreamID})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "streamId": req.StreamID})
}

func (s *Server) serveWebUI(w http.ResponseWriter, r *http.Request, reqPath string) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}

	// 1. Explicit static_dir on disk
	if dir := strings.TrimSpace(s.Cfg.Server.StaticDir); dir != "" {
		return serveSPAFromFS(w, r, os.DirFS(dir), reqPath)
	}

	// 2. Embedded Vue UI (when built with -tags embed_webui)
	if embedded := webui.FS(); embedded != nil {
		return serveSPAFromFS(w, r, embedded, reqPath)
	}

	return false
}

func serveSPAFromFS(w http.ResponseWriter, r *http.Request, fsys fs.FS, reqPath string) bool {
	clean := strings.TrimPrefix(filepath.ToSlash(filepath.Clean(reqPath)), "/")
	if clean == "" || clean == "." {
		clean = "index.html"
	}
	if info, err := fs.Stat(fsys, clean); err == nil && !info.IsDir() {
		http.FileServer(http.FS(fsys)).ServeHTTP(w, r)
		return true
	}
	// SPA fallback to index.html for client-side routes
	if _, err := fs.Stat(fsys, "index.html"); err == nil {
		r2 := r.Clone(r.Context())
		r2.URL.Path = "/"
		http.FileServer(http.FS(fsys)).ServeHTTP(w, r2)
		return true
	}
	return false
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
