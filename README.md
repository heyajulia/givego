# Givego

A pipeline-based DSL for transforming Excel data before importing to SQLite.

## Features

- Excel to SQLite transformation with automatic type detection
- Declarative DSL for defining data pipelines
- Column transformations: trim, replace, regex, type conversion, and more
- Row filtering with boolean logic (and, or, not)
- Date parsing with locale/translation support
- Multi-sheet support with consistent schema validation
- Spec file formatter for canonical styling

## Installation

### Using go install

```bash
go install github.com/heyajulia/givego@latest
```

### Build from source

```bash
git clone https://github.com/heyajulia/givego
cd givego
go build
```

## Quick Start

Create a spec file (e.g., `transform.givego`):

```
transform "donations":
  "Datum" |> parse-date "2 January 2006" {
    "januari" => "January",
    "februari" => "February"
  } |> rename "date"
  "Bedrag" |> strip "€" |> trim |> replace "," "." |> to-decimal |> rename "amount"
  filter "amount" > 0
```

Run the import:

```bash
givego import input.xlsx output.db --spec transform.givego
```

## CLI Reference

### givego import

Transform and import Excel data into SQLite.

```
Usage:
  givego import <input.xlsx> <output.db> [flags]

Flags:
      --spec string   Path to .givego spec file
```

The table name is derived from the input filename. All sheets in the workbook are imported, and they must have identical
headers.

### givego format

Format a .givego spec file to canonical style.

```
Usage:
  givego format <file> [flags]

Flags:
  -w, --write   Write result to file instead of stdout
      --check   Check if file is formatted (exit non-zero if not)
  -d, --diff    Show diff of formatting changes
```

By default, formatted output is printed to stdout. Use in CI with `--check` to enforce consistent formatting.

## DSL Syntax Reference

### Transform Blocks

Each transform block targets a specific sheet or all sheets:

```
transform "SheetName":
  ...statements...

transform *:
  ...applies to all sheets...
```

### Column Pipelines

Transform column values through a series of operations:

```
"Column" |> operation1 |> operation2 |> rename "new_name"
```

### Pipeline Operations

| Operation       | Syntax                           | Description                        |
| --------------- | -------------------------------- | ---------------------------------- |
| `strip`         | `strip "chars"`                  | Remove specified characters        |
| `replace`       | `replace "old" "new"`            | String substitution                |
| `trim`          | `trim`                           | Remove leading/trailing whitespace |
| `lower`         | `lower`                          | Convert to lowercase               |
| `upper`         | `upper`                          | Convert to uppercase               |
| `to-decimal`    | `to-decimal`                     | Parse as floating-point number     |
| `to-int`        | `to-int`                         | Parse as integer                   |
| `to-text`       | `to-text`                        | Identity (pass-through)            |
| `regex-replace` | `regex-replace "pattern" "repl"` | Regex-based substitution           |
| `parse-date`    | `parse-date "format"`            | Parse date with Go format          |
| `rename`        | `rename "name"`                  | Rename column (terminal)           |
| `default`       | `default value`                  | Default for NULL/empty             |

### Date Parsing

Parse dates with optional locale replacements:

```
"Datum" |> parse-date "2 January 2006" {
  "januari" => "January",
  "februari" => "February",
  "maart" => "March"
} |> rename "date"
```

Date format uses Go's reference date: `Mon Jan 2 15:04:05 MST 2006`

Common format components:

- Year: `2006` (4-digit), `06` (2-digit)
- Month: `January`, `Jan`, `01`, `1`
- Day: `02`, `2`
- Hour: `15` (24h), `03` (12h)
- Minute: `04`
- Second: `05`

### Multi-Column Operations

Drop or keep multiple columns:

```
drop "Column1", "Column2", "Column3"
keep "Column1", "Column2"
```

### Filter Syntax

Filter rows based on conditions:

```
# Basic predicates
filter "column" is nonempty
filter "column" is empty
filter "column" == "value"
filter "column" != "value"
filter "column" > 100
filter "column" < 100
filter "column" >= 100
filter "column" <= 100
filter "column" matches "^[A-Z]+"

# Compound predicates
filter "col1" is nonempty and "col2" > 0
filter "status" == "active" or "status" == "pending"
filter not ("col" is empty)
filter ("col1" > 10 and "col2" < 20) or "col3" == "override"
```

### Comments

```
# This is a comment
transform "Sheet1":
  # Comments can appear anywhere
  "col" |> trim
```

### Multi-line Pipelines

Long pipelines can span multiple lines:

```
"Bedrag" |>
  strip "€" |>
  trim |>
  replace "," "." |>
  to-decimal |>
  rename "amount"
```

## Examples

### Currency Conversion

```
transform "transactions":
  "Amount" |> strip "$," |> trim |> to-decimal |> rename "amount_usd"
```

### Date Normalization

```
transform *:
  "Created" |> parse-date "01/02/2006" |> rename "created_at"
  "Updated" |> parse-date "2006-01-02T15:04:05Z" |> rename "updated_at"
```

### Data Cleaning

```
transform "contacts":
  "Email" |> trim |> lower |> rename "email"
  "Phone" |> regex-replace "[^0-9]" "" |> rename "phone"
  filter "email" is nonempty
```

### Selective Import

```
transform "orders":
  keep "OrderID", "CustomerID", "Total", "Status"
  "Total" |> to-decimal
  filter "Status" == "completed" and "Total" > 0
```

## Development

### Prerequisites

- Go 1.25.6 or later

### Running Tests

```bash
go test ./...
```

### Building

```bash
go build
```
