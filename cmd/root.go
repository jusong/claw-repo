package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "gocli",
	Short: "A CLI tool with extensible subcommands",
	Long: `gocli is a command-line tool built with Cobra.
It provides a framework for easily adding new subcommands.`,
}

// Execute runs the root command
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// AddCommand adds a subcommand to the root command
// This function is used by subcommands to register themselves
func AddCommand(cmd *cobra.Command) {
	rootCmd.AddCommand(cmd)
}
