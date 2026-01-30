package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"

	"github.com/heyajulia/givego/internal/dsl"
)

var (
	writeInPlace bool
	checkOnly    bool
	showDiff     bool
)

var formatCmd = &cobra.Command{
	Use:   "format <file>",
	Short: "Format a .givego spec file",
	Long: `Format parses a .givego spec file and outputs it in canonical style.

By default, the formatted output is printed to stdout.
Use -w to write the result back to the file.
Use --check to verify formatting without making changes (exits non-zero if not formatted).
Use -d to show a diff of the changes.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runFormat(args[0])
	},
}

func init() {
	formatCmd.Flags().BoolVarP(&writeInPlace, "write", "w", false, "Write result to file instead of stdout")
	formatCmd.Flags().BoolVar(&checkOnly, "check", false, "Check if file is formatted (exit non-zero if not)")
	formatCmd.Flags().BoolVarP(&showDiff, "diff", "d", false, "Show diff of formatting changes")
	rootCmd.AddCommand(formatCmd)
}

func runFormat(filePath string) error {
	// Read input file
	content, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("reading file: %w", err)
	}

	original := string(content)

	// Format the content
	formatted, err := dsl.Format(original)
	if err != nil {
		return fmt.Errorf("parsing file: %w", err)
	}

	// Handle different modes
	if checkOnly {
		if original != formatted {
			fmt.Fprintf(os.Stderr, "%s: not formatted\n", filePath)
			os.Exit(1)
		}

		return nil
	}

	if showDiff {
		if original == formatted {
			fmt.Println("No changes needed")
			return nil
		}

		return printDiff(filePath, original, formatted)
	}

	if writeInPlace {
		if original == formatted {
			return nil // No changes needed
		}

		if err := os.WriteFile(filePath, []byte(formatted), 0644); err != nil {
			return fmt.Errorf("writing file: %w", err)
		}

		fmt.Printf("Formatted %s\n", filePath)

		return nil
	}

	// Default: print to stdout
	fmt.Print(formatted)

	return nil
}

func printDiff(filePath, original, formatted string) error {
	// Try to use diff command if available
	diffCmd := exec.Command("diff", "-u", "--label", filePath+" (original)", "--label", filePath+" (formatted)", "-", "-")

	// Create pipes for input
	stdin, err := diffCmd.StdinPipe()
	if err != nil {
		return fallbackDiff(original, formatted)
	}

	diffCmd.Stdout = os.Stdout
	diffCmd.Stderr = os.Stderr

	if err := diffCmd.Start(); err != nil {
		return fallbackDiff(original, formatted)
	}

	// Write original to first input
	// Note: diff -u with two - arguments doesn't work the way we want
	// Let's use a simpler approach with temp files
	stdin.Close()
	diffCmd.Wait()

	return diffWithTempFiles(filePath, original, formatted)
}

func diffWithTempFiles(filePath, original, formatted string) error {
	// Create temp files
	origFile, err := os.CreateTemp("", "givego-orig-*")
	if err != nil {
		return fallbackDiff(original, formatted)
	}
	defer os.Remove(origFile.Name())
	defer origFile.Close()

	fmtFile, err := os.CreateTemp("", "givego-fmt-*")
	if err != nil {
		return fallbackDiff(original, formatted)
	}
	defer os.Remove(fmtFile.Name())
	defer fmtFile.Close()

	if _, err := origFile.WriteString(original); err != nil {
		return fallbackDiff(original, formatted)
	}

	if _, err := fmtFile.WriteString(formatted); err != nil {
		return fallbackDiff(original, formatted)
	}

	origFile.Close()
	fmtFile.Close()

	// Run diff
	diffCmd := exec.Command("diff", "-u",
		"--label", filePath+" (original)",
		"--label", filePath+" (formatted)",
		origFile.Name(), fmtFile.Name())
	diffCmd.Stdout = os.Stdout
	diffCmd.Stderr = os.Stderr

	// diff returns exit code 1 when files differ, which is expected
	diffCmd.Run()

	return nil
}

func fallbackDiff(original, formatted string) error {
	// Simple fallback: show before and after
	fmt.Println("=== Original ===")
	fmt.Println(original)
	fmt.Println("=== Formatted ===")
	fmt.Println(formatted)

	// Show basic line count difference
	origLines := strings.Count(original, "\n")

	fmtLines := strings.Count(formatted, "\n")
	if origLines != fmtLines {
		fmt.Printf("Line count: %d -> %d\n", origLines, fmtLines)
	}

	return nil
}
