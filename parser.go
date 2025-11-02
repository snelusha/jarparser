package jarparser

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
)

type Parser struct {
	path   string
	reader *zip.ReadCloser
}

func NewParser(path string) *Parser {
	return &Parser{path: path}
}

func (p *Parser) Open() error {
	if _, err := os.Stat(p.path); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("file does not exist: %s", p.path)
		}
		return fmt.Errorf("error accessing file: %v", err)
	}

	reader, err := zip.OpenReader(p.path)
	if err != nil {
		return fmt.Errorf("failed to open JAR file: %v", err)
	}

	p.reader = reader

	return nil
}

func (p *Parser) Close() error {
	if p.reader == nil {
		return nil
	}

	if err := p.reader.Close(); err != nil {
		return fmt.Errorf("failed to close JAR file: %v", err)
	}

	p.reader = nil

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

	files := make([]string, 0, len(p.reader.File))

	for _, file := range p.reader.File {
		if !file.FileInfo().IsDir() {
			files = append(files, file.Name)
		}
	}

	return files, nil
}

func (p Parser) GetFileCount() (int, error) {
	if err := p.ensureOpen(); err != nil {
		return 0, err
	}

	count := 0

	for _, file := range p.reader.File {
		if !file.FileInfo().IsDir() {
			count = count + 1
		}
	}

	return count, nil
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

func (p Parser) findFile(name string) (*zip.File, error) {
	if err := p.ensureOpen(); err != nil {
		return nil, err
	}

	for _, file := range p.reader.File {
		if file.Name == name {
			return file, nil
		}
	}

	return nil, fmt.Errorf("file not found in JAR: %s", name)
}
