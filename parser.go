package jarparser

import (
	"archive/zip"
	"fmt"
	"io"
	"strings"
)

type Parser struct {
	path   string
	reader *zip.ReadCloser
	// optimization caches/indexes built on Open()
	fileIndex    map[string]*zip.File
	fileNames    []string
	fileCount    int
	classesCache []ClassInfo
}

func NewParser(path string) *Parser {
	return &Parser{path: path}
}

func (p *Parser) Open() error {
	// Let zip.OpenReader surface accurate errors; avoid double filesystem hits
	reader, err := zip.OpenReader(p.path)
	if err != nil {
		return fmt.Errorf("failed to open JAR file %q: %w", p.path, err)
	}

	p.reader = reader

	// Build indexes and caches for faster operations
	p.fileIndex = make(map[string]*zip.File, len(p.reader.File))
	p.fileNames = p.fileNames[:0]
	p.fileCount = 0
	p.classesCache = p.classesCache[:0]

	for _, f := range p.reader.File {
		if f.FileInfo().IsDir() {
			continue
		}
		p.fileIndex[f.Name] = f
		p.fileNames = append(p.fileNames, f.Name)
		p.fileCount++
		if strings.HasSuffix(f.Name, ".class") {
			// parseClassPath is in classes.go (same package)
			p.classesCache = append(p.classesCache, parseClassPath(f.Name))
		}
	}

	return nil
}

func (p *Parser) Close() error {
	if p.reader == nil {
		return nil
	}

	if err := p.reader.Close(); err != nil {
		return fmt.Errorf("failed to close JAR file: %w", err)
	}

	p.reader = nil
	p.fileIndex = nil
	p.fileNames = nil
	p.fileCount = 0
	p.classesCache = nil

	return nil
}

func (p Parser) ensureOpen() error {
	if p.reader == nil {
		return fmt.Errorf("JAR file is not opened: call Open() first")
	}
	return nil
}

func (p *Parser) ListFiles() ([]string, error) {
	if err := p.ensureOpen(); err != nil {
		return nil, err
	}
	// Return a copy to avoid external mutation
	out := make([]string, len(p.fileNames))
	copy(out, p.fileNames)
	return out, nil
}

func (p *Parser) GetFileCount() (int, error) {
	if err := p.ensureOpen(); err != nil {
		return 0, err
	}
	return p.fileCount, nil
}

func (p *Parser) ReadFile(filename string) ([]byte, error) {
	if err := p.ensureOpen(); err != nil {
		return nil, err
	}

	file, err := p.findFile(filename)
	if err != nil {
		return nil, fmt.Errorf("file not found: %s", filename)
	}

	rc, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer rc.Close()

	content, err := io.ReadAll(rc)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	return content, nil
}

// ReadFileStream returns a ReadCloser for a file inside the JAR. Caller must Close.
func (p *Parser) ReadFileStream(filename string) (io.ReadCloser, error) {
	if err := p.ensureOpen(); err != nil {
		return nil, err
	}
	f, err := p.findFile(filename)
	if err != nil {
		return nil, fmt.Errorf("file not found: %s", filename)
	}
	rc, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	return rc, nil
}

func (p *Parser) findFile(name string) (*zip.File, error) {
	if err := p.ensureOpen(); err != nil {
		return nil, err
	}
	if p.fileIndex != nil {
		if f, ok := p.fileIndex[name]; ok {
			return f, nil
		}
		return nil, fmt.Errorf("file not found in JAR: %s", name)
	}
	for _, file := range p.reader.File {
		if file.Name == name {
			return file, nil
		}
	}
	return nil, fmt.Errorf("file not found in JAR: %s", name)
}
