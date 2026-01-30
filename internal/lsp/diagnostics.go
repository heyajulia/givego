package lsp

import (
	"strings"

	"github.com/heyajulia/givego/internal/dsl"
)

// computeDiagnostics computes diagnostics for the given document content.
func computeDiagnostics(content string) []Diagnostic {
	var diagnostics []Diagnostic

	// Try to parse the content and collect errors
	lexer := dsl.NewLexer(content)

	_, lexErr := lexer.Tokenize()
	if lexErr != nil {
		if le, ok := lexErr.(*dsl.LexError); ok {
			diagnostics = append(diagnostics, Diagnostic{
				Range:    makeRange(le.Line, le.Column, content),
				Severity: SeverityError,
				Source:   "givego",
				Message:  le.Message,
			})

			return diagnostics
		}
	}

	// Try parsing
	parser := dsl.NewParser(content)

	_, parseErr := parser.Parse()
	if parseErr != nil {
		if pe, ok := parseErr.(*dsl.ParseError); ok {
			diagnostics = append(diagnostics, Diagnostic{
				Range:    makeRange(pe.Line, pe.Column, content),
				Severity: SeverityError,
				Source:   "givego",
				Message:  pe.Message,
			})

			return diagnostics
		}
	}

	// Try semantic validation
	_, evalErr := dsl.ParseSpec(content)
	if evalErr != nil {
		if ee, ok := evalErr.(*dsl.EvalError); ok {
			diagnostics = append(diagnostics, Diagnostic{
				Range:    makeRange(ee.Line, ee.Column, content),
				Severity: SeverityError,
				Source:   "givego",
				Message:  ee.Message,
			})

			return diagnostics
		}
		// ParseSpec might return a ParseError too
		if pe, ok := evalErr.(*dsl.ParseError); ok {
			diagnostics = append(diagnostics, Diagnostic{
				Range:    makeRange(pe.Line, pe.Column, content),
				Severity: SeverityError,
				Source:   "givego",
				Message:  pe.Message,
			})

			return diagnostics
		}
	}

	return diagnostics
}

// makeRange creates an LSP range from 1-based line/column to a reasonable end.
func makeRange(line, column int, content string) Range {
	// Convert from 1-based (DSL) to 0-based (LSP)
	lspLine := line - 1
	lspCol := column - 1

	if lspLine < 0 {
		lspLine = 0
	}

	if lspCol < 0 {
		lspCol = 0
	}

	// Try to find the end of the word/token at this position
	lines := strings.Split(content, "\n")
	endCol := lspCol + 1

	if lspLine < len(lines) {
		lineText := lines[lspLine]
		// Find the end of the current word
		for i := lspCol; i < len(lineText); i++ {
			ch := lineText[i]
			if ch == ' ' || ch == '\t' || ch == '\n' || ch == ':' || ch == ',' {
				endCol = i
				break
			}

			endCol = i + 1
		}
	}

	return Range{
		Start: Position{Line: lspLine, Character: lspCol},
		End:   Position{Line: lspLine, Character: endCol},
	}
}
