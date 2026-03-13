package gh

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// RunAPI executes a `gh api` command with the given arguments and returns the
// raw JSON output. It detects rate-limit errors and returns a clear message.
func RunAPI(args ...string) ([]byte, error) {
	cmd := exec.Command("gh", append([]string{"api"}, args...)...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		msg := string(output)
		if strings.Contains(msg, "rate limit") {
			return nil, errors.New("GitHub API rate limit exceeded. Try again later.")
		}
		return nil, fmt.Errorf("gh api error: %s", strings.TrimSpace(msg))
	}
	return output, nil
}
