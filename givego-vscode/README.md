# Givego VS Code Extension

Language support for the givego DSL - a pipeline-based language for transforming Excel data.

## Features

- **Syntax highlighting** for `.givego` files
- **Real-time diagnostics** - syntax and semantic error checking
- **Document formatting** - format your spec files with `Shift+Alt+F`
- **Hover documentation** - hover over operations to see documentation
- **Code completion** - context-aware completions for operations, keywords, and locales
- Comment toggling with `Cmd+/` (Mac) or `Ctrl+/` (Windows/Linux)
- Bracket matching and auto-closing

### Supported Syntax Elements

- Control keywords: `transform`, `filter`, `drop`, `keep`
- Pipeline operator: `|>`
- Arrow operator: `=>`
- Functions: `trim`, `strip`, `replace`, `rename`, `parse-date`, etc.
- Logical operators: `and`, `or`, `not`
- Comparison operators: `==`, `!=`, `>`, `<`, `>=`, `<=`
- Predicates: `is`, `empty`, `nonempty`, `matches`
- Locale shortcuts: `:dutch`

## Requirements

The LSP features require the `givego` CLI to be installed and available in your PATH.

```bash
go install github.com/heyajulia/givego@latest
```

Or build from source:

```bash
git clone https://github.com/heyajulia/givego
cd givego
go build -o givego .
```

## Installation

### From Source

1. Clone this repository
2. Navigate to the `givego-vscode` folder
3. Install dependencies and build:

```bash
cd givego-vscode
npm install
npm run compile
```

4. Copy to your VS Code extensions directory:

```bash
cp -r givego-vscode ~/.vscode/extensions/
```

5. Reload VS Code

### Development Mode

1. Open the `givego-vscode` folder in VS Code
2. Press `F5` to launch the Extension Development Host
3. Open a `.givego` file to test the extension

## Configuration

| Setting | Default | Description |
|---------|---------|-------------|
| `givego.lsp.enabled` | `true` | Enable/disable the Language Server |
| `givego.lsp.path` | `"givego"` | Path to the givego executable |

## Usage

### Diagnostics

Errors are shown as you type. Syntax errors and semantic issues are highlighted with red squiggles.

### Formatting

Press `Shift+Alt+F` (or `Cmd+Shift+I` on Mac) to format the current document.

### Hover

Hover over any operation or keyword to see documentation.

### Completion

Start typing after `|>` to see available operations. Completion also works for:
- Keywords at the start of lines (`transform`, `filter`, `drop`, `keep`)
- Locales after `:` in `parse-date`
- Filter operators after `filter`

## Syntax Reference

### Transform Block

```givego
transform *:
  "Column" |> trim |> rename "column"

transform "SheetName":
  "Column" |> to-decimal |> rename "value"
```

### Pipelines

```givego
"Price" |> strip "€" |> replace "," "." |> to-decimal |> rename "price"
```

### Filters

```givego
filter "amount" > 0
filter "status" == "active"
filter "name" is nonempty
filter "amount" > 0 and "status" == "active"
```

### Date Parsing

```givego
# With locale shortcut
"Date" |> parse-date "2 January 2006" :dutch |> rename "date"

# With explicit month replacements
"Date" |> parse-date "2 January 2006" {
  "januari" => "January",
  "februari" => "February"
} |> rename "date"
```

### Drop and Keep

```givego
drop "TempColumn", "Debug"
keep "id", "name", "amount"
```
