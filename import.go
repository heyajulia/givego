package main

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/xuri/excelize/v2"
	_ "modernc.org/sqlite"

	"github.com/heyajulia/givego/internal/dsl"
)

var (
	specPath     string
	workbookPath string
	dbPath       string
	tableName    string
)

var importCmd = &cobra.Command{
	Use:   "import --workbook <input.xlsx> --db <output.db>",
	Short: "Transform and import Excel data into SQLite",
	Long: `Import transforms data from an Excel file and loads it into a SQLite database.

Optionally specify a .givego spec file to apply transformations during import.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runImport(workbookPath, dbPath, specPath, tableName)
	},
}

func init() {
	importCmd.Flags().StringVar(&workbookPath, "workbook", "", "Path to input Excel file")
	importCmd.Flags().StringVar(&dbPath, "db", "", "Path to output SQLite database")
	importCmd.Flags().StringVar(&specPath, "spec", "", "Path to .givego spec file")
	importCmd.Flags().StringVar(&tableName, "table", "", "Override table name (default: derived from workbook filename)")
	importCmd.MarkFlagRequired("workbook")
	importCmd.MarkFlagRequired("db")
	rootCmd.AddCommand(importCmd)
}

func runImport(inputPath, outputPath, specPath, tableNameOverride string) error {
	// Load spec file if provided
	var spec *dsl.Spec

	if specPath != "" {
		var err error

		spec, err = dsl.LoadSpecFile(specPath)
		if err != nil {
			return fmt.Errorf("loading spec: %w", err)
		}

		fmt.Printf("Loaded spec from %s\n", specPath)
	}

	// Open Excel file
	f, err := excelize.OpenFile(inputPath)
	if err != nil {
		return fmt.Errorf("opening excel file: %w", err)
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return fmt.Errorf("no sheets found in workbook")
	}

	// Read all sheets and validate identical headers
	allData, headers, err := readAllSheets(f, sheets)
	if err != nil {
		return err
	}

	if len(headers) == 0 {
		return fmt.Errorf("no headers found in sheets")
	}

	// Apply transforms if spec provided
	if spec != nil {
		allData, headers, err = applyTransforms(spec, allData, headers)
		if err != nil {
			return fmt.Errorf("applying transforms: %w", err)
		}
	}

	// Derive table name from input filename or use override
	var tableName string
	if tableNameOverride != "" {
		tableName = tableNameOverride
	} else {
		tableName = deriveTableName(inputPath)
	}

	// Open/create SQLite database
	db, err := sql.Open("sqlite", outputPath)
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()

	// Create table (drop if exists)
	if err := createTable(db, tableName, headers); err != nil {
		return err
	}

	// Insert all data
	rowCount, err := insertData(db, tableName, headers, allData)
	if err != nil {
		return err
	}

	fmt.Printf("Imported %d rows into table '%s'\n", rowCount, tableName)
	fmt.Println("Done!")

	return nil
}

func applyTransforms(spec *dsl.Spec, data []sheetRow, headers []string) ([]sheetRow, []string, error) {
	transformer := spec.GetTransformer("*")
	if transformer == nil && len(data) > 0 {
		transformer = spec.GetTransformer(data[0].sheetName)
	}

	if transformer == nil {
		return data, headers, nil
	}

	// Make a working copy of headers
	workingHeaders := append([]string{}, headers...)

	var result []sheetRow

	for _, row := range data {
		// Convert row values to map for transformation
		rowMap := make(map[string]any)

		for i, h := range headers {
			if i < len(row.values) {
				rowMap[h] = row.values[i]
			}
		}

		// Apply transforms
		keep, err := transformer.ApplyToRow(rowMap, &workingHeaders)
		if err != nil {
			return nil, nil, err
		}

		if !keep {
			continue // Row filtered out
		}

		// Convert back to values array using transformed headers
		newValues := make([]any, len(workingHeaders))
		for i, h := range workingHeaders {
			newValues[i] = rowMap[h]
		}

		result = append(result, sheetRow{
			sheetName: row.sheetName,
			values:    newValues,
		})
	}

	return result, workingHeaders, nil
}

type sheetRow struct {
	sheetName string
	values    []any
}

func readAllSheets(f *excelize.File, sheets []string) ([]sheetRow, []string, error) {
	var (
		allData         []sheetRow
		expectedHeaders []string
	)

	for i, sheet := range sheets {
		rows, err := f.GetRows(sheet)
		if err != nil {
			return nil, nil, fmt.Errorf("reading sheet %q: %w", sheet, err)
		}

		if len(rows) == 0 {
			continue // Skip empty sheets
		}

		// First row is headers
		headers := rows[0]

		if i == 0 {
			expectedHeaders = headers
		} else {
			if !headersMatch(expectedHeaders, headers) {
				return nil, nil, fmt.Errorf("sheet %q has different headers than first sheet.\nExpected: %v\nGot: %v",
					sheet, expectedHeaders, headers)
			}
		}

		// Process data rows
		for _, row := range rows[1:] {
			values := make([]any, len(expectedHeaders))
			for j := range expectedHeaders {
				if j < len(row) {
					values[j] = parseValue(row[j])
				} else {
					values[j] = nil
				}
			}

			// Skip empty rows
			if isEmptyRow(values) {
				continue
			}

			allData = append(allData, sheetRow{
				sheetName: sheet,
				values:    values,
			})
		}
	}

	return allData, expectedHeaders, nil
}

func isEmptyRow(values []any) bool {
	for _, v := range values {
		if v != nil {
			return false
		}
	}

	return true
}

func headersMatch(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}

	return true
}

// parseValue attempts to detect and convert the value to an appropriate type
func parseValue(s string) any {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}

	// Try integer
	if i, err := strconv.ParseInt(s, 10, 64); err == nil {
		return i
	}

	// Try float
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f
	}

	// Try common date formats
	dateFormats := []string{
		"2006-01-02",
		"01/02/2006",
		"1/2/2006",
		"2006-01-02 15:04:05",
		"01/02/2006 15:04:05",
		"Jan 2, 2006",
		"January 2, 2006",
		"2-Jan-2006",
	}

	for _, format := range dateFormats {
		if t, err := time.Parse(format, s); err == nil {
			return t.Format("2006-01-02 15:04:05")
		}
	}

	// Default to string
	return s
}

func deriveTableName(inputPath string) string {
	base := filepath.Base(inputPath)
	ext := filepath.Ext(base)
	name := strings.TrimSuffix(base, ext)

	// Sanitize: replace non-alphanumeric chars with underscores
	reg := regexp.MustCompile(`[^a-zA-Z0-9]+`)
	name = reg.ReplaceAllString(name, "_")

	// Ensure it doesn't start with a number
	if len(name) > 0 && name[0] >= '0' && name[0] <= '9' {
		name = "t_" + name
	}

	if name == "" {
		name = "data"
	}

	return strings.ToLower(name)
}

func sanitizeColumnName(col string) string {
	col = strings.TrimSpace(col)
	if col == "" {
		return "unnamed"
	}

	// Replace spaces and special chars with underscores
	reg := regexp.MustCompile(`[^a-zA-Z0-9]+`)
	col = reg.ReplaceAllString(col, "_")

	// Ensure it doesn't start with a number
	if len(col) > 0 && col[0] >= '0' && col[0] <= '9' {
		col = "c_" + col
	}

	return strings.ToLower(col)
}

func createTable(db *sql.DB, tableName string, headers []string) error {
	// Drop existing table
	dropSQL := fmt.Sprintf("DROP TABLE IF EXISTS %s", tableName)
	if _, err := db.Exec(dropSQL); err != nil {
		return fmt.Errorf("dropping table: %w", err)
	}

	// Build CREATE TABLE statement
	var columns []string

	columns = append(columns, "id INTEGER PRIMARY KEY AUTOINCREMENT")
	columns = append(columns, "sheet_name TEXT")

	for _, h := range headers {
		colName := sanitizeColumnName(h)
		columns = append(columns, fmt.Sprintf("%s TEXT", colName))
	}

	createSQL := fmt.Sprintf("CREATE TABLE %s (\n  %s\n)", tableName, strings.Join(columns, ",\n  "))

	if _, err := db.Exec(createSQL); err != nil {
		return fmt.Errorf("creating table: %w", err)
	}

	fmt.Printf("Created table '%s' with %d columns\n", tableName, len(headers)+1)

	return nil
}

func insertData(db *sql.DB, tableName string, headers []string, data []sheetRow) (int, error) {
	if len(data) == 0 {
		return 0, nil
	}

	// Build INSERT statement
	var colNames []string

	colNames = append(colNames, "sheet_name")
	for _, h := range headers {
		colNames = append(colNames, sanitizeColumnName(h))
	}

	placeholders := make([]string, len(colNames))
	for i := range placeholders {
		placeholders[i] = "?"
	}

	insertSQL := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)",
		tableName,
		strings.Join(colNames, ", "),
		strings.Join(placeholders, ", "))

	// Use a transaction for better performance
	tx, err := db.Begin()
	if err != nil {
		return 0, fmt.Errorf("beginning transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(insertSQL)
	if err != nil {
		return 0, fmt.Errorf("preparing statement: %w", err)
	}
	defer stmt.Close()

	count := 0

	for _, row := range data {
		args := make([]any, len(colNames))

		args[0] = row.sheetName
		for i, v := range row.values {
			args[i+1] = v
		}

		if _, err := stmt.Exec(args...); err != nil {
			return 0, fmt.Errorf("inserting row: %w", err)
		}

		count++
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("committing transaction: %w", err)
	}

	return count, nil
}
