package zed

import (
	"encoding/json"
	"os"
)

type ExtensionIndex struct {
	Extensions map[string]ExtensionIndexEntry `json:"extensions"`
	Themes     map[string]any                 `json:"themes"`
	IconThemes map[string]any                 `json:"icon_themes,omitempty"`
	Languages  map[string]any                 `json:"languages"`
}

type ExtensionIndexEntry struct {
	Manifest *ExtensionManifest `json:"manifest"`
	Dev      bool               `json:"dev"`
}

func LoadIndex() (*ExtensionIndex, error) {
	data, err := os.ReadFile(IndexPath())
	if err != nil {
		return &ExtensionIndex{
			Extensions: make(map[string]ExtensionIndexEntry),
			Themes:     make(map[string]any),
			Languages:  make(map[string]any),
		}, nil
	}
	var idx ExtensionIndex
	if err := json.Unmarshal(data, &idx); err != nil {
		return nil, err
	}
	return &idx, nil
}

func SaveIndex(idx *ExtensionIndex) error {
	data, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(IndexPath(), data, 0644)
}

func IsInstalled(name string) bool {
	info, err := os.Lstat(installedPath(name))
	if err != nil {
		return false
	}
	return info.IsDir() || info.Mode()&os.ModeSymlink != 0
}

func IsDevInstalled(name string) bool {
	info, err := os.Lstat(installedPath(name))
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeSymlink != 0
}

func installedPath(name string) string {
	return InstalledDir() + "/" + name
}
