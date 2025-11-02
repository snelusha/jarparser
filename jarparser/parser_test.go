package jarparser

import (
	"fmt"
	"testing"
)

func TestNewParser(t *testing.T) {
	parser := NewParser("testdata/sample.jar")
	if parser == nil {
		t.Fatal("Expected parser to be initialized, got nil")
	}
	if parser.path != "testdata/sample.jar" {
		t.Fatalf("expected path 'testdata/sample.jar', got '%s'", parser.path)
	}
}

func TestEnsureOpen(t *testing.T) {
	parser := NewParser("testdata/sample.jar")
	err := parser.ensureOpen()
	if err == nil {
		t.Error("ensureOpen should return an error when reader is nil")
	}
}

func TestOpenNonExistentFile(t *testing.T) {
	parser := NewParser("nonexistent.jar")
	err := parser.Open()
	if err == nil {
		t.Error("expected error when opening non-existent file, got nil")
	}
}

func TestOpenAndClose(t *testing.T) {
	parser := NewParser("testdata/sample.jar")
	err := parser.Open()
	if err != nil {
		t.Fatalf("failed to open valid JAR file: %v", err)
	}

	err = parser.Close()
	if err != nil {
		t.Fatalf("failed to close JAR file: %v", err)
	}
}

func TestCloseWithoutOpen(t *testing.T) {
	parser := NewParser("testdata/sample.jar")
	err := parser.Close()
	if err != nil {
		t.Fatalf("expected no error when closing unopened parser, got: %v", err)
	}
}

func TestListFiles(t *testing.T) {
	parser := NewParser("testdata/sample.jar")
	err := parser.Open()
	if err != nil {
		t.Fatalf("failed to open valid JAR file: %v", err)
	}
	defer parser.Close()

	files, err := parser.ListFiles()
	if err != nil {
		t.Fatalf("failed to list files: %v", err)
	}

	if len(files) == 0 {
		t.Error("expected non-empty file list, got empty")
	}

	expectedFiles := []string{
		"META-INF/MANIFEST.MF",
		"Hello.class",
	}

	for _, expected := range expectedFiles {
		found := false
		for _, file := range files {
			if file == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected file '%s' not found in file list", expected)
		}
	}
}

func TestGetFileCount(t *testing.T) {
	parser := NewParser("testdata/sample.jar")
	err := parser.Open()
	if err != nil {
		t.Fatalf("failed to open valid JAR file: %v", err)
	}
	defer parser.Close()

	count, err := parser.GetFileCount()
	fmt.Println(count)
	if err != nil {
		t.Fatalf("failed to get file count: %v", err)
	}

	if count != 2 {
		t.Fatalf("expected file count 2, got %d", count)
	}
}
