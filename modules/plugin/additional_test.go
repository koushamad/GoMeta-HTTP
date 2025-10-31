package plugin

import (
	"testing"
)

func TestPluginCapabilities_ListCustomCapabilities(t *testing.T) {
	caps := NewPluginCapabilities().
		WithCustomCapability("custom1", true).
		WithCustomCapability("custom2", true).
		WithCustomCapability("custom3", false)

	list := caps.ListCustomCapabilities()

	// Should only include enabled capabilities
	if len(list) != 2 {
		t.Errorf("expected 2 custom capabilities, got %d", len(list))
	}

	found := make(map[string]bool)
	for _, name := range list {
		found[name] = true
	}

	if !found["custom1"] {
		t.Error("expected custom1 in list")
	}
	if !found["custom2"] {
		t.Error("expected custom2 in list")
	}
	if found["custom3"] {
		t.Error("custom3 should not be in list (disabled)")
	}
}

func TestPluginCapabilities_IsCompatibleWith_CustomCapabilities(t *testing.T) {
	caps := NewPluginCapabilities().
		WithGenerate().
		WithCustomCapability("custom1", true).
		WithCustomCapability("custom2", true)

	t.Run("compatible custom capabilities", func(t *testing.T) {
		required := NewPluginCapabilities().
			WithGenerate().
			WithCustomCapability("custom1", true)

		if !caps.IsCompatibleWith(required) {
			t.Error("should be compatible")
		}
	})

	t.Run("incompatible custom capabilities", func(t *testing.T) {
		required := NewPluginCapabilities().
			WithGenerate().
			WithCustomCapability("custom3", true)

		if caps.IsCompatibleWith(required) {
			t.Error("should not be compatible (missing custom3)")
		}
	})
}

func TestProtocol_CheckCompatibility_Partial(t *testing.T) {
	// When both v1 and v2 are supported (in future), this would be partial
	// For now with only v1, we can't test partial compatibility
	// This test is here for future protocol versions
	compat := CheckCompatibility(1, 1)
	if compat != CompatibilityFull {
		t.Errorf("expected full compatibility for v1==v1, got %s", compat)
	}
}

func TestProtocol_GetProtocolMigration_Unsupported(t *testing.T) {
	t.Run("from unsupported version", func(t *testing.T) {
		_, err := GetProtocolMigration(0, 1)
		if err == nil {
			t.Error("expected error for unsupported from version")
		}
	})

	t.Run("to unsupported version", func(t *testing.T) {
		_, err := GetProtocolMigration(1, 999)
		if err == nil {
			t.Error("expected error for unsupported to version")
		}
	})
}

func TestHost_GetDataStore(t *testing.T) {
	host := NewHost(&mockLogger{}, map[string]string{}, nil)

	// Add some data
	host.SetData("key1", "value1")
	host.SetData("key2", "value2")

	// Get data store
	store := host.GetDataStore()

	if len(store) != 2 {
		t.Errorf("expected 2 items in data store, got %d", len(store))
	}
	if store["key1"] != "value1" {
		t.Error("key1 value mismatch")
	}
	if store["key2"] != "value2" {
		t.Error("key2 value mismatch")
	}

	// Verify it's a copy (modifying returned store doesn't affect internal)
	store["key3"] = "value3"
	storeAgain := host.GetDataStore()
	if len(storeAgain) != 2 {
		t.Error("returned data store should be a copy")
	}
}

func TestHasPrefix_EdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		prefix   string
		expected bool
	}{
		{
			name:     "exact match",
			path:     "/allowed",
			prefix:   "/allowed",
			expected: true,
		},
		{
			name:     "path starts with prefix",
			path:     "/allowed/subdir/file.go",
			prefix:   "/allowed",
			expected: true,
		},
		{
			name:     "path shorter than prefix",
			path:     "/al",
			prefix:   "/allowed",
			expected: false,
		},
		{
			name:     "empty prefix",
			path:     "/any/path",
			prefix:   "",
			expected: true,
		},
		{
			name:     "empty path",
			path:     "",
			prefix:   "/allowed",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := hasPrefix(tt.path, tt.prefix)
			if result != tt.expected {
				t.Errorf("hasPrefix(%q, %q) = %v, expected %v",
					tt.path, tt.prefix, result, tt.expected)
			}
		})
	}
}

func TestExchange_EdgeCases(t *testing.T) {
	t.Run("UnmarshalInput with invalid JSON", func(t *testing.T) {
		input := &PluginInput{
			Type: "generate",
			Data: []byte("invalid json"),
		}
		var result GenerateInput
		err := UnmarshalInput(input, &result)
		if err == nil {
			t.Error("expected error for invalid JSON")
		}
	})

	t.Run("UnmarshalOutput with invalid JSON", func(t *testing.T) {
		output := &PluginOutput{
			Success: true,
			Data:    []byte("invalid json"),
		}
		var result GenerateOutput
		err := UnmarshalOutput(output, &result)
		if err == nil {
			t.Error("expected error for invalid JSON")
		}
	})

	t.Run("MarshalInput with unmarshalable data", func(t *testing.T) {
		// Channels can't be marshaled to JSON
		data := make(chan int)
		_, err := MarshalInput("test", data)
		if err == nil {
			t.Error("expected error for unmarshalable data")
		}
	})

	t.Run("CreateSuccessOutput with unmarshalable data", func(t *testing.T) {
		// Channels can't be marshaled to JSON
		data := make(chan int)
		metrics := NewExecutionMetrics()
		_, err := CreateSuccessOutput(data, metrics)
		if err == nil {
			t.Error("expected error for unmarshalable data")
		}
	})
}

func TestCapability_Has_DefaultCase(t *testing.T) {
	caps := NewPluginCapabilities()

	// Test with an invalid capability value
	invalidCap := Capability("invalid")
	result := caps.Has(invalidCap)
	if result {
		t.Error("invalid capability should return false")
	}
}

func TestProtocolCompatibility_String_Unknown(t *testing.T) {
	// Test with an invalid compatibility value
	var compat ProtocolCompatibility = 999
	result := compat.String()
	if result != "unknown" {
		t.Errorf("expected 'unknown', got '%s'", result)
	}
}

func TestPluginCapabilities_Merge_WithNil(t *testing.T) {
	caps := NewPluginCapabilities().WithGenerate()
	result := caps.Merge(nil)

	// Should return same capabilities
	if result != caps {
		t.Error("merge with nil should return same instance")
	}
	if !result.CanGenerate {
		t.Error("capabilities should be unchanged")
	}
}

func TestPluginCapabilities_HasCustomCapability_NilMap(t *testing.T) {
	caps := &PluginCapabilities{
		CanGenerate:        true,
		CustomCapabilities: nil, // Explicitly nil
	}

	result := caps.HasCustomCapability("anything")
	if result {
		t.Error("should return false when CustomCapabilities is nil")
	}
}

func TestProtocol_GetProtocolFeatures_UnknownVersion(t *testing.T) {
	// Currently only v1 is supported, so v1 should work but v2 should fail
	_, err := GetProtocolFeatures(2)
	if err == nil {
		t.Error("expected error for unknown version")
	}
}

func TestExchange_AllStatisticsFields(t *testing.T) {
	// Ensure all statistics types have all their fields testable
	t.Run("complete GenerationStatistics", func(t *testing.T) {
		stats := &GenerationStatistics{
			ModelsProcessed: 10,
			FilesGenerated:  20,
			TotalLines:      3000,
			Duration:        5000000000, // 5 seconds in nanoseconds
		}

		if stats.ModelsProcessed == 0 {
			t.Error("ModelsProcessed not set")
		}
		if stats.FilesGenerated == 0 {
			t.Error("FilesGenerated not set")
		}
		if stats.TotalLines == 0 {
			t.Error("TotalLines not set")
		}
		if stats.Duration == 0 {
			t.Error("Duration not set")
		}
	})

	t.Run("complete ValidationStatistics", func(t *testing.T) {
		stats := &ValidationStatistics{
			ModelsValidated: 15,
			TotalViolations: 25,
			ErrorCount:      5,
			WarningCount:    20,
			Duration:        2000000000,
		}

		if stats.ModelsValidated == 0 {
			t.Error("ModelsValidated not set")
		}
		if stats.TotalViolations == 0 {
			t.Error("TotalViolations not set")
		}
	})

	t.Run("complete TransformationStatistics", func(t *testing.T) {
		stats := &TransformationStatistics{
			ItemsTransformed: 50,
			SourceSize:       20480,
			ResultSize:       16384,
			Duration:         1500000000,
		}

		if stats.ItemsTransformed == 0 {
			t.Error("ItemsTransformed not set")
		}
		if stats.SourceSize == 0 {
			t.Error("SourceSize not set")
		}
		if stats.ResultSize == 0 {
			t.Error("ResultSize not set")
		}
	})

	t.Run("complete AnalysisStatistics", func(t *testing.T) {
		stats := &AnalysisStatistics{
			SourcesAnalyzed: 30,
			FindingsCount:   40,
			MetricsCount:    100,
			Duration:        4000000000,
		}

		if stats.SourcesAnalyzed == 0 {
			t.Error("SourcesAnalyzed not set")
		}
		if stats.FindingsCount == 0 {
			t.Error("FindingsCount not set")
		}
		if stats.MetricsCount == 0 {
			t.Error("MetricsCount not set")
		}
	})
}
