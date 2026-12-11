package agent

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"remote-agent-server/internal/config"
)

// Backend describes one subscribed CLI agent available on the server host.
type Backend struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Available bool   `json:"available"`
}

// Persona is a role/persona discovered from the workspace's agents file.
type Persona struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Catalog holds the personas, skills, and slash commands discovered for one workspace & backend.
type Catalog struct {
	Backend  string    `json:"backend"`
	Personas []Persona `json:"personas"`
	Skills   []string  `json:"skills"`
	Commands []string  `json:"commands"`
}

// Backends returns the supported agent CLIs and whether each executable is installed.
func Backends() []Backend {
	specs := []Backend{
		{ID: "agy", Label: "Antigravity"},
		{ID: "claude", Label: "Claude Code"},
		{ID: "codex", Label: "Codex"},
		{ID: "grok", Label: "Grok Build"},
	}
	for i := range specs {
		specs[i].Available = LookupCLI(specs[i].ID) != ""
	}
	return specs
}

// NormalizeBackend canonicalizes a backend identifier.
func NormalizeBackend(backend string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(backend)) {
	case "", "agy", "antigravity":
		return "agy", nil
	case "claude", "claude-code":
		return "claude", nil
	case "grok":
		return "grok", nil
	case "codex":
		return "codex", nil
	default:
		return "", fmt.Errorf("unknown agent backend %q", backend)
	}
}

func backendLabel(id string) string {
	for _, b := range Backends() {
		if b.ID == id {
			return b.Label
		}
	}
	return id
}

func agentFolder(backend string) string {
	switch backend {
	case "claude":
		return ".claude"
	case "grok":
		return ".grok"
	case "codex":
		return ".codex"
	default:
		return ".agents"
	}
}

func cliSearchDirs() []string {
	dirs := []string{"/opt/homebrew/bin", "/usr/local/bin"}
	home, err := os.UserHomeDir()
	if err != nil {
		return dirs
	}
	dirs = append([]string{
		filepath.Join(home, ".local", "bin"),
		filepath.Join(home, ".grok", "bin"),
		filepath.Join(home, ".npm-global", "bin"),
	}, dirs...)
	nvm := filepath.Join(home, ".nvm", "versions", "node")
	if entries, err := os.ReadDir(nvm); err == nil {
		var versions []string
		for _, entry := range entries {
			if entry.IsDir() {
				versions = append(versions, entry.Name())
			}
		}
		sort.Strings(versions)
		if len(versions) > 0 {
			dirs = append(dirs, filepath.Join(nvm, versions[len(versions)-1], "bin"))
		}
	}
	return dirs
}

// LookupCLI finds a signed-in agent CLI executable on PATH or common install directories.
func LookupCLI(name string) string {
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	for _, dir := range cliSearchDirs() {
		p := filepath.Join(dir, name)
		if st, err := os.Stat(p); err == nil && !st.IsDir() && st.Mode()&0o111 != 0 {
			return p
		}
	}
	return ""
}

func agentCommandEnv() []string {
	pathEnv := os.Getenv("PATH")
	var prefix []string
	seen := map[string]bool{}
	for _, dir := range cliSearchDirs() {
		if seen[dir] {
			continue
		}
		seen[dir] = true
		prefix = append(prefix, dir)
	}
	joined := strings.Join(prefix, string(os.PathListSeparator)) + string(os.PathListSeparator) + pathEnv
	env := os.Environ()
	for i, entry := range env {
		if strings.HasPrefix(entry, "PATH=") {
			env[i] = "PATH=" + joined
			return env
		}
	}
	return append(env, "PATH="+joined)
}

// LoadCatalog discovers personas, skills, and slash commands for a workspace and backend.
func LoadCatalog(workspaceDir, backend string) Catalog {
	id, err := NormalizeBackend(backend)
	if err != nil {
		id = "agy"
	}
	folder := agentFolder(id)
	root := filepath.Join(workspaceDir, folder)

	// Try backend-specific agents.md / AGENTS.md first, then fall back to .agents/ or workspace root.
	personaPaths := []string{
		filepath.Join(root, "agents.md"),
		filepath.Join(root, "AGENTS.md"),
		filepath.Join(workspaceDir, ".agents", "agents.md"),
		filepath.Join(workspaceDir, ".agents", "AGENTS.md"),
		filepath.Join(workspaceDir, "AGENTS.md"),
	}
	var personas []Persona
	for _, p := range personaPaths {
		if _, err := os.Stat(p); err == nil {
			personas = ParsePersonas(p)
			if len(personas) > 1 {
				break
			}
		}
	}
	if len(personas) == 0 {
		personas = []Persona{{
			Name:        "Auto",
			Description: "Choose the persona that fits the task.",
		}}
	}

	skills := listSkills(filepath.Join(root, "skills"))
	if len(skills) <= 1 && folder != ".agents" {
		skills = listSkills(filepath.Join(workspaceDir, ".agents", "skills"))
	}

	commands := listMarkdownCommands(
		filepath.Join(root, "commands"),
		filepath.Join(root, "workflows"),
	)
	if len(commands) == 0 && folder != ".agents" {
		commands = listMarkdownCommands(
			filepath.Join(workspaceDir, ".agents", "commands"),
			filepath.Join(workspaceDir, ".agents", "workflows"),
		)
	}

	return Catalog{
		Backend:  id,
		Personas: personas,
		Skills:   skills,
		Commands: commands,
	}
}

// ParsePersonas reads level-2 headings from an agents markdown file. "Auto" is always first.
func ParsePersonas(path string) []Persona {
	personas := []Persona{{
		Name:        "Auto",
		Description: "Choose the persona that fits the task.",
	}}
	raw, err := os.ReadFile(path)
	if err != nil {
		return personas
	}
	sections := strings.Split("\n"+string(raw), "\n## ")
	for _, sec := range sections {
		sec = strings.TrimSpace(sec)
		if sec == "" {
			continue
		}
		lines := strings.Split(sec, "\n")
		title := strings.TrimSpace(strings.SplitN(lines[0], "---", 2)[0])
		if title == "" || strings.HasPrefix(title, "#") {
			continue
		}
		var desc []string
		for _, line := range lines[1:] {
			if strings.HasPrefix(line, "###") || strings.TrimSpace(line) == "---" {
				break
			}
			desc = append(desc, line)
		}
		personas = append(personas, Persona{
			Name:        title,
			Description: strings.TrimSpace(strings.Join(desc, "\n")),
		})
	}
	return personas
}

func listSkills(dir string) []string {
	skills := []string{"Auto"}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return skills
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	return append(skills, names...)
}

func listMarkdownCommands(dirs ...string) []string {
	seen := map[string]struct{}{}
	var names []string
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() || strings.HasPrefix(name, ".") || !strings.HasSuffix(strings.ToLower(name), ".md") {
				continue
			}
			cmd := strings.TrimSuffix(name, filepath.Ext(name))
			if cmd == "" {
				continue
			}
			key := strings.ToLower(cmd)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			names = append(names, cmd)
		}
	}
	sort.Strings(names)
	if names == nil {
		names = []string{}
	}
	return names
}

// BuildInstructions composes workspace-agnostic guidance for one turn.
func BuildInstructions(ws *config.WorkspaceConfig, backend, persona, skill string) string {
	id, err := NormalizeBackend(backend)
	if err != nil {
		id = "agy"
	}
	folder := agentFolder(id)
	var b strings.Builder
	b.WriteString(fmt.Sprintf("You are an AI agent working in the %q workspace. ", ws.Name))
	b.WriteString("The working directory is the workspace root. Use relative paths when referencing or saving files, and do not write outside this workspace.")

	if strings.TrimSpace(ws.Instructions) != "" {
		b.WriteString("\n\n")
		b.WriteString(strings.TrimSpace(ws.Instructions))
	}

	if persona != "" && !strings.EqualFold(persona, "Auto") {
		b.WriteString("\n\nAdopt this persona: " + persona)
		cat := LoadCatalog(ws.Path, id)
		for _, p := range cat.Personas {
			if strings.EqualFold(p.Name, persona) && p.Description != "" {
				b.WriteString("\n")
				b.WriteString(p.Description)
				break
			}
		}
	}

	if skill != "" && !strings.EqualFold(skill, "Auto") {
		skillPath := folder + "/skills/" + skill + "/SKILL.md"
		if _, err := os.Stat(filepath.Join(ws.Path, filepath.FromSlash(skillPath))); err != nil {
			skillPath = ".agents/skills/" + skill + "/SKILL.md"
		}
		b.WriteString("\n\nUse the skill `" + skill + "`. Read `" + skillPath + "` and follow it before answering.")
	}

	return b.String()
}

// ComposePrompt combines instructions and user prompt for CLIs that accept a single prompt string.
func ComposePrompt(ws *config.WorkspaceConfig, backend, persona, skill, user string) string {
	instructions := BuildInstructions(ws, backend, persona, skill)
	if strings.TrimSpace(user) == "" {
		return instructions
	}
	return instructions + "\n\n" + user
}

// PlanLaunch builds CLI arguments and optional stdin for each supported backend.
func PlanLaunch(backend, workspaceDir, prompt, session, promptFile, rules string) (args []string, stdin string, err error) {
	id, err := NormalizeBackend(backend)
	if err != nil {
		return nil, "", err
	}
	switch id {
	case "claude":
		args = []string{
			"-p",
			"--verbose",
			"--output-format", "stream-json",
			"--include-partial-messages",
			"--permission-mode", "bypassPermissions",
		}
		if strings.TrimSpace(rules) != "" {
			args = append(args, "--append-system-prompt", rules)
		}
		if session != "" {
			args = append(args, "--resume", session)
		}
		args = append(args, "--", prompt)
	case "grok":
		if promptFile == "" {
			return nil, "", fmt.Errorf("grok prompt file is missing")
		}
		args = []string{
			"--prompt-file", promptFile,
			"--cwd", workspaceDir,
			"--output-format", "streaming-messages-json",
			"--include-partial-messages",
			"--always-approve",
			"--no-plan",
		}
		if strings.TrimSpace(rules) != "" {
			args = append(args, "--rules", rules)
		}
		if session != "" {
			args = append(args, "--resume", session)
		}
	case "codex":
		args = []string{
			"-C", workspaceDir,
			"-s", "danger-full-access",
			"-a", "never",
			"--search",
			"-c", "show_raw_agent_reasoning=true",
		}
		if session != "" {
			args = append(args, "exec", "resume", "--skip-git-repo-check", "--trust", "--json", session, "-")
		} else {
			args = append(args, "exec", "--skip-git-repo-check", "--trust", "--json", "-")
		}
		stdin = prompt
	default: // agy
		args = []string{
			"-p", prompt,
			"--output-format", "stream-json",
			"--dangerously-skip-permissions",
			"--disable-slash-commands",
		}
		if session != "" {
			args = append(args, "--conversation", session)
		}
	}
	return args, stdin, nil
}
