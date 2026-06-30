package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/thejones/zi/internal/zed"

	"github.com/spf13/cobra"
)

var installCmd = &cobra.Command{
	Use:     "install <extension>...",
	Aliases: []string{"i"},
	Short:   "Install one or more extensions by name",
	Args:    cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := zed.EnsureRepo(); err != nil {
			return err
		}
		for _, name := range args {
			if err := InstallExtension(name); err != nil {
				return err
			}
		}
		return nil
	},
}

func InstallExtension(name string) error {
	extSrc := filepath.Join(zed.AvailableExtensionsDir(), name)
	if _, err := os.Stat(extSrc); err != nil {
		return fmt.Errorf("extension %q not found in registry", name)
	}

	// Init submodule
	fmt.Printf("  Initializing %s...\n", name)
	gitInit := exec.Command("git", "-C", zed.ExtensionsRepoDir(),
		"submodule", "update", "--init", "--recursive", "extensions/"+name)
	if out, err := gitInit.CombinedOutput(); err != nil {
		return fmt.Errorf("submodule init failed: %s\n%s", err, out)
	}

	// Pull latest
	gitFetch := exec.Command("git", "-C", extSrc, "fetch", "origin")
	gitFetch.CombinedOutput() //nolint: best-effort

	// Create symlink
	dest := filepath.Join(zed.InstalledDir(), name)
	if _, err := os.Lstat(dest); err == nil {
		os.Remove(dest)
	}
	if err := os.Symlink(extSrc, dest); err != nil {
		return fmt.Errorf("failed to symlink: %w", err)
	}

	// Update index.json
	manifest, err := zed.LoadManifest(extSrc)
	if err != nil {
		fmt.Printf("  ⚠️  Could not read manifest for %s: %v\n", name, err)
		// Still installed via symlink, Zed will pick it up on reload
	} else {
		idx, err := zed.LoadIndex()
		if err != nil {
			return fmt.Errorf("failed to read index: %w", err)
		}
		idx.Extensions[name] = zed.ExtensionIndexEntry{
			Manifest: manifest,
			Dev:      true,
		}
		if err := zed.SaveIndex(idx); err != nil {
			return fmt.Errorf("failed to write index: %w", err)
		}
	}

	fmt.Printf("  ✅ %s installed\n", name)
	return nil
}

func init() {
	rootCmd.AddCommand(installCmd)
}
