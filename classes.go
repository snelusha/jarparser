package jarparser

import (
	"fmt"
	"strings"
)

type ClassInfo struct {
	Path        string
	ClassName   string
	PackageName string
	SimpleName  string
}

func (p *Parser) GetClasses() ([]ClassInfo, error) {
	if err := p.ensureOpen(); err != nil {
		return nil, err
	}
	// Use cache built at Open(); build lazily if missing
	if p.classesCache == nil {
		p.classesCache = make([]ClassInfo, 0, len(p.reader.File))
		for _, file := range p.reader.File {
			if file.FileInfo().IsDir() || !strings.HasSuffix(file.Name, ".class") {
				continue
			}
			classInfo := parseClassPath(file.Name)
			p.classesCache = append(p.classesCache, classInfo)
		}
	}
	out := make([]ClassInfo, len(p.classesCache))
	copy(out, p.classesCache)
	return out, nil
}

func (p *Parser) GetClassCount() (int, error) {
	classes, err := p.GetClasses()
	if err != nil {
		return 0, err
	}
	return len(classes), nil
}

func (p *Parser) GetClassesByPackage() (map[string][]ClassInfo, error) {
	classes, err := p.GetClasses()
	if err != nil {
		return nil, err
	}
	packageMap := make(map[string][]ClassInfo)
	for _, class := range classes {
		pkg := class.PackageName
		if pkg == "" {
			pkg = "<default>"
		}
		packageMap[pkg] = append(packageMap[pkg], class)
	}
	return packageMap, nil
}

func (p *Parser) HasClass(className string) (bool, error) {
	if err := p.ensureOpen(); err != nil {
		return false, err
	}

	classPath := strings.ReplaceAll(className, ".", "/") + ".class"

	_, err := p.findFile(classPath)
	if err != nil {
		return false, nil
	}

	return true, nil
}

func (p *Parser) GetClass(className string) (*ClassInfo, error) {
	if err := p.ensureOpen(); err != nil {
		return nil, err
	}

	classPath := strings.ReplaceAll(className, ".", "/") + ".class"

	file, err := p.findFile(classPath)
	if err != nil {
		return nil, fmt.Errorf("class %s not found: %w", className, err)
	}

	classInfo := parseClassPath(file.Name)
	return &classInfo, nil
}

func parseClassPath(path string) ClassInfo {
	pathWithoutExt := strings.TrimSuffix(path, ".class")

	className := strings.ReplaceAll(pathWithoutExt, "/", ".")

	lastDot := strings.LastIndex(className, ".")
	var packageName, simpleName string

	if lastDot > 0 {
		packageName = className[:lastDot]
		simpleName = className[lastDot+1:]
	} else {
		packageName = ""
		simpleName = className
	}

	return ClassInfo{
		Path:        path,
		ClassName:   className,
		PackageName: packageName,
		SimpleName:  simpleName,
	}
}
