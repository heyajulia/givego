package main

import (
	"github.com/heyajulia/givego/internal/lsp"
	"github.com/spf13/cobra"
)

var lspCmd = &cobra.Command{
	Use:   "lsp",
	Short: "Start the Language Server Protocol server",
	Long: `Start the LSP server for IDE integration.

The server communicates over stdio using JSON-RPC 2.0.

Features:
  - Diagnostics (syntax and semantic errors)
  - Document formatting
  - Hover documentation
  - Code completion

Example usage with VS Code:
  Configure your extension to spawn: givego lsp`,
	RunE: func(cmd *cobra.Command, args []string) error {
		server := lsp.NewServer()
		return server.Run()
	},
}

func init() {
	rootCmd.AddCommand(lspCmd)
}
