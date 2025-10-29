package core

// Config holds application-wide configuration
type Config struct {
	// ProjectRoot is the root directory of the project
	ProjectRoot string

	// ModelDir is where model files are located
	ModelDir string

	// GeneratedDir is where generated files are placed
	GeneratedDir string

	// TemplatesDir is where templates are stored
	TemplatesDir string

	// Verbose enables verbose logging
	Verbose bool
}

// DefaultConfig returns a configuration with sensible defaults
func DefaultConfig() *Config {
	return &Config{
		ProjectRoot:  ".",
		ModelDir:     "./app",
		GeneratedDir: "./generated",
		TemplatesDir: "./templates",
		Verbose:      false,
	}
}
