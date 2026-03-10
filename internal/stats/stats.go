package stats

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"
	"sync"
	"time"
)

type searchResponse struct {
	Total int `json:"total_count"`
	Items []struct {
		Title         string `json:"title"`
		HTMLURL       string `json:"html_url"`
		RepositoryURL string `json:"repository_url"`
		Created       string `json:"created_at"`
	} `json:"items"`
}

func Run(since string) error {
	spin := newSpinner("Fetching your username")
	spin.start()

	user, err := currentUser()
	if err != nil {
		spin.stop()
		return err
	}

	dateFilter := ""
	label := "all time"
	if since != "" {
		t, err := parseSince(since)
		if err != nil {
			spin.stop()
			return fmt.Errorf("invalid --since value %q: %w", since, err)
		}
		dateFilter = " created:>=" + t.Format("2006-01-02")
		label = "since " + t.Format("Jan 2, 2006")
	}

	spin.update("Searching PRs")
	query := fmt.Sprintf("is:pr author:%s -user:%s%s", user, user, dateFilter)
	output, err := ghAPI("search/issues", "--method", "GET", "-f", "q="+query, "-f", "per_page=50")
	if err != nil {
		spin.stop()
		return err
	}

	var resp searchResponse
	if err := json.Unmarshal(output, &resp); err != nil {
		spin.stop()
		return err
	}

	repos := map[string]struct{}{}
	for _, item := range resp.Items {
		repos[repoFromURL(item.RepositoryURL)] = struct{}{}
	}

	spin.update(fmt.Sprintf("Fetching languages for %d repos", len(repos)))
	langCounts := fetchLanguages(repos)

	spin.stop()

	fmt.Printf("OSS contribution stats (%s)\n", label)
	fmt.Println(strings.Repeat("─", 40))
	fmt.Printf("Total PRs to external repos: %d\n", resp.Total)
	fmt.Printf("Repos contributed to: %d\n", len(repos))
	fmt.Println("")
	fmt.Println("Languages")
	printLangs(langCounts)
	fmt.Println("")
	fmt.Println("Recent contributions")
	for i, item := range resp.Items {
		if i >= 5 {
			break
		}
		created, _ := time.Parse(time.RFC3339, item.Created)
		repo := repoFromURL(item.RepositoryURL)
		fmt.Printf("- %s (%s) — %s\n", item.Title, repo, created.Format("Jan 2, 2006"))
		fmt.Printf("  %s\n", item.HTMLURL)
	}

	return nil
}

// fetchLanguages fetches the primary language for each repo concurrently.
func fetchLanguages(repos map[string]struct{}) map[string]int {
	type result struct {
		lang string
		err  error
	}
	ch := make(chan result, len(repos))
	var wg sync.WaitGroup
	for repo := range repos {
		wg.Add(1)
		go func(r string) {
			defer wg.Done()
			lang, err := repoLanguage(r)
			ch <- result{lang, err}
		}(repo)
	}
	wg.Wait()
	close(ch)

	counts := map[string]int{}
	for res := range ch {
		if res.err != nil {
			continue
		}
		lang := res.lang
		if lang == "" {
			lang = "Unknown"
		}
		counts[lang]++
	}
	return counts
}

// parseSince converts a duration shorthand like "30d", "6m", "1y" to a time.
func parseSince(s string) (time.Time, error) {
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
	case 'm':
		return now.AddDate(0, -n, 0), nil
	case 'y':
		return now.AddDate(-n, 0, 0), nil
	default:
		return time.Time{}, fmt.Errorf("unknown unit %q (use d, m, or y)", string(unit))
	}
}

func printLangs(counts map[string]int) {
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return counts[keys[i]] > counts[keys[j]] })
	for _, k := range keys {
		fmt.Printf("- %s: %d repos\n", k, counts[k])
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

// repoFromURL extracts "owner/repo" from an API URL like
// "https://api.github.com/repos/owner/repo".
func repoFromURL(apiURL string) string {
	const prefix = "/repos/"
	if i := strings.Index(apiURL, prefix); i >= 0 {
		return apiURL[i+len(prefix):]
	}
	return apiURL
}

func repoLanguage(fullName string) (string, error) {
	parts := strings.Split(fullName, "/")
	if len(parts) != 2 {
		return "", errors.New("invalid repo name")
	}
	output, err := ghAPI(fmt.Sprintf("repos/%s/%s", parts[0], parts[1]))
	if err != nil {
		return "", err
	}
	var resp struct {
		Language string `json:"language"`
	}
	if err := json.Unmarshal(output, &resp); err != nil {
		return "", err
	}
	return resp.Language, nil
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
	// small delay to let the goroutine clear the line
	time.Sleep(100 * time.Millisecond)
}
