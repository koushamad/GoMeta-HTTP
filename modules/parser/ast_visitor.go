package parser

import (
	"fmt"
	"go/ast"
	"regexp"
	"strings"
)

// formatExpr converts ast.Expr to string representation
func formatExpr(expr ast.Expr) string {
	if expr == nil {
		return ""
	}

	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name

	case *ast.StarExpr:
		return "*" + formatExpr(e.X)

	case *ast.ArrayType:
		return "[]" + formatExpr(e.Elt)

	case *ast.MapType:
		return "map[" + formatExpr(e.Key) + "]" + formatExpr(e.Value)

	case *ast.SelectorExpr:
		return formatExpr(e.X) + "." + e.Sel.Name

	case *ast.InterfaceType:
		return "interface{}"

	case *ast.StructType:
		return "struct{}"

	case *ast.FuncType:
		return "func"

	case *ast.ChanType:
		return "chan"

	case *ast.IndexExpr:
		// Generic type: List[T] or similar
		return formatExpr(e.X) + "[" + formatExpr(e.Index) + "]"

	case *ast.IndexListExpr:
		// Multiple type parameters: Map[K, V]
		var parts []string
		for _, idx := range e.Indices {
			parts = append(parts, formatExpr(idx))
		}
		return formatExpr(e.X) + "[" + strings.Join(parts, ", ") + "]"

	default:
		return fmt.Sprintf("%T", expr)
	}
}

// parseTags parses struct tags into key-value map
func parseTags(tag *ast.BasicLit) map[string]string {
	tags := make(map[string]string)

	if tag == nil {
		return tags
	}

	// Remove backticks from tag value
	tagStr := strings.TrimPrefix(strings.TrimSuffix(tag.Value, "`"), "`")

	// Parse tags: key:"value" key2:"value2"
	// Use regex to extract key:"value" pairs
	re := regexp.MustCompile(`(\w+):"([^"]*)"`)
	matches := re.FindAllStringSubmatch(tagStr, -1)

	for _, match := range matches {
		if len(match) >= 3 {
			key := match[1]
			value := match[2]
			tags[key] = value
		}
	}

	return tags
}

// extractComments extracts comment text from CommentGroup
func extractComments(doc *ast.CommentGroup) []string {
	comments := make([]string, 0)

	if doc == nil || doc.List == nil {
		return comments
	}

	for _, comment := range doc.List {
		// Remove // or /* */ and trim whitespace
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

// isExported checks if identifier starts with uppercase
func isExported(name string) bool {
	if len(name) == 0 {
		return false
	}
	return name[0] >= 'A' && name[0] <= 'Z'
}
