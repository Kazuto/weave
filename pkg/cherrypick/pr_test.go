package cherrypick

import (
	"testing"
)

func TestExtractPRNumber(t *testing.T) {
	tests := []struct {
		name    string
		subject string
		want    string
	}{
		{"Squash merge", "feat(CAD-1694) Reintroduce the affiliate id field to promo codes (#211)", "211"},
		{"Cherry-picked squash merge", "feat(update): Add self-update functionality (#22) (#23)", "23"},
		{"No PR reference", "fix: correct typo", ""},
		{"Hash without parentheses", "fix: handle #211 in parser", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ExtractPRNumber(tt.subject); got != tt.want {
				t.Errorf("ExtractPRNumber(%q) = %q, want %q", tt.subject, got, tt.want)
			}
		})
	}
}

func TestBuildPRDescription(t *testing.T) {
	tests := []struct {
		name     string
		shas     []string
		subjects []string
		want     string
	}{
		{
			name:     "Single PR",
			shas:     []string{"aaaaaaa"},
			subjects: []string{"feat(CAD-1694) Reintroduce the affiliate id field to promo codes (#211)"},
			want:     "cherry pick of:\n\n- #211",
		},
		{
			name:     "Several PRs",
			shas:     []string{"aaaaaaa", "bbbbbbb"},
			subjects: []string{"feat: second (#212)", "feat: first (#211)"},
			want:     "cherry pick of:\n\n- #212\n- #211",
		},
		{
			name:     "Same PR twice",
			shas:     []string{"aaaaaaa", "bbbbbbb"},
			subjects: []string{"fix: follow-up (#211)", "feat: first (#211)"},
			want:     "cherry pick of:\n\n- #211",
		},
		{
			name:     "Commit without PR falls back to SHA",
			shas:     []string{"aaaaaaa", "bbbbbbb"},
			subjects: []string{"feat: merged (#211)", "fix: pushed directly"},
			want:     "cherry pick of:\n\n- #211\n- bbbbbbb",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := BuildPRDescription(tt.shas, tt.subjects); got != tt.want {
				t.Errorf("BuildPRDescription() = %q, want %q", got, tt.want)
			}
		})
	}
}
