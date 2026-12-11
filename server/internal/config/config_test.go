package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadYAMLWithMixedFolderRules(t *testing.T) {
	wsDir := t.TempDir()
	cfgPath := filepath.Join(t.TempDir(), "server.yaml")

	yamlContent := `
server:
  name: "Test Box"
  listen: "127.0.0.1:9420"
  token: "secret-123"
workspaces:
  - id: "trading"
    name: "Trading"
    path: "` + filepath.ToSlash(wsDir) + `"
    files:
      roots:
        - "plans"
        - path: "reports"
          label: "Daily Reports"
          sort: "desc"
          read_only: true
      include_root_files: true
`
	if err := os.WriteFile(cfgPath, []byte(yamlContent), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(CLIOptions{
		ConfigPath: cfgPath,
		Port:       9555,
	})
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.Server.Listen != "127.0.0.1:9555" {
		t.Fatalf("expected CLI port override 127.0.0.1:9555, got %q", cfg.Server.Listen)
	}
	if len(cfg.Workspaces) != 1 {
		t.Fatalf("expected 1 workspace, got %d", len(cfg.Workspaces))
	}
	ws := cfg.Workspaces[0]
	if ws.Files.IsWildcardRoots() {
		t.Fatalf("expected explicit roots, got wildcard")
	}
	if len(ws.Files.Roots) != 2 {
		t.Fatalf("expected 2 folder rules, got %d", len(ws.Files.Roots))
	}
	if ws.Files.Roots[0].Path != "plans" || ws.Files.Roots[0].Sort != "asc" {
		t.Fatalf("unexpected first rule: %+v", ws.Files.Roots[0])
	}
	if ws.Files.Roots[1].Path != "reports" || ws.Files.Roots[1].Label != "Daily Reports" || !ws.Files.Roots[1].ReadOnly || ws.Files.Roots[1].Sort != "desc" {
		t.Fatalf("unexpected second rule: %+v", ws.Files.Roots[1])
	}
}

func TestDuplicateWorkspaceIDsAreDeduplicated(t *testing.T) {
	dir1 := t.TempDir()
	dir2 := t.TempDir()
	cfg, err := Load(CLIOptions{
		Workspaces: []string{"Notes=" + dir1, "Notes=" + dir2},
	})
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if len(cfg.Workspaces) != 2 {
		t.Fatalf("expected 2 workspaces, got %d", len(cfg.Workspaces))
	}
	if cfg.Workspaces[0].ID == cfg.Workspaces[1].ID {
		t.Fatalf("expected unique IDs, got duplicate %q", cfg.Workspaces[0].ID)
	}
}
