package zed

import (
	"os"
	"strings"
	"testing"
)

func TestExtensionsRepoDirDefault(t *testing.T) {
	// Unset the env var for this test
	orig := os.Getenv("ZI_EXTENSIONS_REPO")
	os.Unsetenv("ZI_EXTENSIONS_REPO")
	defer os.Setenv("ZI_EXTENSIONS_REPO", orig)

	dir := ExtensionsRepoDir()
	if !strings.HasSuffix(dir, "/.cache/zi/extensions") {
		t.Errorf("expected path ending in /.cache/zi/extensions, got %q", dir)
	}
}

func TestExtensionsRepoDirOverride(t *testing.T) {
	orig := os.Getenv("ZI_EXTENSIONS_REPO")
	defer os.Setenv("ZI_EXTENSIONS_REPO", orig)

	os.Setenv("ZI_EXTENSIONS_REPO", "/tmp/my-extensions")
	dir := ExtensionsRepoDir()
	if dir != "/tmp/my-extensions" {
		t.Errorf("expected /tmp/my-extensions, got %q", dir)
	}
}

func TestDataDirPath(t *testing.T) {
	dir := DataDir()
	if !strings.HasSuffix(dir, "/Library/Application Support/Zed") {
		t.Errorf("expected path ending in /Library/Application Support/Zed, got %q", dir)
	}
}

func TestExtensionsDirPath(t *testing.T) {
	dir := ExtensionsDir()
	if !strings.HasSuffix(dir, "/Library/Application Support/Zed/extensions") {
		t.Errorf("expected path ending in /extensions, got %q", dir)
	}
}

func TestInstalledDirPath(t *testing.T) {
	dir := InstalledDir()
	if !strings.HasSuffix(dir, "/Library/Application Support/Zed/extensions/installed") {
		t.Errorf("expected path ending in /installed, got %q", dir)
	}
}

func TestIndexPathPath(t *testing.T) {
	path := IndexPath()
	if !strings.HasSuffix(path, "/Library/Application Support/Zed/extensions/index.json") {
		t.Errorf("expected path ending in /index.json, got %q", path)
	}
}

func TestAvailableExtensionsDirPath(t *testing.T) {
	orig := os.Getenv("ZI_EXTENSIONS_REPO")
	os.Unsetenv("ZI_EXTENSIONS_REPO")
	defer os.Setenv("ZI_EXTENSIONS_REPO", orig)

	dir := AvailableExtensionsDir()
	if !strings.HasSuffix(dir, "/.cache/zi/extensions/extensions") {
		t.Errorf("expected path ending in /extensions/extensions, got %q", dir)
	}
}

func TestEnsureRepoWithEnvVarExistingDir(t *testing.T) {
	dir := t.TempDir()
	orig := os.Getenv("ZI_EXTENSIONS_REPO")
	defer os.Setenv("ZI_EXTENSIONS_REPO", orig)

	os.Setenv("ZI_EXTENSIONS_REPO", dir)
	err := EnsureRepo()
	if err != nil {
		t.Fatalf("expected no error for existing dir, got: %v", err)
	}
}

func TestEnsureRepoWithEnvVarMissingDir(t *testing.T) {
	orig := os.Getenv("ZI_EXTENSIONS_REPO")
	defer os.Setenv("ZI_EXTENSIONS_REPO", orig)

	os.Setenv("ZI_EXTENSIONS_REPO", "/nonexistent/path/that/should/not/exist")
	err := EnsureRepo()
	if err == nil {
		t.Fatal("expected error for non-existent dir with ZI_EXTENSIONS_REPO set")
	}
	if !strings.Contains(err.Error(), "does not exist") {
		t.Errorf("expected 'does not exist' in error, got: %v", err)
	}
}
