package stats

import (
	"encoding/json"
	"errors"
	"fmt"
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

var (
	lastCall time.Time
	mu       sync.Mutex
)

func Run() error {
	user, err := currentUser()
	if err != nil {
		return err
	}

	query := fmt.Sprintf("is:pr author:%s -user:%s", user, user)
	output, err := ghAPI("search/issues", "--method", "GET", "-f", "q="+query, "-f", "per_page=50")
	if err != nil {
		return err
	}

	var resp searchResponse
	if err := json.Unmarshal(output, &resp); err != nil {
		return err
	}

	repos := map[string]struct{}{}
	for _, item := range resp.Items {
		repos[repoFromURL(item.RepositoryURL)] = struct{}{}
	}

	langCounts := map[string]int{}
	for repo := range repos {
		lang, err := repoLanguage(repo)
		if err != nil {
			continue
		}
		if lang == "" {
			lang = "Unknown"
		}
		langCounts[lang]++
	}

	fmt.Println("OSS contribution stats")
	fmt.Println("----------------------")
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
	mu.Lock()
	if !lastCall.IsZero() {
		elapsed := time.Since(lastCall)
		if elapsed < 3*time.Second {
			time.Sleep(3*time.Second - elapsed)
		}
	}
	lastCall = time.Now()
	mu.Unlock()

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
