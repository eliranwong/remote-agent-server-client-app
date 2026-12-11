package workspace

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"remote-agent-server/internal/config"
)

func setupTestWorkspace(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	dirs := []string{"reports", "docs", "secret_folder", ".git"}
	for _, d := range dirs {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{
		"README.md":             "# Hello",
		".env":                  "API_KEY=supersecret",
		"reports/2026-01.md":    "# Jan",
		"reports/2026-02.md":    "# Feb",
		"reports/data.csv":      "ticker,price\nAAPL,210\n",
		"docs/guide.md":         "# Guide",
		"secret_folder/priv.md": "should not be exposed in explicit roots mode",
		".git/HEAD":             "ref: refs/heads/main",
	}
	for rel, content := range files {
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(rel)), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestExplicitRootsAndReadOnlyAndSort(t *testing.T) {
	root := setupTestWorkspace(t)
	incRoot := true
	ws := &config.WorkspaceConfig{
		ID:   "demo",
		Name: "Demo",
		Path: root,
		Files: config.FilesConfig{
			Roots: []config.FolderRule{
				{Path: "reports", Label: "Reports", Sort: "desc"},
				{Path: "docs", Label: "Docs", ReadOnly: true},
			},
			IncludeRootFiles: &incRoot,
			MaxDepth:         6,
			MaxFileSizeMB:    10,
		},
	}

	tree := ListTree(ws)
	if tree.Wildcard {
		t.Fatalf("expected non-wildcard tree")
	}
	// Expect Reports, Docs, and README.md (not secret_folder, not .env, not .git)
	if len(tree.Nodes) != 3 {
		t.Fatalf("expected 3 top-level nodes, got %d: %+v", len(tree.Nodes), tree.Nodes)
	}
	// Reports should be sorted desc: data.csv, 2026-02.md, 2026-01.md
	rep := tree.Nodes[0]
	if rep.Label != "Reports" || len(rep.Children) != 3 {
		t.Fatalf("unexpected reports node: %+v", rep)
	}
	if rep.Children[0].Label != "data.csv" || rep.Children[1].Label != "2026-02.md" {
		t.Fatalf("expected descending sort in reports, got %+v", rep.Children)
	}

	// Reading outside explicit roots must fail
	if _, err := ReadFile(ws, "secret_folder/priv.md"); !errors.Is(err, ErrPathForbidden) {
		t.Fatalf("expected ErrPathForbidden for secret_folder, got %v", err)
	}
	// Reading .env must fail
	if _, err := ReadFile(ws, ".env"); !errors.Is(err, ErrPathForbidden) {
		t.Fatalf("expected ErrPathForbidden for .env, got %v", err)
	}
	// Traversal must fail
	if _, err := ReadFile(ws, "../etc/passwd"); !errors.Is(err, ErrPathForbidden) {
		t.Fatalf("expected ErrPathForbidden for traversal, got %v", err)
	}

	// Writing into read-only folder must fail
	if _, err := SaveFile(ws, "docs/new.md", "hi"); !errors.Is(err, ErrReadOnly) {
		t.Fatalf("expected ErrReadOnly for docs write, got %v", err)
	}
	// Writing into writable folder must succeed
	if _, err := SaveFile(ws, "reports/2026-03.md", "# Mar"); err != nil {
		t.Fatalf("expected writable save to succeed, got %v", err)
	}
	doc, err := ReadFile(ws, "reports/data.csv")
	if err != nil || doc.Kind != "csv" {
		t.Fatalf("expected csv doc, got %+v, err=%v", doc, err)
	}
}

func TestWildcardRootsWithGitignore(t *testing.T) {
	root := setupTestWorkspace(t)
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte("secret_folder/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ws := &config.WorkspaceConfig{
		ID:   "wild",
		Name: "Wild",
		Path: root,
		Files: config.FilesConfig{
			MaxDepth:      6,
			MaxFileSizeMB: 10,
		},
	}

	tree := ListTree(ws)
	if !tree.Wildcard {
		t.Fatalf("expected wildcard mode")
	}
	for _, n := range tree.Nodes {
		if n.ID == "secret_folder" || n.ID == ".git" || n.ID == ".env" {
			t.Fatalf("ignored entry %q leaked into wildcard tree", n.ID)
		}
	}
}

func TestSymlinkEscapeBlocked(t *testing.T) {
	root := setupTestWorkspace(t)
	outsideDir := t.TempDir()
	outsideFile := filepath.Join(outsideDir, "outside.txt")
	if err := os.WriteFile(outsideFile, []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	linkPath := filepath.Join(root, "reports", "escape.txt")
	if err := os.Symlink(outsideFile, linkPath); err != nil {
		t.Skipf("symlink creation not supported: %v", err)
	}

	ws := &config.WorkspaceConfig{
		ID:   "sym",
		Name: "Sym",
		Path: root,
		Files: config.FilesConfig{
			MaxDepth:      6,
			MaxFileSizeMB: 10,
		},
	}
	if _, err := ReadFile(ws, "reports/escape.txt"); !errors.Is(err, ErrPathForbidden) {
		t.Fatalf("expected symlink escape to be blocked, got %v", err)
	}
}

func TestSaveFileCheckedDetectsConflict(t *testing.T) {
	root := setupTestWorkspace(t)
	ws := &config.WorkspaceConfig{
		ID:   "conflict",
		Name: "Conflict",
		Path: root,
		Files: config.FilesConfig{
			MaxDepth:      6,
			MaxFileSizeMB: 10,
		},
	}
	_, mod1, err := SaveFileChecked(ws, "reports/note.md", "v1", 0)
	if err != nil || mod1 == 0 {
		t.Fatalf("initial save failed: mod=%d err=%v", mod1, err)
	}
	// Passing a stale expectedModTime must trigger ErrConflict
	if _, _, err := SaveFileChecked(ws, "reports/note.md", "v2", mod1-10); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected ErrConflict for stale modTime, got %v", err)
	}
	// Passing the matching expectedModTime must succeed
	if _, _, err := SaveFileChecked(ws, "reports/note.md", "v2", mod1); err != nil {
		t.Fatalf("expected save with matching modTime to succeed, got %v", err)
	}
}

func TestResolveFileURLAndAbsoluteWorkspacePaths(t *testing.T) {
	root := setupTestWorkspace(t)
	ws := &config.WorkspaceConfig{
		ID:   "abs",
		Name: "Abs",
		Path: root,
		Files: config.FilesConfig{
			MaxDepth:      6,
			MaxFileSizeMB: 10,
		},
	}

	absInside := filepath.Join(root, "reports", "2026-01.md")
	doc, err := ReadFile(ws, "file://"+filepath.ToSlash(absInside)+"#L1-L5")
	if err != nil || doc.Path != "reports/2026-01.md" {
		t.Fatalf("expected file:// inside workspace to open, got path=%q err=%v", doc.Path, err)
	}

	doc2, err := ReadFile(ws, absInside)
	if err != nil || doc2.Path != "reports/2026-01.md" {
		t.Fatalf("expected absolute path inside workspace to open, got path=%q err=%v", doc2.Path, err)
	}

	if _, err := ReadFile(ws, "file:///etc/passwd"); !errors.Is(err, ErrPathForbidden) {
		t.Fatalf("expected file:///etc/passwd to be blocked, got %v", err)
	}
}
