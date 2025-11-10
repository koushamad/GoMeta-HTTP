package parser

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/ioutil"
	"os"
	"path/filepath"

	"github.com/kousha/gometa/errors"
)

// ASTParser is the main parser implementation
type ASTParser struct {
	// fileSet is shared across all parsed files
	fileSet *token.FileSet
}

// NewASTParser creates a new parser instance
func NewASTParser() *ASTParser {
	return &ASTParser{
		fileSet: token.NewFileSet(),
	}
}

// ParseFile parses a single Go source file
func (p *ASTParser) ParseFile(path string) (*ast.File, error) {
	// Check file exists
	if _, err := os.Stat(path); err != nil {
		return nil, errors.WrapFileSystem(err, "stat", path).
			WithModule("parser").
			WithOperation("ParseFile")
	}

	// Read file content
	src, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, errors.WrapFileSystem(err, "read", path).
			WithModule("parser").
			WithOperation("ParseFile")
	}

	// Parse file
	file, err := parser.ParseFile(p.fileSet, path, src, parser.ParseComments)
	if err != nil {
		return nil, errors.WrapInternal(err, "syntax error in file").
			WithContext("file", path).
			WithModule("parser").
			WithOperation("ParseFile")
	}

	return file, nil
}

// ParsePackage parses all Go files in a directory
func (p *ASTParser) ParsePackage(dir string) ([]*ast.File, error) {
	// Check directory exists
	if _, err := os.Stat(dir); err != nil {
		return nil, errors.WrapFileSystem(err, "stat", dir).
			WithModule("parser").
			WithOperation("ParsePackage")
	}

	// List Go files
	entries, err := ioutil.ReadDir(dir)
	if err != nil {
		return nil, errors.WrapFileSystem(err, "read directory", dir).
			WithModule("parser").
			WithOperation("ParsePackage")
	}

	var files []*ast.File
	for _, entry := range entries {
		// Recursively parse subdirectories (for DDD structure with models in domains)
		if entry.IsDir() {
			subDir := filepath.Join(dir, entry.Name())
			subFiles, err := p.ParsePackage(subDir)
			if err != nil {
				// Just continue on error for subdirectories, don't fail
				continue
			}
			files = append(files, subFiles...)
			continue
		}

		// Skip non-.go files
		if filepath.Ext(entry.Name()) != ".go" {
			continue
		}

		// Skip test files
		if filepath.Ext(entry.Name()) == ".go" && len(entry.Name()) > 8 && entry.Name()[len(entry.Name())-8:] == "_test.go" {
			continue
		}

		// Parse file
		filePath := filepath.Join(dir, entry.Name())
		file, err := p.ParseFile(filePath)
		if err != nil {
			return nil, err // Return first error encountered
		}

		files = append(files, file)
	}

	return files, nil
}

// ExtractStructs extracts struct definitions from parsed file
func (p *ASTParser) ExtractStructs(file *ast.File) ([]*StructDefinition, error) {
	// Get file path from FileSet
	filePath := ""
	if file != nil && file.Pos().IsValid() {
		position := p.fileSet.Position(file.Pos())
		filePath = position.Filename
	}

	return p.visitFile(file, filePath)
}

// ExtractStructsFromPackage extracts structs from all files in directory
func (p *ASTParser) ExtractStructsFromPackage(dir string) ([]*StructDefinition, error) {
	files, err := p.ParsePackage(dir)
	if err != nil {
		return nil, err
	}

	var allStructs []*StructDefinition
	for _, file := range files {
		structs, err := p.ExtractStructs(file)
		if err != nil {
			return nil, err
		}
		allStructs = append(allStructs, structs...)
	}

	return allStructs, nil
}

// visitFile traverses AST and extracts structs
func (p *ASTParser) visitFile(file *ast.File, filePath string) ([]*StructDefinition, error) {
	structs := make([]*StructDefinition, 0)

	if file == nil || file.Decls == nil {
		return structs, nil
	}

	// Get package name
	pkgName := ""
	if file.Name != nil {
		pkgName = file.Name.Name
	}

	// Iterate through declarations
	for _, decl := range file.Decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok || genDecl.Tok != token.TYPE {
			continue // Skip non-type declarations
		}

		// Process type specifications
		for _, spec := range genDecl.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}

			// Check if this is a struct type
			structType, ok := typeSpec.Type.(*ast.StructType)
			if !ok {
				continue // Skip non-struct types
			}

			// Extract struct definition
			structDef := p.extractStruct(typeSpec, structType, genDecl.Doc, pkgName, filePath)
			structs = append(structs, structDef)
		}
	}

	return structs, nil
}

// extractStruct extracts a single struct definition
func (p *ASTParser) extractStruct(
	typeSpec *ast.TypeSpec,
	structType *ast.StructType,
	doc *ast.CommentGroup,
	pkgName string,
	filePath string,
) *StructDefinition {
	comments := extractComments(doc)

	// Parse annotations from comments
	annotations, _ := ParseAnnotations(comments)
	// Note: Ignoring errors here as they're not critical for AST parsing
	// Invalid annotations will be caught during validation phase

	return &StructDefinition{
		Name:        typeSpec.Name.Name,
		Package:     pkgName,
		File:        filePath,
		Comments:    comments,
		Fields:      p.extractFields(structType.Fields),
		IsExported:  isExported(typeSpec.Name.Name),
		Line:        p.fileSet.Position(typeSpec.Pos()).Line,
		Column:      p.fileSet.Position(typeSpec.Pos()).Column,
		Annotations: annotations,
	}
}

// extractFields extracts fields from field list
func (p *ASTParser) extractFields(fieldList *ast.FieldList) []*FieldDefinition {
	fields := make([]*FieldDefinition, 0)

	if fieldList == nil || fieldList.List == nil {
		return fields // Handle empty structs
	}

	for _, field := range fieldList.List {
		// Handle multiple field names
		names := field.Names
		isEmbedded := len(names) == 0

		// For embedded fields, try to extract type name
		if isEmbedded {
			fieldName := ""
			// Try to get the name from the type
			if ident, ok := field.Type.(*ast.Ident); ok {
				fieldName = ident.Name
			} else if starExpr, ok := field.Type.(*ast.StarExpr); ok {
				if ident, ok := starExpr.X.(*ast.Ident); ok {
					fieldName = ident.Name
				}
			} else if selectorExpr, ok := field.Type.(*ast.SelectorExpr); ok {
				fieldName = selectorExpr.Sel.Name
			}

			// For field comments, use Doc (before field) and Comment (inline after field)
			comments := extractComments(field.Doc)
			comments = append(comments, extractComments(field.Comment)...)

			fieldDef := &FieldDefinition{
				Name:       fieldName,
				Type:       formatExpr(field.Type),
				Tags:       parseTags(field.Tag),
				Comments:   comments,
				IsExported: isExported(fieldName),
				IsEmbedded: true,
				Line:       p.fileSet.Position(field.Pos()).Line,
				Column:     p.fileSet.Position(field.Pos()).Column,
			}
			fields = append(fields, fieldDef)
		} else {
			// Regular fields (one or more names)
			for _, name := range names {
				// For field comments, use Doc (before field) and Comment (inline after field)
				comments := extractComments(field.Doc)
				comments = append(comments, extractComments(field.Comment)...)

				fieldDef := &FieldDefinition{
					Name:       name.Name,
					Type:       formatExpr(field.Type),
					Tags:       parseTags(field.Tag),
					Comments:   comments,
					IsExported: isExported(name.Name),
					IsEmbedded: false,
					Line:       p.fileSet.Position(field.Pos()).Line,
					Column:     p.fileSet.Position(field.Pos()).Column,
				}
				fields = append(fields, fieldDef)
			}
		}
	}

	return fields
}
