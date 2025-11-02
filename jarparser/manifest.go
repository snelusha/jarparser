package jarparser

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

type Manifest struct {
	ManifestVersion string
	CreatedBy       string
	MainClass       string
	ClassPath       string
	Attributes      map[string]string
}

func (p Parser) GetManifest() (*Manifest, error) {
	if err := p.ensureOpen(); err != nil {
		return nil, err
	}

	manifestFile, err := p.findFile("META-INF/MANIFEST.MF")
	if err != nil {
		return nil, fmt.Errorf("manifest not found: %w", err)
	}

	rc, err := manifestFile.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open manifest: %w", err)
	}
	defer rc.Close()

	manifest, err := parseManifest(rc)
	if err != nil {
		return nil, fmt.Errorf("failed to parse manifest: %w", err)
	}

	return manifest, nil
}

func (m *Manifest) setAttribute(key, value string) {
	m.Attributes[key] = value

	switch key {
	case "Manifest-Version":
		m.ManifestVersion = value
	case "Created-By":
		m.CreatedBy = value
	case "Main-Class":
		m.MainClass = value
	case "Class-Path":
		m.ClassPath = value
	}
}

func parseManifest(r io.Reader) (*Manifest, error) {
	manifest := &Manifest{
		Attributes: make(map[string]string),
	}

	scanner := bufio.NewScanner(r)
	var currentKey string
	var currentValue strings.Builder

	for scanner.Scan() {
		line := scanner.Text()

		if line == "" {
			if currentKey != "" {
				manifest.setAttribute(currentKey, strings.TrimSpace(currentValue.String()))
				currentKey = ""
				currentValue.Reset()
			}
			continue
		}

		if len(line) > 0 && (line[0] == ' ' || line[0] == '\t') {
			if currentKey != "" {
				currentValue.WriteString(strings.TrimSpace(line))
			}
			continue
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}

		if currentKey != "" {
			manifest.setAttribute(currentKey, strings.TrimSpace(currentValue.String()))
			currentValue.Reset()
		}

		currentKey = strings.TrimSpace(parts[0])
		currentValue.WriteString(strings.TrimSpace(parts[1]))
	}

	if currentKey != "" {
		manifest.setAttribute(currentKey, strings.TrimSpace(currentValue.String()))
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading manifest: %w", err)
	}

	return manifest, nil
}

func (m Manifest) GetAttribute(key string) (string, bool) {
	value, exists := m.Attributes[key]
	return value, exists
}

func (m Manifest) HasMainClass() bool {
	return m.MainClass != ""
}
