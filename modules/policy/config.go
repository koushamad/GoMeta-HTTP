package policy

// PolicyConfig holds policy module configuration
type PolicyConfig struct {
	// Enable/disable policy system
	Enabled bool `yaml:"enabled" json:"enabled"`

	// Policy definition files
	PolicyFiles []string `yaml:"policy_files" json:"policy_files"`

	// Default roles
	DefaultRoles []string `yaml:"default_roles" json:"default_roles"`

	// Policy enforcement mode
	EnforcementMode EnforcementMode `yaml:"enforcement_mode" json:"enforcement_mode"`

	// Cache settings
	CacheEnabled bool `yaml:"cache_enabled" json:"cache_enabled"`
	CacheTTL     int  `yaml:"cache_ttl" json:"cache_ttl"` // seconds

	// Code generation settings
	OutputDir     string `yaml:"output_dir" json:"output_dir"`
	PackageName   string `yaml:"package_name" json:"package_name"`
	GenerateTests bool   `yaml:"generate_tests" json:"generate_tests"`
}

// EnforcementMode defines how policies are enforced
type EnforcementMode string

const (
	EnforcementModeStrict  EnforcementMode = "strict"  // Deny by default
	EnforcementModeLenient EnforcementMode = "lenient" // Allow by default
	EnforcementModeAudit   EnforcementMode = "audit"   // Log only, don't enforce
)

// DefaultPolicyConfig returns default policy configuration
func DefaultPolicyConfig() *PolicyConfig {
	return &PolicyConfig{
		Enabled:         true,
		PolicyFiles:     []string{},
		DefaultRoles:    []string{"user"},
		EnforcementMode: EnforcementModeStrict,
		CacheEnabled:    true,
		CacheTTL:        300, // 5 minutes
		OutputDir:       "generated/policy",
		PackageName:     "policy",
		GenerateTests:   true,
	}
}
