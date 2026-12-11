package workspace

import (
	"bufio"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"remote-agent-server/internal/config"
)

// TreeNode represents a file or directory in a workspace file tree.
type TreeNode struct {
	ID       string     `json:"id"` // Slash-separated path relative to workspace root
	Label    string     `json:"label"`
	Dir      bool       `json:"dir,omitempty"`
	ReadOnly bool       `json:"readOnly,omitempty"`
	Size     int64      `json:"size,omitempty"`
	ModTime  int64      `json:"modTime,omitempty"`
	Children []TreeNode `json:"children,omitempty"`
}

// TreeResponse is returned by GET /api/workspaces/:ws/files.
type TreeResponse struct {
	WorkspaceID string     `json:"workspaceId"`
	ReadOnly    bool       `json:"readOnly"`
	Wildcard    bool       `json:"wildcard"`
	Roots       []string   `json:"roots"`
	Nodes       []TreeNode `json:"nodes"`
}

// ListTree builds the configured file tree for a workspace.
func ListTree(ws *config.WorkspaceConfig) TreeResponse {
	matcher := newIgnoreMatcher(ws.Path, ws.Files)
	resp := TreeResponse{
		WorkspaceID: ws.ID,
		ReadOnly:    ws.Files.ReadOnly,
		Wildcard:    ws.Files.IsWildcardRoots(),
		Roots:       []string{},
		Nodes:       []TreeNode{},
	}

	if ws.Files.IsWildcardRoots() {
		entries, err := os.ReadDir(ws.Path)
		if err != nil {
			return resp
		}
		var dirNodes []TreeNode
		var fileNodes []TreeNode
		for _, entry := range entries {
			name := entry.Name()
			if matcher.ignored(name, entry.IsDir()) {
				continue
			}
			if entry.IsDir() {
				resp.Roots = append(resp.Roots, name)
				if node, ok := buildNode(ws, matcher, name, name, ws.Files.ReadOnly, "asc", ws.Files.Extensions, 1); ok {
					dirNodes = append(dirNodes, node)
				}
			} else if ws.Files.ShouldIncludeRootFiles() {
				if !extensionAllowed(name, ws.Files.Extensions) {
					continue
				}
				info, _ := entry.Info()
				var size, mod int64
				if info != nil {
					size = info.Size()
					mod = info.ModTime().Unix()
				}
				fileNodes = append(fileNodes, TreeNode{
					ID:       name,
					Label:    name,
					Dir:      false,
					ReadOnly: ws.Files.ReadOnly,
					Size:     size,
					ModTime:  mod,
				})
			}
		}
		sortNodes(dirNodes, "asc")
		sortNodes(fileNodes, "asc")
		resp.Nodes = append(dirNodes, fileNodes...)
		return resp
	}

	// Explicit roots mode
	for _, rule := range ws.Files.Roots {
		rel := filepath.ToSlash(strings.Trim(strings.TrimSpace(rule.Path), "/"))
		if rel == "" || strings.Contains(rel, "..") {
			continue
		}
		full := filepath.Join(ws.Path, filepath.FromSlash(rel))
		info, err := os.Stat(full)
		if err != nil {
			continue
		}
		resp.Roots = append(resp.Roots, rel)
		label := strings.TrimSpace(rule.Label)
		if label == "" {
			label = filepath.Base(rel)
		}
		ro := ws.Files.ReadOnly || rule.ReadOnly
		exts := rule.Extensions
		if len(exts) == 0 {
			exts = ws.Files.Extensions
		}
		sortOrder := rule.Sort
		if sortOrder == "" {
			sortOrder = "asc"
		}
		if info.IsDir() {
			if node, ok := buildNode(ws, matcher, rel, label, ro, sortOrder, exts, 1); ok {
				resp.Nodes = append(resp.Nodes, node)
			}
		} else {
			if !matcher.ignored(rel, false) && extensionAllowed(rel, exts) {
				resp.Nodes = append(resp.Nodes, TreeNode{
					ID:       rel,
					Label:    label,
					Dir:      false,
					ReadOnly: ro,
					Size:     info.Size(),
					ModTime:  info.ModTime().Unix(),
				})
			}
		}
	}

	if ws.Files.ShouldIncludeRootFiles() {
		entries, err := os.ReadDir(ws.Path)
		if err == nil {
			var rootFiles []TreeNode
			for _, entry := range entries {
				if entry.IsDir() {
					continue
				}
				name := entry.Name()
				if matcher.ignored(name, false) || !extensionAllowed(name, ws.Files.Extensions) {
					continue
				}
				info, _ := entry.Info()
				var size, mod int64
				if info != nil {
					size = info.Size()
					mod = info.ModTime().Unix()
				}
				rootFiles = append(rootFiles, TreeNode{
					ID:       name,
					Label:    name,
					Dir:      false,
					ReadOnly: ws.Files.ReadOnly,
					Size:     size,
					ModTime:  mod,
				})
			}
			sortNodes(rootFiles, "asc")
			resp.Nodes = append(resp.Nodes, rootFiles...)
		}
	}

	return resp
}

func buildNode(ws *config.WorkspaceConfig, matcher *ignoreMatcher, rel, label string, readOnly bool, sortOrder string, exts []string, depth int) (TreeNode, bool) {
	full := filepath.Join(ws.Path, filepath.FromSlash(rel))
	info, err := os.Stat(full)
	if err != nil {
		return TreeNode{}, false
	}
	if !info.IsDir() {
		if !extensionAllowed(rel, exts) {
			return TreeNode{}, false
		}
		return TreeNode{
			ID:       filepath.ToSlash(rel),
			Label:    label,
			Dir:      false,
			ReadOnly: readOnly,
			Size:     info.Size(),
			ModTime:  info.ModTime().Unix(),
		}, true
	}

	node := TreeNode{
		ID:       filepath.ToSlash(rel),
		Label:    label,
		Dir:      true,
		ReadOnly: readOnly,
		ModTime:  info.ModTime().Unix(),
		Children: []TreeNode{},
	}
	if depth > ws.Files.MaxDepth {
		return node, true
	}

	entries, err := os.ReadDir(full)
	if err != nil {
		return node, true
	}

	var dirs []TreeNode
	var files []TreeNode
	for _, entry := range entries {
		name := entry.Name()
		childRel := filepath.ToSlash(path.Join(rel, name))
		if matcher.ignored(childRel, entry.IsDir()) {
			continue
		}
		if entry.IsDir() {
			if child, ok := buildNode(ws, matcher, childRel, name, readOnly, sortOrder, exts, depth+1); ok {
				dirs = append(dirs, child)
			}
		} else {
			if child, ok := buildNode(ws, matcher, childRel, name, readOnly, sortOrder, exts, depth+1); ok {
				files = append(files, child)
			}
		}
	}
	sortNodes(dirs, sortOrder)
	sortNodes(files, sortOrder)
	node.Children = append(dirs, files...)
	return node, true
}

func sortNodes(nodes []TreeNode, order string) {
	desc := strings.EqualFold(order, "desc")
	sort.SliceStable(nodes, func(i, j int) bool {
		a := strings.ToLower(nodes[i].Label)
		b := strings.ToLower(nodes[j].Label)
		if desc {
			return a > b
		}
		return a < b
	})
}

func extensionAllowed(rel string, exts []string) bool {
	if len(exts) == 0 {
		return true
	}
	ext := strings.ToLower(filepath.Ext(rel))
	for _, allowed := range exts {
		a := strings.ToLower(strings.TrimSpace(allowed))
		if a == "" {
			continue
		}
		if !strings.HasPrefix(a, ".") {
			a = "." + a
		}
		if ext == a {
			return true
		}
	}
	return false
}

// ignoreMatcher checks configured ignore patterns plus optional root .gitignore rules.
type ignoreMatcher struct {
	patterns []string
}

func newIgnoreMatcher(root string, fc config.FilesConfig) *ignoreMatcher {
	m := &ignoreMatcher{}
	for _, p := range fc.EffectiveIgnore() {
		p = strings.TrimSpace(p)
		if p != "" {
			m.patterns = append(m.patterns, p)
		}
	}
	if fc.ShouldRespectGitignore() {
		f, err := os.Open(filepath.Join(root, ".gitignore"))
		if err == nil {
			defer f.Close()
			sc := bufio.NewScanner(f)
			for sc.Scan() {
				line := strings.TrimSpace(sc.Text())
				if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!") {
					continue
				}
				m.patterns = append(m.patterns, line)
			}
		}
	}
	return m
}

func (m *ignoreMatcher) ignored(rel string, isDir bool) bool {
	rel = filepath.ToSlash(strings.TrimPrefix(rel, "./"))
	base := path.Base(rel)

	// Always hide hidden dotfiles/dotdirs by default unless explicitly listed as a root.
	if strings.HasPrefix(base, ".") {
		return true
	}

	for _, raw := range m.patterns {
		p := filepath.ToSlash(strings.TrimSpace(raw))
		if p == "" {
			continue
		}
		dirOnly := strings.HasSuffix(p, "/")
		p = strings.TrimSuffix(p, "/")
		p = strings.TrimPrefix(p, "/")
		if dirOnly && !isDir {
			// Also ignore anything nested under an ignored directory
			if strings.HasPrefix(rel, p+"/") {
				return true
			}
			continue
		}
		if matched, _ := path.Match(p, base); matched {
			return true
		}
		if matched, _ := path.Match(p, rel); matched {
			return true
		}
		if strings.HasPrefix(rel, p+"/") {
			return true
		}
	}
	return false
}
