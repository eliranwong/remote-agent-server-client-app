package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"remote-agent-server/internal/config"
)

func TestServerAuthMultiWorkspaceAndAutoPort(t *testing.T) {
	ws1 := t.TempDir()
	ws2 := t.TempDir()
	_ = os.WriteFile(filepath.Join(ws1, "README.md"), []byte("# Workspace One"), 0o644)
	_ = os.WriteFile(filepath.Join(ws2, "notes.md"), []byte("# Workspace Two"), 0o644)

	cfg, err := config.Load(config.CLIOptions{
		ServerName: "Test Server",
		Listen:     "127.0.0.1:0",
		Token:      "tok-xyz",
		Workspaces: []string{"Alpha=" + ws1, "Beta=" + ws2},
	})
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}

	srv, err := Start(cfg)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Stop(ctx)
	}()

	// 1. /health is public
	resp, err := http.Get(srv.BoundURL + "/health")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on /health, got err=%v resp=%v", err, resp)
	}
	resp.Body.Close()

	// 2. /api/server rejects missing token
	resp, err = http.Get(srv.BoundURL + "/api/server")
	if err != nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got err=%v status=%d", err, resp.StatusCode)
	}
	resp.Body.Close()

	// 3. /api/server succeeds with Bearer token and lists both workspaces
	req, _ := http.NewRequest(http.MethodGet, srv.BoundURL+"/api/server", nil)
	req.Header.Set("Authorization", "Bearer tok-xyz")
	resp, err = http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 with token, got err=%v status=%d", err, resp.StatusCode)
	}
	var info ServerInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		t.Fatalf("decode ServerInfo: %v", err)
	}
	resp.Body.Close()
	if len(info.Workspaces) != 2 || info.Workspaces[0].ID != "alpha" || info.Workspaces[1].ID != "beta" {
		t.Fatalf("unexpected workspaces: %+v", info.Workspaces)
	}

	// 4. Save and read a file in workspace alpha
	body, _ := json.Marshal(map[string]string{"path": "hello.md", "content": "# Hi"})
	putReq, _ := http.NewRequest(http.MethodPut, srv.BoundURL+"/api/workspaces/alpha/file", bytes.NewReader(body))
	putReq.Header.Set("Authorization", "Bearer tok-xyz")
	putReq.Header.Set("Content-Type", "application/json")
	resp, err = http.DefaultClient.Do(putReq)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("PUT file failed: err=%v status=%d", err, resp.StatusCode)
	}
	resp.Body.Close()

	// 5. Auto-port fallback binds a different free port when first port is busy
	cfg2, err := config.Load(config.CLIOptions{
		Listen:     srv.Addr, // already occupied by srv!
		AutoPort:   true,
		Workspaces: []string{"Alpha=" + ws1},
	})
	if err != nil {
		t.Fatalf("config2 load: %v", err)
	}
	srv2, err := Start(cfg2)
	if err != nil {
		t.Fatalf("expected auto-port fallback to succeed, got %v", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv2.Stop(ctx)
	}()
	if srv2.Addr == srv.Addr {
		t.Fatalf("expected auto-port to pick a different port than %s", srv.Addr)
	}
}
