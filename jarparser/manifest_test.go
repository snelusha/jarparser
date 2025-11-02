package jarparser

import "testing"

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
