package data

import (
	"encoding/json"
	"os"
)

type Settings struct {
	User            *string
	RepositoryOwner *string
	Repository      *string
}

func (s *Settings) Save() error {
	path, err := settingsFilePath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}

	return atomicWrite(path, data, 0644)
}

func (s *Settings) IsSet() bool {
	return !(s.User == nil || s.RepositoryOwner == nil || s.Repository == nil || *s.User == "" || *s.RepositoryOwner == "" || *s.Repository == "")
}

func defaultSettings() *Settings {
	return &Settings{}
}

func LoadSettings() (*Settings, error) {
	path, err := settingsFilePath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return defaultSettings(), nil
		}
		return nil, err
	}

	settings := &Settings{}
	err = json.Unmarshal(data, settings)
	if err != nil {
		return nil, err
	}

	return settings, nil
}
