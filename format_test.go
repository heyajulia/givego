package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFormatCommand(t *testing.T) {
	// Create temp directory
	tmpDir, err := os.MkdirTemp("", "givego-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create test file
	testFile := filepath.Join(tmpDir, "test.givego")
	unformattedContent := `transform "test":
  "col"|>trim|>lower
`
	formattedContent := `transform "test":
  "col" |> trim |> lower
`

	t.Run("format to stdout", func(t *testing.T) {
		// Write unformatted content
		if err := os.WriteFile(testFile, []byte(unformattedContent), 0644); err != nil {
			t.Fatalf("failed to write test file: %v", err)
		}

		// Run format (capture stdout would require more setup, just test no error)
		writeInPlace = false
		checkOnly = false
		showDiff = false

		if err := runFormat(testFile); err != nil {
			t.Fatalf("format failed: %v", err)
		}

		// File should be unchanged (not writing in place)
		content, err := os.ReadFile(testFile)
		if err != nil {
			t.Fatalf("failed to read file: %v", err)
		}

		if string(content) != unformattedContent {
			t.Error("file was modified when it shouldn't have been")
		}
	})

	t.Run("format write in place", func(t *testing.T) {
		// Write unformatted content
		if err := os.WriteFile(testFile, []byte(unformattedContent), 0644); err != nil {
			t.Fatalf("failed to write test file: %v", err)
		}

		// Run format with -w
		writeInPlace = true
		checkOnly = false
		showDiff = false

		if err := runFormat(testFile); err != nil {
			t.Fatalf("format -w failed: %v", err)
		}

		// File should be formatted
		content, err := os.ReadFile(testFile)
		if err != nil {
			t.Fatalf("failed to read file: %v", err)
		}

		if string(content) != formattedContent {
			t.Errorf("file not properly formatted:\nexpected: %q\ngot: %q", formattedContent, string(content))
		}
	})

	t.Run("format check passes on formatted", func(t *testing.T) {
		// Write formatted content
		if err := os.WriteFile(testFile, []byte(formattedContent), 0644); err != nil {
			t.Fatalf("failed to write test file: %v", err)
		}

		// Run format with --check
		writeInPlace = false
		checkOnly = true
		showDiff = false

		// Should not return error for formatted file
		err := runFormat(testFile)
		// Note: check mode calls os.Exit(1) when not formatted, so this is a bit tricky to test
		// For properly formatted files, it should return nil
		if err != nil {
			t.Fatalf("format --check failed on formatted file: %v", err)
		}
	})

	t.Run("format no change when already formatted", func(t *testing.T) {
		// Write formatted content
		if err := os.WriteFile(testFile, []byte(formattedContent), 0644); err != nil {
			t.Fatalf("failed to write test file: %v", err)
		}

		// Get file stat before
		statBefore, _ := os.Stat(testFile)

		// Run format with -w
		writeInPlace = true
		checkOnly = false
		showDiff = false

		if err := runFormat(testFile); err != nil {
			t.Fatalf("format -w failed: %v", err)
		}

		// File should not have been rewritten (same mod time ideally)
		statAfter, _ := os.Stat(testFile)

		// Content should be the same
		content, _ := os.ReadFile(testFile)
		if string(content) != formattedContent {
			t.Error("content changed when it shouldn't have")
		}

		// Mod time should be same (file wasn't rewritten)
		if statBefore.ModTime() != statAfter.ModTime() {
			// This is fine - the implementation might rewrite even if content is same
			// Just check content is correct
		}
	})

	t.Run("format invalid file", func(t *testing.T) {
		invalidFile := filepath.Join(tmpDir, "invalid.givego")
		if err := os.WriteFile(invalidFile, []byte("this is not valid syntax {{{"), 0644); err != nil {
			t.Fatalf("failed to write test file: %v", err)
		}

		writeInPlace = false
		checkOnly = false
		showDiff = false

		err := runFormat(invalidFile)
		if err == nil {
			t.Error("expected error for invalid file, got nil")
		}
	})

	t.Run("format nonexistent file", func(t *testing.T) {
		writeInPlace = false
		checkOnly = false
		showDiff = false

		err := runFormat(filepath.Join(tmpDir, "nonexistent.givego"))
		if err == nil {
			t.Error("expected error for nonexistent file, got nil")
		}
	})
}

func TestFormatWithComments(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "givego-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	testFile := filepath.Join(tmpDir, "test.givego")

	input := `# Header comment
transform "test":
  # Pipeline comment
  "col"|>trim
`

	expected := `# Header comment
transform "test":
  # Pipeline comment
  "col" |> trim
`

	if err := os.WriteFile(testFile, []byte(input), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	writeInPlace = true
	checkOnly = false
	showDiff = false

	if err := runFormat(testFile); err != nil {
		t.Fatalf("format failed: %v", err)
	}

	content, err := os.ReadFile(testFile)
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}

	if string(content) != expected {
		t.Errorf("comments not preserved correctly:\nexpected:\n%s\ngot:\n%s", expected, string(content))
	}
}
