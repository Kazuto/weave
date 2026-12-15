package cherrypick

import (
	"strings"
	"testing"
)

func TestExtractTicketID(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"Valid Ticket ID", "feature/PROJ-123-add-login", "PROJ-123"},
		{"Ticket ID in middle", "fix/WEAVE-456-bug", "WEAVE-456"},
		{"No Ticket ID", "feature/add-login", ""},
		{"Multiple IDs", "PROJ-123 and PROJ-456", "PROJ-123"},
		{"Lowercase", "feature/proj-123", ""}, // Regex expects uppercase [A-Z]
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ExtractTicketID(tt.input); got != tt.want {
				t.Errorf("ExtractTicketID() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestInApplyOrder(t *testing.T) {
	// Newest first, as GetCommitsBetween returns them.
	all := []string{"c3", "c2", "c1"}

	tests := []struct {
		name   string
		picked []string
		want   []string
	}{
		{"all", []string{"c3", "c2", "c1"}, []string{"c1", "c2", "c3"}},
		{"subset", []string{"c3", "c1"}, []string{"c1", "c3"}},
		{"picked out of order", []string{"c1", "c3", "c2"}, []string{"c1", "c2", "c3"}},
		{"duplicates", []string{"c2", "c2"}, []string{"c2"}},
		{"unknown sha", []string{"c2", "zz"}, []string{"c2"}},
		{"none", nil, []string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := InApplyOrder(all, tt.picked)
			if strings.Join(got, ",") != strings.Join(tt.want, ",") {
				t.Errorf("InApplyOrder() = %v, want %v", got, tt.want)
			}
		})
	}
}
