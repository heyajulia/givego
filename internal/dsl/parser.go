package dsl

import (
	"fmt"
	"strconv"
)

// AST Node Types

// Stmt represents a statement in the AST
type Stmt interface {
	stmtNode()
	Line() int
	Column() int
}

// TransformBlock represents a transform block
type TransformBlock struct {
	Target          string
	Statements      []Stmt
	LeadingComments []string
	line            int
	column          int
}

func (t *TransformBlock) stmtNode()   {}
func (t *TransformBlock) Line() int   { return t.line }
func (t *TransformBlock) Column() int { return t.column }

// Pipeline represents a column transformation pipeline
type Pipeline struct {
	ColumnName      string
	Ops             []PipelineOp
	LeadingComments []string
	line            int
	col             int
}

func (p *Pipeline) stmtNode()   {}
func (p *Pipeline) Line() int   { return p.line }
func (p *Pipeline) Column() int { return p.col }

// DropStmt represents a drop statement
type DropStmt struct {
	Columns         []string
	LeadingComments []string
	line            int
	column          int
}

func (d *DropStmt) stmtNode()   {}
func (d *DropStmt) Line() int   { return d.line }
func (d *DropStmt) Column() int { return d.column }

// KeepStmt represents a keep statement
type KeepStmt struct {
	Columns         []string
	LeadingComments []string
	line            int
	column          int
}

func (k *KeepStmt) stmtNode()   {}
func (k *KeepStmt) Line() int   { return k.line }
func (k *KeepStmt) Column() int { return k.column }

// FilterStmt represents a filter statement
type FilterStmt struct {
	Predicate       PredicateExpr
	LeadingComments []string
	line            int
	column          int
}

func (f *FilterStmt) stmtNode()   {}
func (f *FilterStmt) Line() int   { return f.line }
func (f *FilterStmt) Column() int { return f.column }

// PipelineOp represents an operation in a pipeline
type PipelineOp interface {
	pipelineOpNode()
	Line() int
	Column() int
}

// StripPipeOp represents strip operation
type StripPipeOp struct {
	Chars  string
	line   int
	column int
}

func (s *StripPipeOp) pipelineOpNode() {}
func (s *StripPipeOp) Line() int       { return s.line }
func (s *StripPipeOp) Column() int     { return s.column }

// ReplacePipeOp represents replace operation
type ReplacePipeOp struct {
	Old    string
	New    string
	line   int
	column int
}

func (r *ReplacePipeOp) pipelineOpNode() {}
func (r *ReplacePipeOp) Line() int       { return r.line }
func (r *ReplacePipeOp) Column() int     { return r.column }

// TrimPipeOp represents trim operation
type TrimPipeOp struct {
	line   int
	column int
}

func (t *TrimPipeOp) pipelineOpNode() {}
func (t *TrimPipeOp) Line() int       { return t.line }
func (t *TrimPipeOp) Column() int     { return t.column }

// LowerPipeOp represents lower operation
type LowerPipeOp struct {
	line   int
	column int
}

func (l *LowerPipeOp) pipelineOpNode() {}
func (l *LowerPipeOp) Line() int       { return l.line }
func (l *LowerPipeOp) Column() int     { return l.column }

// UpperPipeOp represents upper operation
type UpperPipeOp struct {
	line   int
	column int
}

func (u *UpperPipeOp) pipelineOpNode() {}
func (u *UpperPipeOp) Line() int       { return u.line }
func (u *UpperPipeOp) Column() int     { return u.column }

// ToDecimalPipeOp represents to-decimal operation
type ToDecimalPipeOp struct {
	line   int
	column int
}

func (t *ToDecimalPipeOp) pipelineOpNode() {}
func (t *ToDecimalPipeOp) Line() int       { return t.line }
func (t *ToDecimalPipeOp) Column() int     { return t.column }

// ToIntPipeOp represents to-int operation
type ToIntPipeOp struct {
	line   int
	column int
}

func (t *ToIntPipeOp) pipelineOpNode() {}
func (t *ToIntPipeOp) Line() int       { return t.line }
func (t *ToIntPipeOp) Column() int     { return t.column }

// ToTextPipeOp represents to-text operation
type ToTextPipeOp struct {
	line   int
	column int
}

func (t *ToTextPipeOp) pipelineOpNode() {}
func (t *ToTextPipeOp) Line() int       { return t.line }
func (t *ToTextPipeOp) Column() int     { return t.column }

// RegexReplacePipeOp represents regex-replace operation
type RegexReplacePipeOp struct {
	Pattern     string
	Replacement string
	line        int
	column      int
}

func (r *RegexReplacePipeOp) pipelineOpNode() {}
func (r *RegexReplacePipeOp) Line() int       { return r.line }
func (r *RegexReplacePipeOp) Column() int     { return r.column }

// Replacement represents a single old -> new string replacement
type Replacement struct {
	Old string
	New string
}

// ParseDatePipeOp represents parse-date operation
type ParseDatePipeOp struct {
	Format       string
	Replacements []Replacement
	Locale       string // If set, replacements came from a locale shortcut (e.g., "dutch")
	line         int
	column       int
}

func (p *ParseDatePipeOp) pipelineOpNode() {}
func (p *ParseDatePipeOp) Line() int       { return p.line }
func (p *ParseDatePipeOp) Column() int     { return p.column }

// RenamePipeOp represents rename operation (terminal)
type RenamePipeOp struct {
	NewName string
	line    int
	column  int
}

func (r *RenamePipeOp) pipelineOpNode() {}
func (r *RenamePipeOp) Line() int       { return r.line }
func (r *RenamePipeOp) Column() int     { return r.column }

// DefaultPipeOp represents default operation
type DefaultPipeOp struct {
	Value  any
	line   int
	column int
}

func (d *DefaultPipeOp) pipelineOpNode() {}
func (d *DefaultPipeOp) Line() int       { return d.line }
func (d *DefaultPipeOp) Column() int     { return d.column }

// PredicateExpr represents a predicate expression
type PredicateExpr interface {
	predicateExprNode()
	Line() int
	Column() int
}

// ColumnPredExpr represents a column-based predicate (e.g., "col" is nonempty)
type ColumnPredExpr struct {
	ColumnName string
	Operator   string // "is", "==", "!=", ">", "<", ">=", "<=", "matches"
	Value      any    // the value to compare against (or predicate type for "is")
	line       int
	col        int
}

func (c *ColumnPredExpr) predicateExprNode() {}
func (c *ColumnPredExpr) Line() int          { return c.line }
func (c *ColumnPredExpr) Column() int        { return c.col }

// AndPredExpr represents AND of predicates
type AndPredExpr struct {
	Left   PredicateExpr
	Right  PredicateExpr
	line   int
	column int
}

func (a *AndPredExpr) predicateExprNode() {}
func (a *AndPredExpr) Line() int          { return a.line }
func (a *AndPredExpr) Column() int        { return a.column }

// OrPredExpr represents OR of predicates
type OrPredExpr struct {
	Left   PredicateExpr
	Right  PredicateExpr
	line   int
	column int
}

func (o *OrPredExpr) predicateExprNode() {}
func (o *OrPredExpr) Line() int          { return o.line }
func (o *OrPredExpr) Column() int        { return o.column }

// NotPredExpr represents NOT of a predicate
type NotPredExpr struct {
	Predicate PredicateExpr
	line      int
	column    int
}

func (n *NotPredExpr) predicateExprNode() {}
func (n *NotPredExpr) Line() int          { return n.line }
func (n *NotPredExpr) Column() int        { return n.column }

// ParseError represents a parsing error with location
type ParseError struct {
	Message string
	Line    int
	Column  int
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("line %d, column %d: %s", e.Line, e.Column, e.Message)
}

// Parser parses tokens into an AST
type Parser struct {
	lexer           *Lexer
	current         Token
	pendingComments []string
}

// NewParser creates a new parser for the given input
func NewParser(input string) *Parser {
	return &Parser{
		lexer: NewLexer(input),
	}
}

// NewParserWithComments creates a new parser that preserves comments
func NewParserWithComments(input string) *Parser {
	return &Parser{
		lexer: NewLexerWithComments(input),
	}
}

func (p *Parser) advance() error {
	for {
		tok, err := p.lexer.NextToken()
		if err != nil {
			return err
		}

		if tok.Type == TokenComment {
			p.pendingComments = append(p.pendingComments, tok.Value)
			continue
		}

		p.current = tok

		return nil
	}
}

// collectComments returns and clears any pending comments
func (p *Parser) collectComments() []string {
	if len(p.pendingComments) == 0 {
		return nil
	}

	comments := p.pendingComments
	p.pendingComments = nil

	return comments
}

func (p *Parser) expect(tokenType TokenType) error {
	if p.current.Type != tokenType {
		return &ParseError{
			Message: fmt.Sprintf("expected %s, got %s", tokenType, p.current.Type),
			Line:    p.current.Line,
			Column:  p.current.Column,
		}
	}

	return p.advance()
}

// skipNewlinesAndDedents skips newlines and extra dedents at the top level
func (p *Parser) skipNewlinesAndDedents() error {
	for p.current.Type == TokenNewline || p.current.Type == TokenDedent {
		if err := p.advance(); err != nil {
			return err
		}
	}

	return nil
}

// Parse parses the input and returns a list of transform blocks
func (p *Parser) Parse() ([]*TransformBlock, error) {
	if err := p.advance(); err != nil {
		return nil, err
	}

	if err := p.skipNewlinesAndDedents(); err != nil {
		return nil, err
	}

	var blocks []*TransformBlock

	for p.current.Type != TokenEOF {
		block, err := p.parseTransformBlock()
		if err != nil {
			return nil, err
		}

		blocks = append(blocks, block)

		if err := p.skipNewlinesAndDedents(); err != nil {
			return nil, err
		}
	}

	return blocks, nil
}

func (p *Parser) parseTransformBlock() (*TransformBlock, error) {
	comments := p.collectComments()

	if p.current.Type != TokenTransform {
		return nil, &ParseError{
			Message: "expected 'transform'",
			Line:    p.current.Line,
			Column:  p.current.Column,
		}
	}

	block := &TransformBlock{
		line:            p.current.Line,
		column:          p.current.Column,
		LeadingComments: comments,
	}

	if err := p.advance(); err != nil {
		return nil, err
	}

	// Parse target (string or *)
	switch p.current.Type {
	case TokenString:
		block.Target = p.current.Value
		if err := p.advance(); err != nil {
			return nil, err
		}
	case TokenStar:
		block.Target = "*"

		if err := p.advance(); err != nil {
			return nil, err
		}
	default:
		return nil, &ParseError{
			Message: "expected sheet name (string) or *",
			Line:    p.current.Line,
			Column:  p.current.Column,
		}
	}

	// Expect colon
	if err := p.expect(TokenColon); err != nil {
		return nil, err
	}

	// Expect newline and indent
	if err := p.expect(TokenNewline); err != nil {
		return nil, err
	}

	if err := p.expect(TokenIndent); err != nil {
		return nil, err
	}

	// Parse statements until dedent
	for p.current.Type != TokenDedent && p.current.Type != TokenEOF {
		if p.current.Type == TokenNewline {
			if err := p.advance(); err != nil {
				return nil, err
			}

			continue
		}

		stmt, err := p.parseStatement()
		if err != nil {
			return nil, err
		}

		block.Statements = append(block.Statements, stmt)
	}

	if p.current.Type == TokenDedent {
		if err := p.advance(); err != nil {
			return nil, err
		}
	}

	return block, nil
}

func (p *Parser) parseStatement() (Stmt, error) {
	comments := p.collectComments()

	switch p.current.Type {
	case TokenString:
		return p.parsePipelineWithComments(comments)
	case TokenDrop:
		return p.parseDropStmtWithComments(comments)
	case TokenKeep:
		return p.parseKeepStmtWithComments(comments)
	case TokenFilter:
		return p.parseFilterStmtWithComments(comments)
	default:
		return nil, &ParseError{
			Message: fmt.Sprintf("expected statement (pipeline, drop, keep, or filter), got %s", p.current.Type),
			Line:    p.current.Line,
			Column:  p.current.Column,
		}
	}
}

func (p *Parser) parsePipelineWithComments(comments []string) (*Pipeline, error) {
	pipeline := &Pipeline{
		line:            p.current.Line,
		col:             p.current.Column,
		ColumnName:      p.current.Value,
		LeadingComments: comments,
	}

	if err := p.advance(); err != nil {
		return nil, err
	}

	// Track if we consumed an indent for continuation
	consumedContinuationIndent := false

	// Parse pipeline operations
	for p.current.Type == TokenPipe {
		if err := p.advance(); err != nil {
			return nil, err
		}

		// Handle multi-line pipelines (newline after |>)
		if p.current.Type == TokenNewline {
			if err := p.advance(); err != nil {
				return nil, err
			}
			// Skip additional indentation for continuation
			if p.current.Type == TokenIndent {
				consumedContinuationIndent = true

				if err := p.advance(); err != nil {
					return nil, err
				}
			}
		}

		op, err := p.parsePipelineOp()
		if err != nil {
			return nil, err
		}

		pipeline.Ops = append(pipeline.Ops, op)
	}

	// Skip newline at end of pipeline
	if p.current.Type == TokenNewline {
		if err := p.advance(); err != nil {
			return nil, err
		}
	}

	// Consume matching dedent if we consumed an indent for continuation
	if consumedContinuationIndent && p.current.Type == TokenDedent {
		if err := p.advance(); err != nil {
			return nil, err
		}
	}

	return pipeline, nil
}

func (p *Parser) parsePipelineOp() (PipelineOp, error) {
	if p.current.Type != TokenIdent {
		return nil, &ParseError{
			Message: fmt.Sprintf("expected operation name, got %s", p.current.Type),
			Line:    p.current.Line,
			Column:  p.current.Column,
		}
	}

	opName := p.current.Value
	opLine := p.current.Line
	opColumn := p.current.Column

	if err := p.advance(); err != nil {
		return nil, err
	}

	switch opName {
	case "strip":
		if p.current.Type != TokenString {
			return nil, &ParseError{
				Message: "strip requires a string argument",
				Line:    p.current.Line,
				Column:  p.current.Column,
			}
		}

		chars := p.current.Value
		if err := p.advance(); err != nil {
			return nil, err
		}

		return &StripPipeOp{Chars: chars, line: opLine, column: opColumn}, nil

	case "replace":
		if p.current.Type != TokenString {
			return nil, &ParseError{
				Message: "replace requires two string arguments",
				Line:    p.current.Line,
				Column:  p.current.Column,
			}
		}

		old := p.current.Value
		if err := p.advance(); err != nil {
			return nil, err
		}

		if p.current.Type != TokenString {
			return nil, &ParseError{
				Message: "replace requires two string arguments",
				Line:    p.current.Line,
				Column:  p.current.Column,
			}
		}

		new := p.current.Value
		if err := p.advance(); err != nil {
			return nil, err
		}

		return &ReplacePipeOp{Old: old, New: new, line: opLine, column: opColumn}, nil

	case "trim":
		return &TrimPipeOp{line: opLine, column: opColumn}, nil

	case "lower":
		return &LowerPipeOp{line: opLine, column: opColumn}, nil

	case "upper":
		return &UpperPipeOp{line: opLine, column: opColumn}, nil

	case "to-decimal":
		return &ToDecimalPipeOp{line: opLine, column: opColumn}, nil

	case "to-int":
		return &ToIntPipeOp{line: opLine, column: opColumn}, nil

	case "to-text":
		return &ToTextPipeOp{line: opLine, column: opColumn}, nil

	case "regex-replace":
		if p.current.Type != TokenString {
			return nil, &ParseError{
				Message: "regex-replace requires two string arguments",
				Line:    p.current.Line,
				Column:  p.current.Column,
			}
		}

		pattern := p.current.Value
		if err := p.advance(); err != nil {
			return nil, err
		}

		if p.current.Type != TokenString {
			return nil, &ParseError{
				Message: "regex-replace requires two string arguments",
				Line:    p.current.Line,
				Column:  p.current.Column,
			}
		}

		replacement := p.current.Value
		if err := p.advance(); err != nil {
			return nil, err
		}

		return &RegexReplacePipeOp{Pattern: pattern, Replacement: replacement, line: opLine, column: opColumn}, nil

	case "parse-date":
		if p.current.Type != TokenString {
			return nil, &ParseError{
				Message: "parse-date requires a format string argument",
				Line:    p.current.Line,
				Column:  p.current.Column,
			}
		}

		format := p.current.Value
		if err := p.advance(); err != nil {
			return nil, err
		}

		// Check for locale shortcut (:dutch) or explicit replacement block { }
		var (
			replacements []Replacement
			locale       string
		)

		if p.current.Type == TokenColon {
			// Locale shortcut: parse-date "format" :dutch
			if err := p.advance(); err != nil {
				return nil, err
			}

			if p.current.Type != TokenIdent {
				return nil, &ParseError{
					Message: "expected locale name after ':'",
					Line:    p.current.Line,
					Column:  p.current.Column,
				}
			}

			locale = p.current.Value

			localeReplacements, err := GetLocaleReplacements(locale)
			if err != nil {
				return nil, &ParseError{
					Message: err.Error(),
					Line:    p.current.Line,
					Column:  p.current.Column,
				}
			}

			replacements = localeReplacements

			if err := p.advance(); err != nil {
				return nil, err
			}
		} else if p.current.Type == TokenLBrace {
			// Explicit replacement block
			if err := p.advance(); err != nil {
				return nil, err
			}

			// Skip newline after {
			if p.current.Type == TokenNewline {
				if err := p.advance(); err != nil {
					return nil, err
				}
			}
			// Skip indent
			if p.current.Type == TokenIndent {
				if err := p.advance(); err != nil {
					return nil, err
				}
			}

			for p.current.Type != TokenRBrace {
				if p.current.Type == TokenNewline {
					if err := p.advance(); err != nil {
						return nil, err
					}

					continue
				}

				if p.current.Type == TokenDedent {
					if err := p.advance(); err != nil {
						return nil, err
					}

					continue
				}

				if p.current.Type != TokenString {
					return nil, &ParseError{
						Message: "expected string in replacement block",
						Line:    p.current.Line,
						Column:  p.current.Column,
					}
				}

				old := p.current.Value
				if err := p.advance(); err != nil {
					return nil, err
				}

				if err := p.expect(TokenArrow); err != nil {
					return nil, err
				}

				if p.current.Type != TokenString {
					return nil, &ParseError{
						Message: "expected string after =>",
						Line:    p.current.Line,
						Column:  p.current.Column,
					}
				}

				newVal := p.current.Value
				if err := p.advance(); err != nil {
					return nil, err
				}

				replacements = append(replacements, Replacement{Old: old, New: newVal})

				// Skip comma if present
				if p.current.Type == TokenComma {
					if err := p.advance(); err != nil {
						return nil, err
					}
				}
			}

			if err := p.advance(); err != nil { // consume }
				return nil, err
			}
		}

		return &ParseDatePipeOp{Format: format, Replacements: replacements, Locale: locale, line: opLine, column: opColumn}, nil

	case "rename":
		if p.current.Type != TokenString {
			return nil, &ParseError{
				Message: "rename requires a string argument",
				Line:    p.current.Line,
				Column:  p.current.Column,
			}
		}

		newName := p.current.Value
		if err := p.advance(); err != nil {
			return nil, err
		}

		return &RenamePipeOp{NewName: newName, line: opLine, column: opColumn}, nil

	case "default":
		value, err := p.parseValue()
		if err != nil {
			return nil, err
		}

		return &DefaultPipeOp{Value: value, line: opLine, column: opColumn}, nil

	default:
		return nil, &ParseError{
			Message: fmt.Sprintf("unknown operation: %s", opName),
			Line:    opLine,
			Column:  opColumn,
		}
	}
}

func (p *Parser) parseValue() (any, error) {
	switch p.current.Type {
	case TokenString:
		val := p.current.Value
		if err := p.advance(); err != nil {
			return nil, err
		}

		return val, nil
	case TokenNumber:
		val, err := strconv.ParseFloat(p.current.Value, 64)
		if err != nil {
			return nil, &ParseError{
				Message: fmt.Sprintf("invalid number: %s", p.current.Value),
				Line:    p.current.Line,
				Column:  p.current.Column,
			}
		}

		if err := p.advance(); err != nil {
			return nil, err
		}

		return val, nil
	default:
		return nil, &ParseError{
			Message: "expected value (string or number)",
			Line:    p.current.Line,
			Column:  p.current.Column,
		}
	}
}

func (p *Parser) parseDropStmtWithComments(comments []string) (*DropStmt, error) {
	stmt := &DropStmt{
		line:            p.current.Line,
		column:          p.current.Column,
		LeadingComments: comments,
	}

	if err := p.advance(); err != nil { // consume 'drop'
		return nil, err
	}

	// Parse comma-separated column list
	for {
		if p.current.Type != TokenString {
			return nil, &ParseError{
				Message: "expected column name (string)",
				Line:    p.current.Line,
				Column:  p.current.Column,
			}
		}

		stmt.Columns = append(stmt.Columns, p.current.Value)
		if err := p.advance(); err != nil {
			return nil, err
		}

		if p.current.Type != TokenComma {
			break
		}

		if err := p.advance(); err != nil { // consume comma
			return nil, err
		}
	}

	// Skip newline
	if p.current.Type == TokenNewline {
		if err := p.advance(); err != nil {
			return nil, err
		}
	}

	return stmt, nil
}

func (p *Parser) parseKeepStmtWithComments(comments []string) (*KeepStmt, error) {
	stmt := &KeepStmt{
		line:            p.current.Line,
		column:          p.current.Column,
		LeadingComments: comments,
	}

	if err := p.advance(); err != nil { // consume 'keep'
		return nil, err
	}

	// Parse comma-separated column list
	for {
		if p.current.Type != TokenString {
			return nil, &ParseError{
				Message: "expected column name (string)",
				Line:    p.current.Line,
				Column:  p.current.Column,
			}
		}

		stmt.Columns = append(stmt.Columns, p.current.Value)
		if err := p.advance(); err != nil {
			return nil, err
		}

		if p.current.Type != TokenComma {
			break
		}

		if err := p.advance(); err != nil { // consume comma
			return nil, err
		}
	}

	// Skip newline
	if p.current.Type == TokenNewline {
		if err := p.advance(); err != nil {
			return nil, err
		}
	}

	return stmt, nil
}

func (p *Parser) parseFilterStmtWithComments(comments []string) (*FilterStmt, error) {
	stmt := &FilterStmt{
		line:            p.current.Line,
		column:          p.current.Column,
		LeadingComments: comments,
	}

	if err := p.advance(); err != nil { // consume 'filter'
		return nil, err
	}

	pred, err := p.parsePredicateExpr()
	if err != nil {
		return nil, err
	}

	stmt.Predicate = pred

	// Skip newline
	if p.current.Type == TokenNewline {
		if err := p.advance(); err != nil {
			return nil, err
		}
	}

	return stmt, nil
}

// Predicate parsing with operator precedence:
// 'or' has lowest precedence, then 'and', then 'not', then atoms

func (p *Parser) parsePredicateExpr() (PredicateExpr, error) {
	return p.parseOrExpr()
}

func (p *Parser) parseOrExpr() (PredicateExpr, error) {
	left, err := p.parseAndExpr()
	if err != nil {
		return nil, err
	}

	for p.current.Type == TokenOr {
		opLine := p.current.Line

		opColumn := p.current.Column
		if err := p.advance(); err != nil {
			return nil, err
		}

		right, err := p.parseAndExpr()
		if err != nil {
			return nil, err
		}

		left = &OrPredExpr{Left: left, Right: right, line: opLine, column: opColumn}
	}

	return left, nil
}

func (p *Parser) parseAndExpr() (PredicateExpr, error) {
	left, err := p.parseNotExpr()
	if err != nil {
		return nil, err
	}

	for p.current.Type == TokenAnd {
		opLine := p.current.Line

		opColumn := p.current.Column
		if err := p.advance(); err != nil {
			return nil, err
		}

		right, err := p.parseNotExpr()
		if err != nil {
			return nil, err
		}

		left = &AndPredExpr{Left: left, Right: right, line: opLine, column: opColumn}
	}

	return left, nil
}

func (p *Parser) parseNotExpr() (PredicateExpr, error) {
	if p.current.Type == TokenNot {
		notLine := p.current.Line

		notColumn := p.current.Column
		if err := p.advance(); err != nil {
			return nil, err
		}

		pred, err := p.parseNotExpr()
		if err != nil {
			return nil, err
		}

		return &NotPredExpr{Predicate: pred, line: notLine, column: notColumn}, nil
	}

	return p.parseAtomPredExpr()
}

func (p *Parser) parseAtomPredExpr() (PredicateExpr, error) {
	// Handle parenthesized expressions
	if p.current.Type == TokenLParen {
		if err := p.advance(); err != nil {
			return nil, err
		}

		pred, err := p.parsePredicateExpr()
		if err != nil {
			return nil, err
		}

		if err := p.expect(TokenRParen); err != nil {
			return nil, err
		}

		return pred, nil
	}

	// Column-based predicate: "column" operator value
	if p.current.Type != TokenString {
		return nil, &ParseError{
			Message: "expected column name (string) in filter predicate",
			Line:    p.current.Line,
			Column:  p.current.Column,
		}
	}

	colName := p.current.Value
	colLine := p.current.Line
	colColumn := p.current.Column

	if err := p.advance(); err != nil {
		return nil, err
	}

	// Determine operator
	var operator string

	switch p.current.Type {
	case TokenIs:
		operator = "is"

		if err := p.advance(); err != nil {
			return nil, err
		}
		// "is" can be followed by "empty" or "nonempty"
		switch p.current.Type {
		case TokenEmpty:
			if err := p.advance(); err != nil {
				return nil, err
			}

			return &ColumnPredExpr{
				ColumnName: colName,
				Operator:   "is",
				Value:      "empty",
				line:       colLine,
				col:        colColumn,
			}, nil
		case TokenNotEmpty:
			if err := p.advance(); err != nil {
				return nil, err
			}

			return &ColumnPredExpr{
				ColumnName: colName,
				Operator:   "is",
				Value:      "nonempty",
				line:       colLine,
				col:        colColumn,
			}, nil
		default:
			return nil, &ParseError{
				Message: "expected 'empty' or 'nonempty' after 'is'",
				Line:    p.current.Line,
				Column:  p.current.Column,
			}
		}

	case TokenEq:
		operator = "=="
	case TokenNe:
		operator = "!="
	case TokenGt:
		operator = ">"
	case TokenLt:
		operator = "<"
	case TokenGe:
		operator = ">="
	case TokenLe:
		operator = "<="
	case TokenMatches:
		operator = "matches"
	default:
		return nil, &ParseError{
			Message: fmt.Sprintf("expected comparison operator, got %s", p.current.Type),
			Line:    p.current.Line,
			Column:  p.current.Column,
		}
	}

	if err := p.advance(); err != nil {
		return nil, err
	}

	// Parse value
	value, err := p.parseValue()
	if err != nil {
		return nil, err
	}

	return &ColumnPredExpr{
		ColumnName: colName,
		Operator:   operator,
		Value:      value,
		line:       colLine,
		col:        colColumn,
	}, nil
}

// ParseFile is a convenience function that parses a complete file
func ParseFile(input string) ([]*TransformBlock, error) {
	parser := NewParser(input)
	return parser.Parse()
}
