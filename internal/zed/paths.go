package zed

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const (
	repoURL      = "https://github.com/zed-industries/extensions.git"
	syncInterval = 24 * time.Hour
)

func ExtensionsRepoDir() string {
	if v := os.Getenv("ZI_EXTENSIONS_REPO"); v != "" {
		return v
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".cache", "zi", "extensions")
}

// EnsureRepo clones the extensions registry if missing, and auto-syncs if stale (>24h).
func EnsureRepo() error {
	dir := ExtensionsRepoDir()

	if os.Getenv("ZI_EXTENSIONS_REPO") != "" {
		// User-provided path — assume they manage it
		if _, err := os.Stat(dir); err != nil {
			return fmt.Errorf("ZI_EXTENSIONS_REPO=%s does not exist", dir)
		}
		return nil
	}

	gitDir := filepath.Join(dir, ".git")
	if _, err := os.Stat(gitDir); err != nil {
		// First-time clone
		fmt.Println("  Cloning extensions registry (one-time setup)...")
		if err := os.MkdirAll(filepath.Dir(dir), 0755); err != nil {
			return err
		}
		cmd := exec.Command("git", "clone", "--depth", "1", repoURL, dir)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("clone failed: %w", err)
		}
		return nil
	}

	// Auto-sync if stale
	fetchHead := filepath.Join(gitDir, "FETCH_HEAD")
	info, err := os.Stat(fetchHead)
	if err != nil || time.Since(info.ModTime()) > syncInterval {
		fmt.Println("  Syncing extensions registry...")
		cmd := exec.Command("git", "-C", dir, "pull", "--ff-only", "--depth", "1")
		cmd.Run() // best-effort, don't block on network issues
	}

	return nil
}

func DataDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "Application Support", "Zed")
}

func ExtensionsDir() string {
	return filepath.Join(DataDir(), "extensions")
}

func InstalledDir() string {
	return filepath.Join(ExtensionsDir(), "installed")
}

func IndexPath() string {
	return filepath.Join(ExtensionsDir(), "index.json")
}

func AvailableExtensionsDir() string {
	return filepath.Join(ExtensionsRepoDir(), "extensions")
}
