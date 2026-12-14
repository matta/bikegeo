package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// queryDir is the package the committed generated file documents.
var queryDir = filepath.Join("..", "..", "internal", "query")

// TestGeneratedFileIsFresh fails when a doc comment changed without go
// generate rewriting the committed file.
func TestGeneratedFileIsFresh(t *testing.T) {
	if err := checkFresh(queryDir); err != nil {
		t.Fatal(err)
	}
}

// copyPackage copies a package directory's Go files to a new directory.
func copyPackage(t *testing.T, from string) string {
	t.Helper()
	entries, err := os.ReadDir(from)
	if err != nil {
		t.Fatal(err)
	}
	to := t.TempDir()
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(from, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(to, entry.Name()), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return to
}

// TestEditedDocCommentIsStale proves the freshness check detects a changed
// comment: it edits one field's doc comment in a copy of the package.
func TestEditedDocCommentIsStale(t *testing.T) {
	dir := copyPackage(t, queryDir)
	if err := checkFresh(dir); err != nil {
		t.Fatalf("unedited copy: %v", err)
	}
	path := filepath.Join(dir, "bike.go")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	const comment = "// Frame is the catalog frame ID."
	if !strings.Contains(string(data), comment) {
		t.Fatalf("bike.go no longer holds %q; point this test at another comment", comment)
	}
	edited := strings.Replace(string(data), comment, comment+" Reworded.", 1)
	if err := os.WriteFile(path, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkFresh(dir); !errors.Is(err, errStale) {
		t.Errorf("edited comment: got %v, want errStale", err)
	}
}

func TestMissingGeneratedFileIsStale(t *testing.T) {
	dir := copyPackage(t, queryDir)
	if err := os.Remove(filepath.Join(dir, outputFile)); err != nil {
		t.Fatal(err)
	}
	if err := checkFresh(dir); !errors.Is(err, errStale) {
		t.Errorf("missing file: got %v, want errStale", err)
	}
}
