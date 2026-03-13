package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/maxbeizer/gh-oss/internal/search"
)

func TestSaveAndLoadProfile(t *testing.T) {
	tests := []struct {
		name    string
		profile Profile
	}{
		{
			name: "full profile",
			profile: Profile{
				Languages: []string{"go", "rust"},
				Topics:    []string{"cli", "tui"},
				Labels:    []string{"good first issue", "help wanted"},
				MinStars:  100,
				Orgs:      []string{"cli", "charmbracelet"},
			},
		},
		{
			name: "empty slices",
			profile: Profile{
				Languages: []string{},
				Topics:    []string{},
				Labels:    []string{},
				MinStars:  0,
				Orgs:      []string{},
			},
		},
		{
			name: "single values",
			profile: Profile{
				Languages: []string{"python"},
				Topics:    nil,
				Labels:    nil,
				MinStars:  50,
				Orgs:      nil,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			t.Setenv("HOME", tmpDir)

			if err := SaveProfile(&tt.profile); err != nil {
				t.Fatalf("SaveProfile() error = %v", err)
			}

			got, err := LoadProfile()
			if err != nil {
				t.Fatalf("LoadProfile() error = %v", err)
			}
			if got == nil {
				t.Fatal("LoadProfile() returned nil")
			}
			if got.MinStars != tt.profile.MinStars {
				t.Errorf("MinStars = %d, want %d", got.MinStars, tt.profile.MinStars)
			}
			if len(got.Languages) != len(tt.profile.Languages) {
				t.Errorf("Languages len = %d, want %d", len(got.Languages), len(tt.profile.Languages))
			}
			for i := range got.Languages {
				if got.Languages[i] != tt.profile.Languages[i] {
					t.Errorf("Languages[%d] = %q, want %q", i, got.Languages[i], tt.profile.Languages[i])
				}
			}
			if len(got.Topics) != len(tt.profile.Topics) {
				t.Errorf("Topics len = %d, want %d", len(got.Topics), len(tt.profile.Topics))
			}
			if len(got.Labels) != len(tt.profile.Labels) {
				t.Errorf("Labels len = %d, want %d", len(got.Labels), len(tt.profile.Labels))
			}
			if len(got.Orgs) != len(tt.profile.Orgs) {
				t.Errorf("Orgs len = %d, want %d", len(got.Orgs), len(tt.profile.Orgs))
			}
		})
	}
}

func TestLoadProfile_NoFile(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	got, err := LoadProfile()
	if err != nil {
		t.Fatalf("LoadProfile() error = %v, want nil", err)
	}
	if got != nil {
		t.Errorf("LoadProfile() = %v, want nil", got)
	}
}

func TestLoadProfile_InvalidJSON(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	dir := filepath.Join(tmpDir, ".gh-oss")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "profile.json"), []byte("{invalid json"), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := LoadProfile()
	if err == nil {
		t.Fatal("LoadProfile() expected error for invalid JSON, got nil")
	}
}

func TestSaveAndLoadSaved(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	issues := []search.Issue{
		{Title: "Fix bug", URL: "https://github.com/org/repo/issues/1", RepoFullName: "org/repo"},
		{Title: "Add feature", URL: "https://github.com/org/repo/issues/2", RepoFullName: "org/repo"},
	}

	for _, issue := range issues {
		if err := AddSaved(issue); err != nil {
			t.Fatalf("AddSaved() error = %v", err)
		}
	}

	got, err := LoadSaved()
	if err != nil {
		t.Fatalf("LoadSaved() error = %v", err)
	}
	if len(got) != len(issues) {
		t.Fatalf("LoadSaved() returned %d issues, want %d", len(got), len(issues))
	}
	for i, issue := range issues {
		if got[i].URL != issue.URL {
			t.Errorf("saved[%d].URL = %q, want %q", i, got[i].URL, issue.URL)
		}
		if got[i].Title != issue.Title {
			t.Errorf("saved[%d].Title = %q, want %q", i, got[i].Title, issue.Title)
		}
		if got[i].Repo != issue.RepoFullName {
			t.Errorf("saved[%d].Repo = %q, want %q", i, got[i].Repo, issue.RepoFullName)
		}
		if got[i].SavedAt.IsZero() {
			t.Errorf("saved[%d].SavedAt is zero", i)
		}
	}
}

func TestAddSaved_Duplicate(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	issue := search.Issue{
		Title:        "Fix bug",
		URL:          "https://github.com/org/repo/issues/1",
		RepoFullName: "org/repo",
	}

	if err := AddSaved(issue); err != nil {
		t.Fatalf("AddSaved() first call error = %v", err)
	}

	err := AddSaved(issue)
	if err == nil {
		t.Fatal("AddSaved() expected error for duplicate, got nil")
	}
	if err.Error() != "issue already saved" {
		t.Errorf("AddSaved() error = %q, want %q", err.Error(), "issue already saved")
	}
}

func TestLoadSaved_NoFile(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	got, err := LoadSaved()
	if err != nil {
		t.Fatalf("LoadSaved() error = %v, want nil", err)
	}
	if got == nil {
		t.Fatal("LoadSaved() returned nil, want empty slice")
	}
	if len(got) != 0 {
		t.Errorf("LoadSaved() returned %d items, want 0", len(got))
	}
}

func TestFilePermissions(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	// Test profile file permissions
	profile := &Profile{Languages: []string{"go"}, MinStars: 10}
	if err := SaveProfile(profile); err != nil {
		t.Fatalf("SaveProfile() error = %v", err)
	}

	profileFile := filepath.Join(tmpDir, ".gh-oss", "profile.json")
	info, err := os.Stat(profileFile)
	if err != nil {
		t.Fatalf("Stat profile.json error = %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("profile.json permissions = %o, want 600", perm)
	}

	// Test saved file permissions
	issue := search.Issue{
		Title:        "Test",
		URL:          "https://github.com/org/repo/issues/1",
		RepoFullName: "org/repo",
	}
	if err := AddSaved(issue); err != nil {
		t.Fatalf("AddSaved() error = %v", err)
	}

	savedFile := filepath.Join(tmpDir, ".gh-oss", "saved.json")
	info, err = os.Stat(savedFile)
	if err != nil {
		t.Fatalf("Stat saved.json error = %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("saved.json permissions = %o, want 600", perm)
	}
}

func TestRemoveSaved(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	issue1 := search.Issue{
		Title:        "First",
		URL:          "https://github.com/org/repo/issues/1",
		RepoFullName: "org/repo",
	}
	issue2 := search.Issue{
		Title:        "Second",
		URL:          "https://github.com/org/repo/issues/2",
		RepoFullName: "org/repo",
	}

	if err := AddSaved(issue1); err != nil {
		t.Fatalf("AddSaved(issue1) error = %v", err)
	}
	if err := AddSaved(issue2); err != nil {
		t.Fatalf("AddSaved(issue2) error = %v", err)
	}

	if err := RemoveSaved(issue1.URL); err != nil {
		t.Fatalf("RemoveSaved() error = %v", err)
	}

	saved, err := LoadSaved()
	if err != nil {
		t.Fatalf("LoadSaved() error = %v", err)
	}
	if len(saved) != 1 {
		t.Fatalf("expected 1 saved issue, got %d", len(saved))
	}
	if saved[0].URL != issue2.URL {
		t.Errorf("remaining issue URL = %q, want %q", saved[0].URL, issue2.URL)
	}
}

func TestRemoveSaved_NotFound(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)

	err := RemoveSaved("https://github.com/org/repo/issues/999")
	if err == nil {
		t.Fatal("expected error for non-existent issue")
	}
}
