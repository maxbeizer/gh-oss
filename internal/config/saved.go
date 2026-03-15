package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/maxbeizer/gh-oss/internal/search"
)

type SavedIssue struct {
	URL     string    `json:"url"`
	Title   string    `json:"title"`
	Repo    string    `json:"repo"`
	SavedAt time.Time `json:"savedAt"`
}

func LoadSaved() ([]SavedIssue, error) {
	path, err := savedPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []SavedIssue{}, nil
		}
		return nil, err
	}
	var saved []SavedIssue
	if err := json.Unmarshal(data, &saved); err != nil {
		return nil, err
	}
	return saved, nil
}

func AddSaved(issue search.Issue) error {
	saved, err := LoadSaved()
	if err != nil {
		return err
	}
	for _, s := range saved {
		if s.URL == issue.URL {
			return errors.New("issue already saved")
		}
	}
	saved = append(saved, SavedIssue{
		URL:     issue.URL,
		Title:   issue.Title,
		Repo:    issue.RepoFullName,
		SavedAt: time.Now(),
	})
	return writeSaved(saved)
}

// RemoveSaved deletes the saved issue with the given URL.
func RemoveSaved(url string) error {
	saved, err := LoadSaved()
	if err != nil {
		return err
	}
	filtered := make([]SavedIssue, 0, len(saved))
	found := false
	for _, s := range saved {
		if s.URL == url {
			found = true
			continue
		}
		filtered = append(filtered, s)
	}
	if !found {
		return errors.New("issue not found in saved list")
	}
	return writeSaved(filtered)
}

func writeSaved(saved []SavedIssue) error {
	path, err := savedPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(saved, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func savedPath() (string, error) {
	base, err := stateDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "saved.json"), nil
}

func stateDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".gh-oss"), nil
}
