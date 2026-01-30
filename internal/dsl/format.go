package dsl

import (
	"fmt"
	"strings"
)

// FormatConfig controls formatting behavior
type FormatConfig struct {
	IndentStr     string // Default: "  " (2 spaces)
	MaxLineLength int    // Default: 100
}

// DefaultFormatConfig returns the default formatting configuration
func DefaultFormatConfig() FormatConfig {
	return FormatConfig{
		IndentStr:     "  ",
		MaxLineLength: 100,
	}
}

// Format parses and formats a .givego spec file
func Format(input string) (string, error) {
	parser := NewParserWithComments(input)

	blocks, err := parser.Parse()
	if err != nil {
		return "", err
	}

	return FormatBlocks(blocks), nil
}

// FormatBlocks formats a slice of TransformBlocks to canonical style
func FormatBlocks(blocks []*TransformBlock) string {
	return FormatBlocksWithConfig(blocks, DefaultFormatConfig())
}

// FormatBlocksWithConfig formats blocks with custom configuration
func FormatBlocksWithConfig(blocks []*TransformBlock, config FormatConfig) string {
	var sb strings.Builder

	for i, block := range blocks {
		if i > 0 {
			sb.WriteString("\n")
		}

		formatBlock(&sb, block, config)
	}

	// Ensure trailing newline
	result := sb.String()
	if len(result) > 0 && result[len(result)-1] != '\n' {
		result += "\n"
	}

	return result
}

func formatBlock(sb *strings.Builder, block *TransformBlock, config FormatConfig) {
	// Write leading comments
	for _, comment := range block.LeadingComments {
		sb.WriteString("# ")
		sb.WriteString(comment)
		sb.WriteString("\n")
	}

	// Write transform header
	sb.WriteString("transform ")

	if block.Target == "*" {
		sb.WriteString("*")
	} else {
		sb.WriteString(escapeString(block.Target))
	}

	sb.WriteString(":\n")

	// Write statements
	for _, stmt := range block.Statements {
		formatStatement(sb, stmt, config)
	}
}

func formatStatement(sb *strings.Builder, stmt Stmt, config FormatConfig) {
	switch s := stmt.(type) {
	case *Pipeline:
		formatPipeline(sb, s, config)
	case *DropStmt:
		formatDropStmt(sb, s, config)
	case *KeepStmt:
		formatKeepStmt(sb, s, config)
	case *FilterStmt:
		formatFilterStmt(sb, s, config)
	}
}

func formatPipeline(sb *strings.Builder, p *Pipeline, config FormatConfig) {
	// Write leading comments
	for _, comment := range p.LeadingComments {
		sb.WriteString(config.IndentStr)
		sb.WriteString("# ")
		sb.WriteString(comment)
		sb.WriteString("\n")
	}

	// Build the pipeline string to check length
	var pipelineParts []string

	pipelineParts = append(pipelineParts, escapeString(p.ColumnName))
	for _, op := range p.Ops {
		pipelineParts = append(pipelineParts, formatPipelineOp(op, "", ""))
	}

	// Join with |> and check length
	singleLine := config.IndentStr + strings.Join(pipelineParts, " |> ")

	if len(singleLine) <= config.MaxLineLength {
		sb.WriteString(singleLine)
		sb.WriteString("\n")
	} else {
		// Multi-line format
		sb.WriteString(config.IndentStr)
		sb.WriteString(escapeString(p.ColumnName))

		doubleIndent := config.IndentStr + config.IndentStr
		prevOpHadNewlines := false

		for _, op := range p.Ops {
			// For multi-line ops like parse-date with replacements:
			// - Map entries use doubleIndent (same level as parse-date keyword)
			// - Closing brace uses config.IndentStr (base level, avoids DEDENT issues)
			opStr := formatPipelineOp(op, doubleIndent, config.IndentStr)

			if prevOpHadNewlines {
				// Keep on same line after a multi-line op to avoid indent issues
				sb.WriteString(" |> ")
				sb.WriteString(opStr)
			} else {
				sb.WriteString(" |>\n")
				sb.WriteString(doubleIndent)
				sb.WriteString(opStr)
			}

			prevOpHadNewlines = strings.Contains(opStr, "\n")
		}

		sb.WriteString("\n")
	}
}

func formatPipelineOp(op PipelineOp, baseIndent string, closingIndent string) string {
	switch o := op.(type) {
	case *StripPipeOp:
		return fmt.Sprintf("strip %s", escapeString(o.Chars))
	case *ReplacePipeOp:
		return fmt.Sprintf("replace %s %s", escapeString(o.Old), escapeString(o.New))
	case *TrimPipeOp:
		return "trim"
	case *LowerPipeOp:
		return "lower"
	case *UpperPipeOp:
		return "upper"
	case *ToDecimalPipeOp:
		return "to-decimal"
	case *ToIntPipeOp:
		return "to-int"
	case *ToTextPipeOp:
		return "to-text"
	case *RegexReplacePipeOp:
		return fmt.Sprintf("regex-replace %s %s", escapeString(o.Pattern), escapeString(o.Replacement))
	case *ParseDatePipeOp:
		return formatParseDateOp(o, baseIndent, closingIndent)
	case *RenamePipeOp:
		return fmt.Sprintf("rename %s", escapeString(o.NewName))
	case *DefaultPipeOp:
		return fmt.Sprintf("default %s", formatValue(o.Value))
	default:
		return ""
	}
}

func formatParseDateOp(op *ParseDatePipeOp, baseIndent string, closingIndent string) string {
	var sb strings.Builder
	sb.WriteString("parse-date ")
	sb.WriteString(escapeString(op.Format))

	if op.Locale != "" {
		// Use locale shortcut instead of expanding replacements
		sb.WriteString(" :")
		sb.WriteString(op.Locale)
	} else if len(op.Replacements) > 0 {
		sb.WriteString(" {\n")

		for _, r := range op.Replacements {
			sb.WriteString(baseIndent)
			sb.WriteString(escapeString(r.Old))
			sb.WriteString(" => ")
			sb.WriteString(escapeString(r.New))
			sb.WriteString(",\n")
		}

		sb.WriteString(closingIndent)
		sb.WriteString("}")
	}

	return sb.String()
}

func formatDropStmt(sb *strings.Builder, stmt *DropStmt, config FormatConfig) {
	// Write leading comments
	for _, comment := range stmt.LeadingComments {
		sb.WriteString(config.IndentStr)
		sb.WriteString("# ")
		sb.WriteString(comment)
		sb.WriteString("\n")
	}

	sb.WriteString(config.IndentStr)
	sb.WriteString("drop ")
	sb.WriteString(formatColumnList(stmt.Columns))
	sb.WriteString("\n")
}

func formatKeepStmt(sb *strings.Builder, stmt *KeepStmt, config FormatConfig) {
	// Write leading comments
	for _, comment := range stmt.LeadingComments {
		sb.WriteString(config.IndentStr)
		sb.WriteString("# ")
		sb.WriteString(comment)
		sb.WriteString("\n")
	}

	sb.WriteString(config.IndentStr)
	sb.WriteString("keep ")
	sb.WriteString(formatColumnList(stmt.Columns))
	sb.WriteString("\n")
}

func formatFilterStmt(sb *strings.Builder, stmt *FilterStmt, config FormatConfig) {
	// Write leading comments
	for _, comment := range stmt.LeadingComments {
		sb.WriteString(config.IndentStr)
		sb.WriteString("# ")
		sb.WriteString(comment)
		sb.WriteString("\n")
	}

	sb.WriteString(config.IndentStr)
	sb.WriteString("filter ")
	sb.WriteString(formatPredicate(stmt.Predicate))
	sb.WriteString("\n")
}

func formatColumnList(columns []string) string {
	escaped := make([]string, len(columns))
	for i, col := range columns {
		escaped[i] = escapeString(col)
	}

	return strings.Join(escaped, ", ")
}

func formatPredicate(pred PredicateExpr) string {
	return formatPredicateWithPrecedence(pred, 0)
}

// Precedence levels: or=1, and=2, not=3, atom=4
func formatPredicateWithPrecedence(pred PredicateExpr, parentPrecedence int) string {
	switch p := pred.(type) {
	case *OrPredExpr:
		result := formatPredicateWithPrecedence(p.Left, 1) + " or " + formatPredicateWithPrecedence(p.Right, 1)
		if parentPrecedence > 1 {
			return "(" + result + ")"
		}

		return result

	case *AndPredExpr:
		result := formatPredicateWithPrecedence(p.Left, 2) + " and " + formatPredicateWithPrecedence(p.Right, 2)
		if parentPrecedence > 2 {
			return "(" + result + ")"
		}

		return result

	case *NotPredExpr:
		inner := formatPredicateWithPrecedence(p.Predicate, 3)
		// Wrap inner in parens if it's a compound expression
		switch p.Predicate.(type) {
		case *OrPredExpr, *AndPredExpr:
			return "not (" + inner + ")"
		default:
			return "not " + inner
		}

	case *ColumnPredExpr:
		return formatColumnPredicate(p)

	default:
		return ""
	}
}

func formatColumnPredicate(pred *ColumnPredExpr) string {
	col := escapeString(pred.ColumnName)

	switch pred.Operator {
	case "is":
		switch pred.Value {
		case "empty":
			return col + " is empty"
		case "nonempty":
			return col + " is nonempty"
		default:
			return col + " is " + fmt.Sprintf("%v", pred.Value)
		}
	case "==":
		return col + " == " + formatValue(pred.Value)
	case "!=":
		return col + " != " + formatValue(pred.Value)
	case ">":
		return col + " > " + formatValue(pred.Value)
	case "<":
		return col + " < " + formatValue(pred.Value)
	case ">=":
		return col + " >= " + formatValue(pred.Value)
	case "<=":
		return col + " <= " + formatValue(pred.Value)
	case "matches":
		return col + " matches " + formatValue(pred.Value)
	default:
		return col + " " + pred.Operator + " " + formatValue(pred.Value)
	}
}

func formatValue(v any) string {
	switch val := v.(type) {
	case string:
		return escapeString(val)
	case float64:
		// Format without unnecessary decimals
		if val == float64(int64(val)) {
			return fmt.Sprintf("%d", int64(val))
		}

		return fmt.Sprintf("%g", val)
	case int:
		return fmt.Sprintf("%d", val)
	case int64:
		return fmt.Sprintf("%d", val)
	default:
		return fmt.Sprintf("%v", v)
	}
}

func escapeString(s string) string {
	var sb strings.Builder
	sb.WriteRune('"')

	for _, r := range s {
		switch r {
		case '"':
			sb.WriteString(`\"`)
		case '\\':
			sb.WriteString(`\\`)
		case '\n':
			sb.WriteString(`\n`)
		case '\t':
			sb.WriteString(`\t`)
		case '\r':
			sb.WriteString(`\r`)
		default:
			sb.WriteRune(r)
		}
	}

	sb.WriteRune('"')

	return sb.String()
}
