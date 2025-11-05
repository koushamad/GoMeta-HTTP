package docgen

import (
	"fmt"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
)

// Parser provides AST-based parsing for Go plugin source code
type Parser struct {
	fileSet  *token.FileSet
	packages map[string]*ast.Package
	docs     map[string]*doc.Package
}

// NewParser creates a new AST parser
func NewParser() *Parser {
	return &Parser{
		fileSet:  token.NewFileSet(),
		packages: make(map[string]*ast.Package),
		docs:     make(map[string]*doc.Package),
	}
}

// ParsePlugin parses a single plugin file or directory
func (p *Parser) ParsePlugin(path string) (*ParsedPlugin, error) {
	info, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path: %w", err)
	}

	// Parse the Go source
	var pkg *ast.Package
	if strings.HasSuffix(info, ".go") {
		// Single file
		pkg, err = p.parseFile(info)
	} else {
		// Directory
		pkg, err = p.parseDirectory(info)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to parse source: %w", err)
	}

	// Extract documentation
	docPkg := doc.New(pkg, info, doc.AllDecls)
	p.docs[pkg.Name] = docPkg

	// Find the plugin struct
	plugin, err := p.findPluginStruct(pkg, docPkg)
	if err != nil {
		return nil, fmt.Errorf("failed to find plugin struct: %w", err)
	}

	return plugin, nil
}

// parseFile parses a single Go file
func (p *Parser) parseFile(path string) (*ast.Package, error) {
	src, err := parser.ParseFile(p.fileSet, path, nil, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("failed to parse file %s: %w", path, err)
	}

	pkg := &ast.Package{
		Name:  src.Name.Name,
		Files: map[string]*ast.File{path: src},
	}

	p.packages[pkg.Name] = pkg
	return pkg, nil
}

// parseDirectory parses all Go files in a directory
func (p *Parser) parseDirectory(dir string) (*ast.Package, error) {
	pkgs, err := parser.ParseDir(p.fileSet, dir, func(info fs.FileInfo) bool {
		// Skip test files and vendor
		name := info.Name()
		return !strings.HasSuffix(name, "_test.go") && !strings.HasPrefix(name, ".")
	}, parser.ParseComments)

	if err != nil {
		return nil, fmt.Errorf("failed to parse directory %s: %w", dir, err)
	}

	// Return the first non-test package
	for name, pkg := range pkgs {
		if !strings.HasSuffix(name, "_test") {
			p.packages[name] = pkg
			return pkg, nil
		}
	}

	return nil, fmt.Errorf("no Go packages found in %s", dir)
}

// findPluginStruct finds the struct that implements the plugin interface
func (p *Parser) findPluginStruct(pkg *ast.Package, docPkg *doc.Package) (*ParsedPlugin, error) {
	result := &ParsedPlugin{
		Package:    pkg.Name,
		ImportPath: p.getImportPath(pkg),
		Imports:    p.extractImports(pkg),
	}

	// Look for struct that embeds plugin.Base or implements ExtendedPlugin
	for _, file := range pkg.Files {
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				if d.Tok == token.TYPE {
					for _, spec := range d.Specs {
						if typeSpec, ok := spec.(*ast.TypeSpec); ok {
							if structType, ok := typeSpec.Type.(*ast.StructType); ok {
								if p.isPluginStruct(typeSpec.Name.Name, structType, pkg) {
									result.StructName = typeSpec.Name.Name
									result.EmbeddedBase = p.hasEmbeddedBase(structType)
									result.Fields = p.extractFields(structType)
									result.Comments = p.extractComments(d.Doc)
									result.Annotations = p.extractAnnotations(d.Doc)
								}
							}
						}
					}
				}
			}
		}
	}

	if result.StructName == "" {
		return nil, fmt.Errorf("no plugin struct found")
	}

	// Extract methods
	result.Methods = p.extractMethods(pkg, result.StructName)

	// Extract type definitions
	result.TypeDefs = p.extractTypes(pkg)

	return result, nil
}

// isPluginStruct checks if a struct is a plugin implementation
func (p *Parser) isPluginStruct(name string, st *ast.StructType, pkg *ast.Package) bool {
	// Check if it embeds plugin.Base
	if p.hasEmbeddedBase(st) {
		return true
	}

	// Check if it implements required methods
	methods := p.extractMethods(pkg, name)
	requiredMethods := []string{"Name", "Version", "Initialize", "Execute", "Cleanup"}

	methodMap := make(map[string]bool)
	for _, m := range methods {
		methodMap[m.Name] = true
	}

	hasAllMethods := true
	for _, req := range requiredMethods {
		if !methodMap[req] {
			hasAllMethods = false
			break
		}
	}

	return hasAllMethods
}

// hasEmbeddedBase checks if struct embeds plugin.Base
func (p *Parser) hasEmbeddedBase(st *ast.StructType) bool {
	for _, field := range st.Fields.List {
		if len(field.Names) == 0 { // Embedded field
			if sel, ok := field.Type.(*ast.SelectorExpr); ok {
				if ident, ok := sel.X.(*ast.Ident); ok {
					if ident.Name == "plugin" && sel.Sel.Name == "Base" {
						return true
					}
				}
			}
		}
	}
	return false
}

// extractFields extracts struct fields
func (p *Parser) extractFields(st *ast.StructType) []ParsedField {
	var fields []ParsedField

	for _, field := range st.Fields.List {
		if len(field.Names) > 0 {
			for _, name := range field.Names {
				pf := ParsedField{
					Name:     name.Name,
					Type:     p.typeString(field.Type),
					Comments: p.extractComments(field.Doc),
				}

				// Extract struct tags
				if field.Tag != nil {
					pf.Tags = p.parseStructTags(field.Tag.Value)
				}

				fields = append(fields, pf)
			}
		}
	}

	return fields
}

// extractMethods extracts methods for a given receiver
func (p *Parser) extractMethods(pkg *ast.Package, receiver string) []ParsedMethod {
	var methods []ParsedMethod

	for _, file := range pkg.Files {
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok {
				if fn.Recv != nil && len(fn.Recv.List) > 0 {
					recvType := p.getReceiverType(fn.Recv.List[0].Type)
					if recvType == receiver {
						method := ParsedMethod{
							Name:       fn.Name.Name,
							Receiver:   receiver,
							Comments:   p.extractComments(fn.Doc),
							LineNumber: p.fileSet.Position(fn.Pos()).Line,
						}

						// Extract parameters
						if fn.Type.Params != nil {
							for _, param := range fn.Type.Params.List {
								for _, name := range param.Names {
									method.Params = append(method.Params, ParsedParam{
										Name: name.Name,
										Type: p.typeString(param.Type),
									})
								}
							}
						}

						// Extract returns
						if fn.Type.Results != nil {
							for _, result := range fn.Type.Results.List {
								method.Returns = append(method.Returns, ParsedReturn{
									Type: p.typeString(result.Type),
								})
							}
						}

						methods = append(methods, method)
					}
				}
			}
		}
	}

	return methods
}

// extractTypes extracts type definitions from the package
func (p *Parser) extractTypes(pkg *ast.Package) []ParsedType {
	var types []ParsedType

	for _, file := range pkg.Files {
		for _, decl := range file.Decls {
			if genDecl, ok := decl.(*ast.GenDecl); ok && genDecl.Tok == token.TYPE {
				for _, spec := range genDecl.Specs {
					if typeSpec, ok := spec.(*ast.TypeSpec); ok {
						pt := ParsedType{
							Name:     typeSpec.Name.Name,
							Comments: p.extractComments(genDecl.Doc),
						}

						switch t := typeSpec.Type.(type) {
						case *ast.StructType:
							pt.Kind = "struct"
							pt.Fields = p.extractFields(t)
						case *ast.InterfaceType:
							pt.Kind = "interface"
							// Extract interface methods
						case *ast.Ident, *ast.SelectorExpr:
							pt.Kind = "alias"
						}

						types = append(types, pt)
					}
				}
			}
		}
	}

	return types
}

// extractComments extracts comments from a comment group
func (p *Parser) extractComments(cg *ast.CommentGroup) []string {
	if cg == nil {
		return nil
	}

	var comments []string
	for _, comment := range cg.List {
		text := strings.TrimPrefix(comment.Text, "//")
		text = strings.TrimPrefix(text, "/*")
		text = strings.TrimSuffix(text, "*/")
		text = strings.TrimSpace(text)
		if text != "" {
			comments = append(comments, text)
		}
	}

	return comments
}

// extractAnnotations extracts custom annotations from comments
func (p *Parser) extractAnnotations(cg *ast.CommentGroup) []Annotation {
	if cg == nil {
		return nil
	}

	var annotations []Annotation
	for _, comment := range cg.List {
		text := strings.TrimSpace(strings.TrimPrefix(comment.Text, "//"))
		if strings.HasPrefix(text, "@") {
			parts := strings.SplitN(text, " ", 2)
			name := strings.TrimPrefix(parts[0], "@")
			value := ""
			if len(parts) > 1 {
				value = parts[1]
			}
			annotations = append(annotations, Annotation{
				Name:  name,
				Value: value,
			})
		}
	}

	return annotations
}

// extractImports extracts import statements
func (p *Parser) extractImports(pkg *ast.Package) []string {
	var imports []string
	seen := make(map[string]bool)

	for _, file := range pkg.Files {
		for _, imp := range file.Imports {
			path := strings.Trim(imp.Path.Value, `"`)
			if !seen[path] {
				imports = append(imports, path)
				seen[path] = true
			}
		}
	}

	return imports
}

// typeString converts an AST expression to a string representation
func (p *Parser) typeString(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return "*" + p.typeString(t.X)
	case *ast.SelectorExpr:
		return p.typeString(t.X) + "." + t.Sel.Name
	case *ast.ArrayType:
		return "[]" + p.typeString(t.Elt)
	case *ast.MapType:
		return "map[" + p.typeString(t.Key) + "]" + p.typeString(t.Value)
	case *ast.InterfaceType:
		return "interface{}"
	case *ast.FuncType:
		return "func" // Simplified
	case *ast.ChanType:
		return "chan " + p.typeString(t.Value)
	default:
		return fmt.Sprintf("%T", expr)
	}
}

// getReceiverType extracts the receiver type name
func (p *Parser) getReceiverType(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return p.getReceiverType(t.X)
	default:
		return ""
	}
}

// parseStructTags parses struct field tags
func (p *Parser) parseStructTags(tagString string) map[string]string {
	tags := make(map[string]string)
	tagString = strings.Trim(tagString, "`")

	// Simple tag parsing (can be enhanced)
	parts := strings.Fields(tagString)
	for _, part := range parts {
		kv := strings.SplitN(part, ":", 2)
		if len(kv) == 2 {
			key := strings.Trim(kv[0], `"`)
			value := strings.Trim(kv[1], `"`)
			tags[key] = value
		}
	}

	return tags
}

// getImportPath attempts to determine the import path for the package
func (p *Parser) getImportPath(pkg *ast.Package) string {
	// This would normally use go/build or modules to determine the actual import path
	// For now, we'll use a placeholder
	return "github.com/kousha/gometa/plugins/" + pkg.Name
}
