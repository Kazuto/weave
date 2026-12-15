package llm

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// TruncateDiff shortens diff to at most maxBytes of diff content, cutting at a
// line boundary, and appends a note saying that it was cut. Without the note,
// a diff that stops mid-line no longer matches its own hunk headers, and models
// tend to reject it as broken instead of describing the part they can see.
// A maxBytes of zero or less leaves the diff unchanged.
func TruncateDiff(diff string, maxBytes int) string {
	if maxBytes <= 0 || len(diff) <= maxBytes {
		return diff
	}

	cut := diff[:maxBytes]
	if i := strings.LastIndexByte(cut, '\n'); i > 0 {
		cut = cut[:i+1]
	} else {
		// One very long line: back off to the start of a UTF-8 rune.
		for len(cut) > 0 && !utf8.RuneStart(diff[len(cut)]) {
			cut = cut[:len(cut)-1]
		}
	}
	if !strings.HasSuffix(cut, "\n") {
		cut += "\n"
	}

	return cut + fmt.Sprintf(
		"[diff truncated by weave: showing the first %d of %d bytes; the rest was left out on purpose]\n",
		len(cut), len(diff),
	)
}
