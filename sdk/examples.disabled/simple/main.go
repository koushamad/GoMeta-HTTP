//go:build ignore

// simple/main.go - A simple plugin example using the GoMeta SDK
package main

import (
	"fmt"
	"strings"

	gometaplugin "github.com/kousha/gometa/modules/plugin"
	"github.com/kousha/gometa/sdk/plugin"
)

// TextTransformer is a simple plugin that transforms text
type TextTransformer struct {
	plugin.Base
}

// NewTextTransformer creates a new text transformer plugin
func NewTextTransformer() *TextTransformer {
	return &TextTransformer{
		Base: plugin.NewBase(
			"text-transformer",
			"Simple text transformation plugin",
			"GoMeta SDK Examples",
			plugin.Version{1, 0, 0},
		),
	}
}

// Process transforms the input text based on the specified operation
func (p *TextTransformer) Process(ctx *gometaplugin.Context) error {
	log := plugin.NewLogger(ctx)
	log.Info("Starting text transformation")

	// Get input text
	text := plugin.GetString(ctx, "input.text", "")
	if text == "" {
		return fmt.Errorf("no input text provided")
	}

	// Get transformation operation
	operation := plugin.GetString(ctx, "transform.operation", "uppercase")

	// Perform transformation
	var result string
	switch operation {
	case "uppercase":
		result = strings.ToUpper(text)
	case "lowercase":
		result = strings.ToLower(text)
	case "reverse":
		result = reverseString(text)
	case "title":
		result = strings.Title(text)
	case "count":
		result = fmt.Sprintf("Character count: %d", len(text))
	default:
		return fmt.Errorf("unknown operation: %s", operation)
	}

	// Store result
	plugin.SetValue(ctx, "output.text", result)
	plugin.SetValue(ctx, "output.operation", operation)
	plugin.SetInt(ctx, "output.length", len(result))

	// Emit completion event
	plugin.EmitCompleted(ctx, p.Name(), map[string]interface{}{
		"operation":     operation,
		"input_length":  len(text),
		"output_length": len(result),
	})

	log.Info("Text transformation completed",
		"operation", operation,
		"input_length", len(text),
		"output_length", len(result),
	)

	return nil
}

// reverseString reverses a string
func reverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func main() {
	// Create and serve the plugin
	plugin.MustServe(NewTextTransformer())
}
