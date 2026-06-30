package zed

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadManifest(t *testing.T) {
	dir := t.TempDir()
	tomlContent := `
id = "dark-plus"
name = "Dark+"
version = "0.2.0"
schema_version = 1
description = "A dark color theme"
repository = "https://github.com/example/dark-plus"
authors = ["Author One", "Author Two"]

[lib]
kind = "rust"
version = "0.1.0"

[grammars.typescript]
repository = "https://github.com/tree-sitter/tree-sitter-typescript"
`

	if err := os.WriteFile(filepath.Join(dir, "extension.toml"), []byte(tomlContent), 0644); err != nil {
		t.Fatal(err)
	}

	m, err := LoadManifest(dir)
	if err != nil {
		t.Fatalf("LoadManifest failed: %v", err)
	}

	if m.ID != "dark-plus" {
		t.Errorf("expected ID 'dark-plus', got %q", m.ID)
	}
	if m.Name != "Dark+" {
		t.Errorf("expected Name 'Dark+', got %q", m.Name)
	}
	if m.Version != "0.2.0" {
		t.Errorf("expected Version '0.2.0', got %q", m.Version)
	}
	if m.SchemaVersion != 1 {
		t.Errorf("expected SchemaVersion 1, got %d", m.SchemaVersion)
	}
	if m.Description != "A dark color theme" {
		t.Errorf("expected Description 'A dark color theme', got %q", m.Description)
	}
	if m.Repository != "https://github.com/example/dark-plus" {
		t.Errorf("expected Repository URL, got %q", m.Repository)
	}
	if len(m.Authors) != 2 {
		t.Errorf("expected 2 authors, got %d", len(m.Authors))
	}
	if m.Lib.Kind == nil || *m.Lib.Kind != "rust" {
		t.Errorf("expected Lib.Kind 'rust', got %v", m.Lib.Kind)
	}
	if m.Lib.Version == nil || *m.Lib.Version != "0.1.0" {
		t.Errorf("expected Lib.Version '0.1.0', got %v", m.Lib.Version)
	}
	if len(m.Grammars) != 1 {
		t.Errorf("expected 1 grammar entry, got %d", len(m.Grammars))
	}
}

func TestLoadManifestMinimal(t *testing.T) {
	dir := t.TempDir()
	tomlContent := `
id = "minimal"
name = "Minimal"
version = "1.0.0"
schema_version = 1
`

	if err := os.WriteFile(filepath.Join(dir, "extension.toml"), []byte(tomlContent), 0644); err != nil {
		t.Fatal(err)
	}

	m, err := LoadManifest(dir)
	if err != nil {
		t.Fatalf("LoadManifest failed: %v", err)
	}

	if m.ID != "minimal" {
		t.Errorf("expected ID 'minimal', got %q", m.ID)
	}
	// Verify nil maps/slices are initialized
	if m.Grammars == nil {
		t.Error("expected Grammars to be non-nil")
	}
	if m.LanguageServers == nil {
		t.Error("expected LanguageServers to be non-nil")
	}
	if m.ContextServers == nil {
		t.Error("expected ContextServers to be non-nil")
	}
	if m.SlashCommands == nil {
		t.Error("expected SlashCommands to be non-nil")
	}
	if m.Themes == nil {
		t.Error("expected Themes to be non-nil")
	}
	if m.Languages == nil {
		t.Error("expected Languages to be non-nil")
	}
}

func TestLoadManifestWithThemes(t *testing.T) {
	dir := t.TempDir()
	tomlContent := `
id = "catppuccin"
name = "Catppuccin"
version = "0.3.1"
schema_version = 1
description = "Soothing pastel theme"
themes = ["themes/mocha.json", "themes/latte.json", "themes/macchiato.json"]
`

	if err := os.WriteFile(filepath.Join(dir, "extension.toml"), []byte(tomlContent), 0644); err != nil {
		t.Fatal(err)
	}

	m, err := LoadManifest(dir)
	if err != nil {
		t.Fatalf("LoadManifest failed: %v", err)
	}

	if len(m.Themes) != 3 {
		t.Fatalf("expected 3 themes, got %d", len(m.Themes))
	}
	if m.Themes[0] != "themes/mocha.json" {
		t.Errorf("expected first theme 'themes/mocha.json', got %q", m.Themes[0])
	}
}

func TestLoadManifestMissingFile(t *testing.T) {
	dir := t.TempDir()
	_, err := LoadManifest(dir)
	if err == nil {
		t.Fatal("expected error for missing extension.toml")
	}
}

func TestLoadManifestInvalidToml(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "extension.toml"), []byte("not valid {{{{"), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := LoadManifest(dir)
	if err == nil {
		t.Fatal("expected error for invalid TOML")
	}
}
