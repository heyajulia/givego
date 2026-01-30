package dsl

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// TokenType represents the type of a lexical token
type TokenType int

const (
	TokenEOF TokenType = iota
	TokenNewline
	TokenIndent
	TokenDedent
	TokenString
	TokenNumber
	TokenIdent
	TokenPipe    // |>
	TokenColon   // :
	TokenComma   // ,
	TokenLBrace  // {
	TokenRBrace  // }
	TokenLParen  // (
	TokenRParen  // )
	TokenArrow   // =>
	TokenEq      // ==
	TokenNe      // !=
	TokenGt      // >
	TokenLt      // <
	TokenGe      // >=
	TokenLe      // <=
	TokenStar    // *
	TokenComment // # comment
	// Keywords
	TokenTransform
	TokenFilter
	TokenDrop
	TokenKeep
	TokenAnd
	TokenOr
	TokenNot
	TokenIs
	TokenEmpty
	TokenNotEmpty
	TokenMatches
)

func (t TokenType) String() string {
	switch t {
	case TokenEOF:
		return "EOF"
	case TokenNewline:
		return "NEWLINE"
	case TokenIndent:
		return "INDENT"
	case TokenDedent:
		return "DEDENT"
	case TokenString:
		return "STRING"
	case TokenNumber:
		return "NUMBER"
	case TokenIdent:
		return "IDENT"
	case TokenPipe:
		return "PIPE"
	case TokenColon:
		return "COLON"
	case TokenComma:
		return "COMMA"
	case TokenLBrace:
		return "LBRACE"
	case TokenRBrace:
		return "RBRACE"
	case TokenLParen:
		return "LPAREN"
	case TokenRParen:
		return "RPAREN"
	case TokenArrow:
		return "ARROW"
	case TokenEq:
		return "EQ"
	case TokenNe:
		return "NE"
	case TokenGt:
		return "GT"
	case TokenLt:
		return "LT"
	case TokenGe:
		return "GE"
	case TokenLe:
		return "LE"
	case TokenStar:
		return "STAR"
	case TokenComment:
		return "COMMENT"
	case TokenTransform:
		return "TRANSFORM"
	case TokenFilter:
		return "FILTER"
	case TokenDrop:
		return "DROP"
	case TokenKeep:
		return "KEEP"
	case TokenAnd:
		return "AND"
	case TokenOr:
		return "OR"
	case TokenNot:
		return "NOT"
	case TokenIs:
		return "IS"
	case TokenEmpty:
		return "EMPTY"
	case TokenNotEmpty:
		return "NOT-EMPTY"
	case TokenMatches:
		return "MATCHES"
	default:
		return "UNKNOWN"
	}
}

// Token represents a lexical token
type Token struct {
	Type   TokenType
	Value  string
	Line   int
	Column int
}

// Lexer tokenizes DSL input
type Lexer struct {
	input            string
	pos              int
	line             int
	column           int
	indentStack      []int
	pendingDedents   int
	pendingIndent    bool
	newIndent        int
	PreserveComments bool
	pendingComments  []Token
}

// NewLexer creates a new lexer for the given input
func NewLexer(input string) *Lexer {
	return &Lexer{
		input:       input,
		pos:         0,
		line:        1,
		column:      1,
		indentStack: []int{0},
	}
}

// NewLexerWithComments creates a new lexer that preserves comments
func NewLexerWithComments(input string) *Lexer {
	return &Lexer{
		input:            input,
		pos:              0,
		line:             1,
		column:           1,
		indentStack:      []int{0},
		PreserveComments: true,
	}
}

// LexError represents a lexing error with location
type LexError struct {
	Message string
	Line    int
	Column  int
}

func (e *LexError) Error() string {
	return fmt.Sprintf("line %d, column %d: %s", e.Line, e.Column, e.Message)
}

func (l *Lexer) peek() rune {
	if l.pos >= len(l.input) {
		return 0
	}

	r, _ := utf8.DecodeRuneInString(l.input[l.pos:])

	return r
}

func (l *Lexer) peekN(n int) string {
	if l.pos+n > len(l.input) {
		return l.input[l.pos:]
	}

	return l.input[l.pos : l.pos+n]
}

func (l *Lexer) advance() rune {
	if l.pos >= len(l.input) {
		return 0
	}

	r, size := utf8.DecodeRuneInString(l.input[l.pos:])

	l.pos += size
	if r == '\n' {
		l.line++
		l.column = 1
	} else {
		l.column++
	}

	return r
}

func (l *Lexer) skipToEndOfLine() {
	for l.peek() != 0 && l.peek() != '\n' {
		l.advance()
	}
}

func (l *Lexer) readComment() (Token, error) {
	startLine := l.line
	startColumn := l.column

	l.advance() // consume '#'

	// Skip optional single space after #
	if l.peek() == ' ' {
		l.advance()
	}

	var sb strings.Builder
	for l.peek() != 0 && l.peek() != '\n' {
		sb.WriteRune(l.advance())
	}

	return Token{
		Type:   TokenComment,
		Value:  sb.String(),
		Line:   startLine,
		Column: startColumn,
	}, nil
}

// NextToken returns the next token from the input
func (l *Lexer) NextToken() (Token, error) {
	// Return pending comments first
	if len(l.pendingComments) > 0 {
		tok := l.pendingComments[0]
		l.pendingComments = l.pendingComments[1:]

		return tok, nil
	}

	// Handle pending dedents
	if l.pendingDedents > 0 {
		l.pendingDedents--
		return Token{Type: TokenDedent, Line: l.line, Column: l.column}, nil
	}

	// Handle pending indent
	if l.pendingIndent {
		l.pendingIndent = false
		l.indentStack = append(l.indentStack, l.newIndent)

		return Token{Type: TokenIndent, Line: l.line, Column: 1}, nil
	}

	// Skip inline whitespace (not newlines)
	for {
		ch := l.peek()
		if ch == ' ' || ch == '\t' {
			l.advance()
		} else {
			break
		}
	}

	// Handle comments
	if l.peek() == '#' {
		if l.PreserveComments {
			return l.readComment()
		}

		l.skipToEndOfLine()
	}

	startLine := l.line
	startColumn := l.column

	ch := l.peek()
	if ch == 0 {
		// At EOF, emit any remaining dedents
		if len(l.indentStack) > 1 {
			l.indentStack = l.indentStack[:len(l.indentStack)-1]
			return Token{Type: TokenDedent, Line: startLine, Column: startColumn}, nil
		}

		return Token{Type: TokenEOF, Line: startLine, Column: startColumn}, nil
	}

	// Handle newline
	if ch == '\n' {
		l.advance()

		// Skip blank lines and comment-only lines, tracking where we end up
		for {
			// Measure indentation at start of this line
			indent := 0

		countIndent:
			for {
				ch := l.peek()
				switch ch {
				case ' ':
					indent++

					l.advance()
				case '\t':
					indent += 4

					l.advance()
				default:
					break countIndent
				}
			}

			// Check what follows the indentation
			ch := l.peek()
			if ch == '#' {
				if l.PreserveComments {
					// Queue comment token
					tok, _ := l.readComment()
					l.pendingComments = append(l.pendingComments, tok)
				} else {
					// Comment line - skip to end and continue
					l.skipToEndOfLine()
				}

				if l.peek() == '\n' {
					l.advance()
					continue
				}

				if l.peek() == 0 {
					break
				}
			} else if ch == '\n' {
				// Blank line - skip and continue
				l.advance()
				continue
			} else if ch == 0 {
				// End of file
				break
			} else {
				// Non-blank, non-comment line - check indentation
				currentIndent := l.indentStack[len(l.indentStack)-1]

				if indent > currentIndent {
					// Schedule an indent token
					l.pendingIndent = true
					l.newIndent = indent
				} else if indent < currentIndent {
					// Schedule dedent tokens
					for len(l.indentStack) > 1 && l.indentStack[len(l.indentStack)-1] > indent {
						l.indentStack = l.indentStack[:len(l.indentStack)-1]
						l.pendingDedents++
					}
				}

				break
			}
		}

		return Token{Type: TokenNewline, Line: startLine, Column: startColumn}, nil
	}

	// Two-character tokens
	if l.peekN(2) == "|>" {
		l.advance()
		l.advance()

		return Token{Type: TokenPipe, Value: "|>", Line: startLine, Column: startColumn}, nil
	}

	if l.peekN(2) == "=>" {
		l.advance()
		l.advance()

		return Token{Type: TokenArrow, Value: "=>", Line: startLine, Column: startColumn}, nil
	}

	if l.peekN(2) == "==" {
		l.advance()
		l.advance()

		return Token{Type: TokenEq, Value: "==", Line: startLine, Column: startColumn}, nil
	}

	if l.peekN(2) == "!=" {
		l.advance()
		l.advance()

		return Token{Type: TokenNe, Value: "!=", Line: startLine, Column: startColumn}, nil
	}

	if l.peekN(2) == ">=" {
		l.advance()
		l.advance()

		return Token{Type: TokenGe, Value: ">=", Line: startLine, Column: startColumn}, nil
	}

	if l.peekN(2) == "<=" {
		l.advance()
		l.advance()

		return Token{Type: TokenLe, Value: "<=", Line: startLine, Column: startColumn}, nil
	}

	// Single-character tokens
	switch ch {
	case ':':
		l.advance()
		return Token{Type: TokenColon, Value: ":", Line: startLine, Column: startColumn}, nil
	case ',':
		l.advance()
		return Token{Type: TokenComma, Value: ",", Line: startLine, Column: startColumn}, nil
	case '{':
		l.advance()
		return Token{Type: TokenLBrace, Value: "{", Line: startLine, Column: startColumn}, nil
	case '}':
		l.advance()
		return Token{Type: TokenRBrace, Value: "}", Line: startLine, Column: startColumn}, nil
	case '(':
		l.advance()
		return Token{Type: TokenLParen, Value: "(", Line: startLine, Column: startColumn}, nil
	case ')':
		l.advance()
		return Token{Type: TokenRParen, Value: ")", Line: startLine, Column: startColumn}, nil
	case '>':
		l.advance()
		return Token{Type: TokenGt, Value: ">", Line: startLine, Column: startColumn}, nil
	case '<':
		l.advance()
		return Token{Type: TokenLt, Value: "<", Line: startLine, Column: startColumn}, nil
	case '*':
		l.advance()
		return Token{Type: TokenStar, Value: "*", Line: startLine, Column: startColumn}, nil
	case '"':
		return l.readString()
	}

	// Numbers (including negative)
	if isDigit(ch) || (ch == '-' && isDigit(l.peekAhead(1))) {
		return l.readNumber()
	}

	// Identifiers and keywords
	if isIdentStart(ch) {
		return l.readIdent()
	}

	return Token{}, &LexError{
		Message: fmt.Sprintf("unexpected character: %q", ch),
		Line:    startLine,
		Column:  startColumn,
	}
}

func (l *Lexer) peekAhead(n int) rune {
	pos := l.pos
	for range n {
		if pos >= len(l.input) {
			return 0
		}

		_, size := utf8.DecodeRuneInString(l.input[pos:])
		pos += size
	}

	if pos >= len(l.input) {
		return 0
	}

	r, _ := utf8.DecodeRuneInString(l.input[pos:])

	return r
}

func (l *Lexer) readString() (Token, error) {
	startLine := l.line
	startColumn := l.column

	l.advance() // consume opening quote

	var sb strings.Builder

	for {
		ch := l.peek()
		if ch == 0 {
			return Token{}, &LexError{
				Message: "unterminated string",
				Line:    startLine,
				Column:  startColumn,
			}
		}

		if ch == '"' {
			l.advance() // consume closing quote
			break
		}

		if ch == '\\' {
			l.advance()

			escaped := l.peek()
			if escaped == 0 {
				return Token{}, &LexError{
					Message: "unterminated string escape",
					Line:    l.line,
					Column:  l.column,
				}
			}

			switch escaped {
			case 'n':
				sb.WriteRune('\n')
			case 't':
				sb.WriteRune('\t')
			case 'r':
				sb.WriteRune('\r')
			case '\\':
				sb.WriteRune('\\')
			case '"':
				sb.WriteRune('"')
			default:
				sb.WriteRune(escaped)
			}

			l.advance()
		} else {
			sb.WriteRune(ch)
			l.advance()
		}
	}

	return Token{
		Type:   TokenString,
		Value:  sb.String(),
		Line:   startLine,
		Column: startColumn,
	}, nil
}

func (l *Lexer) readNumber() (Token, error) {
	startLine := l.line
	startColumn := l.column

	var sb strings.Builder

	// Handle negative numbers
	if l.peek() == '-' {
		sb.WriteRune(l.advance())
	}

	hasDecimal := false

	for {
		ch := l.peek()
		if isDigit(ch) {
			sb.WriteRune(l.advance())
		} else if ch == '.' && !hasDecimal {
			hasDecimal = true

			sb.WriteRune(l.advance())
		} else {
			break
		}
	}

	return Token{
		Type:   TokenNumber,
		Value:  sb.String(),
		Line:   startLine,
		Column: startColumn,
	}, nil
}

func (l *Lexer) readIdent() (Token, error) {
	startLine := l.line
	startColumn := l.column

	var sb strings.Builder

	for {
		ch := l.peek()
		if isIdentChar(ch) {
			sb.WriteRune(l.advance())
		} else {
			break
		}
	}

	value := sb.String()
	tokenType := identToKeyword(value)

	return Token{
		Type:   tokenType,
		Value:  value,
		Line:   startLine,
		Column: startColumn,
	}, nil
}

func identToKeyword(value string) TokenType {
	switch value {
	case "transform":
		return TokenTransform
	case "filter":
		return TokenFilter
	case "drop":
		return TokenDrop
	case "keep":
		return TokenKeep
	case "and":
		return TokenAnd
	case "or":
		return TokenOr
	case "not":
		return TokenNot
	case "is":
		return TokenIs
	case "empty":
		return TokenEmpty
	case "nonempty":
		return TokenNotEmpty
	case "matches":
		return TokenMatches
	default:
		return TokenIdent
	}
}

func isDigit(ch rune) bool {
	return ch >= '0' && ch <= '9'
}

func isIdentStart(ch rune) bool {
	return unicode.IsLetter(ch) || ch == '_'
}

func isIdentChar(ch rune) bool {
	return unicode.IsLetter(ch) || unicode.IsDigit(ch) || ch == '_' || ch == '-'
}

// Tokenize returns all tokens from the input
func (l *Lexer) Tokenize() ([]Token, error) {
	var tokens []Token

	for {
		tok, err := l.NextToken()
		if err != nil {
			return nil, err
		}

		tokens = append(tokens, tok)
		if tok.Type == TokenEOF {
			break
		}
	}

	return tokens, nil
}
