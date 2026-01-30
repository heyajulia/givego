package lsp

import (
	"strings"

	"github.com/heyajulia/givego/internal/dsl"
)

// computeCompletions computes completion items for the given position.
func computeCompletions(content string, pos Position) []CompletionItem {
	lines := strings.Split(content, "\n")
	if pos.Line >= len(lines) {
		return nil
	}

	line := lines[pos.Line]

	linePrefix := ""
	if pos.Character <= len(line) {
		linePrefix = line[:pos.Character]
	}

	// Determine context
	ctx := getCompletionContext(linePrefix, lines, pos.Line)

	switch ctx {
	case contextTopLevel:
		return topLevelCompletions()
	case contextAfterPipe:
		return operationCompletions()
	case contextAfterColon:
		return localeCompletions()
	case contextAfterTransform:
		return targetCompletions()
	case contextStatementStart:
		return statementCompletions()
	case contextAfterFilter:
		return filterOperatorCompletions()
	default:
		return nil
	}
}

type completionContext int

const (
	contextUnknown completionContext = iota
	contextTopLevel
	contextAfterPipe
	contextAfterColon
	contextAfterTransform
	contextStatementStart
	contextAfterFilter
)

func getCompletionContext(linePrefix string, lines []string, lineNum int) completionContext {
	trimmed := strings.TrimSpace(linePrefix)

	// Check if we're at the start of a file or after a blank line
	if trimmed == "" {
		// Check if we're inside a transform block
		if isInsideTransformBlock(lines, lineNum) {
			return contextStatementStart
		}

		return contextTopLevel
	}

	// After |> with space
	if strings.HasSuffix(linePrefix, "|> ") || strings.HasSuffix(trimmed, "|>") {
		return contextAfterPipe
	}

	// After : for locale
	if strings.HasSuffix(trimmed, ":") && strings.Contains(trimmed, "parse-date") {
		return contextAfterColon
	}

	// After transform keyword
	if strings.HasSuffix(trimmed, "transform ") || trimmed == "transform" {
		return contextAfterTransform
	}

	// After filter keyword
	if strings.HasSuffix(trimmed, "filter ") || trimmed == "filter" {
		return contextAfterFilter
	}

	// At start of line inside a block
	if strings.HasPrefix(linePrefix, "  ") && !strings.HasPrefix(linePrefix, "    ") {
		if len(trimmed) == 0 || trimmed == "\"" {
			return contextStatementStart
		}
	}

	return contextUnknown
}

func isInsideTransformBlock(lines []string, lineNum int) bool {
	// Look backwards for a transform statement
	for i := lineNum - 1; i >= 0; i-- {
		trimmed := strings.TrimSpace(lines[i])
		if strings.HasPrefix(trimmed, "transform ") && strings.HasSuffix(trimmed, ":") {
			return true
		}
		// If we hit another top-level statement, we're not in a block
		if trimmed != "" && !strings.HasPrefix(lines[i], " ") && !strings.HasPrefix(lines[i], "\t") {
			return false
		}
	}

	return false
}

func topLevelCompletions() []CompletionItem {
	return []CompletionItem{
		{
			Label:         "transform",
			Kind:          CompletionKindKeyword,
			Detail:        "Define a transformation block",
			Documentation: "transform \"SheetName\":\n  ...\n\nDefines transformations for a specific sheet or all sheets (*).",
			InsertText:    "transform ",
		},
	}
}

func targetCompletions() []CompletionItem {
	return []CompletionItem{
		{
			Label:         "*",
			Kind:          CompletionKindValue,
			Detail:        "All sheets",
			Documentation: "Apply transformations to all sheets in the workbook.",
			InsertText:    "*:",
		},
		{
			Label:         "\"SheetName\"",
			Kind:          CompletionKindValue,
			Detail:        "Specific sheet",
			Documentation: "Apply transformations to a specific sheet.",
			InsertText:    "\"",
		},
	}
}

func statementCompletions() []CompletionItem {
	return []CompletionItem{
		{
			Label:         "\"column\"",
			Kind:          CompletionKindField,
			Detail:        "Column pipeline",
			Documentation: "Start a transformation pipeline for a column.\n\n\"ColumnName\" |> trim |> rename \"new_name\"",
			InsertText:    "\"",
		},
		{
			Label:         "drop",
			Kind:          CompletionKindKeyword,
			Detail:        "Remove columns",
			Documentation: "drop \"col1\", \"col2\"\n\nRemoves specified columns from the output.",
			InsertText:    "drop ",
		},
		{
			Label:         "keep",
			Kind:          CompletionKindKeyword,
			Detail:        "Keep only specified columns",
			Documentation: "keep \"col1\", \"col2\"\n\nKeeps only the specified columns, removing all others.",
			InsertText:    "keep ",
		},
		{
			Label:         "filter",
			Kind:          CompletionKindKeyword,
			Detail:        "Filter rows",
			Documentation: "filter \"column\" > 0 and \"other\" is nonempty\n\nFilters rows based on conditions.",
			InsertText:    "filter ",
		},
	}
}

func operationCompletions() []CompletionItem {
	return []CompletionItem{
		{
			Label:         "strip",
			Kind:          CompletionKindFunction,
			Detail:        "strip \"chars\"",
			Documentation: "Remove specified characters from the value.\n\nExample: strip \"€\" removes all € characters.",
			InsertText:    "strip \"",
		},
		{
			Label:         "trim",
			Kind:          CompletionKindFunction,
			Detail:        "Remove whitespace",
			Documentation: "Remove leading and trailing whitespace from the value.",
			InsertText:    "trim",
		},
		{
			Label:         "lower",
			Kind:          CompletionKindFunction,
			Detail:        "Convert to lowercase",
			Documentation: "Convert the value to lowercase.",
			InsertText:    "lower",
		},
		{
			Label:         "upper",
			Kind:          CompletionKindFunction,
			Detail:        "Convert to uppercase",
			Documentation: "Convert the value to uppercase.",
			InsertText:    "upper",
		},
		{
			Label:         "replace",
			Kind:          CompletionKindFunction,
			Detail:        "replace \"old\" \"new\"",
			Documentation: "Replace all occurrences of a string.\n\nExample: replace \",\" \".\" replaces commas with periods.",
			InsertText:    "replace \"",
		},
		{
			Label:         "regex-replace",
			Kind:          CompletionKindFunction,
			Detail:        "regex-replace \"pattern\" \"replacement\"",
			Documentation: "Replace using a regular expression.\n\nExample: regex-replace \"\\\\s+\" \" \" normalizes whitespace.",
			InsertText:    "regex-replace \"",
		},
		{
			Label:         "to-decimal",
			Kind:          CompletionKindFunction,
			Detail:        "Parse as decimal number",
			Documentation: "Parse the value as a decimal (floating-point) number.",
			InsertText:    "to-decimal",
		},
		{
			Label:         "to-int",
			Kind:          CompletionKindFunction,
			Detail:        "Parse as integer",
			Documentation: "Parse the value as an integer.",
			InsertText:    "to-int",
		},
		{
			Label:         "to-text",
			Kind:          CompletionKindFunction,
			Detail:        "Keep as text",
			Documentation: "Keep the value as text (no conversion).",
			InsertText:    "to-text",
		},
		{
			Label:         "parse-date",
			Kind:          CompletionKindFunction,
			Detail:        "parse-date \"format\" [:locale]",
			Documentation: "Parse a date with the specified format.\n\nFormat uses Go time format (e.g., \"2 January 2006\").\nOptionally specify a locale for month names (e.g., :dutch).",
			InsertText:    "parse-date \"",
		},
		{
			Label:         "default",
			Kind:          CompletionKindFunction,
			Detail:        "default value",
			Documentation: "Provide a default value for NULL or empty cells.\n\nExample: default 0 or default \"unknown\"",
			InsertText:    "default ",
		},
		{
			Label:         "rename",
			Kind:          CompletionKindFunction,
			Detail:        "rename \"new_name\"",
			Documentation: "Rename the column. Should be the last operation in a pipeline.",
			InsertText:    "rename \"",
		},
	}
}

func localeCompletions() []CompletionItem {
	var items []CompletionItem

	for locale := range dsl.MonthLocales {
		items = append(items, CompletionItem{
			Label:         locale,
			Kind:          CompletionKindValue,
			Detail:        "Locale for month names",
			Documentation: "Use " + locale + " month names for date parsing.",
			InsertText:    locale,
		})
	}

	return items
}

func filterOperatorCompletions() []CompletionItem {
	return []CompletionItem{
		{
			Label:         "is empty",
			Kind:          CompletionKindOperator,
			Detail:        "Check if NULL or empty",
			Documentation: "\"column\" is empty\n\nTrue if the column value is NULL or empty string.",
			InsertText:    "is empty",
		},
		{
			Label:         "is nonempty",
			Kind:          CompletionKindOperator,
			Detail:        "Check if not NULL/empty",
			Documentation: "\"column\" is nonempty\n\nTrue if the column value is not NULL and not empty.",
			InsertText:    "is nonempty",
		},
		{
			Label:         "== (equals)",
			Kind:          CompletionKindOperator,
			Detail:        "Equality comparison",
			Documentation: "\"column\" == \"value\" or \"column\" == 42",
			InsertText:    "==",
		},
		{
			Label:         "!= (not equals)",
			Kind:          CompletionKindOperator,
			Detail:        "Inequality comparison",
			Documentation: "\"column\" != \"value\"",
			InsertText:    "!=",
		},
		{
			Label:         "> (greater than)",
			Kind:          CompletionKindOperator,
			Detail:        "Numeric comparison",
			Documentation: "\"column\" > 0",
			InsertText:    ">",
		},
		{
			Label:         "< (less than)",
			Kind:          CompletionKindOperator,
			Detail:        "Numeric comparison",
			Documentation: "\"column\" < 100",
			InsertText:    "<",
		},
		{
			Label:         "matches",
			Kind:          CompletionKindOperator,
			Detail:        "Regex match",
			Documentation: "\"column\" matches \"pattern\"\n\nTrue if the column value matches the regex pattern.",
			InsertText:    "matches \"",
		},
		{
			Label:         "and",
			Kind:          CompletionKindKeyword,
			Detail:        "Logical AND",
			Documentation: "condition1 and condition2",
			InsertText:    "and",
		},
		{
			Label:         "or",
			Kind:          CompletionKindKeyword,
			Detail:        "Logical OR",
			Documentation: "condition1 or condition2",
			InsertText:    "or",
		},
		{
			Label:         "not",
			Kind:          CompletionKindKeyword,
			Detail:        "Logical NOT",
			Documentation: "not condition",
			InsertText:    "not",
		},
	}
}
