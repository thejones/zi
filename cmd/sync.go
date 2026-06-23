package cmd

import (
	"fmt"
	"os/exec"

	"github.com/thejones/zi/internal/zed"

	"github.com/spf13/cobra"
)

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Pull latest from the extensions registry",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := zed.EnsureRepo(); err != nil {
			return err
		}
		fmt.Println("Syncing extensions registry...")
		git := exec.Command("git", "-C", zed.ExtensionsRepoDir(), "pull", "--ff-only")
		git.Stdout = cmd.OutOrStdout()
		git.Stderr = cmd.ErrOrStderr()
		if err := git.Run(); err != nil {
			return fmt.Errorf("failed to sync: %w", err)
		}
		fmt.Println("✅ Extensions registry up to date")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(syncCmd)
}
