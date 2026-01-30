package lsp

import (
	"strings"
)

// operationDocs maps operation names to their documentation.
var operationDocs = map[string]string{
	"strip": `**strip** "chars"

Remove specified characters from the value.

**Example:**
` + "```givego" + `
"Amount" |> strip "€" |> to-decimal
` + "```" + `

Removes all € characters from the Amount column.`,

	"trim": `**trim**

Remove leading and trailing whitespace from the value.

**Example:**
` + "```givego" + `
"Name" |> trim |> rename "name"
` + "```",

	"lower": `**lower**

Convert the value to lowercase.

**Example:**
` + "```givego" + `
"Email" |> lower |> rename "email"
` + "```",

	"upper": `**upper**

Convert the value to uppercase.

**Example:**
` + "```givego" + `
"Code" |> upper
` + "```",

	"replace": `**replace** "old" "new"

Replace all occurrences of a string with another.

**Example:**
` + "```givego" + `
"Price" |> replace "," "." |> to-decimal
` + "```" + `

Replaces commas with periods (for European number formats).`,

	"regex-replace": `**regex-replace** "pattern" "replacement"

Replace using a regular expression pattern.

**Example:**
` + "```givego" + `
"Text" |> regex-replace "\\s+" " "
` + "```" + `

Normalizes multiple whitespace characters to a single space.`,

	"to-decimal": `**to-decimal**

Parse the value as a decimal (floating-point) number.

**Example:**
` + "```givego" + `
"Amount" |> strip "€" |> replace "," "." |> to-decimal
` + "```",

	"to-int": `**to-int**

Parse the value as an integer.

**Example:**
` + "```givego" + `
"Quantity" |> to-int
` + "```",

	"to-text": `**to-text**

Keep the value as text (identity operation).

Useful when you want to ensure a column stays as text.`,

	"parse-date": `**parse-date** "format" [:locale | {replacements}]

Parse a date string using the specified Go time format.

**Format reference:**
- Year: 2006, 06
- Month: January, Jan, 01, 1
- Day: 02, 2
- Hour: 15, 03, 3
- Minute: 04, 4
- Second: 05, 5

**Examples:**
` + "```givego" + `
"Date" |> parse-date "2006-01-02"
"Datum" |> parse-date "2 January 2006" :dutch
"Date" |> parse-date "2 January 2006" {
  "januari" => "January",
  "februari" => "February"
}
` + "```",

	"rename": `**rename** "new_name"

Rename the column to a new name.

Should be the last operation in a pipeline.

**Example:**
` + "```givego" + `
"Bedrag" |> strip "€" |> to-decimal |> rename "amount"
` + "```",

	"default": `**default** value

Provide a default value for NULL or empty cells.

**Examples:**
` + "```givego" + `
"Status" |> default "unknown"
"Count" |> default 0
` + "```",

	"transform": `**transform** target:

Define transformations for a sheet or all sheets.

**Examples:**
` + "```givego" + `
transform "Sheet1":
  "Column" |> trim

transform *:
  keep "col1", "col2"
` + "```" + `

Use ` + "`*`" + ` to apply to all sheets.`,

	"filter": `**filter** predicate

Filter rows based on conditions.

**Operators:**
- ` + "`is empty`" + ` / ` + "`is nonempty`" + ` - NULL/empty checks
- ` + "`==`" + `, ` + "`!=`" + ` - equality comparison
- ` + "`>`" + `, ` + "`<`" + `, ` + "`>=`" + `, ` + "`<=`" + ` - numeric comparison
- ` + "`matches`" + ` - regex pattern matching
- ` + "`and`" + `, ` + "`or`" + `, ` + "`not`" + ` - logical operators

**Examples:**
` + "```givego" + `
filter "amount" > 0
filter "status" == "active" and "date" is nonempty
filter "email" matches ".*@example\\.com"
` + "```",

	"drop": `**drop** "col1", "col2", ...

Remove specified columns from the output.

**Example:**
` + "```givego" + `
transform *:
  drop "internal_id", "temp_field"
` + "```",

	"keep": `**keep** "col1", "col2", ...

Keep only the specified columns, removing all others.

**Example:**
` + "```givego" + `
transform *:
  keep "name", "email", "date"
` + "```",

	"and": `**and**

Logical AND operator for combining filter conditions.

**Example:**
` + "```givego" + `
filter "amount" > 0 and "status" == "active"
` + "```",

	"or": `**or**

Logical OR operator for combining filter conditions.

**Example:**
` + "```givego" + `
filter "type" == "A" or "type" == "B"
` + "```",

	"not": `**not**

Logical NOT operator for negating a condition.

**Example:**
` + "```givego" + `
filter not "status" == "deleted"
` + "```",

	"is": `**is** empty | nonempty

Check if a column value is NULL/empty or not.

**Examples:**
` + "```givego" + `
filter "email" is nonempty
filter "notes" is empty
` + "```",

	"empty": `**empty**

Used with ` + "`is`" + ` to check if a value is NULL or empty string.

**Example:**
` + "```givego" + `
filter "optional_field" is empty
` + "```",

	"nonempty": `**nonempty**

Used with ` + "`is`" + ` to check if a value is not NULL and not empty.

**Example:**
` + "```givego" + `
filter "required_field" is nonempty
` + "```",

	"matches": `**matches** "pattern"

Check if a column value matches a regex pattern.

**Example:**
` + "```givego" + `
filter "email" matches ".*@company\\.com$"
` + "```",
}

// computeHover computes hover information for the given position.
func computeHover(content string, pos Position) *Hover {
	lines := strings.Split(content, "\n")
	if pos.Line >= len(lines) {
		return nil
	}

	line := lines[pos.Line]
	if pos.Character >= len(line) {
		return nil
	}

	// Find the word at the position
	word, wordRange := getWordAtPosition(line, pos)
	if word == "" {
		return nil
	}

	// Look up documentation
	doc, ok := operationDocs[word]
	if !ok {
		return nil
	}

	return &Hover{
		Contents: MarkupContent{
			Kind:  MarkupMarkdown,
			Value: doc,
		},
		Range: &Range{
			Start: Position{Line: pos.Line, Character: wordRange.start},
			End:   Position{Line: pos.Line, Character: wordRange.end},
		},
	}
}

type wordRange struct {
	start int
	end   int
}

func getWordAtPosition(line string, pos Position) (string, wordRange) {
	if pos.Character >= len(line) {
		return "", wordRange{}
	}

	// Find word boundaries
	start := pos.Character
	end := pos.Character

	// Move start back to beginning of word
	for start > 0 {
		ch := line[start-1]
		if isWordChar(ch) {
			start--
		} else {
			break
		}
	}

	// Move end forward to end of word
	for end < len(line) {
		ch := line[end]
		if isWordChar(ch) {
			end++
		} else {
			break
		}
	}

	if start == end {
		return "", wordRange{}
	}

	return line[start:end], wordRange{start: start, end: end}
}

func isWordChar(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '-' || ch == '_'
}
