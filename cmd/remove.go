package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/thejones/zi/internal/zed"

	"github.com/spf13/cobra"
)

var removeCmd = &cobra.Command{
	Use:     "remove <extension>...",
	Aliases: []string{"rm", "uninstall"},
	Short:   "Remove an installed extension",
	Args:    cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		for _, name := range args {
			if err := RemoveExtension(name); err != nil {
				return err
			}
		}
		return nil
	},
}

func RemoveExtension(name string) error {
	dest := filepath.Join(zed.InstalledDir(), name)
	if _, err := os.Lstat(dest); err != nil {
		return fmt.Errorf("extension %q is not installed", name)
	}

	if err := os.RemoveAll(dest); err != nil {
		return fmt.Errorf("failed to remove %s: %w", name, err)
	}

	// Remove from index.json
	idx, err := zed.LoadIndex()
	if err == nil {
		delete(idx.Extensions, name)
		zed.SaveIndex(idx) //nolint: best-effort
	}

	fmt.Printf("  ✅ %s removed\n", name)
	return nil
}

func init() {
	rootCmd.AddCommand(removeCmd)
}
