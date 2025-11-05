package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	pluginpkg "github.com/kousha/gometa/modules/plugin"
)

// GeneratorPlugin implements the Plugin interface for code generation
type GeneratorPlugin struct {
	config          *pluginpkg.PluginConfig
	generationCount int
	templates       map[string]*template.Template
	outputDir       string
}

// GenerationRequest represents input for code generation
type GenerationRequest struct {
	Template string                 `json:"template"`         // Template name or inline template
	Data     map[string]interface{} `json:"data"`             // Data for template rendering
	Output   string                 `json:"output"`           // Output file path
	Format   string                 `json:"format,omitempty"` // Output format (go, json, yaml)
}

// GenerationResult represents generation output
type GenerationResult struct {
	Success        bool     `json:"success"`
	FilesCreated   []string `json:"files_created"`
	LinesGenerated int      `json:"lines_generated"`
	Count          int      `json:"generation_count"`
}

// Built-in templates
var builtinTemplates = map[string]string{
	"struct": `package {{.Package}}

type {{.Name}} struct {
{{range .Fields -}}
	{{.Name}} {{.Type}} ` + "`json:\"{{.JsonTag}}\"`" + `
{{end -}}
}
`,
	"interface": `package {{.Package}}

type {{.Name}} interface {
{{range .Methods -}}
	{{.Name}}({{.Params}}) {{.Returns}}
{{end -}}
}
`,
	"handler": `package {{.Package}}

import (
	"net/http"
	"encoding/json"
)

// {{.Name}}Handler handles {{.Name}} requests
func {{.Name}}Handler(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement handler logic
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "{{.Name}} handler",
	})
}
`,
}

// Init initializes the generator plugin
func (p *GeneratorPlugin) Init(config *pluginpkg.PluginConfig) error {
	if err := config.ValidateConfig(); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	p.config = config
	p.generationCount = 0
	p.templates = make(map[string]*template.Template)
	p.outputDir = config.WorkDir

	// Load built-in templates
	for name, tmplStr := range builtinTemplates {
		tmpl, err := template.New(name).Parse(tmplStr)
		if err != nil {
			return fmt.Errorf("failed to parse template %s: %w", name, err)
		}
		p.templates[name] = tmpl
	}

	// Ensure output directory exists
	if err := os.MkdirAll(p.outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	return nil
}

// Execute processes generation requests
func (p *GeneratorPlugin) Execute(ctx context.Context, input *pluginpkg.PluginInput) (*pluginpkg.PluginOutput, error) {
	metrics := pluginpkg.NewExecutionMetrics()
	defer metrics.Complete()

	if err := input.ValidateInput(); err != nil {
		return &pluginpkg.PluginOutput{
			Success: false,
			Errors:  []string{err.Error()},
			Metrics: metrics,
		}, nil
	}

	// Parse generation request
	var req GenerationRequest
	if err := json.Unmarshal(input.Data, &req); err != nil {
		return &pluginpkg.PluginOutput{
			Success: false,
			Errors:  []string{fmt.Sprintf("invalid request format: %v", err)},
			Metrics: metrics,
		}, nil
	}

	// Generate code
	result, err := p.generate(&req)
	if err != nil {
		return &pluginpkg.PluginOutput{
			Success: false,
			Errors:  []string{err.Error()},
			Metrics: metrics,
		}, nil
	}

	p.generationCount++
	metrics.FilesAffected = len(result.FilesCreated)
	metrics.LinesProcessed = result.LinesGenerated

	// Return result
	resultData, _ := json.Marshal(result)

	return &pluginpkg.PluginOutput{
		Success: true,
		Data:    resultData,
		Metrics: metrics,
	}, nil
}

// generate performs the actual code generation
func (p *GeneratorPlugin) generate(req *GenerationRequest) (*GenerationResult, error) {
	result := &GenerationResult{
		Success:        true,
		FilesCreated:   []string{},
		LinesGenerated: 0,
		Count:          p.generationCount + 1,
	}

	// Get or parse template
	var tmpl *template.Template
	var err error

	if p.templates[req.Template] != nil {
		tmpl = p.templates[req.Template]
	} else {
		// Parse inline template
		tmpl, err = template.New("inline").Parse(req.Template)
		if err != nil {
			return nil, fmt.Errorf("failed to parse template: %w", err)
		}
	}

	// Prepare output path
	outputPath := req.Output
	if !filepath.IsAbs(outputPath) {
		outputPath = filepath.Join(p.outputDir, outputPath)
	}

	// Ensure output directory exists
	outputDir := filepath.Dir(outputPath)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create output directory: %w", err)
	}

	// Execute template
	var buf strings.Builder
	if err := tmpl.Execute(&buf, req.Data); err != nil {
		return nil, fmt.Errorf("failed to execute template: %w", err)
	}

	content := buf.String()

	// Write output file
	if err := os.WriteFile(outputPath, []byte(content), 0644); err != nil {
		return nil, fmt.Errorf("failed to write output file: %w", err)
	}

	result.FilesCreated = append(result.FilesCreated, outputPath)
	result.LinesGenerated = strings.Count(content, "\n") + 1

	return result, nil
}

// Capabilities returns the plugin's capabilities
func (p *GeneratorPlugin) Capabilities() *pluginpkg.PluginCapabilities {
	caps := pluginpkg.NewPluginCapabilities().
		WithGenerate().
		WithCustomCapability("template-generation", true).
		WithCustomCapability("struct-generation", true).
		WithCustomCapability("interface-generation", true).
		WithCustomCapability("handler-generation", true)
	caps.SupportedFormats = []string{"go", "json", "yaml"}
	return caps
}

// ProtocolVersion returns the supported protocol version
func (p *GeneratorPlugin) ProtocolVersion() int {
	return 1
}

// Metadata returns plugin metadata
func (p *GeneratorPlugin) Metadata() *pluginpkg.PluginMetadata {
	return &pluginpkg.PluginMetadata{
		Name:        "generator",
		Version:     "1.0.0",
		Author:      "GoMeta Team",
		Description: "Example code generation plugin using Go templates",
		Capabilities: []string{
			"generate",
			"template-generation",
		},
		EntryPoint: "generator",
		Config: map[string]interface{}{
			"type": "generator",
		},
	}
}

// Shutdown cleans up plugin resources
func (p *GeneratorPlugin) Shutdown() error {
	return nil
}

func main() {
	pluginpkg.ServePlugin(&GeneratorPlugin{})
}
