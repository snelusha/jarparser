package jarparser

import "strings"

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

	var classes []ClassInfo

	for _, file := range p.reader.File {
		if file.FileInfo().IsDir() || !strings.HasSuffix(file.Name, ".class") {
			continue
		}

		classInfo := parseClassPath(file.Name)
		classes = append(classes, classInfo)
	}

	return classes, nil
}

func (p *Parser) GetClassCount() (int, error) {
	classes, err := p.GetClasses()
	if err != nil {
		return 0, err
	}

	return len(classes), nil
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
