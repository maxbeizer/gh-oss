package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Profile struct {
	Languages []string `json:"languages"`
	Topics    []string `json:"topics"`
	Labels    []string `json:"labels"`
	MinStars  int      `json:"minStars"`
	Orgs      []string `json:"orgs"`
	Repos     []string `json:"repos"`
	Users     []string `json:"users"`
}

func LoadProfile() (*Profile, error) {
	path, err := profilePath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var prof Profile
	if err := json.Unmarshal(data, &prof); err != nil {
		return nil, err
	}
	return &prof, nil
}

func SaveProfile(profile *Profile) error {
	path, err := profilePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(profile, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func profilePath() (string, error) {
	base, err := stateDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "profile.json"), nil
}
