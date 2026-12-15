package commit

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/Kazuto/weave/pkg/config"
	"github.com/Kazuto/weave/pkg/llm"
)

type Generator struct {
	provider  llm.Provider
	config    config.CommitConfig
	llmConfig config.LLMConfig
}

func NewGenerator(cfg config.CommitConfig, llmCfg config.LLMConfig) (*Generator, error) {
	provider, err := llm.NewProvider(llmCfg)
	if err != nil {
		return nil, err
	}

	return &Generator{
		provider:  provider,
		config:    cfg,
		llmConfig: llmCfg,
	}, nil
}

func (g *Generator) CheckProvider() error {
	if !g.provider.CheckConnection() {
		providerType := g.llmConfig.Provider
		if providerType == "" {
			providerType = "ollama"
		}
		return fmt.Errorf("cannot connect to %s provider", providerType)
	}

	if !g.provider.IsModelAvailable() {
		return fmt.Errorf("model is not available")
	}

	return nil
}

func (g *Generator) CheckConnection() bool {
	return g.provider.CheckConnection()
}

func (g *Generator) CheckModel() bool {
	return g.provider.IsModelAvailable()
}

func (g *Generator) Generate(diff string, files []string) (string, error) {
	diff = llm.TruncateDiff(diff, g.llmConfig.MaxDiff)

	// Get recent commits for context
	recentCommits, _ := GetRecentCommitsFromBranch(g.config.ReferenceCommits, g.config.ReferenceBranch)
	branch, _ := GetCurrentBranch()

	prompt := g.buildPrompt(diff, files, recentCommits, branch)

	response, err := g.provider.Generate(prompt)
	if err != nil {
		return "", err
	}

	return g.cleanResponse(response), nil
}

func (g *Generator) buildPrompt(diff string, files []string, recentCommits []string, branch string) string {
	prompt := g.config.Prompt
	prompt = strings.ReplaceAll(prompt, "{{.Branch}}", branch)
	prompt = strings.ReplaceAll(prompt, "{{.Types}}", strings.Join(g.config.Types, ", "))
	prompt = strings.ReplaceAll(prompt, "{{.Files}}", strings.Join(files, "\n"))
	prompt = strings.ReplaceAll(prompt, "{{.Diff}}", diff)

	// Add recent commits for context
	if len(recentCommits) > 0 {
		prompt = strings.ReplaceAll(prompt, "{{.RecentCommits}}", strings.Join(recentCommits, "\n"))
	} else {
		prompt = strings.ReplaceAll(prompt, "{{.RecentCommits}}", "No recent commits available")
	}

	return prompt
}

func (g *Generator) cleanResponse(response string) string {
	msg := strings.TrimSpace(response)

	// Unwrap a reply the model put in a ``` code block.
	if strings.HasPrefix(msg, "```") && strings.HasSuffix(msg, "```") && len(msg) > 6 {
		msg = strings.TrimSuffix(msg, "```")
		if i := strings.IndexByte(msg, '\n'); i >= 0 {
			msg = msg[i+1:]
		} else {
			msg = strings.TrimPrefix(msg, "```")
		}
		msg = strings.TrimSpace(msg)
	}

	msg = strings.Trim(msg, `"'`)
	return msg
}

// Validate reports an error when the first line of message is not a
// Conventional Commits header, "type(scope): description", whose type is one
// of the configured types. It catches replies such as "No diff provided" or
// an explanation from the model before they are committed.
func (g *Generator) Validate(message string) error {
	header, _, _ := strings.Cut(strings.TrimSpace(message), "\n")
	header = strings.TrimSpace(header)

	typePattern := `[a-zA-Z]+`
	if len(g.config.Types) > 0 {
		quoted := make([]string, len(g.config.Types))
		for i, t := range g.config.Types {
			quoted[i] = regexp.QuoteMeta(t)
		}
		typePattern = strings.Join(quoted, "|")
	}

	re := regexp.MustCompile(`^(?:` + typePattern + `)(?:\([^()]+\))?!?: \S`)
	if !re.MatchString(header) {
		if len(header) > 100 {
			header = header[:100] + "…"
		}
		return fmt.Errorf("the model's reply is not a commit message of the form type(scope): description: %q", header)
	}
	return nil
}
