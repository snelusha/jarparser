package jarparser

import "testing"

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

func TestGetClassesByPackage(t *testing.T) {
	parser := NewParser("testdata/sample.jar")
	err := parser.Open()
	if err != nil {
		t.Fatalf("failed to open valid JAR file: %v", err)
	}
	defer parser.Close()

	classes, err := parser.GetClassesByPackage()
	if err != nil {
		t.Fatalf("failed to get classes by package: %v", err)
	}

	if len(classes) != 1 {
		t.Fatalf("expected 1 package, got %d", len(classes))
	}

	defaultPackageClasses, exists := classes["<default>"]
	if !exists {
		t.Fatalf("expected default package to exist")
	}

	if len(defaultPackageClasses) != 1 {
		t.Fatalf("expected 1 class in default package, got %d", len(defaultPackageClasses))
	}

	classInfo := defaultPackageClasses[0]
	if classInfo.SimpleName != "Hello" {
		t.Errorf("expected SimpleName 'Hello', got '%s'", classInfo.SimpleName)
	}
}

func TestHasClass(t *testing.T) {
	parser := NewParser("testdata/sample.jar")
	err := parser.Open()
	if err != nil {
		t.Fatalf("failed to open valid JAR file: %v", err)
	}
	defer parser.Close()

	exists, err := parser.HasClass("Hello")
	if err != nil {
		t.Fatalf("failed to check class existence: %v", err)
	}
	if !exists {
		t.Errorf("expected Hello.class to exist")
	}

	exists, err = parser.HasClass("NonExistent")
	if err != nil {
		t.Fatalf("failed to check class existence: %v", err)
	}
	if exists {
		t.Errorf("expected NonExistent.class to not exist")
	}
}

func TestGetClass(t *testing.T) {
	parser := NewParser("testdata/sample.jar")
	err := parser.Open()
	if err != nil {
		t.Fatalf("failed to open valid JAR file: %v", err)
	}
	defer parser.Close()

	classInfo, err := parser.GetClass("Hello")
	if err != nil {
		t.Fatalf("failed to get class: %v", err)
	}

	if classInfo.ClassName != "Hello" {
		t.Errorf("expected ClassName 'Hello', got '%s'", classInfo.ClassName)
	}

	_, err = parser.GetClass("NonExistent")
	if err == nil {
		t.Fatalf("expected error for non-existent class, got nil")
	}
}
