package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/thejones/zi/internal/zed"

	"github.com/spf13/cobra"
)

var installedCmd = &cobra.Command{
	Use:   "installed",
	Short: "Show currently installed extensions",
	RunE: func(cmd *cobra.Command, args []string) error {
		entries, err := os.ReadDir(zed.InstalledDir())
		if err != nil {
			return fmt.Errorf("cannot read installed dir: %w", err)
		}

		if len(entries) == 0 {
			fmt.Println("No extensions installed.")
			return nil
		}

		for _, e := range entries {
			name := e.Name()
			full := filepath.Join(zed.InstalledDir(), name)
			info, _ := os.Lstat(full)
			marker := "  "
			if info != nil && info.Mode()&os.ModeSymlink != 0 {
				marker = "◆ "
			}
			fmt.Printf("  %s%s\n", marker, name)
		}
		fmt.Println("\n  ◆ = dev extension (symlink)")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(installedCmd)
}
