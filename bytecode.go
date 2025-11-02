package jarparser

import (
	"encoding/binary"
	"fmt"
)

type ClassFile struct {
	MinorVersion uint16
	MajorVersion uint16
	ClassName    string
	SuperClass   string
	Interfaces   []string
	Fields       []FieldInfo
	Methods      []MethodInfo
	AccessFlags  uint16
}

type FieldInfo struct {
	Name        string
	Descriptor  string
	AccessFlags uint16
}

type MethodInfo struct {
	Name        string
	Descriptor  string
	AccessFlags uint16
	Signature   string
}

const (
	AccPublic    = 0x0001
	AccPrivate   = 0x0002
	AccProtected = 0x0004
	AccStatic    = 0x0008
	AccFinal     = 0x0010
	AccInterface = 0x0200
	AccAbstract  = 0x0400
)

func (p *Parser) ParseClassFile(className string) (*ClassFile, error) {
	if err := p.ensureOpen(); err != nil {
		return nil, err
	}

	classPath := className
	if !endsWith(classPath, ".class") {
		classPath = replaceAll(className, ".", "/") + ".class"
	}

	content, err := p.ReadFile(classPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read class file: %w", err)
	}

	return parseClassBytes(content)
}

func parseClassBytes(data []byte) (*ClassFile, error) {
	reader := &bytecodeReader{data: data, pos: 0}

	// Verify magic number (0xCAFEBABE)
	magic := reader.readU4()
	if magic != 0xCAFEBABE {
		return nil, fmt.Errorf("invalid class file: magic number mismatch")
	}

	classFile := &ClassFile{}

	// Read version
	classFile.MinorVersion = reader.readU2()
	classFile.MajorVersion = reader.readU2()

	// Read constant pool
	constantPool, err := reader.readConstantPool()
	if err != nil {
		return nil, fmt.Errorf("failed to read constant pool: %w", err)
	}

	// Read access flags
	classFile.AccessFlags = reader.readU2()

	// Read this class
	thisClass := reader.readU2()
	classFile.ClassName = constantPool.getClassName(thisClass)

	// Read super class
	superClass := reader.readU2()
	if superClass != 0 {
		classFile.SuperClass = constantPool.getClassName(superClass)
	}

	// Read interfaces
	interfaceCount := reader.readU2()
	classFile.Interfaces = make([]string, interfaceCount)
	for i := uint16(0); i < interfaceCount; i++ {
		interfaceIndex := reader.readU2()
		classFile.Interfaces[i] = constantPool.getClassName(interfaceIndex)
	}

	// Read fields
	fieldCount := reader.readU2()
	classFile.Fields = make([]FieldInfo, fieldCount)
	for i := uint16(0); i < fieldCount; i++ {
		field, err := reader.readFieldInfo(constantPool)
		if err != nil {
			return nil, fmt.Errorf("failed to read field: %w", err)
		}
		classFile.Fields[i] = field
	}

	// Read methods
	methodCount := reader.readU2()
	classFile.Methods = make([]MethodInfo, methodCount)
	for i := uint16(0); i < methodCount; i++ {
		method, err := reader.readMethodInfo(constantPool)
		if err != nil {
			return nil, fmt.Errorf("failed to read method: %w", err)
		}
		classFile.Methods[i] = method
	}

	return classFile, nil
}

type bytecodeReader struct {
	data []byte
	pos  int
}

func (r *bytecodeReader) readU1() uint8 {
	val := r.data[r.pos]
	r.pos++
	return val
}

func (r *bytecodeReader) readU2() uint16 {
	val := binary.BigEndian.Uint16(r.data[r.pos:])
	r.pos += 2
	return val
}

func (r *bytecodeReader) readU4() uint32 {
	val := binary.BigEndian.Uint32(r.data[r.pos:])
	r.pos += 4
	return val
}

func (r *bytecodeReader) readBytes(n int) []byte {
	val := r.data[r.pos : r.pos+n]
	r.pos += n
	return val
}

// constantPool represents the constant pool
type constantPool struct {
	entries []cpInfo
}

type cpInfo interface {
	tag() uint8
}

type cpUtf8 struct {
	value string
}

func (c cpUtf8) tag() uint8 { return 1 }

type cpClass struct {
	nameIndex uint16
}

func (c cpClass) tag() uint8 { return 7 }

type cpNameAndType struct {
	nameIndex       uint16
	descriptorIndex uint16
}

func (c cpNameAndType) tag() uint8 { return 12 }

// readConstantPool reads the constant pool
func (r *bytecodeReader) readConstantPool() (*constantPool, error) {
	count := r.readU2()
	pool := &constantPool{
		entries: make([]cpInfo, count),
	}

	// Constant pool indices start at 1
	for i := uint16(1); i < count; i++ {
		tag := r.readU1()

		switch tag {
		case 1: // UTF8
			length := r.readU2()
			bytes := r.readBytes(int(length))
			pool.entries[i] = cpUtf8{value: string(bytes)}

		case 7: // Class
			nameIndex := r.readU2()
			pool.entries[i] = cpClass{nameIndex: nameIndex}

		case 8: // String
			r.readU2()
			pool.entries[i] = nil

		case 3, 4: // Integer, Float
			r.readU4()
			pool.entries[i] = nil

		case 5, 6: // Long, Double (takes 2 entries)
			r.readU4()
			r.readU4()
			pool.entries[i] = nil
			i++ // Skip next entry

		case 9, 10, 11: // Fieldref, Methodref, InterfaceMethodref
			r.readU2() // class_index
			r.readU2() // name_and_type_index
			pool.entries[i] = nil

		case 12: // NameAndType
			nameIndex := r.readU2()
			descriptorIndex := r.readU2()
			pool.entries[i] = cpNameAndType{
				nameIndex:       nameIndex,
				descriptorIndex: descriptorIndex,
			}

		case 15: // MethodHandle
			r.readU1()
			r.readU2()
			pool.entries[i] = nil

		case 16: // MethodType
			r.readU2()
			pool.entries[i] = nil

		case 18: // InvokeDynamic
			r.readU2()
			r.readU2()
			pool.entries[i] = nil

		default:
			return nil, fmt.Errorf("unknown constant pool tag: %d", tag)
		}
	}

	return pool, nil
}

func (cp *constantPool) getString(index uint16) string {
	if index == 0 || int(index) >= len(cp.entries) {
		return ""
	}
	if utf8, ok := cp.entries[index].(cpUtf8); ok {
		return utf8.value
	}
	return ""
}

func (cp *constantPool) getClassName(index uint16) string {
	if index == 0 || int(index) >= len(cp.entries) {
		return ""
	}
	if class, ok := cp.entries[index].(cpClass); ok {
		name := cp.getString(class.nameIndex)
		return replaceAll(name, "/", ".")
	}
	return ""
}

func (r *bytecodeReader) readFieldInfo(pool *constantPool) (FieldInfo, error) {
	accessFlags := r.readU2()
	nameIndex := r.readU2()
	descriptorIndex := r.readU2()
	attributeCount := r.readU2()

	// Skip attributes
	for range attributeCount {
		r.readU2()               // attribute_name_index
		length := r.readU4()     // attribute_length
		r.readBytes(int(length)) // info
	}

	return FieldInfo{
		Name:        pool.getString(nameIndex),
		Descriptor:  pool.getString(descriptorIndex),
		AccessFlags: accessFlags,
	}, nil
}

func (r *bytecodeReader) readMethodInfo(pool *constantPool) (MethodInfo, error) {
	accessFlags := r.readU2()
	nameIndex := r.readU2()
	descriptorIndex := r.readU2()
	attributeCount := r.readU2()

	// Skip attributes
	for range attributeCount {
		r.readU2()               // attribute_name_index
		length := r.readU4()     // attribute_length
		r.readBytes(int(length)) // info
	}

	name := pool.getString(nameIndex)
	descriptor := pool.getString(descriptorIndex)

	return MethodInfo{
		Name:        name,
		Descriptor:  descriptor,
		AccessFlags: accessFlags,
		Signature:   formatMethodSignature(name, descriptor),
	}, nil
}

func formatMethodSignature(name, descriptor string) string {
	return name + descriptor
}

func endsWith(s, suffix string) bool {
	return len(s) >= len(suffix) && s[len(s)-len(suffix):] == suffix
}

func replaceAll(s, old, new string) string {
	result := ""
	for i := 0; i < len(s); i++ {
		if i <= len(s)-len(old) && s[i:i+len(old)] == old {
			result += new
			i += len(old) - 1
		} else {
			result += string(s[i])
		}
	}
	return result
}

func (cf *ClassFile) IsPublic() bool    { return cf.AccessFlags&AccPublic != 0 }
func (cf *ClassFile) IsInterface() bool { return cf.AccessFlags&AccInterface != 0 }
func (cf *ClassFile) IsAbstract() bool  { return cf.AccessFlags&AccAbstract != 0 }
func (cf *ClassFile) IsFinal() bool     { return cf.AccessFlags&AccFinal != 0 }

func (f *FieldInfo) IsPublic() bool  { return f.AccessFlags&AccPublic != 0 }
func (f *FieldInfo) IsPrivate() bool { return f.AccessFlags&AccPrivate != 0 }
func (f *FieldInfo) IsStatic() bool  { return f.AccessFlags&AccStatic != 0 }
func (f *FieldInfo) IsFinal() bool   { return f.AccessFlags&AccFinal != 0 }

func (m *MethodInfo) IsPublic() bool  { return m.AccessFlags&AccPublic != 0 }
func (m *MethodInfo) IsPrivate() bool { return m.AccessFlags&AccPrivate != 0 }
func (m *MethodInfo) IsStatic() bool  { return m.AccessFlags&AccStatic != 0 }
func (m *MethodInfo) IsFinal() bool   { return m.AccessFlags&AccFinal != 0 }

func (cf *ClassFile) GetPublicMethods() []MethodInfo {
	var methods []MethodInfo
	for _, method := range cf.Methods {
		if method.IsPublic() {
			methods = append(methods, method)
		}
	}
	return methods
}

func (cf *ClassFile) GetPublicFields() []FieldInfo {
	var fields []FieldInfo
	for _, field := range cf.Fields {
		if field.IsPublic() {
			fields = append(fields, field)
		}
	}
	return fields
}

func (cf *ClassFile) GetMethodByName(name string) *MethodInfo {
	for i := range cf.Methods {
		if cf.Methods[i].Name == name {
			return &cf.Methods[i]
		}
	}
	return nil
}

func (cf *ClassFile) HasMethod(name string) bool {
	return cf.GetMethodByName(name) != nil
}

func (cf *ClassFile) GetJavaVersion() string {
	versions := map[uint16]string{
		45: "Java 1.1",
		46: "Java 1.2",
		47: "Java 1.3",
		48: "Java 1.4",
		49: "Java 5",
		50: "Java 6",
		51: "Java 7",
		52: "Java 8",
		53: "Java 9",
		54: "Java 10",
		55: "Java 11",
		56: "Java 12",
		57: "Java 13",
		58: "Java 14",
		59: "Java 15",
		60: "Java 16",
		61: "Java 17",
		62: "Java 18",
		63: "Java 19",
		64: "Java 20",
		65: "Java 21",
	}

	if ver, ok := versions[cf.MajorVersion]; ok {
		return ver
	}
	return fmt.Sprintf("unknown (class version %d.%d)", cf.MajorVersion, cf.MinorVersion)
}
