package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	DefaultPort          = 9420
	DefaultListen        = "0.0.0.0:9420"
	DefaultMaxFileSizeMB = 12
	DefaultMaxDepth      = 6
)

var DefaultIgnorePatterns = []string{
	".git",
	"node_modules",
	".venv",
	"venv",
	"__pycache__",
	".DS_Store",
	"Thumbs.db",
	".env",
	".env.*",
	"*.pyc",
}

// Config is the top-level server configuration loaded from YAML/JSON or CLI flags.
type Config struct {
	Server     ServerConfig      `yaml:"server" json:"server"`
	Workspaces []WorkspaceConfig `yaml:"workspaces" json:"workspaces"`
}

// ServerConfig controls HTTP/WebSocket binding, authentication, and web UI serving.
type ServerConfig struct {
	Name      string `yaml:"name" json:"name"`
	Listen    string `yaml:"listen" json:"listen"`
	AutoPort  bool   `yaml:"auto_port" json:"auto_port"`
	Token     string `yaml:"token" json:"token"`
	StaticDir string `yaml:"static_dir" json:"static_dir"`
}

// WorkspaceConfig defines one agentic workspace exposed by this server.
type WorkspaceConfig struct {
	ID             string      `yaml:"id" json:"id"`
	Name           string      `yaml:"name" json:"name"`
	Description    string      `yaml:"description" json:"description"`
	Icon           string      `yaml:"icon" json:"icon"`
	Color          string      `yaml:"color" json:"color"`
	Path           string      `yaml:"path" json:"path"`
	DefaultBackend string      `yaml:"default_backend" json:"default_backend"`
	Instructions   string      `yaml:"instructions" json:"instructions"`
	Files          FilesConfig `yaml:"files" json:"files"`
}

// FilesConfig controls which folders and files are visible and editable in a workspace.
type FilesConfig struct {
	// Roots lists the top-level folders to expose. Empty or containing "*" exposes
	// all non-ignored folders under the workspace root.
	Roots            []FolderRule `yaml:"roots" json:"roots"`
	IncludeRootFiles *bool        `yaml:"include_root_files" json:"include_root_files"`
	Ignore           []string     `yaml:"ignore" json:"ignore"`
	RespectGitignore *bool        `yaml:"respect_gitignore" json:"respect_gitignore"`
	Extensions       []string     `yaml:"extensions" json:"extensions"`
	MaxFileSizeMB    int          `yaml:"max_file_size_mb" json:"max_file_size_mb"`
	MaxDepth         int          `yaml:"max_depth" json:"max_depth"`
	ReadOnly         bool         `yaml:"read_only" json:"read_only"`
}

// FolderRule configures one exposed folder root. It supports both short string form
// ("docs") and full object form ({ path: "docs", label: "Docs", sort: "desc", read_only: true }).
type FolderRule struct {
	Path       string   `yaml:"path" json:"path"`
	Label      string   `yaml:"label,omitempty" json:"label,omitempty"`
	Sort       string   `yaml:"sort,omitempty" json:"sort,omitempty"` // "asc" (default) or "desc"
	ReadOnly   bool     `yaml:"read_only,omitempty" json:"read_only,omitempty"`
	Extensions []string `yaml:"extensions,omitempty" json:"extensions,omitempty"`
}

// UnmarshalYAML allows FolderRule to be specified either as a plain string or a mapping.
func (f *FolderRule) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind == yaml.ScalarNode {
		var s string
		if err := value.Decode(&s); err != nil {
			return err
		}
		f.Path = strings.TrimSpace(s)
		return nil
	}
	type rawFolderRule FolderRule
	var raw rawFolderRule
	if err := value.Decode(&raw); err != nil {
		return err
	}
	*f = FolderRule(raw)
	f.Path = strings.TrimSpace(f.Path)
	return nil
}

// UnmarshalJSON allows FolderRule to be specified either as a plain string or an object.
func (f *FolderRule) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		f.Path = strings.TrimSpace(s)
		return nil
	}
	type rawFolderRule FolderRule
	var raw rawFolderRule
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*f = FolderRule(raw)
	f.Path = strings.TrimSpace(f.Path)
	return nil
}

// Bool helpers for pointer defaults.
func (fc FilesConfig) ShouldIncludeRootFiles() bool {
	if fc.IncludeRootFiles == nil {
		return true
	}
	return *fc.IncludeRootFiles
}

func (fc FilesConfig) ShouldRespectGitignore() bool {
	if fc.RespectGitignore == nil {
		return true
	}
	return *fc.RespectGitignore
}

// EffectiveIgnore returns the configured ignore patterns, falling back to DefaultIgnorePatterns.
func (fc FilesConfig) EffectiveIgnore() []string {
	if len(fc.Ignore) > 0 {
		return fc.Ignore
	}
	out := make([]string, len(DefaultIgnorePatterns))
	copy(out, DefaultIgnorePatterns)
	return out
}

// IsWildcardRoots returns true when all non-ignored folders under the workspace root should be exposed.
func (fc FilesConfig) IsWildcardRoots() bool {
	if len(fc.Roots) == 0 {
		return true
	}
	for _, r := range fc.Roots {
		p := strings.TrimSpace(r.Path)
		if p == "*" || p == "." || p == "/" {
			return true
		}
	}
	return false
}

// CLIOptions represents command-line overrides applied on top of file & env config.
type CLIOptions struct {
	ConfigPath string
	Workspaces []string // Repeated --workspace /path or name=/path
	ServerName string
	Listen     string
	Port       int
	AutoPort   bool
	Token      string
	StaticDir  string
}

// Load loads configuration from file (if provided), applies env vars and CLI overrides,
// and validates the result.
func Load(opts CLIOptions) (*Config, error) {
	cfg := &Config{
		Server: ServerConfig{
			Listen: DefaultListen,
		},
	}

	if strings.TrimSpace(opts.ConfigPath) != "" {
		raw, err := os.ReadFile(opts.ConfigPath)
		if err != nil {
			return nil, fmt.Errorf("read config %q: %w", opts.ConfigPath, err)
		}
		if strings.HasSuffix(strings.ToLower(opts.ConfigPath), ".json") {
			if err := json.Unmarshal(raw, cfg); err != nil {
				return nil, fmt.Errorf("parse json config %q: %w", opts.ConfigPath, err)
			}
		} else {
			if err := yaml.Unmarshal(raw, cfg); err != nil {
				return nil, fmt.Errorf("parse yaml config %q: %w", opts.ConfigPath, err)
			}
		}
	}

	// Environment variable overrides
	if v := strings.TrimSpace(os.Getenv("AGENT_SERVER_NAME")); v != "" {
		cfg.Server.Name = v
	}
	if v := strings.TrimSpace(os.Getenv("AGENT_SERVER_LISTEN")); v != "" {
		cfg.Server.Listen = v
	}
	if v := strings.TrimSpace(os.Getenv("AGENT_SERVER_PORT")); v != "" {
		if p, err := strconv.Atoi(v); err == nil && p >= 0 && p <= 65535 {
			cfg.Server.Listen = replacePort(cfg.Server.Listen, p)
		}
	}
	if v := strings.TrimSpace(os.Getenv("AGENT_SERVER_AUTO_PORT")); v == "1" || strings.EqualFold(v, "true") {
		cfg.Server.AutoPort = true
	}
	if v := strings.TrimSpace(os.Getenv("AGENT_SERVER_TOKEN")); v != "" {
		cfg.Server.Token = v
	}
	if v := strings.TrimSpace(os.Getenv("AGENT_SERVER_STATIC_DIR")); v != "" {
		cfg.Server.StaticDir = v
	}

	// CLI flag overrides
	if strings.TrimSpace(opts.ServerName) != "" {
		cfg.Server.Name = strings.TrimSpace(opts.ServerName)
	}
	if strings.TrimSpace(opts.Listen) != "" {
		cfg.Server.Listen = strings.TrimSpace(opts.Listen)
	}
	if opts.Port > 0 {
		cfg.Server.Listen = replacePort(cfg.Server.Listen, opts.Port)
	}
	if opts.AutoPort {
		cfg.Server.AutoPort = true
	}
	if strings.TrimSpace(opts.Token) != "" {
		cfg.Server.Token = strings.TrimSpace(opts.Token)
	}
	if strings.TrimSpace(opts.StaticDir) != "" {
		cfg.Server.StaticDir = strings.TrimSpace(opts.StaticDir)
	}

	// Add workspaces passed via --workspace flags
	for _, spec := range opts.Workspaces {
		spec = strings.TrimSpace(spec)
		if spec == "" {
			continue
		}
		ws := parseWorkspaceFlag(spec)
		cfg.Workspaces = append(cfg.Workspaces, ws)
	}

	// Zero-config fallback: if no workspaces were configured, use current working directory
	if len(cfg.Workspaces) == 0 {
		cwd, err := os.Getwd()
		if err != nil {
			return nil, fmt.Errorf("determine working directory: %w", err)
		}
		cfg.Workspaces = append(cfg.Workspaces, WorkspaceConfig{
			Name: filepath.Base(cwd),
			Path: cwd,
			Icon: "🗂️",
		})
	}

	if err := cfg.NormalizeAndValidate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func parseWorkspaceFlag(spec string) WorkspaceConfig {
	name := ""
	path := spec
	if idx := strings.Index(spec, "="); idx > 0 {
		name = strings.TrimSpace(spec[:idx])
		path = strings.TrimSpace(spec[idx+1:])
	}
	if name == "" {
		name = filepath.Base(expandHome(path))
	}
	return WorkspaceConfig{
		Name: name,
		Path: path,
		Icon: "🗂️",
	}
}

var slugRe = regexp.MustCompile(`[^a-z0-9-]+`)

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "_", "-")
	s = strings.ReplaceAll(s, " ", "-")
	s = slugRe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		return "workspace"
	}
	return s
}

func expandHome(p string) string {
	p = strings.TrimSpace(p)
	if p == "~" || strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			if p == "~" {
				return home
			}
			return filepath.Join(home, p[2:])
		}
	}
	return p
}

func replacePort(listen string, port int) string {
	listen = strings.TrimSpace(listen)
	if listen == "" {
		return fmt.Sprintf("0.0.0.0:%d", port)
	}
	if idx := strings.LastIndex(listen, ":"); idx >= 0 {
		host := listen[:idx]
		return fmt.Sprintf("%s:%d", host, port)
	}
	return fmt.Sprintf("%s:%d", listen, port)
}

// NormalizeAndValidate fills defaults, resolves paths, ensures unique IDs, and validates directories.
func (c *Config) NormalizeAndValidate() error {
	if strings.TrimSpace(c.Server.Name) == "" {
		if host, err := os.Hostname(); err == nil && host != "" {
			c.Server.Name = host
		} else {
			c.Server.Name = "Remote Agent Server"
		}
	}
	if strings.TrimSpace(c.Server.Listen) == "" {
		c.Server.Listen = DefaultListen
	}
	if len(c.Workspaces) == 0 {
		return fmt.Errorf("at least one workspace must be configured")
	}

	seenIDs := map[string]int{}
	palette := []string{"#6366f1", "#10b981", "#f59e0b", "#ec4899", "#06b6d4", "#8b5cf6"}

	for i := range c.Workspaces {
		ws := &c.Workspaces[i]
		ws.Path = expandHome(ws.Path)
		if ws.Path == "" {
			return fmt.Errorf("workspace[%d] (%q) is missing path", i, ws.Name)
		}
		abs, err := filepath.Abs(ws.Path)
		if err != nil {
			return fmt.Errorf("workspace[%d] path %q: %w", i, ws.Path, err)
		}
		info, err := os.Stat(abs)
		if err != nil {
			return fmt.Errorf("workspace[%d] path %q does not exist: %w", i, abs, err)
		}
		if !info.IsDir() {
			return fmt.Errorf("workspace[%d] path %q is not a directory", i, abs)
		}
		ws.Path = abs

		if strings.TrimSpace(ws.Name) == "" {
			ws.Name = filepath.Base(abs)
		}
		baseID := slugify(ws.ID)
		if strings.TrimSpace(ws.ID) == "" {
			baseID = slugify(ws.Name)
		}
		if count, exists := seenIDs[baseID]; exists {
			seenIDs[baseID] = count + 1
			ws.ID = fmt.Sprintf("%s-%d", baseID, count+1)
		} else {
			seenIDs[baseID] = 1
			ws.ID = baseID
		}

		if strings.TrimSpace(ws.Icon) == "" {
			ws.Icon = "🗂️"
		}
		if strings.TrimSpace(ws.Color) == "" {
			ws.Color = palette[i%len(palette)]
		}
		if ws.Files.MaxFileSizeMB <= 0 {
			ws.Files.MaxFileSizeMB = DefaultMaxFileSizeMB
		}
		if ws.Files.MaxDepth <= 0 {
			ws.Files.MaxDepth = DefaultMaxDepth
		}
		for j := range ws.Files.Roots {
			ws.Files.Roots[j].Path = filepath.ToSlash(strings.Trim(strings.TrimSpace(ws.Files.Roots[j].Path), "/"))
			if ws.Files.Roots[j].Sort == "" {
				ws.Files.Roots[j].Sort = "asc"
			}
		}
	}
	return nil
}

// FindWorkspace looks up a workspace by ID.
func (c *Config) FindWorkspace(id string) (*WorkspaceConfig, bool) {
	for i := range c.Workspaces {
		if c.Workspaces[i].ID == id {
			return &c.Workspaces[i], true
		}
	}
	return nil, false
}
