package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var version = "0.1.0"

var rootCmd = &cobra.Command{
	Use:   "zi",
	Short: "Manage Zed extensions from the command line",
	Long: `zi — Manage Zed extensions from the command line.

Browse, install, and remove Zed editor extensions backed by a local
clone of the zed-industries/extensions registry.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.Version = version
	rootCmd.CompletionOptions.HiddenDefaultCmd = true
}
