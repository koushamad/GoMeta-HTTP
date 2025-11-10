package parser

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"

	"github.com/kousha/gometa/errors"
)

// TypeResolver resolves custom types to their definitions using go/types
type TypeResolver struct {
	fset     *token.FileSet
	packages map[string]*types.Package
	info     *types.Info
}

// NewTypeResolver creates a new type resolver
func NewTypeResolver() *TypeResolver {
	return &TypeResolver{
		fset:     token.NewFileSet(),
		packages: make(map[string]*types.Package),
		info: &types.Info{
			Types:      make(map[ast.Expr]types.TypeAndValue),
			Defs:       make(map[*ast.Ident]types.Object),
			Uses:       make(map[*ast.Ident]types.Object),
			Implicits:  make(map[ast.Node]types.Object),
			Selections: make(map[*ast.SelectorExpr]*types.Selection),
			Scopes:     make(map[ast.Node]*types.Scope),
		},
	}
}

// ResolvedType contains complete type information
type ResolvedType struct {
	// Name is the type name
	Name string

	// QualifiedName includes package path (e.g., "github.com/user/pkg.Type")
	QualifiedName string

	// Package is the package path
	Package string

	// Kind is the type kind (struct, interface, basic, etc.)
	Kind types.BasicKind

	// IsBasic indicates if this is a basic Go type
	IsBasic bool

	// IsStruct indicates if this is a struct type
	IsStruct bool

	// IsInterface indicates if this is an interface type
	IsInterface bool

	// IsPointer indicates if this is a pointer type
	IsPointer bool

	// IsSlice indicates if this is a slice type
	IsSlice bool

	// IsMap indicates if this is a map type
	IsMap bool

	// ElementType is the element type for slices
	ElementType *ResolvedType

	// KeyType is the key type for maps
	KeyType *ResolvedType

	// ValueType is the value type for maps
	ValueType *ResolvedType

	// Fields are the struct fields (if IsStruct)
	Fields []*ResolvedField

	// Methods are the type methods
	Methods []*ResolvedMethod

	// Underlying is the underlying type info
	Underlying types.Type
}

// ResolvedField contains field information
type ResolvedField struct {
	Name      string
	Type      *ResolvedType
	Tag       string
	Exported  bool
	Embedded  bool
	Anonymous bool
}

// ResolvedMethod contains method information
type ResolvedMethod struct {
	Name      string
	Signature string
	Exported  bool
}

// ResolveType resolves a type string to its complete definition
func (tr *TypeResolver) ResolveType(typeStr string, pkgPath string) (*ResolvedType, error) {
	if typeStr == "" {
		return nil, errors.NewInvalidInput("type string", "cannot be empty").
			WithModule("parser").
			WithOperation("ResolveType")
	}

	// Handle basic types
	if IsPrimitiveType(typeStr) {
		return tr.resolveBasicType(typeStr), nil
	}

	// Handle pointer types
	if strings.HasPrefix(typeStr, "*") {
		baseType := strings.TrimPrefix(typeStr, "*")
		resolved, err := tr.ResolveType(baseType, pkgPath)
		if err != nil {
			return nil, err
		}
		return &ResolvedType{
			Name:          "*" + resolved.Name,
			QualifiedName: "*" + resolved.QualifiedName,
			Package:       resolved.Package,
			IsPointer:     true,
			ElementType:   resolved,
		}, nil
	}

	// Handle slice types
	if strings.HasPrefix(typeStr, "[]") {
		elementType := strings.TrimPrefix(typeStr, "[]")
		resolved, err := tr.ResolveType(elementType, pkgPath)
		if err != nil {
			return nil, err
		}
		return &ResolvedType{
			Name:          "[]" + resolved.Name,
			QualifiedName: "[]" + resolved.QualifiedName,
			Package:       resolved.Package,
			IsSlice:       true,
			ElementType:   resolved,
		}, nil
	}

	// Handle map types
	if strings.HasPrefix(typeStr, "map[") {
		keyType, valueType := ExtractMapTypes(typeStr)
		resolvedKey, err := tr.ResolveType(keyType, pkgPath)
		if err != nil {
			return nil, errors.WrapInternal(err, "failed to resolve map key type").
				WithContext("key_type", keyType).
				WithContext("type_string", typeStr).
				WithModule("parser").
				WithOperation("ResolveType")
		}
		resolvedValue, err := tr.ResolveType(valueType, pkgPath)
		if err != nil {
			return nil, errors.WrapInternal(err, "failed to resolve map value type").
				WithContext("value_type", valueType).
				WithContext("type_string", typeStr).
				WithModule("parser").
				WithOperation("ResolveType")
		}
		return &ResolvedType{
			Name:          typeStr,
			QualifiedName: typeStr,
			IsMap:         true,
			KeyType:       resolvedKey,
			ValueType:     resolvedValue,
		}, nil
	}

	// For custom types, we need package information
	return tr.resolveCustomType(typeStr, pkgPath)
}

// resolveBasicType resolves basic Go types
func (tr *TypeResolver) resolveBasicType(typeStr string) *ResolvedType {
	return &ResolvedType{
		Name:          typeStr,
		QualifiedName: typeStr,
		IsBasic:       true,
	}
}

// resolveCustomType resolves custom types from packages
func (tr *TypeResolver) resolveCustomType(typeStr string, pkgPath string) (*ResolvedType, error) {
	// Extract package and type name
	var pkg, typeName string

	if strings.Contains(typeStr, ".") {
		parts := strings.SplitN(typeStr, ".", 2)
		pkg = parts[0]
		typeName = parts[1]
	} else {
		// No package qualifier, use current package
		typeName = typeStr
		pkg = pkgPath
	}

	// Try to load the package
	if pkg != "" && pkgPath != "" {
		// For now, return a basic resolved type
		// Full implementation would use go/types to load and inspect the package
		return &ResolvedType{
			Name:          typeName,
			QualifiedName: pkg + "." + typeName,
			Package:       pkg,
			IsStruct:      true, // Assume struct for custom types
		}, nil
	}

	return &ResolvedType{
		Name:          typeName,
		QualifiedName: typeName,
		Package:       pkg,
	}, nil
}

// LoadPackage loads and type-checks a Go package
func (tr *TypeResolver) LoadPackage(pkgPath string) (*types.Package, error) {
	// Check cache
	if pkg, ok := tr.packages[pkgPath]; ok {
		return pkg, nil
	}

	// Parse the package directory
	files, err := tr.parsePackageFiles(pkgPath)
	if err != nil {
		return nil, errors.WrapInternal(err, "failed to parse package files").
			WithContext("package_path", pkgPath).
			WithModule("parser").
			WithOperation("LoadPackage")
	}

	// Type-check the package
	config := &types.Config{
		Importer: importer.Default(),
	}

	pkg, err := config.Check(pkgPath, tr.fset, files, tr.info)
	if err != nil {
		return nil, errors.WrapInternal(err, "failed to type-check package").
			WithContext("package_path", pkgPath).
			WithModule("parser").
			WithOperation("LoadPackage")
	}

	// Cache the package
	tr.packages[pkgPath] = pkg

	return pkg, nil
}

// parsePackageFiles parses all Go files in a directory
func (tr *TypeResolver) parsePackageFiles(dirPath string) ([]*ast.File, error) {
	pattern := filepath.Join(dirPath, "*.go")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return nil, errors.WrapInternal(err, "failed to glob files").
			WithContext("pattern", pattern).
			WithContext("directory", dirPath).
			WithModule("parser").
			WithOperation("parsePackageFiles")
	}

	files := make([]*ast.File, 0, len(matches))
	for _, path := range matches {
		// Skip test files
		if strings.HasSuffix(path, "_test.go") {
			continue
		}

		file, err := parser.ParseFile(tr.fset, path, nil, parser.ParseComments)
		if err != nil {
			return nil, errors.WrapInternal(err, "failed to parse file").
				WithContext("file", path).
				WithContext("directory", dirPath).
				WithModule("parser").
				WithOperation("parsePackageFiles")
		}

		files = append(files, file)
	}

	return files, nil
}

// GetTypeInfo returns detailed type information for an identifier
func (tr *TypeResolver) GetTypeInfo(ident *ast.Ident) (*ResolvedType, error) {
	if ident == nil {
		return nil, errors.NewInvalidInput("identifier", "cannot be nil").
			WithModule("parser").
			WithOperation("GetTypeInfo")
	}

	// Look up the type in our info
	obj := tr.info.Defs[ident]
	if obj == nil {
		obj = tr.info.Uses[ident]
	}

	if obj == nil {
		return nil, errors.NewNotFound("type information", ident.Name).
			WithContext("identifier", ident.Name).
			WithModule("parser").
			WithOperation("GetTypeInfo")
	}

	return tr.convertTypesObject(obj), nil
}

// convertTypesObject converts types.Object to ResolvedType
func (tr *TypeResolver) convertTypesObject(obj types.Object) *ResolvedType {
	if obj == nil {
		return nil
	}

	t := obj.Type()
	result := &ResolvedType{
		Name:       obj.Name(),
		Package:    obj.Pkg().Path(),
		Underlying: t,
	}

	// Analyze the type
	switch ut := t.Underlying().(type) {
	case *types.Struct:
		result.IsStruct = true
		result.Fields = tr.extractStructFields(ut)
	case *types.Interface:
		result.IsInterface = true
	case *types.Pointer:
		result.IsPointer = true
		// Recursively resolve element type
		if named, ok := ut.Elem().(*types.Named); ok {
			result.ElementType = tr.convertTypesObject(named.Obj())
		}
	case *types.Slice:
		result.IsSlice = true
		// Resolve element type
		if named, ok := ut.Elem().(*types.Named); ok {
			result.ElementType = tr.convertTypesObject(named.Obj())
		}
	case *types.Map:
		result.IsMap = true
		// Resolve key and value types
		if named, ok := ut.Key().(*types.Named); ok {
			result.KeyType = tr.convertTypesObject(named.Obj())
		}
		if named, ok := ut.Elem().(*types.Named); ok {
			result.ValueType = tr.convertTypesObject(named.Obj())
		}
	case *types.Basic:
		result.IsBasic = true
		result.Kind = ut.Kind()
	}

	// Extract methods
	if named, ok := t.(*types.Named); ok {
		result.Methods = tr.extractMethods(named)
	}

	result.QualifiedName = result.Package + "." + result.Name

	return result
}

// extractStructFields extracts fields from a struct type
func (tr *TypeResolver) extractStructFields(st *types.Struct) []*ResolvedField {
	fields := make([]*ResolvedField, 0, st.NumFields())

	for i := 0; i < st.NumFields(); i++ {
		field := st.Field(i)
		tag := st.Tag(i)

		resolvedField := &ResolvedField{
			Name:      field.Name(),
			Tag:       tag,
			Exported:  field.Exported(),
			Embedded:  field.Embedded(),
			Anonymous: field.Anonymous(),
		}

		// Resolve field type
		if named, ok := field.Type().(*types.Named); ok {
			resolvedField.Type = tr.convertTypesObject(named.Obj())
		} else {
			// For non-named types, create a basic resolved type
			resolvedField.Type = &ResolvedType{
				Name: field.Type().String(),
			}
		}

		fields = append(fields, resolvedField)
	}

	return fields
}

// extractMethods extracts methods from a named type
func (tr *TypeResolver) extractMethods(named *types.Named) []*ResolvedMethod {
	methods := make([]*ResolvedMethod, 0, named.NumMethods())

	for i := 0; i < named.NumMethods(); i++ {
		method := named.Method(i)

		resolvedMethod := &ResolvedMethod{
			Name:      method.Name(),
			Signature: method.Type().String(),
			Exported:  method.Exported(),
		}

		methods = append(methods, resolvedMethod)
	}

	return methods
}

// ResolveImport resolves an import path to a package
func (tr *TypeResolver) ResolveImport(importPath string) (*types.Package, error) {
	imp := importer.Default()
	pkg, err := imp.Import(importPath)
	if err != nil {
		return nil, errors.WrapInternal(err, "failed to import package").
			WithContext("import_path", importPath).
			WithModule("parser").
			WithOperation("ResolveImport")
	}

	tr.packages[importPath] = pkg
	return pkg, nil
}

// FindTypeInPackage finds a type by name in a package
func (tr *TypeResolver) FindTypeInPackage(pkg *types.Package, typeName string) (*ResolvedType, error) {
	if pkg == nil {
		return nil, errors.NewInvalidInput("package", "cannot be nil").
			WithModule("parser").
			WithOperation("FindTypeInPackage")
	}

	scope := pkg.Scope()
	obj := scope.Lookup(typeName)
	if obj == nil {
		return nil, errors.NewNotFound("type", typeName).
			WithContext("type_name", typeName).
			WithContext("package", pkg.Path()).
			WithModule("parser").
			WithOperation("FindTypeInPackage")
	}

	return tr.convertTypesObject(obj), nil
}

// String returns formatted resolved type representation
func (rt *ResolvedType) String() string {
	if rt.IsPointer {
		return "*" + rt.Name
	}
	if rt.IsSlice {
		return "[]" + rt.Name
	}
	if rt.IsMap {
		return "map[...]"
	}
	return rt.QualifiedName
}

// Validate checks ResolvedType validity
func (rt *ResolvedType) Validate() error {
	if rt.Name == "" {
		return errors.NewInvalidInput("type name", "cannot be empty").
			WithModule("parser").
			WithOperation("Validate")
	}
	return nil
}

// IsExported checks if type is exported
func (rt *ResolvedType) IsExported() bool {
	if len(rt.Name) == 0 {
		return false
	}
	first := rune(rt.Name[0])
	return first >= 'A' && first <= 'Z'
}
