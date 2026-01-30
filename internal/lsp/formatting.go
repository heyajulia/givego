package lsp

import (
	"strings"

	"github.com/heyajulia/givego/internal/dsl"
)

// formatDocument formats the document content and returns text edits.
func formatDocument(content string) ([]TextEdit, error) {
	// Use the existing formatter
	formatted, err := dsl.Format(content)
	if err != nil {
		return nil, err
	}

	// If no changes, return empty edits
	if formatted == content {
		return []TextEdit{}, nil
	}

	// Return a single edit that replaces the entire document
	lines := strings.Split(content, "\n")
	lastLine := len(lines) - 1

	lastChar := 0
	if lastLine >= 0 && len(lines[lastLine]) > 0 {
		lastChar = len(lines[lastLine])
	}

	return []TextEdit{
		{
			Range: Range{
				Start: Position{Line: 0, Character: 0},
				End:   Position{Line: lastLine, Character: lastChar},
			},
			NewText: formatted,
		},
	}, nil
}
