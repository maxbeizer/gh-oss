package search

import (
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

type Client struct{}

func NewClient() *Client { return &Client{} }

type Issue struct {
	Title        string
	URL          string
	Body         string
	RepoFullName string
	RepoStars    int
	Labels       []string
	CreatedAt    time.Time
	Comments     int
	Language     string
}

type ghSearchItem struct {
	Title         string `json:"title"`
	HTMLURL       string `json:"html_url"`
	Body          string `json:"body"`
	Comments      int    `json:"comments"`
	Created       string `json:"created_at"`
	RepositoryURL string `json:"repository_url"`
	Labels        []struct {
		Name string `json:"name"`
	} `json:"labels"`
}

type ghSearchIssuesResponse struct {
	Items []ghSearchItem `json:"items"`
}

type ghRepoSearchResponse struct {
	Items []struct {
		FullName string `json:"full_name"`
	} `json:"items"`
}


func (c *Client) SearchIssues(filters Filters) ([]Issue, error) {
	if len(filters.Topics) > 0 {
		repos, err := c.searchReposByTopic(filters.Topics)
		if err != nil {
			return nil, err
		}
		filters.Repos = repos
	}

	queries, err := BuildIssueQueries(filters)
	if err != nil {
		return nil, err
	}

	// Run one query per label concurrently and merge results.
	type queryResult struct {
		items []ghSearchItem
		err   error
	}
	ch := make(chan queryResult, len(queries))
	for _, q := range queries {
		go func(query string) {
			output, err := ghAPI("search/issues", "--method", "GET",
				"-f", "q="+query, "-f", "per_page=50",
				"--jq", ".items")
			if err != nil {
				ch <- queryResult{err: err}
				return
			}
			var items []ghSearchItem
			if err := json.Unmarshal(output, &items); err != nil {
				ch <- queryResult{err: err}
				return
			}
			ch <- queryResult{items: items}
		}(q)
	}

	seen := map[string]struct{}{}
	var allItems []ghSearchItem
	for range queries {
		res := <-ch
		if res.err != nil {
			return nil, res.err
		}
		for _, item := range res.items {
			if _, dup := seen[item.HTMLURL]; !dup {
				seen[item.HTMLURL] = struct{}{}
				allItems = append(allItems, item)
			}
		}
	}

	issues := make([]Issue, 0, len(allItems))
	repoCache := map[string]repoInfo{}
	for _, item := range allItems {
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
			Body:         item.Body,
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
	output, err := ghAPI("search/repositories", "--method", "GET", "-f", "q="+query, "-f", "per_page=30")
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
	}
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
