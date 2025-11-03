package policy

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// RBACExporter exports policies to RBAC rule files in various formats
type RBACExporter struct {
	registry *PolicyRegistry
	logger   *slog.Logger
}

// NewRBACExporter creates a new RBAC exporter
func NewRBACExporter(registry *PolicyRegistry, logger *slog.Logger) *RBACExporter {
	if registry == nil {
		panic("RBACExporter requires non-nil PolicyRegistry")
	}
	if logger == nil {
		panic("RBACExporter requires non-nil logger")
	}

	return &RBACExporter{
		registry: registry,
		logger:   logger,
	}
}

// ExportPolicy exports a single policy to bytes in the specified format
func (e *RBACExporter) ExportPolicy(policy *Policy, format ExportFormat, includeMetadata bool) ([]byte, error) {
	if policy == nil {
		return nil, fmt.Errorf("cannot export nil policy")
	}

	// Convert to export-friendly structure
	rbacPolicy := e.convertToRBACPolicy(policy, includeMetadata)

	// Create document wrapper
	doc := &RBACDocument{
		Version:   "1.0",
		Generated: time.Now(),
		Policies:  []*RBACPolicy{rbacPolicy},
	}

	// Marshal based on format
	return e.marshalDocument(doc, format, false)
}

// ExportAllPolicies exports all policies from the registry according to the provided options
func (e *RBACExporter) ExportAllPolicies(options *ExportOptions) error {
	if options == nil {
		return fmt.Errorf("export options cannot be nil")
	}

	// Get all policies from registry
	policies := e.registry.GetAll()
	if len(policies) == 0 {
		e.logger.Warn("no policies to export")
		return nil
	}

	e.logger.Info("exporting policies",
		"count", len(policies),
		"format", options.Format,
		"per_policy", options.PerPolicy)

	// Create output directory
	if err := os.MkdirAll(options.OutputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory %s: %w", options.OutputDir, err)
	}

	// Export based on mode
	if options.PerPolicy {
		return e.exportPerPolicy(policies, options)
	}
	return e.exportConsolidated(policies, options)
}

// ExportToFile exports a single policy to a file
func (e *RBACExporter) ExportToFile(policy *Policy, filePath string, format ExportFormat, includeMetadata bool) error {
	if policy == nil {
		return fmt.Errorf("cannot export nil policy")
	}

	// Export to bytes
	data, err := e.ExportPolicy(policy, format, includeMetadata)
	if err != nil {
		return fmt.Errorf("failed to export policy %s: %w", policy.Name, err)
	}

	// Ensure directory exists
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	// Write to file
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write file %s: %w", filePath, err)
	}

	e.logger.Debug("exported policy to file",
		"policy", policy.Name,
		"file", filePath,
		"format", format)

	return nil
}

// exportPerPolicy exports each policy to its own file
func (e *RBACExporter) exportPerPolicy(policies []*Policy, options *ExportOptions) error {
	for _, policy := range policies {
		// Generate filename
		filename := e.generateFilename(policy.Name, options.Format)
		filePath := filepath.Join(options.OutputDir, filename)

		// Export to file
		if err := e.ExportToFile(policy, filePath, options.Format, options.IncludeMetadata); err != nil {
			return fmt.Errorf("failed to export policy %s: %w", policy.Name, err)
		}

		e.logger.Info("exported policy file",
			"policy", policy.Name,
			"file", filePath)
	}

	return nil
}

// exportConsolidated exports all policies to a single file
func (e *RBACExporter) exportConsolidated(policies []*Policy, options *ExportOptions) error {
	// Convert all policies
	rbacPolicies := make([]*RBACPolicy, len(policies))
	for i, policy := range policies {
		rbacPolicies[i] = e.convertToRBACPolicy(policy, options.IncludeMetadata)
	}

	// Create document
	doc := &RBACDocument{
		Version:   "1.0",
		Generated: time.Now(),
		Policies:  rbacPolicies,
	}

	// Marshal based on format
	data, err := e.marshalDocument(doc, options.Format, options.Compact)
	if err != nil {
		return fmt.Errorf("failed to marshal policies: %w", err)
	}

	// Generate consolidated filename
	filename := e.generateConsolidatedFilename(options.Format)
	filePath := filepath.Join(options.OutputDir, filename)

	// Write to file
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write consolidated file %s: %w", filePath, err)
	}

	e.logger.Info("exported consolidated policy file",
		"policy_count", len(policies),
		"file", filePath)

	return nil
}

// marshalDocument marshals an RBACDocument to bytes in the specified format
func (e *RBACExporter) marshalDocument(doc *RBACDocument, format ExportFormat, compact bool) ([]byte, error) {
	switch format {
	case FormatYAML:
		return yaml.Marshal(doc)
	case FormatJSON:
		if compact {
			return json.Marshal(doc)
		}
		return json.MarshalIndent(doc, "", "  ")
	default:
		return nil, fmt.Errorf("unsupported export format: %s", format)
	}
}

// convertToRBACPolicy converts an internal Policy to export-friendly RBACPolicy
func (e *RBACExporter) convertToRBACPolicy(policy *Policy, includeMetadata bool) *RBACPolicy {
	rbacPolicy := &RBACPolicy{
		ID:          policy.ID,
		Name:        policy.Name,
		Description: policy.Description,
		Enabled:     policy.Enabled,
		Rules:       make([]RBACRule, len(policy.Rules)),
	}

	// Include metadata if requested
	if includeMetadata {
		rbacPolicy.CreatedAt = policy.CreatedAt
		rbacPolicy.UpdatedAt = policy.UpdatedAt
	}

	// Convert rules
	for i, rule := range policy.Rules {
		rbacPolicy.Rules[i] = e.convertToRBACRule(rule)
	}

	return rbacPolicy
}

// convertToRBACRule converts an internal Rule to export-friendly RBACRule
func (e *RBACExporter) convertToRBACRule(rule Rule) RBACRule {
	rbacRule := RBACRule{
		ID:       rule.ID,
		Resource: rule.Resource,
		Action:   string(rule.Action),
		Effect:   string(rule.Effect),
		Priority: rule.Priority,
	}

	// Extract condition type and details
	if rule.Condition != nil {
		condType, details := e.extractConditionInfo(rule.Condition)
		rbacRule.ConditionType = condType
		rbacRule.ConditionDetails = details
	}

	return rbacRule
}

// extractConditionInfo extracts condition type and details from a Condition interface
func (e *RBACExporter) extractConditionInfo(cond Condition) (string, map[string]interface{}) {
	if cond == nil {
		return "", nil
	}

	details := make(map[string]interface{})

	switch c := cond.(type) {
	case *RoleCondition:
		details["role"] = c.Role
		return "role", details

	case *OwnerCondition:
		details["subject_key"] = c.SubjectKey
		details["resource_key"] = c.ResourceKey
		return "owner", details

	case *TimeCondition:
		if !c.After.IsZero() {
			details["after"] = c.After.Format(time.RFC3339)
		}
		if !c.Before.IsZero() {
			details["before"] = c.Before.Format(time.RFC3339)
		}
		return "time", details

	case *AndCondition:
		subConditions := make([]map[string]interface{}, len(c.Conditions))
		for i, subCond := range c.Conditions {
			condType, condDetails := e.extractConditionInfo(subCond)
			subConditions[i] = map[string]interface{}{
				"type":    condType,
				"details": condDetails,
			}
		}
		details["conditions"] = subConditions
		return "and", details

	case *OrCondition:
		subConditions := make([]map[string]interface{}, len(c.Conditions))
		for i, subCond := range c.Conditions {
			condType, condDetails := e.extractConditionInfo(subCond)
			subConditions[i] = map[string]interface{}{
				"type":    condType,
				"details": condDetails,
			}
		}
		details["conditions"] = subConditions
		return "or", details

	default:
		// For unknown condition types, try to extract field values using reflection
		val := reflect.ValueOf(cond)
		if val.Kind() == reflect.Ptr {
			val = val.Elem()
		}
		if val.Kind() == reflect.Struct {
			typ := val.Type()
			for i := 0; i < val.NumField(); i++ {
				field := typ.Field(i)
				fieldVal := val.Field(i)
				if fieldVal.CanInterface() {
					details[strings.ToLower(field.Name)] = fieldVal.Interface()
				}
			}
		}
		return "custom", details
	}
}

// generateFilename generates a filename for a policy based on format
func (e *RBACExporter) generateFilename(policyName string, format ExportFormat) string {
	// Normalize policy name (lowercase, replace spaces with underscores)
	normalized := strings.ToLower(policyName)
	normalized = strings.ReplaceAll(normalized, " ", "_")

	// Add extension based on format
	switch format {
	case FormatYAML:
		return fmt.Sprintf("%s_policy.yaml", normalized)
	case FormatJSON:
		return fmt.Sprintf("%s_policy.json", normalized)
	default:
		return fmt.Sprintf("%s_policy.txt", normalized)
	}
}

// generateConsolidatedFilename generates a filename for consolidated export
func (e *RBACExporter) generateConsolidatedFilename(format ExportFormat) string {
	switch format {
	case FormatYAML:
		return "policies.yaml"
	case FormatJSON:
		return "policies.json"
	default:
		return "policies.txt"
	}
}
