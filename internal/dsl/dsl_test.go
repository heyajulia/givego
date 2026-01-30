package dsl

import (
	"strings"
	"testing"
)

// ============================================================================
// Lexer Tests
// ============================================================================

func TestLexer(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []TokenType
	}{
		{
			name:     "pipe operator",
			input:    "|>",
			expected: []TokenType{TokenPipe, TokenEOF},
		},
		{
			name:     "comparison operators",
			input:    "== != > < >= <=",
			expected: []TokenType{TokenEq, TokenNe, TokenGt, TokenLt, TokenGe, TokenLe, TokenEOF},
		},
		{
			name:     "string",
			input:    `"hello"`,
			expected: []TokenType{TokenString, TokenEOF},
		},
		{
			name:     "number",
			input:    "123.45",
			expected: []TokenType{TokenNumber, TokenEOF},
		},
		{
			name:     "negative number",
			input:    "-42",
			expected: []TokenType{TokenNumber, TokenEOF},
		},
		{
			name:     "identifier",
			input:    "strip",
			expected: []TokenType{TokenIdent, TokenEOF},
		},
		{
			name:  "keywords",
			input: "transform filter drop keep and or not is empty nonempty matches",
			expected: []TokenType{
				TokenTransform, TokenFilter, TokenDrop, TokenKeep,
				TokenAnd, TokenOr, TokenNot, TokenIs, TokenEmpty, TokenNotEmpty, TokenMatches,
				TokenEOF,
			},
		},
		{
			name:     "braces and arrow",
			input:    "{ } =>",
			expected: []TokenType{TokenLBrace, TokenRBrace, TokenArrow, TokenEOF},
		},
		{
			name:     "parentheses",
			input:    "( )",
			expected: []TokenType{TokenLParen, TokenRParen, TokenEOF},
		},
		{
			name:     "colon and comma",
			input:    ": ,",
			expected: []TokenType{TokenColon, TokenComma, TokenEOF},
		},
		{
			name:     "star",
			input:    "*",
			expected: []TokenType{TokenStar, TokenEOF},
		},
		{
			name:     "comment skipped",
			input:    "# this is a comment\n123",
			expected: []TokenType{TokenNewline, TokenNumber, TokenEOF},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewLexer(tt.input)

			tokens, err := lexer.Tokenize()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(tokens) != len(tt.expected) {
				t.Fatalf("expected %d tokens, got %d: %v", len(tt.expected), len(tokens), tokens)
			}

			for i, tok := range tokens {
				if tok.Type != tt.expected[i] {
					t.Errorf("token %d: expected %v, got %v", i, tt.expected[i], tok.Type)
				}
			}
		})
	}
}

func TestLexerUTF8(t *testing.T) {
	input := `"€ 123,45"`
	lexer := NewLexer(input)

	tokens, err := lexer.Tokenize()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if tokens[0].Value != "€ 123,45" {
		t.Errorf("expected '€ 123,45', got %q", tokens[0].Value)
	}
}

func TestLexerStringEscapes(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{`"hello\nworld"`, "hello\nworld"},
		{`"tab\there"`, "tab\there"},
		{`"quote\"inside"`, `quote"inside`},
		{`"backslash\\"`, `backslash\`},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			lexer := NewLexer(tt.input)

			tokens, err := lexer.Tokenize()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tokens[0].Value != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, tokens[0].Value)
			}
		})
	}
}

func TestLexerIndentation(t *testing.T) {
	input := `transform "test":
  "col" |> trim`

	lexer := NewLexer(input)

	tokens, err := lexer.Tokenize()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should have: TRANSFORM STRING COLON NEWLINE INDENT STRING PIPE IDENT DEDENT EOF
	expectedTypes := []TokenType{
		TokenTransform, TokenString, TokenColon, TokenNewline,
		TokenIndent, TokenString, TokenPipe, TokenIdent,
		TokenDedent, TokenEOF,
	}

	if len(tokens) != len(expectedTypes) {
		t.Fatalf("expected %d tokens, got %d", len(expectedTypes), len(tokens))
	}

	for i, expected := range expectedTypes {
		if tokens[i].Type != expected {
			t.Errorf("token %d: expected %v, got %v", i, expected, tokens[i].Type)
		}
	}
}

// ============================================================================
// Parser Tests
// ============================================================================

func TestParserSimplePipeline(t *testing.T) {
	input := `transform "Sheet1":
  "Bedrag" |> strip "€" |> to-decimal |> rename "amount"
`

	blocks, err := ParseFile(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(blocks) != 1 {
		t.Fatalf("expected 1 block, got %d", len(blocks))
	}

	block := blocks[0]
	if block.Target != "Sheet1" {
		t.Errorf("expected target 'Sheet1', got %q", block.Target)
	}

	if len(block.Statements) != 1 {
		t.Fatalf("expected 1 statement, got %d", len(block.Statements))
	}

	pipeline, ok := block.Statements[0].(*Pipeline)
	if !ok {
		t.Fatalf("expected Pipeline, got %T", block.Statements[0])
	}

	if pipeline.ColumnName != "Bedrag" {
		t.Errorf("expected column 'Bedrag', got %q", pipeline.ColumnName)
	}

	if len(pipeline.Ops) != 3 {
		t.Fatalf("expected 3 ops, got %d", len(pipeline.Ops))
	}
}

func TestParserWildcardTarget(t *testing.T) {
	input := `transform *:
  "col" |> trim
`

	blocks, err := ParseFile(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if blocks[0].Target != "*" {
		t.Errorf("expected target '*', got %q", blocks[0].Target)
	}
}

func TestParserDropStatement(t *testing.T) {
	input := `transform "test":
  drop "col1", "col2", "col3"
`

	blocks, err := ParseFile(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	stmt, ok := blocks[0].Statements[0].(*DropStmt)
	if !ok {
		t.Fatalf("expected DropStmt, got %T", blocks[0].Statements[0])
	}

	if len(stmt.Columns) != 3 {
		t.Fatalf("expected 3 columns, got %d", len(stmt.Columns))
	}

	expected := []string{"col1", "col2", "col3"}
	for i, col := range stmt.Columns {
		if col != expected[i] {
			t.Errorf("column %d: expected %q, got %q", i, expected[i], col)
		}
	}
}

func TestParserKeepStatement(t *testing.T) {
	input := `transform "test":
  keep "col1", "col2"
`

	blocks, err := ParseFile(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	stmt, ok := blocks[0].Statements[0].(*KeepStmt)
	if !ok {
		t.Fatalf("expected KeepStmt, got %T", blocks[0].Statements[0])
	}

	if len(stmt.Columns) != 2 {
		t.Fatalf("expected 2 columns, got %d", len(stmt.Columns))
	}
}

func TestParserFilterStatement(t *testing.T) {
	input := `transform "test":
  filter "amount" > 100
`

	blocks, err := ParseFile(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	stmt, ok := blocks[0].Statements[0].(*FilterStmt)
	if !ok {
		t.Fatalf("expected FilterStmt, got %T", blocks[0].Statements[0])
	}

	pred, ok := stmt.Predicate.(*ColumnPredExpr)
	if !ok {
		t.Fatalf("expected ColumnPredExpr, got %T", stmt.Predicate)
	}

	if pred.ColumnName != "amount" {
		t.Errorf("expected column 'amount', got %q", pred.ColumnName)
	}

	if pred.Operator != ">" {
		t.Errorf("expected operator '>', got %q", pred.Operator)
	}

	if pred.Value != float64(100) {
		t.Errorf("expected value 100, got %v", pred.Value)
	}
}

func TestParserFilterIsNotEmpty(t *testing.T) {
	input := `transform "test":
  filter "col" is nonempty
`

	blocks, err := ParseFile(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	stmt := blocks[0].Statements[0].(*FilterStmt)
	pred := stmt.Predicate.(*ColumnPredExpr)

	if pred.Operator != "is" {
		t.Errorf("expected operator 'is', got %q", pred.Operator)
	}

	if pred.Value != "nonempty" {
		t.Errorf("expected value 'nonempty', got %v", pred.Value)
	}
}

func TestParserFilterIsEmpty(t *testing.T) {
	input := `transform "test":
  filter "col" is empty
`

	blocks, err := ParseFile(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	stmt := blocks[0].Statements[0].(*FilterStmt)
	pred := stmt.Predicate.(*ColumnPredExpr)

	if pred.Value != "empty" {
		t.Errorf("expected value 'empty', got %v", pred.Value)
	}
}

func TestParserFilterCompoundAnd(t *testing.T) {
	input := `transform "test":
  filter "col1" is nonempty and "col2" > 0
`

	blocks, err := ParseFile(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	stmt := blocks[0].Statements[0].(*FilterStmt)

	pred, ok := stmt.Predicate.(*AndPredExpr)
	if !ok {
		t.Fatalf("expected AndPredExpr, got %T", stmt.Predicate)
	}

	_, ok = pred.Left.(*ColumnPredExpr)
	if !ok {
		t.Errorf("expected left to be ColumnPredExpr, got %T", pred.Left)
	}

	_, ok = pred.Right.(*ColumnPredExpr)
	if !ok {
		t.Errorf("expected right to be ColumnPredExpr, got %T", pred.Right)
	}
}

func TestParserFilterCompoundOr(t *testing.T) {
	input := `transform "test":
  filter "status" == "active" or "status" == "pending"
`

	blocks, err := ParseFile(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	stmt := blocks[0].Statements[0].(*FilterStmt)

	_, ok := stmt.Predicate.(*OrPredExpr)
	if !ok {
		t.Fatalf("expected OrPredExpr, got %T", stmt.Predicate)
	}
}

func TestParserFilterNot(t *testing.T) {
	input := `transform "test":
  filter not ("col" is empty)
`

	blocks, err := ParseFile(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	stmt := blocks[0].Statements[0].(*FilterStmt)

	pred, ok := stmt.Predicate.(*NotPredExpr)
	if !ok {
		t.Fatalf("expected NotPredExpr, got %T", stmt.Predicate)
	}

	_, ok = pred.Predicate.(*ColumnPredExpr)
	if !ok {
		t.Errorf("expected inner predicate to be ColumnPredExpr, got %T", pred.Predicate)
	}
}

func TestParserFilterParentheses(t *testing.T) {
	input := `transform "test":
  filter ("col1" > 10 and "col2" < 20) or "col3" == "override"
`

	blocks, err := ParseFile(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	stmt := blocks[0].Statements[0].(*FilterStmt)

	pred, ok := stmt.Predicate.(*OrPredExpr)
	if !ok {
		t.Fatalf("expected OrPredExpr, got %T", stmt.Predicate)
	}

	// Left should be AndPredExpr (from parentheses)
	_, ok = pred.Left.(*AndPredExpr)
	if !ok {
		t.Errorf("expected left to be AndPredExpr, got %T", pred.Left)
	}
}

func TestParserParseDateWithReplacements(t *testing.T) {
	input := `transform "test":
  "Datum" |> parse-date "2 January 2006" {
    "januari" => "January",
    "februari" => "February"
  } |> rename "date"
`

	blocks, err := ParseFile(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	pipeline := blocks[0].Statements[0].(*Pipeline)
	if len(pipeline.Ops) != 2 {
		t.Fatalf("expected 2 ops, got %d", len(pipeline.Ops))
	}

	parseDate, ok := pipeline.Ops[0].(*ParseDatePipeOp)
	if !ok {
		t.Fatalf("expected ParseDatePipeOp, got %T", pipeline.Ops[0])
	}

	if parseDate.Format != "2 January 2006" {
		t.Errorf("expected format '2 January 2006', got %q", parseDate.Format)
	}

	if len(parseDate.Replacements) != 2 {
		t.Fatalf("expected 2 replacements, got %d", len(parseDate.Replacements))
	}

	// Check that order is preserved
	if parseDate.Replacements[0].Old != "januari" || parseDate.Replacements[0].New != "January" {
		t.Errorf("expected first replacement januari->January, got %s->%s",
			parseDate.Replacements[0].Old, parseDate.Replacements[0].New)
	}

	if parseDate.Replacements[1].Old != "februari" || parseDate.Replacements[1].New != "February" {
		t.Errorf("expected second replacement februari->February, got %s->%s",
			parseDate.Replacements[1].Old, parseDate.Replacements[1].New)
	}
}

func TestParserAllPipelineOps(t *testing.T) {
	input := `transform "test":
  "col" |> strip "€" |> replace "," "." |> trim |> lower |> upper |> to-decimal |> to-int |> to-text |> regex-replace "\\s+" " " |> default "N/A" |> rename "new_col"
`

	blocks, err := ParseFile(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	pipeline := blocks[0].Statements[0].(*Pipeline)
	if len(pipeline.Ops) != 11 {
		t.Fatalf("expected 11 ops, got %d", len(pipeline.Ops))
	}

	// Verify each operation type
	ops := pipeline.Ops
	if _, ok := ops[0].(*StripPipeOp); !ok {
		t.Errorf("op 0: expected StripPipeOp, got %T", ops[0])
	}

	if _, ok := ops[1].(*ReplacePipeOp); !ok {
		t.Errorf("op 1: expected ReplacePipeOp, got %T", ops[1])
	}

	if _, ok := ops[2].(*TrimPipeOp); !ok {
		t.Errorf("op 2: expected TrimPipeOp, got %T", ops[2])
	}

	if _, ok := ops[3].(*LowerPipeOp); !ok {
		t.Errorf("op 3: expected LowerPipeOp, got %T", ops[3])
	}

	if _, ok := ops[4].(*UpperPipeOp); !ok {
		t.Errorf("op 4: expected UpperPipeOp, got %T", ops[4])
	}

	if _, ok := ops[5].(*ToDecimalPipeOp); !ok {
		t.Errorf("op 5: expected ToDecimalPipeOp, got %T", ops[5])
	}

	if _, ok := ops[6].(*ToIntPipeOp); !ok {
		t.Errorf("op 6: expected ToIntPipeOp, got %T", ops[6])
	}

	if _, ok := ops[7].(*ToTextPipeOp); !ok {
		t.Errorf("op 7: expected ToTextPipeOp, got %T", ops[7])
	}

	if _, ok := ops[8].(*RegexReplacePipeOp); !ok {
		t.Errorf("op 8: expected RegexReplacePipeOp, got %T", ops[8])
	}

	if _, ok := ops[9].(*DefaultPipeOp); !ok {
		t.Errorf("op 9: expected DefaultPipeOp, got %T", ops[9])
	}

	if _, ok := ops[10].(*RenamePipeOp); !ok {
		t.Errorf("op 10: expected RenamePipeOp, got %T", ops[10])
	}
}

func TestParserMultipleTransformBlocks(t *testing.T) {
	input := `transform "Sheet1":
  "col1" |> trim

transform "Sheet2":
  "col2" |> lower
`

	blocks, err := ParseFile(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(blocks) != 2 {
		t.Fatalf("expected 2 blocks, got %d", len(blocks))
	}

	if blocks[0].Target != "Sheet1" {
		t.Errorf("expected first target 'Sheet1', got %q", blocks[0].Target)
	}

	if blocks[1].Target != "Sheet2" {
		t.Errorf("expected second target 'Sheet2', got %q", blocks[1].Target)
	}
}

func TestParserFilterAllComparisonOps(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		operator string
	}{
		{"equals", `filter "col" == "value"`, "=="},
		{"not equals", `filter "col" != "value"`, "!="},
		{"greater than", `filter "col" > 10`, ">"},
		{"less than", `filter "col" < 10`, "<"},
		{"greater or equal", `filter "col" >= 10`, ">="},
		{"less or equal", `filter "col" <= 10`, "<="},
		{"matches", `filter "col" matches "^[A-Z]+"`, "matches"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := "transform \"test\":\n  " + tt.input + "\n"

			blocks, err := ParseFile(input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			stmt := blocks[0].Statements[0].(*FilterStmt)
			pred := stmt.Predicate.(*ColumnPredExpr)

			if pred.Operator != tt.operator {
				t.Errorf("expected operator %q, got %q", tt.operator, pred.Operator)
			}
		})
	}
}

// ============================================================================
// Spec Parsing and Evaluation Tests
// ============================================================================

func TestParseSpec(t *testing.T) {
	input := `
transform "Sheet1":
  "old" |> rename "new"
  drop "unused"
  "price" |> strip "$" |> to-decimal
`

	spec, err := ParseSpec(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(spec.Transformers) != 1 {
		t.Fatalf("expected 1 transformer, got %d", len(spec.Transformers))
	}

	transformer := spec.Transformers[0]
	if transformer.Target != "Sheet1" {
		t.Errorf("expected target 'Sheet1', got %q", transformer.Target)
	}

	// Should have: RenameOp, DropOp, CleanOp
	if len(transformer.Operations) != 3 {
		t.Fatalf("expected 3 operations, got %d", len(transformer.Operations))
	}
}

func TestRenameOp(t *testing.T) {
	op := &RenameOp{OldName: "old", NewName: "new"}
	headers := []string{"old", "other"}
	row := map[string]any{"old": "value", "other": "x"}

	err := op.Apply(row, &headers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if headers[0] != "new" {
		t.Errorf("expected header 'new', got %q", headers[0])
	}

	if row["new"] != "value" {
		t.Errorf("expected row['new'] = 'value', got %v", row["new"])
	}

	if _, ok := row["old"]; ok {
		t.Error("expected 'old' key to be deleted")
	}
}

func TestCleanOps(t *testing.T) {
	tests := []struct {
		name     string
		subOps   []CleanSubOp
		input    string
		expected string
	}{
		{
			name:     "strip",
			subOps:   []CleanSubOp{&StripOp{Chars: "$,"}},
			input:    "$1,234",
			expected: "1234",
		},
		{
			name:     "replace",
			subOps:   []CleanSubOp{&ReplaceOp{Old: ",", New: "."}},
			input:    "1,5",
			expected: "1.5",
		},
		{
			name:     "trim",
			subOps:   []CleanSubOp{&TrimOp{}},
			input:    "  hello  ",
			expected: "hello",
		},
		{
			name:     "lower",
			subOps:   []CleanSubOp{&LowerOp{}},
			input:    "HELLO",
			expected: "hello",
		},
		{
			name:     "upper",
			subOps:   []CleanSubOp{&UpperOp{}},
			input:    "hello",
			expected: "HELLO",
		},
		{
			name:     "to-decimal",
			subOps:   []CleanSubOp{&ToDecimalOp{}},
			input:    "123.45",
			expected: "123.45",
		},
		{
			name:     "to-int",
			subOps:   []CleanSubOp{&ToIntOp{}},
			input:    "123.9",
			expected: "123",
		},
		{
			name:     "regex-replace",
			subOps:   []CleanSubOp{&RegexReplaceOp{Pattern: `\s+`, Replacement: " "}},
			input:    "hello   world",
			expected: "hello world",
		},
		{
			name:     "pipeline",
			subOps:   []CleanSubOp{&StripOp{Chars: "€"}, &TrimOp{}, &ReplaceOp{Old: ",", New: "."}, &ToDecimalOp{}},
			input:    "€ 123,45",
			expected: "123.45",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			op := &CleanOp{Column: "col", SubOps: tt.subOps}
			headers := []string{"col"}
			row := map[string]any{"col": tt.input}

			err := op.Apply(row, &headers)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if row["col"] != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, row["col"])
			}
		})
	}
}

func TestFilterPredicates(t *testing.T) {
	tests := []struct {
		name     string
		pred     Predicate
		row      map[string]any
		expected bool
	}{
		{
			name:     "nonempty true",
			pred:     &NotEmptyPred{Column: "col"},
			row:      map[string]any{"col": "value"},
			expected: true,
		},
		{
			name:     "nonempty false on empty string",
			pred:     &NotEmptyPred{Column: "col"},
			row:      map[string]any{"col": ""},
			expected: false,
		},
		{
			name:     "nonempty false on nil",
			pred:     &NotEmptyPred{Column: "col"},
			row:      map[string]any{"col": nil},
			expected: false,
		},
		{
			name:     "empty true",
			pred:     &EmptyPred{Column: "col"},
			row:      map[string]any{"col": ""},
			expected: true,
		},
		{
			name:     "empty false",
			pred:     &EmptyPred{Column: "col"},
			row:      map[string]any{"col": "value"},
			expected: false,
		},
		{
			name:     "eq true",
			pred:     &EqPred{Column: "col", Value: "test"},
			row:      map[string]any{"col": "test"},
			expected: true,
		},
		{
			name:     "eq false",
			pred:     &EqPred{Column: "col", Value: "test"},
			row:      map[string]any{"col": "other"},
			expected: false,
		},
		{
			name:     "ne true",
			pred:     &NePred{Column: "col", Value: "test"},
			row:      map[string]any{"col": "other"},
			expected: true,
		},
		{
			name:     "ne false",
			pred:     &NePred{Column: "col", Value: "test"},
			row:      map[string]any{"col": "test"},
			expected: false,
		},
		{
			name:     "gt true",
			pred:     &GtPred{Column: "col", Value: 10},
			row:      map[string]any{"col": float64(15)},
			expected: true,
		},
		{
			name:     "gt false",
			pred:     &GtPred{Column: "col", Value: 10},
			row:      map[string]any{"col": float64(5)},
			expected: false,
		},
		{
			name:     "lt true",
			pred:     &LtPred{Column: "col", Value: 10},
			row:      map[string]any{"col": float64(5)},
			expected: true,
		},
		{
			name:     "lt false",
			pred:     &LtPred{Column: "col", Value: 10},
			row:      map[string]any{"col": float64(15)},
			expected: false,
		},
		{
			name:     "ge true equal",
			pred:     &GePred{Column: "col", Value: 10},
			row:      map[string]any{"col": float64(10)},
			expected: true,
		},
		{
			name:     "ge true greater",
			pred:     &GePred{Column: "col", Value: 10},
			row:      map[string]any{"col": float64(15)},
			expected: true,
		},
		{
			name:     "ge false",
			pred:     &GePred{Column: "col", Value: 10},
			row:      map[string]any{"col": float64(5)},
			expected: false,
		},
		{
			name:     "le true equal",
			pred:     &LePred{Column: "col", Value: 10},
			row:      map[string]any{"col": float64(10)},
			expected: true,
		},
		{
			name:     "le true less",
			pred:     &LePred{Column: "col", Value: 10},
			row:      map[string]any{"col": float64(5)},
			expected: true,
		},
		{
			name:     "le false",
			pred:     &LePred{Column: "col", Value: 10},
			row:      map[string]any{"col": float64(15)},
			expected: false,
		},
		{
			name:     "matches true",
			pred:     &MatchesPred{Column: "col", Pattern: `^\d+$`},
			row:      map[string]any{"col": "123"},
			expected: true,
		},
		{
			name:     "matches false",
			pred:     &MatchesPred{Column: "col", Pattern: `^\d+$`},
			row:      map[string]any{"col": "abc"},
			expected: false,
		},
		{
			name:     "and true",
			pred:     &AndPred{Predicates: []Predicate{&NotEmptyPred{Column: "a"}, &NotEmptyPred{Column: "b"}}},
			row:      map[string]any{"a": "x", "b": "y"},
			expected: true,
		},
		{
			name:     "and false",
			pred:     &AndPred{Predicates: []Predicate{&NotEmptyPred{Column: "a"}, &NotEmptyPred{Column: "b"}}},
			row:      map[string]any{"a": "x", "b": ""},
			expected: false,
		},
		{
			name:     "or true",
			pred:     &OrPred{Predicates: []Predicate{&NotEmptyPred{Column: "a"}, &NotEmptyPred{Column: "b"}}},
			row:      map[string]any{"a": "", "b": "y"},
			expected: true,
		},
		{
			name:     "or false",
			pred:     &OrPred{Predicates: []Predicate{&NotEmptyPred{Column: "a"}, &NotEmptyPred{Column: "b"}}},
			row:      map[string]any{"a": "", "b": ""},
			expected: false,
		},
		{
			name:     "not true",
			pred:     &NotPred{Predicate: &NotEmptyPred{Column: "col"}},
			row:      map[string]any{"col": ""},
			expected: true,
		},
		{
			name:     "not false",
			pred:     &NotPred{Predicate: &NotEmptyPred{Column: "col"}},
			row:      map[string]any{"col": "x"},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := tt.pred.Evaluate(tt.row)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestParseDateOp(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		format       string
		replacements []struct{ Old, New string }
		expected     string
	}{
		{
			name:     "simple date",
			input:    "22 January 2026",
			format:   "2 January 2006",
			expected: "2026-01-22 00:00:00",
		},
		{
			name:   "dutch month replacement",
			input:  "22 januari 2026",
			format: "2 January 2006",
			replacements: []struct{ Old, New string }{
				{"januari", "January"},
			},
			expected: "2026-01-22 00:00:00",
		},
		{
			name:   "multiple replacements",
			input:  "15 maart 2025",
			format: "2 January 2006",
			replacements: []struct{ Old, New string }{
				{"januari", "January"},
				{"februari", "February"},
				{"maart", "March"},
			},
			expected: "2025-03-15 00:00:00",
		},
		{
			name:     "ISO format",
			input:    "2026-01-22",
			format:   "2006-01-02",
			expected: "2026-01-22 00:00:00",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			op := &ParseDateOp{
				Column:       "date",
				Format:       tt.format,
				Replacements: tt.replacements,
			}
			headers := []string{"date"}
			row := map[string]any{"date": tt.input}

			err := op.Apply(row, &headers)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if row["date"] != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, row["date"])
			}
		})
	}
}

func TestParseDateWithReplacementsDSL(t *testing.T) {
	input := `
transform *:
  "date" |> parse-date "2 January 2006" {
    "januari" => "January",
    "februari" => "February"
  }
`

	spec, err := ParseSpec(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(spec.Transformers) != 1 {
		t.Fatalf("expected 1 transformer, got %d", len(spec.Transformers))
	}

	transformer := spec.Transformers[0]
	if len(transformer.Operations) != 1 {
		t.Fatalf("expected 1 operation, got %d", len(transformer.Operations))
	}

	op, ok := transformer.Operations[0].(*ParseDateOp)
	if !ok {
		t.Fatalf("expected ParseDateOp, got %T", transformer.Operations[0])
	}

	if op.Column != "date" {
		t.Errorf("expected column 'date', got %q", op.Column)
	}

	if op.Format != "2 January 2006" {
		t.Errorf("expected format '2 January 2006', got %q", op.Format)
	}

	if len(op.Replacements) != 2 {
		t.Fatalf("expected 2 replacements, got %d", len(op.Replacements))
	}

	// Test applying to a row
	headers := []string{"date"}
	row := map[string]any{"date": "22 januari 2026"}

	keep, err := transformer.ApplyToRow(row, &headers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !keep {
		t.Error("expected row to be kept")
	}

	if row["date"] != "2026-01-22 00:00:00" {
		t.Errorf("expected '2026-01-22 00:00:00', got %q", row["date"])
	}
}

func TestGetTransformer(t *testing.T) {
	spec := &Spec{
		Transformers: []*Transformer{
			{Target: "*"},
			{Target: "Sheet1"},
			{Target: "Sheet2"},
		},
	}

	// Exact match
	if tr := spec.GetTransformer("Sheet1"); tr.Target != "Sheet1" {
		t.Error("expected Sheet1 transformer")
	}

	// Wildcard fallback
	if tr := spec.GetTransformer("Unknown"); tr.Target != "*" {
		t.Error("expected wildcard transformer")
	}

	// No wildcard, no match
	specNoWildcard := &Spec{
		Transformers: []*Transformer{
			{Target: "Sheet1"},
		},
	}
	if tr := specNoWildcard.GetTransformer("Unknown"); tr != nil {
		t.Error("expected nil transformer")
	}
}

// ============================================================================
// Integration Tests
// ============================================================================

func TestFullPipelineIntegration(t *testing.T) {
	input := `
transform "donations":
  "Datum" |> parse-date "2 January 2006" {
    "januari" => "January"
  } |> rename "date"
  "Bedrag" |> strip "€" |> trim |> replace "," "." |> to-decimal |> rename "amount"
  filter "amount" > 0
`

	spec, err := ParseSpec(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	transformer := spec.GetTransformer("donations")
	if transformer == nil {
		t.Fatal("expected transformer for 'donations'")
	}

	headers := []string{"Datum", "Bedrag"}
	row := map[string]any{
		"Datum":  "22 januari 2026",
		"Bedrag": "€ 123,45",
	}

	keep, err := transformer.ApplyToRow(row, &headers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !keep {
		t.Error("expected row to be kept")
	}

	// Check headers were renamed
	if headers[0] != "date" {
		t.Errorf("expected header 'date', got %q", headers[0])
	}

	if headers[1] != "amount" {
		t.Errorf("expected header 'amount', got %q", headers[1])
	}

	// Check values were transformed
	if row["date"] != "2026-01-22 00:00:00" {
		t.Errorf("expected date '2026-01-22 00:00:00', got %v", row["date"])
	}

	if row["amount"] != "123.45" {
		t.Errorf("expected amount '123.45', got %v", row["amount"])
	}
}

func TestFilteredOutRow(t *testing.T) {
	input := `
transform "test":
  "amount" |> to-decimal
  filter "amount" > 100
`

	spec, err := ParseSpec(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	transformer := spec.GetTransformer("test")
	headers := []string{"amount"}
	row := map[string]any{"amount": "50"}

	keep, err := transformer.ApplyToRow(row, &headers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if keep {
		t.Error("expected row to be filtered out")
	}
}

func TestMultilinePipeline(t *testing.T) {
	input := `transform "test":
  "col" |>
    strip "€" |>
    replace "," "." |>
    to-decimal |>
    rename "amount"
`

	blocks, err := ParseFile(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	pipeline := blocks[0].Statements[0].(*Pipeline)
	if len(pipeline.Ops) != 4 {
		t.Errorf("expected 4 ops, got %d", len(pipeline.Ops))
	}
}

func TestCommentsInSpec(t *testing.T) {
	input := `
# This is a comment
transform "test":
  # Another comment
  "col" |> trim  # Inline comments not supported, but this line should work
`

	_, err := ParseSpec(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// ============================================================================
// Locale Shortcut Tests
// ============================================================================

func TestParserParseDateWithLocale(t *testing.T) {
	input := `transform "test":
  "Datum" |> parse-date "2 January 2006" :dutch |> rename "date"
`

	blocks, err := ParseFile(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	pipeline := blocks[0].Statements[0].(*Pipeline)
	if len(pipeline.Ops) != 2 {
		t.Fatalf("expected 2 ops, got %d", len(pipeline.Ops))
	}

	parseDate, ok := pipeline.Ops[0].(*ParseDatePipeOp)
	if !ok {
		t.Fatalf("expected ParseDatePipeOp, got %T", pipeline.Ops[0])
	}

	if parseDate.Format != "2 January 2006" {
		t.Errorf("expected format '2 January 2006', got %q", parseDate.Format)
	}

	if parseDate.Locale != "dutch" {
		t.Errorf("expected locale 'dutch', got %q", parseDate.Locale)
	}

	// Should have all 12 Dutch month replacements
	if len(parseDate.Replacements) != 12 {
		t.Fatalf("expected 12 replacements for Dutch locale, got %d", len(parseDate.Replacements))
	}

	// Check first and last replacements
	if parseDate.Replacements[0].Old != "januari" || parseDate.Replacements[0].New != "January" {
		t.Errorf("expected first replacement januari->January, got %s->%s",
			parseDate.Replacements[0].Old, parseDate.Replacements[0].New)
	}

	if parseDate.Replacements[11].Old != "december" || parseDate.Replacements[11].New != "December" {
		t.Errorf("expected last replacement december->December, got %s->%s",
			parseDate.Replacements[11].Old, parseDate.Replacements[11].New)
	}
}

func TestParserParseDateUnknownLocale(t *testing.T) {
	input := `transform "test":
  "Datum" |> parse-date "2 January 2006" :german
`

	_, err := ParseFile(input)
	if err == nil {
		t.Fatal("expected error for unknown locale, got nil")
	}

	errMsg := err.Error()
	if !strings.Contains(errMsg, "unknown locale") {
		t.Errorf("expected error message to contain 'unknown locale', got: %s", errMsg)
	}

	if !strings.Contains(errMsg, ":german") {
		t.Errorf("expected error message to contain ':german', got: %s", errMsg)
	}

	if !strings.Contains(errMsg, "dutch") {
		t.Errorf("expected error message to list available locales, got: %s", errMsg)
	}
}

func TestParseDateWithLocaleDSL(t *testing.T) {
	input := `
transform *:
  "date" |> parse-date "2 January 2006" :dutch
`

	spec, err := ParseSpec(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	transformer := spec.GetTransformer("test")
	if transformer == nil {
		t.Fatal("expected transformer")
	}

	// Test applying to a row with Dutch date
	headers := []string{"date"}
	row := map[string]any{"date": "22 januari 2026"}

	keep, err := transformer.ApplyToRow(row, &headers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !keep {
		t.Error("expected row to be kept")
	}

	if row["date"] != "2026-01-22 00:00:00" {
		t.Errorf("expected '2026-01-22 00:00:00', got %q", row["date"])
	}
}

func TestParseDateWithLocaleAllMonths(t *testing.T) {
	input := `
transform *:
  "date" |> parse-date "2 January 2006" :dutch
`

	spec, err := ParseSpec(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	transformer := spec.GetTransformer("test")

	tests := []struct {
		input    string
		expected string
	}{
		{"1 januari 2026", "2026-01-01 00:00:00"},
		{"15 februari 2026", "2026-02-15 00:00:00"},
		{"22 maart 2026", "2026-03-22 00:00:00"},
		{"30 april 2026", "2026-04-30 00:00:00"},
		{"5 mei 2026", "2026-05-05 00:00:00"},
		{"10 juni 2026", "2026-06-10 00:00:00"},
		{"4 juli 2026", "2026-07-04 00:00:00"},
		{"15 augustus 2026", "2026-08-15 00:00:00"},
		{"21 september 2026", "2026-09-21 00:00:00"},
		{"31 oktober 2026", "2026-10-31 00:00:00"},
		{"11 november 2026", "2026-11-11 00:00:00"},
		{"25 december 2026", "2026-12-25 00:00:00"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			headers := []string{"date"}
			row := map[string]any{"date": tt.input}

			_, err := transformer.ApplyToRow(row, &headers)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if row["date"] != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, row["date"])
			}
		})
	}
}
