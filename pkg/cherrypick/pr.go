package cherrypick

import (
	"fmt"
	"regexp"
	"strings"
)

// prNumberRegex matches the "(#123)" GitHub appends to squash-merged commit subjects.
var prNumberRegex = regexp.MustCompile(`\(#(\d+)\)`)

// ExtractPRNumber returns the pull request number referenced in a commit subject, or "" if there is none.
// When a subject references several, e.g. "feat: x (#22) (#23)", the last one is the PR that merged it.
func ExtractPRNumber(subject string) string {
	matches := prNumberRegex.FindAllStringSubmatch(subject, -1)
	if len(matches) == 0 {
		return ""
	}
	return matches[len(matches)-1][1]
}

// BuildPRDescription lists the pull requests the cherry-picked commits came from. GitHub renders
// each "#123" list item with the PR's title. Commits without a PR reference are listed by SHA.
func BuildPRDescription(shas, subjects []string) string {
	var b strings.Builder
	b.WriteString("cherry pick of:\n")

	seen := make(map[string]bool)
	for i, sha := range shas {
		ref := sha
		if i < len(subjects) {
			if number := ExtractPRNumber(subjects[i]); number != "" {
				ref = "#" + number
			}
		}

		if seen[ref] {
			continue
		}
		seen[ref] = true

		fmt.Fprintf(&b, "\n- %s", ref)
	}

	return b.String()
}
