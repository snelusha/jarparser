package jarparser

import (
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
	if err != nil {
		t.Fatalf("failed to get file count: %v", err)
	}

	if count != 2 {
		t.Fatalf("expected file count 2, got %d", count)
	}
}

func TestGetManifest(t *testing.T) {
	parser := NewParser("testdata/sample.jar")
	err := parser.Open()
	if err != nil {
		t.Fatalf("failed to open valid JAR file: %v", err)
	}
	defer parser.Close()

	manifest, err := parser.GetManifest()
	if err != nil {
		t.Fatalf("failed to get manifest: %v", err)
	}

	if manifest.ManifestVersion != "1.0" {
		t.Errorf("expected Manifest-Version '1.0', got '%s'", manifest.ManifestVersion)
	}

	if manifest.MainClass != "Hello" {
		t.Errorf("expected Main-Class 'Hello', got '%s'", manifest.MainClass)
	}

	if manifest.CreatedBy != "21.0.2" {
		t.Errorf("expected Created-By '1.8.0_201 (Oracle Corporation)', got '%s'", manifest.CreatedBy)
	}

	if manifest.ClassPath != "" {
		t.Errorf("expected empty Class-Path, got '%s'", manifest.ClassPath)
	}

	expectedAttributes := map[string]string{
		"Manifest-Version": "1.0",
		"Main-Class":       "Hello",
		"Created-By":       "21.0.2",
	}

	for key, expectedValue := range expectedAttributes {
		value, exists := manifest.Attributes[key]
		if !exists {
			t.Errorf("expected attribute '%s' not found", key)
			continue
		}
		if value != expectedValue {
			t.Errorf("expected attribute '%s' to be '%s', got '%s'", key, expectedValue, value)
		}
	}
}

func TestManifestGetAttribute(t *testing.T) {
	parser := NewParser("testdata/sample.jar")
	err := parser.Open()
	if err != nil {
		t.Fatalf("failed to open valid JAR file: %v", err)
	}
	defer parser.Close()

	manifest, err := parser.GetManifest()
	if err != nil {
		t.Fatalf("failed to get manifest: %v", err)
	}

	value, exists := manifest.Attributes["Main-Class"]
	if !exists {
		t.Error("expected Main-Class attribute to exist")
	} else if value != "Hello" {
		t.Errorf("expected Main-Class to be 'Hello', got '%s'", value)
	}

	value, exists = manifest.Attributes["Non-Existent-Attribute"]
	if exists {
		t.Errorf("expected Non-Existent-Attribute to not exist, got '%s'", value)
	}
}

func TestGetClasses(t *testing.T) {
	parser := NewParser("testdata/sample.jar")
	err := parser.Open()
	if err != nil {
		t.Fatalf("failed to open valid JAR file: %v", err)
	}
	defer parser.Close()

	classes, err := parser.GetClasses()
	if err != nil {
		t.Fatalf("failed to get classes: %v", err)
	}

	if len(classes) != 1 {
		t.Fatalf("expected 1 class, got %d", len(classes))
	}

	classInfo := classes[0]
	if classInfo.Path != "Hello.class" {
		t.Errorf("expected Path 'Hello.class', got '%s'", classInfo.Path)
	}
	if classInfo.ClassName != "Hello" {
		t.Errorf("expected ClassName 'Hello', got '%s'", classInfo.ClassName)
	}
	if classInfo.PackageName != "" {
		t.Errorf("expected PackageName '', got '%s'", classInfo.PackageName)
	}
	if classInfo.SimpleName != "Hello" {
		t.Errorf("expected SimpleName 'Hello', got '%s'", classInfo.SimpleName)
	}
}

func TestGetClassCount(t *testing.T) {
	parser := NewParser("testdata/sample.jar")
	err := parser.Open()
	if err != nil {
		t.Fatalf("failed to open valid JAR file: %v", err)
	}
	defer parser.Close()

	count, err := parser.GetClassCount()
	if err != nil {
		t.Fatalf("failed to get class count: %v", err)
	}

	if count != 1 {
		t.Fatalf("expected class count 1, got %d", count)
	}
}
