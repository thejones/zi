package zed

import (
	"path/filepath"

	"github.com/BurntSushi/toml"
)

type ExtensionManifest struct {
	ID              string            `json:"id" toml:"id"`
	Name            string            `json:"name" toml:"name"`
	Version         string            `json:"version" toml:"version"`
	SchemaVersion   int               `json:"schema_version" toml:"schema_version"`
	Description     string            `json:"description" toml:"description"`
	Repository      string            `json:"repository" toml:"repository"`
	Authors         []string          `json:"authors" toml:"authors"`
	Lib             ManifestLib       `json:"lib" toml:"lib"`
	Themes          []string          `json:"themes" toml:"themes"`
	IconThemes      []string          `json:"icon_themes" toml:"icon_themes"`
	Languages       []string          `json:"languages" toml:"languages"`
	Grammars        map[string]any    `json:"grammars" toml:"grammars"`
	LanguageServers map[string]any    `json:"language_servers" toml:"language_servers"`
	ContextServers  map[string]any    `json:"context_servers" toml:"context_servers"`
	SlashCommands   map[string]any    `json:"slash_commands" toml:"slash_commands"`
	Snippets        *string           `json:"snippets" toml:"snippets"`
	Capabilities    []string          `json:"capabilities" toml:"capabilities"`
}

type ManifestLib struct {
	Kind    *string `json:"kind" toml:"kind"`
	Version *string `json:"version" toml:"version"`
}

func LoadManifest(extensionDir string) (*ExtensionManifest, error) {
	path := filepath.Join(extensionDir, "extension.toml")
	var m ExtensionManifest
	if _, err := toml.DecodeFile(path, &m); err != nil {
		return nil, err
	}
	// Ensure maps are non-nil for JSON serialization
	if m.Grammars == nil {
		m.Grammars = make(map[string]any)
	}
	if m.LanguageServers == nil {
		m.LanguageServers = make(map[string]any)
	}
	if m.ContextServers == nil {
		m.ContextServers = make(map[string]any)
	}
	if m.SlashCommands == nil {
		m.SlashCommands = make(map[string]any)
	}
	if m.Themes == nil {
		m.Themes = []string{}
	}
	if m.IconThemes == nil {
		m.IconThemes = []string{}
	}
	if m.Languages == nil {
		m.Languages = []string{}
	}
	if m.Capabilities == nil {
		m.Capabilities = []string{}
	}
	return &m, nil
}
