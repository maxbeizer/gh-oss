package search

import (
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"
)

type Client struct{}

func NewClient() *Client { return &Client{} }

type Issue struct {
	Title        string
	URL          string
	RepoFullName string
	RepoStars    int
	Labels       []string
	CreatedAt    time.Time
	Comments     int
	Language     string
}

type ghSearchIssuesResponse struct {
	Items []struct {
		Title         string `json:"title"`
		HTMLURL       string `json:"html_url"`
		Comments      int    `json:"comments"`
		Created       string `json:"created_at"`
		RepositoryURL string `json:"repository_url"`
		Labels        []struct {
			Name string `json:"name"`
		} `json:"labels"`
	} `json:"items"`
}

type ghRepoSearchResponse struct {
	Items []struct {
		FullName string `json:"full_name"`
	} `json:"items"`
}

var (
	lastCall time.Time
	mu       sync.Mutex
)

func (c *Client) SearchIssues(filters Filters) ([]Issue, error) {
	if len(filters.Topics) > 0 {
		repos, err := c.searchReposByTopic(filters.Topics)
		if err != nil {
			return nil, err
		}
		filters.Repos = repos
	}

	query, err := BuildIssueQuery(filters)
	if err != nil {
		return nil, err
	}

	output, err := ghAPI("search/issues", "-f", "q="+query, "-f", "per_page=20")
	if err != nil {
		return nil, err
	}

	var resp ghSearchIssuesResponse
	if err := json.Unmarshal(output, &resp); err != nil {
		return nil, err
	}

	issues := make([]Issue, 0, len(resp.Items))
	repoCache := map[string]repoInfo{}
	for _, item := range resp.Items {
		labels := make([]string, 0, len(item.Labels))
		for _, l := range item.Labels {
			labels = append(labels, l.Name)
		}
		repoName := parseRepoFromURL(item.RepositoryURL)
		info := repoCache[repoName]
		if repoName != "" && info.FullName == "" {
			if fetched, err := fetchRepoInfo(repoName); err == nil {
				info = fetched
				repoCache[repoName] = fetched
			}
		}
		created, _ := time.Parse(time.RFC3339, item.Created)
		issues = append(issues, Issue{
			Title:        item.Title,
			URL:          item.HTMLURL,
			RepoFullName: info.FullName,
			RepoStars:    info.Stars,
			Labels:       labels,
			CreatedAt:    created,
			Comments:     item.Comments,
			Language:     info.Language,
		})
	}

	return issues, nil
}

func (c *Client) searchReposByTopic(topics []string) ([]string, error) {
	queryParts := make([]string, 0, len(topics))
	for _, topic := range topics {
		queryParts = append(queryParts, fmt.Sprintf("topic:%s", topic))
	}
	query := strings.Join(queryParts, " ")
	output, err := ghAPI("search/repositories", "-f", "q="+query, "-f", "per_page=30")
	if err != nil {
		return nil, err
	}
	var resp ghRepoSearchResponse
	if err := json.Unmarshal(output, &resp); err != nil {
		return nil, err
	}
	repos := make([]string, 0, len(resp.Items))
	for _, item := range resp.Items {
		repos = append(repos, item.FullName)
	}
	return repos, nil
}

func FetchIssueByURL(url string) (Issue, error) {
	parts := strings.Split(strings.TrimPrefix(url, "https://github.com/"), "/")
	if len(parts) < 4 {
		return Issue{}, errors.New("invalid issue URL")
	}
	owner := parts[0]
	repo := parts[1]
	number := parts[3]
	output, err := ghAPI(fmt.Sprintf("repos/%s/%s/issues/%s", owner, repo, number))
	if err != nil {
		return Issue{}, err
	}
	var resp struct {
		Title    string `json:"title"`
		HTMLURL  string `json:"html_url"`
		Comments int    `json:"comments"`
		Created  string `json:"created_at"`
		Labels   []struct {
			Name string `json:"name"`
		} `json:"labels"`
	}{}
	if err := json.Unmarshal(output, &resp); err != nil {
		return Issue{}, err
	}
	labels := make([]string, 0, len(resp.Labels))
	for _, l := range resp.Labels {
		labels = append(labels, l.Name)
	}
	created, _ := time.Parse(time.RFC3339, resp.Created)
	info, _ := fetchRepoInfo(fmt.Sprintf("%s/%s", owner, repo))
	return Issue{
		Title:        resp.Title,
		URL:          resp.HTMLURL,
		RepoFullName: info.FullName,
		RepoStars:    info.Stars,
		Labels:       labels,
		CreatedAt:    created,
		Comments:     resp.Comments,
		Language:     info.Language,
	}, nil
}

type repoInfo struct {
	FullName string
	Stars    int
	Language string
}

func parseRepoFromURL(url string) string {
	parts := strings.Split(url, "/repos/")
	if len(parts) != 2 {
		return ""
	}
	return parts[1]
}

func fetchRepoInfo(fullName string) (repoInfo, error) {
	parts := strings.Split(fullName, "/")
	if len(parts) != 2 {
		return repoInfo{}, errors.New("invalid repo name")
	}
	output, err := ghAPI(fmt.Sprintf("repos/%s/%s", parts[0], parts[1]))
	if err != nil {
		return repoInfo{}, err
	}
	var resp struct {
		FullName string `json:"full_name"`
		Stars    int    `json:"stargazers_count"`
		Language string `json:"language"`
	}
	if err := json.Unmarshal(output, &resp); err != nil {
		return repoInfo{}, err
	}
	return repoInfo{FullName: resp.FullName, Stars: resp.Stars, Language: resp.Language}, nil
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
