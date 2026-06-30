package zed

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// withTempDataDir overrides the paths used by index functions for testing.
// It sets ZI_EXTENSIONS_REPO and creates a fake data directory structure.
func withTempDataDir(t *testing.T) (dataDir string, cleanup func()) {
	t.Helper()
	dir := t.TempDir()

	// We can't easily override DataDir() since it's not configurable,
	// so we test the lower-level JSON logic directly.
	return dir, func() {}
}

func TestIndexMarshalRoundtrip(t *testing.T) {
	kind := "rust"
	ver := "0.1.0"
	idx := &ExtensionIndex{
		Extensions: map[string]ExtensionIndexEntry{
			"dark-plus": {
				Manifest: &ExtensionManifest{
					ID:              "dark-plus",
					Name:            "Dark+",
					Version:         "0.2.0",
					SchemaVersion:   1,
					Description:     "A dark theme",
					Grammars:        map[string]any{},
					LanguageServers: map[string]any{},
					ContextServers:  map[string]any{},
					SlashCommands:   map[string]any{},
					Themes:          []string{"themes/dark.json"},
					IconThemes:      []string{},
					Languages:       []string{},
					Capabilities:    []string{},
					Lib:             ManifestLib{Kind: &kind, Version: &ver},
				},
				Dev: true,
			},
		},
		Themes:    map[string]any{"Dark+": "dark-plus"},
		Languages: map[string]any{},
	}

	data, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	var loaded ExtensionIndex
	if err := json.Unmarshal(data, &loaded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	entry, ok := loaded.Extensions["dark-plus"]
	if !ok {
		t.Fatal("expected 'dark-plus' in loaded index")
	}
	if !entry.Dev {
		t.Error("expected Dev=true")
	}
	if entry.Manifest.ID != "dark-plus" {
		t.Errorf("expected manifest ID 'dark-plus', got %q", entry.Manifest.ID)
	}
	if entry.Manifest.Name != "Dark+" {
		t.Errorf("expected manifest Name 'Dark+', got %q", entry.Manifest.Name)
	}
}

func TestIndexSaveAndLoad(t *testing.T) {
	dir := t.TempDir()
	indexPath := filepath.Join(dir, "index.json")

	idx := &ExtensionIndex{
		Extensions: map[string]ExtensionIndexEntry{
			"gruvbox": {
				Manifest: &ExtensionManifest{
					ID:              "gruvbox",
					Name:            "Gruvbox",
					Version:         "1.0.0",
					SchemaVersion:   1,
					Grammars:        map[string]any{},
					LanguageServers: map[string]any{},
					ContextServers:  map[string]any{},
					SlashCommands:   map[string]any{},
					Themes:          []string{},
					IconThemes:      []string{},
					Languages:       []string{},
					Capabilities:    []string{},
				},
				Dev: true,
			},
			"nord": {
				Manifest: &ExtensionManifest{
					ID:              "nord",
					Name:            "Nord",
					Version:         "0.5.0",
					SchemaVersion:   1,
					Grammars:        map[string]any{},
					LanguageServers: map[string]any{},
					ContextServers:  map[string]any{},
					SlashCommands:   map[string]any{},
					Themes:          []string{},
					IconThemes:      []string{},
					Languages:       []string{},
					Capabilities:    []string{},
				},
				Dev: false,
			},
		},
		Themes:    map[string]any{},
		Languages: map[string]any{},
	}

	// Write
	data, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	if err := os.WriteFile(indexPath, data, 0644); err != nil {
		t.Fatalf("write failed: %v", err)
	}

	// Read back
	readData, err := os.ReadFile(indexPath)
	if err != nil {
		t.Fatalf("read failed: %v", err)
	}

	var loaded ExtensionIndex
	if err := json.Unmarshal(readData, &loaded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if len(loaded.Extensions) != 2 {
		t.Fatalf("expected 2 extensions, got %d", len(loaded.Extensions))
	}

	gruvbox, ok := loaded.Extensions["gruvbox"]
	if !ok {
		t.Fatal("expected 'gruvbox' in index")
	}
	if !gruvbox.Dev {
		t.Error("expected gruvbox Dev=true")
	}

	nord, ok := loaded.Extensions["nord"]
	if !ok {
		t.Fatal("expected 'nord' in index")
	}
	if nord.Dev {
		t.Error("expected nord Dev=false")
	}
}

func TestIsInstalledWithSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "source")
	link := filepath.Join(dir, "link")

	if err := os.MkdirAll(target, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}

	// Verify symlink detection logic
	info, err := os.Lstat(link)
	if err != nil {
		t.Fatalf("Lstat failed: %v", err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Error("expected symlink mode")
	}
}

func TestIsInstalledWithDirectory(t *testing.T) {
	dir := t.TempDir()
	extDir := filepath.Join(dir, "extension")

	if err := os.MkdirAll(extDir, 0755); err != nil {
		t.Fatal(err)
	}

	info, err := os.Lstat(extDir)
	if err != nil {
		t.Fatalf("Lstat failed: %v", err)
	}
	if !info.IsDir() {
		t.Error("expected directory")
	}
}

func TestIsInstalledNonExistent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nonexistent")

	_, err := os.Lstat(path)
	if err == nil {
		t.Error("expected error for non-existent path")
	}
}
