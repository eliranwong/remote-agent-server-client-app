package workspace

import (
	"encoding/base64"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"remote-agent-server/internal/config"
)

// FileDoc is returned by GET /api/workspaces/:ws/file.
type FileDoc struct {
	Path     string `json:"path"`
	Name     string `json:"name"`
	Kind     string `json:"kind"` // markdown, json, csv, code, text, image, pdf, binary
	Language string `json:"language,omitempty"`
	MimeType string `json:"mimeType,omitempty"`
	Text     string `json:"text,omitempty"`
	DataURL  string `json:"dataUrl,omitempty"`
	Size     int64  `json:"size"`
	ModTime  int64  `json:"modTime"`
	ReadOnly bool   `json:"readOnly"`
}

var (
	ErrPathForbidden = errors.New("path is outside allowed workspace roots")
	ErrReadOnly      = errors.New("workspace or folder is read-only")
	ErrFileTooLarge  = errors.New("file exceeds configured maximum size")
	ErrConflict      = errors.New("file was modified on the server since you opened it")
)

// ResolvePath safely resolves a workspace-relative path (or an absolute/file:// path
// that lives strictly inside the workspace root), enforcing workspace containment,
// allowed roots, ignore rules, and symlink safety. It also returns whether the path is read-only.
func ResolvePath(ws *config.WorkspaceConfig, rel string, forWrite bool) (cleanRel string, fullPath string, readOnly bool, err error) {
	raw := strings.TrimSpace(rel)
	// Support file:// URLs emitted by agents (e.g. file:///path/to/ws/wiim/report.md#L1-L10)
	if strings.HasPrefix(strings.ToLower(raw), "file://") {
		if u, uerr := url.Parse(raw); uerr == nil && u.Path != "" {
			raw = u.Path
		} else {
			raw = strings.TrimPrefix(raw, "file://")
		}
	}
	if idx := strings.IndexAny(raw, "#?"); idx >= 0 {
		raw = raw[:idx]
	}
	if unesc, uerr := url.PathUnescape(raw); uerr == nil {
		raw = unesc
	}

	wsRootReal, err := filepath.EvalSymlinks(ws.Path)
	if err != nil {
		wsRootReal = ws.Path
	}

	// If an agent emitted an absolute path inside this workspace, convert to workspace-relative.
	if filepath.IsAbs(raw) {
		absClean := filepath.Clean(raw)
		if isWithin(ws.Path, absClean) {
			if r, rerr := filepath.Rel(ws.Path, absClean); rerr == nil {
				raw = r
			}
		} else if isWithin(wsRootReal, absClean) {
			if r, rerr := filepath.Rel(wsRootReal, absClean); rerr == nil {
				raw = r
			}
		} else {
			return "", "", false, ErrPathForbidden
		}
	}

	raw = strings.ReplaceAll(raw, "\\", "/")
	raw = strings.TrimPrefix(raw, "./")
	raw = strings.TrimPrefix(raw, "/")
	clean := path.Clean(raw)
	if clean == "" || clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", "", false, ErrPathForbidden
	}

	matcher := newIgnoreMatcher(ws.Path, ws.Files)
	// Check each path segment against ignore rules
	parts := strings.Split(clean, "/")
	for i := range parts {
		sub := strings.Join(parts[:i+1], "/")
		isDir := i < len(parts)-1
		if matcher.ignored(sub, isDir) {
			return "", "", false, ErrPathForbidden
		}
	}

	readOnly = ws.Files.ReadOnly
	allowedExts := ws.Files.Extensions

	if !ws.Files.IsWildcardRoots() {
		matchedRoot := false
		for _, rule := range ws.Files.Roots {
			rp := filepath.ToSlash(strings.Trim(strings.TrimSpace(rule.Path), "/"))
			if rp == "" {
				continue
			}
			if clean == rp || strings.HasPrefix(clean, rp+"/") {
				matchedRoot = true
				if rule.ReadOnly {
					readOnly = true
				}
				if len(rule.Extensions) > 0 {
					allowedExts = rule.Extensions
				}
				break
			}
		}
		if !matchedRoot {
			// Allow root-level files when include_root_files is enabled
			if ws.Files.ShouldIncludeRootFiles() && !strings.Contains(clean, "/") {
				matchedRoot = true
			}
		}
		if !matchedRoot {
			return "", "", false, ErrPathForbidden
		}
	}

	if forWrite && readOnly {
		return "", "", true, ErrReadOnly
	}
	if !extensionAllowed(clean, allowedExts) {
		return "", "", readOnly, fmt.Errorf("file extension not allowed in this workspace")
	}

	joined := filepath.Join(ws.Path, filepath.FromSlash(clean))
	if info, statErr := os.Lstat(joined); statErr == nil {
		// File exists: verify symlink target stays inside workspace root
		realTarget, evalErr := filepath.EvalSymlinks(joined)
		if evalErr != nil {
			return "", "", readOnly, ErrPathForbidden
		}
		if !isWithin(wsRootReal, realTarget) {
			return "", "", readOnly, ErrPathForbidden
		}
		_ = info
	} else {
		// File doesn't exist yet (e.g. write): verify nearest existing ancestor is inside workspace root
		parent := filepath.Dir(joined)
		for parent != ws.Path && parent != filepath.Dir(parent) {
			if _, perr := os.Lstat(parent); perr == nil {
				realParent, evalErr := filepath.EvalSymlinks(parent)
				if evalErr != nil || !isWithin(wsRootReal, realParent) {
					return "", "", readOnly, ErrPathForbidden
				}
				break
			}
			parent = filepath.Dir(parent)
		}
	}

	return clean, joined, readOnly, nil
}

func isWithin(base, target string) bool {
	rel, err := filepath.Rel(base, target)
	if err != nil {
		return false
	}
	return rel == "." || (!strings.HasPrefix(rel, ".."+string(filepath.Separator)) && rel != "..")
}

// ReadFile reads a file and formats it as a FileDoc for the client viewer.
func ReadFile(ws *config.WorkspaceConfig, rel string) (FileDoc, error) {
	clean, full, ro, err := ResolvePath(ws, rel, false)
	if err != nil {
		return FileDoc{}, err
	}
	info, err := os.Stat(full)
	if err != nil {
		return FileDoc{}, fmt.Errorf("file not found")
	}
	if info.IsDir() {
		return FileDoc{}, fmt.Errorf("path is a directory")
	}

	maxBytes := int64(ws.Files.MaxFileSizeMB) << 20
	if maxBytes <= 0 {
		maxBytes = int64(config.DefaultMaxFileSizeMB) << 20
	}
	if info.Size() > maxBytes {
		return FileDoc{}, ErrFileTooLarge
	}

	data, err := os.ReadFile(full)
	if err != nil {
		return FileDoc{}, err
	}

	name := filepath.Base(clean)
	ext := strings.ToLower(filepath.Ext(name))
	mimeType := mime.TypeByExtension(ext)
	if mimeType == "" && len(data) > 0 {
		mimeType = http.DetectContentType(data)
	}

	doc := FileDoc{
		Path:     clean,
		Name:     name,
		MimeType: mimeType,
		Size:     info.Size(),
		ModTime:  info.ModTime().Unix(),
		ReadOnly: ro,
	}

	switch ext {
	case ".md", ".markdown", ".mdx":
		doc.Kind = "markdown"
		doc.Text = string(data)
	case ".json", ".jsonl":
		doc.Kind = "json"
		doc.Language = "json"
		doc.Text = string(data)
	case ".csv", ".tsv":
		doc.Kind = "csv"
		doc.Text = string(data)
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg":
		doc.Kind = "image"
		if mimeType == "" {
			mimeType = "image/png"
		}
		if ext == ".svg" {
			mimeType = "image/svg+xml"
		}
		doc.MimeType = mimeType
		doc.DataURL = "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(data)
	case ".pdf":
		doc.Kind = "pdf"
		doc.MimeType = "application/pdf"
	default:
		if lang := detectLanguage(ext); lang != "" {
			doc.Kind = "code"
			doc.Language = lang
			doc.Text = string(data)
		} else if isLikelyText(data) {
			doc.Kind = "text"
			doc.Text = string(data)
		} else {
			doc.Kind = "binary"
		}
	}

	return doc, nil
}

// SaveFile writes text content to a workspace file, creating parent dirs if needed.
func SaveFile(ws *config.WorkspaceConfig, rel, content string) (string, error) {
	clean, _, err := SaveFileChecked(ws, rel, content, 0)
	return clean, err
}

// SaveFileChecked writes text content with optional optimistic concurrency checking.
// When expectedModTime > 0 and the file already exists with a different ModTime().Unix(),
// ErrConflict is returned instead of overwriting newer changes.
func SaveFileChecked(ws *config.WorkspaceConfig, rel, content string, expectedModTime int64) (string, int64, error) {
	clean, full, _, err := ResolvePath(ws, rel, true)
	if err != nil {
		return "", 0, err
	}
	if expectedModTime > 0 {
		if info, statErr := os.Stat(full); statErr == nil && !info.IsDir() {
			if info.ModTime().Unix() != expectedModTime {
				return "", info.ModTime().Unix(), ErrConflict
			}
		}
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return "", 0, err
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		return "", 0, err
	}
	var modTime int64
	if info, statErr := os.Stat(full); statErr == nil {
		modTime = info.ModTime().Unix()
	}
	return clean, modTime, nil
}

// DeleteFile removes a file within the workspace.
func DeleteFile(ws *config.WorkspaceConfig, rel string) error {
	_, full, _, err := ResolvePath(ws, rel, true)
	if err != nil {
		return err
	}
	info, err := os.Stat(full)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return fmt.Errorf("cannot delete directory via file endpoint")
	}
	return os.Remove(full)
}

// RenameFile renames or moves a file within the allowed workspace roots.
func RenameFile(ws *config.WorkspaceConfig, oldRel, newRel string) (string, error) {
	_, oldFull, _, err := ResolvePath(ws, oldRel, true)
	if err != nil {
		return "", err
	}
	newClean, newFull, _, err := ResolvePath(ws, newRel, true)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(newFull), 0o755); err != nil {
		return "", err
	}
	if err := os.Rename(oldFull, newFull); err != nil {
		return "", err
	}
	return newClean, nil
}

func detectLanguage(ext string) string {
	switch ext {
	case ".go":
		return "go"
	case ".py":
		return "python"
	case ".ts", ".tsx":
		return "typescript"
	case ".js", ".jsx", ".mjs", ".cjs":
		return "javascript"
	case ".vue":
		return "vue"
	case ".html", ".htm":
		return "html"
	case ".css", ".scss":
		return "css"
	case ".yaml", ".yml":
		return "yaml"
	case ".toml":
		return "toml"
	case ".sh", ".bash", ".zsh":
		return "bash"
	case ".sql":
		return "sql"
	case ".rs":
		return "rust"
	case ".java":
		return "java"
	case ".swift":
		return "swift"
	case ".c", ".h", ".cpp", ".hpp":
		return "cpp"
	case ".xml":
		return "xml"
	case ".ini", ".conf", ".cfg":
		return "ini"
	default:
		return ""
	}
}

func isLikelyText(data []byte) bool {
	if len(data) == 0 {
		return true
	}
	sample := data
	if len(sample) > 8192 {
		sample = sample[:8192]
	}
	for _, b := range sample {
		if b == 0 {
			return false
		}
	}
	return utf8.Valid(sample)
}
