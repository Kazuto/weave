package cherrypick

import (
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

var (
	ticketRegex      = regexp.MustCompile(`([A-Z]+-[0-9]+)`)
	ticketIDPattern  = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]+-\d+$`)
	commitSHAPattern = regexp.MustCompile(`^[0-9a-fA-F]{4,64}$`)
)

func isSafeChar(c rune, extra string) bool {
	if (c >= 'a' && c <= 'z') ||
		(c >= 'A' && c <= 'Z') ||
		(c >= '0' && c <= '9') {
		return true
	}

	for _, e := range extra {
		if c == e {
			return true
		}
	}

	return false
}

// validateRef checks that a git ref contains only safe characters and cannot be parsed as an option.
func validateRef(ref string) error {
	if ref == "" {
		return fmt.Errorf("empty git ref")
	}

	if strings.HasPrefix(ref, "-") {
		return fmt.Errorf("git ref %q must not start with '-'", ref)
	}

	for _, c := range ref {
		if !isSafeChar(c, "/-_.") {
			return fmt.Errorf("invalid character %q in git ref %q", c, ref)
		}
	}

	return nil
}

// validateSHA checks that a commit SHA is a hexadecimal object name.
func validateSHA(sha string) error {
	if !commitSHAPattern.MatchString(sha) {
		return fmt.Errorf("invalid commit SHA %q", sha)
	}
	return nil
}

// validateTicketID checks that a ticket ID matches the expected PROJECT-123 format.
func validateTicketID(ticketID string) error {
	if !ticketIDPattern.MatchString(ticketID) {
		return fmt.Errorf("invalid ticket ID %q", ticketID)
	}
	return nil
}

// GetCurrentBranch returns the current git branch name.
func GetCurrentBranch() (string, error) {
	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get current branch: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

// ExtractTicketID attempts to find a Jira ticket ID in the given string.
func ExtractTicketID(input string) string {
	match := ticketRegex.FindString(input)
	return match
}

// FindTicketCommits finds all commit SHAs on the staging branch that contain the ticket ID in their message.
func FindTicketCommits(stagingBranch, ticketID string) ([]string, error) {
	shas, _, err := GetCommitsWithMessages(stagingBranch, ticketID)
	return shas, err
}

// GetCommitsByTicket finds all commit SHAs on the staging branch that contain the ticket ID in their message.
func GetCommitsByTicket(stagingBranch, ticketID string) ([]string, error) {
	return FindTicketCommits(stagingBranch, ticketID)
}

// GetCommitsWithMessages finds all commit SHAs and their messages on the staging branch that contain the ticket ID.
func GetCommitsWithMessages(stagingBranch, ticketID string) ([]string, []string, error) {
	if err := validateRef(stagingBranch); err != nil {
		return nil, nil, err
	}
	if err := validateTicketID(ticketID); err != nil {
		return nil, nil, err
	}

	// git log stagingBranch --grep="TICKET-ID" --format="%H|%s"
	args := []string{"log", stagingBranch, fmt.Sprintf("--grep=%s", ticketID), "--format=%H|%s"}
	cmd := exec.Command("git", args...) // #nosec G204 -- stagingBranch and ticketID are validated above
	output, err := cmd.Output()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to find commits for ticket %s on branch %s: %w", ticketID, stagingBranch, err)
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	var shas []string
	var messages []string
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 2)
		if len(parts) == 2 {
			shas = append(shas, parts[0])
			messages = append(messages, parts[1])
		}
	}

	// Newest first, as git log lists them. Use InApplyOrder before cherry-picking.
	return shas, messages, nil
}

// GetCommitsBetween branches finds all commit SHAs and their messages that are on the staging branch but not on the base branch, ignoring commits that are already present on the base branch (cherry-picks).
func GetCommitsBetween(baseBranch, stagingBranch string, limit int) ([]string, []string, error) {
	if err := validateRef(baseBranch); err != nil {
		return nil, nil, err
	}
	if err := validateRef(stagingBranch); err != nil {
		return nil, nil, err
	}

	// --topo-order guarantees children are listed before their parents, so the reversed list is a
	// valid order to apply them in even when commit dates are out of order.
	// git log baseBranch...stagingBranch --cherry-pick --right-only --no-merges --topo-order --format="%H|%s"
	args := []string{"log", fmt.Sprintf("%s...%s", baseBranch, stagingBranch), "--cherry-pick", "--right-only", "--no-merges", "--topo-order", "--format=%H|%s"}
	if limit > 0 {
		args = append(args, "-n", strconv.Itoa(limit))
	}
	cmd := exec.Command("git", args...) // #nosec G204 -- refs are validated above, limit is an integer
	output, err := cmd.Output()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to find commits between %s and %s: %w", baseBranch, stagingBranch, err)
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	var shas []string
	var messages []string
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 2)
		if len(parts) == 2 {
			shas = append(shas, parts[0])
			messages = append(messages, parts[1])
		}
	}

	// Newest first, as git log lists them. Use InApplyOrder before cherry-picking.
	return shas, messages, nil
}

// InApplyOrder returns the picked SHAs in the order they have to be cherry-picked: oldest first.
// all is the newest-first list from GetCommitsBetween, picked any subset of it in any order.
// Applying newest first would make later commits land before the ones they build on.
func InApplyOrder(all, picked []string) []string {
	want := make(map[string]bool, len(picked))
	for _, sha := range picked {
		want[sha] = true
	}

	ordered := make([]string, 0, len(picked))
	for i := len(all) - 1; i >= 0; i-- {
		if want[all[i]] {
			ordered = append(ordered, all[i])
			delete(want, all[i])
		}
	}

	return ordered
}
