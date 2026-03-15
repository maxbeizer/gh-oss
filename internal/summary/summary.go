package summary

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// RepoActivity represents a single repository's recent activity.
type RepoActivity struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	URL          string `json:"url"`
	LastPushDate string `json:"last_push_date"`
	ActivityType string `json:"activity_type"`
}

// Options holds the configuration for a summary run.
type Options struct {
	Since        string
	User         string
	Format       string
	IncludeForks bool
	Quiet        bool
}

// Run executes the summary command with the given options.
func Run(opts Options) error {
	var spin *spinner
	if !opts.Quiet {
		spin = newSpinner("Fetching user info")
		spin.start()
	}
	stopSpin := func() {
		if spin != nil {
			spin.stop()
		}
	}
	updateSpin := func(msg string) {
		if spin != nil {
			spin.update(msg)
		}
	}

	user := opts.User
	if user == "" {
		u, err := currentUser()
		if err != nil {
			stopSpin()
			return err
		}
		user = u
	}

	since := opts.Since
	if since == "" {
		since = "7d"
	}
	cutoff, err := ParseSince(since)
	if err != nil {
		stopSpin()
		return fmt.Errorf("invalid --since value %q: %w", since, err)
	}

	updateSpin("Fetching repositories")
	repos, err := fetchUserRepos(user, opts.IncludeForks)
	if err != nil {
		stopSpin()
		return err
	}

	// Filter repos pushed within the time window.
	var recent []ghRepo
	for _, r := range repos {
		pushed, perr := time.Parse(time.RFC3339, r.PushedAt)
		if perr != nil {
			continue
		}
		if pushed.After(cutoff) {
			recent = append(recent, r)
		}
	}

	if len(recent) == 0 {
		stopSpin()
		return formatOutput(nil, opts.Format)
	}

	updateSpin(fmt.Sprintf("Classifying activity for %d repos", len(recent)))
	activities := classifyActivity(recent, cutoff)
	stopSpin()

	return formatOutput(activities, opts.Format)
}

type ghRepo struct {
	FullName    string `json:"full_name"`
	Description string `json:"description"`
	HTMLURL     string `json:"html_url"`
	Fork        bool   `json:"fork"`
	PushedAt    string `json:"pushed_at"`
	CreatedAt   string `json:"created_at"`
}

type ghRelease struct {
	PublishedAt string `json:"published_at"`
}

func fetchUserRepos(user string, includeForks bool) ([]ghRepo, error) {
	var allRepos []ghRepo
	page := 1
	for {
		output, err := ghAPI(fmt.Sprintf("users/%s/repos", user),
			"--method", "GET",
			"-f", "sort=pushed",
			"-f", "direction=desc",
			"-f", "type=owner",
			"-f", fmt.Sprintf("per_page=%d", 100),
			"-f", fmt.Sprintf("page=%d", page),
		)
		if err != nil {
			return nil, err
		}
		var repos []ghRepo
		if err := json.Unmarshal(output, &repos); err != nil {
			return nil, err
		}
		if len(repos) == 0 {
			break
		}
		for _, r := range repos {
			if r.Fork && !includeForks {
				continue
			}
			allRepos = append(allRepos, r)
		}
		if len(repos) < 100 {
			break
		}
		page++
	}
	return allRepos, nil
}

func classifyActivity(repos []ghRepo, cutoff time.Time) []RepoActivity {
	type result struct {
		idx      int
		activity RepoActivity
	}
	ch := make(chan result, len(repos))
	var wg sync.WaitGroup
	// Limit concurrent API calls to avoid exhausting rate limits.
	sem := make(chan struct{}, 10)

	for i, r := range repos {
		wg.Add(1)
		sem <- struct{}{}
		go func(idx int, repo ghRepo) {
			defer func() { <-sem }()
			defer wg.Done()
			actType := ClassifyRepo(repo.CreatedAt, repo.FullName, cutoff)
			pushDate := repo.PushedAt
			if pushed, err := time.Parse(time.RFC3339, repo.PushedAt); err == nil {
				pushDate = pushed.Format("2006-01-02")
			}
			ch <- result{
				idx: idx,
				activity: RepoActivity{
					Name:         repo.FullName,
					Description:  repo.Description,
					URL:          repo.HTMLURL,
					LastPushDate: pushDate,
					ActivityType: actType,
				},
			}
		}(i, r)
	}
	wg.Wait()
	close(ch)

	// Collect results and sort by original order.
	results := make([]RepoActivity, len(repos))
	for res := range ch {
		results[res.idx] = res.activity
	}
	return results
}

// ClassifyRepo determines the activity type for a repo.
func ClassifyRepo(createdAt string, fullName string, cutoff time.Time) string {
	created, err := time.Parse(time.RFC3339, createdAt)
	if err == nil && created.After(cutoff) {
		return "new_repo"
	}

	if hasRecentRelease(fullName, cutoff) {
		return "new_release"
	}

	return "recent_push"
}

func hasRecentRelease(fullName string, cutoff time.Time) bool {
	output, err := ghAPI(fmt.Sprintf("repos/%s/releases/latest", fullName))
	if err != nil {
		return false
	}
	var rel ghRelease
	if err := json.Unmarshal(output, &rel); err != nil {
		return false
	}
	published, err := time.Parse(time.RFC3339, rel.PublishedAt)
	if err != nil {
		return false
	}
	return published.After(cutoff)
}

func formatOutput(activities []RepoActivity, format string) error {
	switch format {
	case "json", "":
		return FormatJSON(os.Stdout, activities)
	case "table":
		return FormatTable(os.Stdout, activities)
	case "text":
		return FormatText(os.Stdout, activities)
	default:
		return fmt.Errorf("unknown format %q (use json, table, or text)", format)
	}
}

// ParseSince converts a duration shorthand like "7d", "2w", "1m" to an absolute time.
func ParseSince(s string) (time.Time, error) {
	if len(s) < 2 {
		return time.Time{}, errors.New("too short")
	}
	numStr := s[:len(s)-1]
	unit := s[len(s)-1]
	var n int
	if _, err := fmt.Sscanf(numStr, "%d", &n); err != nil || n <= 0 {
		return time.Time{}, fmt.Errorf("invalid number %q", numStr)
	}
	now := time.Now()
	switch unit {
	case 'd':
		return now.AddDate(0, 0, -n), nil
	case 'w':
		return now.AddDate(0, 0, -n*7), nil
	case 'm':
		return now.AddDate(0, -n, 0), nil
	case 'y':
		return now.AddDate(-n, 0, 0), nil
	default:
		return time.Time{}, fmt.Errorf("unknown unit %q (use d, w, m, or y)", string(unit))
	}
}

func currentUser() (string, error) {
	output, err := ghAPI("user")
	if err != nil {
		return "", err
	}
	var resp struct {
		Login string `json:"login"`
	}
	if err := json.Unmarshal(output, &resp); err != nil {
		return "", err
	}
	return resp.Login, nil
}

func ghAPI(args ...string) ([]byte, error) {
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

// spinner provides simple terminal progress feedback.
type spinner struct {
	msg  string
	done chan struct{}
	mu   sync.Mutex
}

func newSpinner(msg string) *spinner {
	return &spinner{msg: msg, done: make(chan struct{})}
}

func (s *spinner) start() {
	frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	go func() {
		i := 0
		for {
			select {
			case <-s.done:
				fmt.Fprintf(os.Stderr, "\r\033[K")
				return
			default:
				s.mu.Lock()
				msg := s.msg
				s.mu.Unlock()
				fmt.Fprintf(os.Stderr, "\r%s %s", frames[i%len(frames)], msg)
				i++
				time.Sleep(80 * time.Millisecond)
			}
		}
	}()
}

func (s *spinner) update(msg string) {
	s.mu.Lock()
	s.msg = msg
	s.mu.Unlock()
}

func (s *spinner) stop() {
	select {
	case <-s.done:
	default:
		close(s.done)
	}
	time.Sleep(100 * time.Millisecond)
}
