package agent

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadCatalogDiscoversPersonasSkillsAndCommands(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".claude", "skills", "deep-dive"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, ".claude", "commands"), 0o755); err != nil {
		t.Fatal(err)
	}
	agentsMD := "# Agents\n\n## Quant Analyst\nFocuses on numbers and risk.\n\n## Macro Strategist\nTracks rates and catalysts.\n"
	if err := os.WriteFile(filepath.Join(root, ".claude", "agents.md"), []byte(agentsMD), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".claude", "commands", "scan.md"), []byte("# scan"), 0o644); err != nil {
		t.Fatal(err)
	}

	cat := LoadCatalog(root, "claude")
	if len(cat.Personas) != 3 || cat.Personas[1].Name != "Quant Analyst" {
		t.Fatalf("unexpected personas: %+v", cat.Personas)
	}
	if len(cat.Skills) != 2 || cat.Skills[1] != "deep-dive" {
		t.Fatalf("unexpected skills: %+v", cat.Skills)
	}
	if len(cat.Commands) != 1 || cat.Commands[0] != "scan" {
		t.Fatalf("unexpected commands: %+v", cat.Commands)
	}
}

func TestParseStreamJSONEventHandlesMultipleCLIs(t *testing.T) {
	var events []string
	emit := func(kind, content string) {
		events = append(events, kind+":"+content)
	}

	// Claude content_block_delta
	ParseStreamJSONEvent(map[string]any{
		"type": "content_block_delta",
		"delta": map[string]any{
			"type": "text_delta",
			"text": "hello ",
		},
	}, emit)

	// Grok text event
	ParseStreamJSONEvent(map[string]any{
		"type": "text",
		"data": "world",
	}, emit)

	// Antigravity step_update tool
	ParseStreamJSONEvent(map[string]any{
		"type": "step_update",
		"step_update": map[string]any{
			"step_type": "tool",
			"tool_name": "run_command",
			"state":     "running",
		},
	}, emit)

	if len(events) < 3 {
		t.Fatalf("expected at least 3 parsed events, got %v", events)
	}
	if events[0] != "text:hello " || events[1] != "text:world" {
		t.Fatalf("unexpected text events: %v", events)
	}
}
