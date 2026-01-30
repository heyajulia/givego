package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "givego",
	Short: "Transform and import Excel files into SQLite databases",
	Long: `Givego is a tool for transforming Excel data using a DSL and importing it into SQLite.

Use 'givego import' to transform and import data, or 'givego format' to format spec files.`,
	Version: "0.1.0",
}

// Execute runs the root command
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.CompletionOptions.DisableDefaultCmd = true
}
