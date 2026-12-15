package llm

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTruncateDiff(t *testing.T) {
	t.Run("leaves a short diff unchanged", func(t *testing.T) {
		diff := "+a\n+b\n"
		if got := TruncateDiff(diff, 100); got != diff {
			t.Errorf("TruncateDiff() = %q, want %q", got, diff)
		}
	})

	t.Run("zero limit means no limit", func(t *testing.T) {
		diff := strings.Repeat("+line\n", 100)
		if got := TruncateDiff(diff, 0); got != diff {
			t.Errorf("TruncateDiff() changed the diff with a zero limit")
		}
	})

	t.Run("cuts at a line boundary and says so", func(t *testing.T) {
		diff := "+first line\n+second line\n+third line\n"
		got := TruncateDiff(diff, 20) // falls inside "+second line"

		want := "+first line\n[diff truncated by weave: showing the first 12 of 37 bytes; the rest was left out on purpose]\n"
		if got != want {
			t.Errorf("TruncateDiff() = %q, want %q", got, want)
		}
	})

	t.Run("does not split a multi-byte character on one long line", func(t *testing.T) {
		diff := "+" + strings.Repeat("ä", 50)
		got := TruncateDiff(diff, 10) // byte 10 is in the middle of an "ä"

		content, _, _ := strings.Cut(got, "[diff truncated")
		if !utf8.ValidString(content) {
			t.Errorf("TruncateDiff() produced invalid UTF-8: %q", content)
		}
		if !strings.Contains(got, "[diff truncated by weave") {
			t.Errorf("TruncateDiff() did not add the truncation note: %q", got)
		}
	})
}
