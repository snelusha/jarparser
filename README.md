# jarparser

[![Go Reference](https://pkg.go.dev/badge/github.com/snelusha/jarparser.svg)](https://pkg.go.dev/github.com/snelusha/jarparser)
[![Go Report Card](https://goreportcard.com/badge/github.com/snelusha/jarparser)](https://goreportcard.com/report/github.com/snelusha/jarparser)

A lightweight, zero-dependency Go library for parsing and analyzing Java JAR files.

## Features

- Parse JAR archives and read files
- Extract class information and metadata
- Parse JAR manifests
- Analyze Java bytecode (methods, fields, interfaces)
- Zero external dependencies

## Installation

```bash
go get github.com/snelusha/jarparser
```

## Quick Start

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/snelusha/jarparser"
)

func main() {
    parser := jarparser.NewParser("example.jar")
    if err := parser.Open(); err != nil {
        log.Fatal(err)
    }
    defer parser.Close()

    classes, _ := parser.GetClasses()
    fmt.Printf("Found %d classes\n", len(classes))
}
```

## Usage

### File Operations

```go
parser := jarparser.NewParser("app.jar")
parser.Open()
defer parser.Close()

// List all files
files, _ := parser.ListFiles()

// Read specific file
data, _ := parser.ReadFile("config.properties")
```

### Class Discovery

```go
// Get all classes
classes, _ := parser.GetClasses()
for _, class := range classes {
    fmt.Println(class.ClassName, class.PackageName)
}

// Check if class exists
exists, _ := parser.HasClass("com.example.Main")

// Group classes by package
packages, _ := parser.GetClassesByPackage()
```

### Manifest Parsing

```go
manifest, _ := parser.GetManifest()
fmt.Println("Version:", manifest.ManifestVersion)
fmt.Println("Main-Class:", manifest.MainClass)

// Get custom attributes
version, ok := manifest.GetAttribute("Implementation-Version")
```

### Bytecode Analysis

```go
classFile, _ := parser.ParseClassFile("com.example.MyClass")

// Class metadata
fmt.Println("Java Version:", classFile.GetJavaVersion())
fmt.Println("Super Class:", classFile.SuperClass)
fmt.Println("Is Public:", classFile.IsPublic())

// Methods and fields
for _, method := range classFile.GetPublicMethods() {
    fmt.Println("Method:", method.Name, method.Descriptor)
}

for _, field := range classFile.GetPublicFields() {
    fmt.Println("Field:", field.Name, field.Descriptor)
}
```

## API Reference

### Types

```go
type Parser struct { ... }
type ClassInfo struct {
    Path        string
    ClassName   string
    PackageName string
    SimpleName  string
}
type Manifest struct {
    ManifestVersion string
    CreatedBy       string
    MainClass       string
    ClassPath       string
    Attributes      map[string]string
}
type ClassFile struct {
    MajorVersion uint16
    MinorVersion uint16
    ClassName    string
    SuperClass   string
    Interfaces   []string
    Fields       []FieldInfo
    Methods      []MethodInfo
    AccessFlags  uint16
}
```

### Methods

**Parser**
- `NewParser(path string) *Parser`
- `Open() error`
- `Close() error`
- `ListFiles() ([]string, error)`
- `ReadFile(filename string) ([]byte, error)`
- `GetClasses() ([]ClassInfo, error)`
- `GetClassesByPackage() (map[string][]ClassInfo, error)`
- `HasClass(className string) (bool, error)`
- `GetManifest() (*Manifest, error)`
- `ParseClassFile(className string) (*ClassFile, error)`

**ClassFile**
- `GetJavaVersion() string`
- `IsPublic/IsInterface/IsAbstract/IsFinal() bool`
- `GetPublicMethods() []MethodInfo`
- `GetPublicFields() []FieldInfo`
- `HasMethod(name string) bool`

## Requirements

Go 1.18 or higher

## License

MIT License - See LICENSE file for details

## Contributing

Contributions welcome! Please open an issue or submit a pull request.
