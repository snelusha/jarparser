package jarparser

import (
	"testing"
)

func TestParseClassBytes_MagicNumber(t *testing.T) {
	invalidData := []byte{0xDE, 0xAD, 0xBE, 0xEF}
	_, err := parseClassBytes(invalidData)

	if err == nil {
		t.Error("Expected error for invalid magic number")
	}
}

func TestBytecodeReader(t *testing.T) {
	data := []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08}
	reader := &bytecodeReader{data: data, pos: 0}

	if reader.readU1() != 0x01 {
		t.Error("readU1 failed")
	}

	if reader.readU2() != 0x0203 {
		t.Error("readU2 failed")
	}

	if reader.readU4() != 0x04050607 {
		t.Error("readU4 failed")
	}
}

func TestAccessFlags(t *testing.T) {
	cf := &ClassFile{AccessFlags: AccPublic | AccFinal}

	if !cf.IsPublic() {
		t.Error("IsPublic() should return true")
	}

	if !cf.IsFinal() {
		t.Error("IsFinal() should return true")
	}

	if cf.IsAbstract() {
		t.Error("IsAbstract() should return false")
	}
}

func TestMethodHelpers(t *testing.T) {
	cf := &ClassFile{
		Methods: []MethodInfo{
			{Name: "main", AccessFlags: AccPublic | AccStatic},
			{Name: "helper", AccessFlags: AccPrivate},
		},
	}

	if !cf.HasMethod("main") {
		t.Error("HasMethod('main') should return true")
	}

	if cf.HasMethod("nonexistent") {
		t.Error("HasMethod('nonexistent') should return false")
	}

	main := cf.GetMethodByName("main")
	if main == nil {
		t.Fatal("GetMethodByName('main') should not return nil")
	}

	if !main.IsPublic() || !main.IsStatic() {
		t.Error("main method should be public static")
	}
}

func TestGetJavaVersion(t *testing.T) {
	tests := []struct {
		major    uint16
		expected string
	}{
		{52, "Java 8"},
		{55, "Java 11"},
		{61, "Java 17"},
		{65, "Java 21"},
	}

	for _, tt := range tests {
		cf := &ClassFile{MajorVersion: tt.major}
		version := cf.GetJavaVersion()
		if version != tt.expected {
			t.Errorf("Expected %s, got %s", tt.expected, version)
		}
	}
}

func TestParseClassFile(t *testing.T) {
	parser := NewParser("testdata/sample.jar")
	err := parser.Open()
	if err != nil {
		t.Fatalf("failed to open valid JAR file: %v", err)
	}
	defer parser.Close()

	cf, err := parser.ParseClassFile("Hello.class")
	if err != nil {
		t.Fatalf("Failed to parse class file: %v", err)
	}

	if len(cf.Methods) == 0 {
		t.Error("parsed class file should have methods")
	}
}

func TestParseInvalidClassFile(t *testing.T) {
	parser := NewParser("testdata/sample.jar")
	err := parser.Open()
	if err != nil {
		t.Fatalf("failed to open valid JAR file: %v", err)
	}
	defer parser.Close()

	_, err = parser.ParseClassFile("Invalid.class")
	if err == nil {
		t.Fatal("Expected error when parsing invalid class file, got nil")
	}
}
