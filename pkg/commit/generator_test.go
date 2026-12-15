package commit

import (
	"strings"
	"testing"

	"github.com/Kazuto/weave/pkg/config"
)

func TestGenerator_buildPrompt(t *testing.T) {
	cfg := config.CommitConfig{
		Types:  []string{"feat", "fix", "docs"},
		Prompt: "Branch: {{.Branch}}\nTypes: {{.Types}}\nFiles: {{.Files}}\nDiff: {{.Diff}}",
	}
	llmCfg := config.LLMConfig{
		Provider: "ollama",
		MaxDiff:  4000,
		Ollama: config.OllamaConfig{
			Model:       "llama3.2",
			Host:        "http://localhost:11434",
			Temperature: 0.3,
			TopP:        0.9,
		},
	}

	g, err := NewGenerator(cfg, llmCfg)
	if err != nil {
		t.Fatalf("NewGenerator() error = %v", err)
	}

	diff := "diff --git a/file.go"
	files := []string{"file.go", "other.go"}
	recentCommits := []string{"feat(api): add endpoint", "fix(core): resolve bug"}

	prompt := g.buildPrompt(diff, files, recentCommits, "feature/PROJ-123")

	if !strings.Contains(prompt, "Branch: feature/PROJ-123") {
		t.Error("Prompt should contain the current branch name")
	}

	if !strings.Contains(prompt, "feat, fix, docs") {
		t.Error("Prompt should contain commit types")
	}

	if !strings.Contains(prompt, "file.go") {
		t.Error("Prompt should contain changed files")
	}

	if !strings.Contains(prompt, diff) {
		t.Error("Prompt should contain diff")
	}
}

func TestGenerator_cleanResponse(t *testing.T) {
	cfg := config.CommitConfig{
		Types: []string{},
	}
	llmCfg := config.LLMConfig{
		Provider: "ollama",
		Ollama:   config.OllamaConfig{},
	}

	g, err := NewGenerator(cfg, llmCfg)
	if err != nil {
		t.Fatalf("NewGenerator() error = %v", err)
	}

	tests := []struct {
		input    string
		expected string
	}{
		{
			input:    "  feat(api): add endpoint  ",
			expected: "feat(api): add endpoint",
		},
		{
			input:    `"feat(api): add endpoint"`,
			expected: "feat(api): add endpoint",
		},
		{
			input:    `'feat(api): add endpoint'`,
			expected: "feat(api): add endpoint",
		},
		{
			input:    "\n\nfeat(api): add endpoint\n\n",
			expected: "feat(api): add endpoint",
		},
		{
			input:    "```\nfeat(api): add endpoint\n\n- Add GET /items\n```",
			expected: "feat(api): add endpoint\n\n- Add GET /items",
		},
		{
			input:    "```text\nfeat(api): add endpoint\n```",
			expected: "feat(api): add endpoint",
		},
	}

	for _, tt := range tests {
		result := g.cleanResponse(tt.input)
		if result != tt.expected {
			t.Errorf("cleanResponse(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestNewGenerator(t *testing.T) {
	cfg := config.CommitConfig{
		Types: []string{"feat", "fix"},
	}
	llmCfg := config.LLMConfig{
		Provider: "ollama",
		MaxDiff:  4000,
		Ollama: config.OllamaConfig{
			Model:       "llama3.2",
			Host:        "http://localhost:11434",
			Temperature: 0.3,
			TopP:        0.9,
		},
	}

	g, err := NewGenerator(cfg, llmCfg)
	if err != nil {
		t.Fatalf("NewGenerator() error = %v", err)
	}

	if g == nil {
		t.Fatal("NewGenerator() returned nil")
	}

	if g.provider == nil {
		t.Error("Generator should have provider")
	}

	if len(g.config.Types) != 2 {
		t.Errorf("Expected 2 types, got %d", len(g.config.Types))
	}
}

func TestGenerator_Validate(t *testing.T) {
	cfg := config.CommitConfig{
		Types: []string{"feat", "fix", "test"},
	}
	llmCfg := config.LLMConfig{
		Provider: "ollama",
		Ollama:   config.OllamaConfig{},
	}

	g, err := NewGenerator(cfg, llmCfg)
	if err != nil {
		t.Fatalf("NewGenerator() error = %v", err)
	}

	valid := []string{
		"feat(API): Add endpoint",
		"test(CAD-1889): Cover slot options\n\n- Add cases for overrides",
		"fix: Handle empty input",
		"feat(Core)!: Drop the old config format",
	}
	for _, msg := range valid {
		if err := g.Validate(msg); err != nil {
			t.Errorf("Validate(%q) = %v, want nil", msg, err)
		}
	}

	invalid := []string{
		"",
		"No diff provided",
		"No diff provided\n\nThe supplied diff appears to be truncated",
		"chore(Deps): Bump versions", // not a configured type
		"feat(API):Add endpoint",     // no space after the colon
		"Here is the commit message:\nfeat(API): Add endpoint",
	}
	for _, msg := range invalid {
		if err := g.Validate(msg); err == nil {
			t.Errorf("Validate(%q) = nil, want an error", msg)
		}
	}
}
