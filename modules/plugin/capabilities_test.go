package plugin

import (
	"testing"
)

func TestNewPluginCapabilities(t *testing.T) {
	caps := NewPluginCapabilities()

	if caps.CanGenerate {
		t.Error("CanGenerate should be false by default")
	}
	if caps.CanValidate {
		t.Error("CanValidate should be false by default")
	}
	if caps.CanTransform {
		t.Error("CanTransform should be false by default")
	}
	if caps.CanAnalyze {
		t.Error("CanAnalyze should be false by default")
	}
	if caps.SupportedTypes == nil {
		t.Error("SupportedTypes should not be nil")
	}
	if caps.SupportedFormats == nil {
		t.Error("SupportedFormats should not be nil")
	}
}

func TestPluginCapabilities_WithMethods(t *testing.T) {
	caps := NewPluginCapabilities().
		WithGenerate().
		WithValidate().
		WithTransform().
		WithAnalyze().
		WithSupportedTypes("struct", "interface").
		WithSupportedFormats("go", "json").
		WithContext().
		WithAsync().
		WithCustomCapability("custom", true)

	if !caps.CanGenerate {
		t.Error("CanGenerate should be true")
	}
	if !caps.CanValidate {
		t.Error("CanValidate should be true")
	}
	if !caps.CanTransform {
		t.Error("CanTransform should be true")
	}
	if !caps.CanAnalyze {
		t.Error("CanAnalyze should be true")
	}
	if len(caps.SupportedTypes) != 2 {
		t.Errorf("expected 2 supported types, got %d", len(caps.SupportedTypes))
	}
	if len(caps.SupportedFormats) != 2 {
		t.Errorf("expected 2 supported formats, got %d", len(caps.SupportedFormats))
	}
	if !caps.RequiresContext {
		t.Error("RequiresContext should be true")
	}
	if !caps.IsAsync {
		t.Error("IsAsync should be true")
	}
	if !caps.HasCustomCapability("custom") {
		t.Error("custom capability should be true")
	}
}

func TestPluginCapabilities_Has(t *testing.T) {
	caps := NewPluginCapabilities().WithGenerate().WithValidate()

	if !caps.Has(CapabilityGenerate) {
		t.Error("should have generate capability")
	}
	if !caps.Has(CapabilityValidate) {
		t.Error("should have validate capability")
	}
	if caps.Has(CapabilityTransform) {
		t.Error("should not have transform capability")
	}
	if caps.Has(CapabilityAnalyze) {
		t.Error("should not have analyze capability")
	}
}

func TestPluginCapabilities_SupportsType(t *testing.T) {
	t.Run("empty list supports all", func(t *testing.T) {
		caps := NewPluginCapabilities()
		if !caps.SupportsType("anything") {
			t.Error("empty list should support all types")
		}
	})

	t.Run("specific types", func(t *testing.T) {
		caps := NewPluginCapabilities().WithSupportedTypes("struct", "interface")
		if !caps.SupportsType("struct") {
			t.Error("should support struct")
		}
		if !caps.SupportsType("STRUCT") {
			t.Error("should support STRUCT (case insensitive)")
		}
		if caps.SupportsType("enum") {
			t.Error("should not support enum")
		}
	})
}

func TestPluginCapabilities_SupportsFormat(t *testing.T) {
	t.Run("empty list supports all", func(t *testing.T) {
		caps := NewPluginCapabilities()
		if !caps.SupportsFormat("anything") {
			t.Error("empty list should support all formats")
		}
	})

	t.Run("specific formats", func(t *testing.T) {
		caps := NewPluginCapabilities().WithSupportedFormats("go", "json")
		if !caps.SupportsFormat("go") {
			t.Error("should support go")
		}
		if !caps.SupportsFormat("GO") {
			t.Error("should support GO (case insensitive)")
		}
		if caps.SupportsFormat("yaml") {
			t.Error("should not support yaml")
		}
	})
}

func TestPluginCapabilities_HasAnyCapability(t *testing.T) {
	t.Run("no capabilities", func(t *testing.T) {
		caps := NewPluginCapabilities()
		if caps.HasAnyCapability() {
			t.Error("should have no capabilities")
		}
	})

	t.Run("with capability", func(t *testing.T) {
		caps := NewPluginCapabilities().WithGenerate()
		if !caps.HasAnyCapability() {
			t.Error("should have at least one capability")
		}
	})
}

func TestPluginCapabilities_ListCapabilities(t *testing.T) {
	caps := NewPluginCapabilities().WithGenerate().WithValidate()
	list := caps.ListCapabilities()

	if len(list) != 2 {
		t.Errorf("expected 2 capabilities, got %d", len(list))
	}

	found := make(map[Capability]bool)
	for _, cap := range list {
		found[cap] = true
	}

	if !found[CapabilityGenerate] {
		t.Error("expected generate capability in list")
	}
	if !found[CapabilityValidate] {
		t.Error("expected validate capability in list")
	}
}

func TestPluginCapabilities_String(t *testing.T) {
	t.Run("no capabilities", func(t *testing.T) {
		caps := NewPluginCapabilities()
		str := caps.String()
		if str != "no capabilities" {
			t.Errorf("expected 'no capabilities', got '%s'", str)
		}
	})

	t.Run("with capabilities", func(t *testing.T) {
		caps := NewPluginCapabilities().WithGenerate().WithValidate()
		str := caps.String()
		if str == "" {
			t.Error("expected non-empty string")
		}
	})
}

func TestPluginCapabilities_Validate(t *testing.T) {
	t.Run("no capabilities", func(t *testing.T) {
		caps := NewPluginCapabilities()
		err := caps.Validate()
		if err == nil {
			t.Error("expected error for no capabilities")
		}
	})

	t.Run("with capability", func(t *testing.T) {
		caps := NewPluginCapabilities().WithGenerate()
		err := caps.Validate()
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("invalid supported type", func(t *testing.T) {
		caps := NewPluginCapabilities().WithGenerate().WithSupportedTypes("valid", "  ")
		err := caps.Validate()
		if err == nil {
			t.Error("expected error for empty type")
		}
	})

	t.Run("invalid supported format", func(t *testing.T) {
		caps := NewPluginCapabilities().WithGenerate().WithSupportedFormats("valid", "  ")
		err := caps.Validate()
		if err == nil {
			t.Error("expected error for empty format")
		}
	})
}

func TestPluginCapabilities_Merge(t *testing.T) {
	caps1 := NewPluginCapabilities().
		WithGenerate().
		WithSupportedTypes("struct").
		WithCustomCapability("custom1", true)

	caps2 := NewPluginCapabilities().
		WithValidate().
		WithSupportedTypes("interface").
		WithCustomCapability("custom2", true)

	merged := caps1.Merge(caps2)

	if !merged.CanGenerate {
		t.Error("merged should have generate capability")
	}
	if !merged.CanValidate {
		t.Error("merged should have validate capability")
	}
	if len(merged.SupportedTypes) != 2 {
		t.Errorf("expected 2 supported types, got %d", len(merged.SupportedTypes))
	}
	if !merged.HasCustomCapability("custom1") {
		t.Error("merged should have custom1")
	}
	if !merged.HasCustomCapability("custom2") {
		t.Error("merged should have custom2")
	}
}

func TestPluginCapabilities_Clone(t *testing.T) {
	original := NewPluginCapabilities().
		WithGenerate().
		WithSupportedTypes("struct").
		WithCustomCapability("custom", true)

	clone := original.Clone()

	// Verify clone has same values
	if clone.CanGenerate != original.CanGenerate {
		t.Error("clone should have same CanGenerate")
	}
	if len(clone.SupportedTypes) != len(original.SupportedTypes) {
		t.Error("clone should have same supported types")
	}

	// Verify clone is independent
	clone.WithValidate()
	if original.CanValidate {
		t.Error("original should not be affected by clone changes")
	}
}

func TestPluginCapabilities_IsCompatibleWith(t *testing.T) {
	t.Run("nil requirement", func(t *testing.T) {
		caps := NewPluginCapabilities().WithGenerate()
		if !caps.IsCompatibleWith(nil) {
			t.Error("should be compatible with nil requirement")
		}
	})

	t.Run("compatible capabilities", func(t *testing.T) {
		caps := NewPluginCapabilities().WithGenerate().WithValidate()
		required := NewPluginCapabilities().WithGenerate()
		if !caps.IsCompatibleWith(required) {
			t.Error("should be compatible")
		}
	})

	t.Run("incompatible capabilities", func(t *testing.T) {
		caps := NewPluginCapabilities().WithGenerate()
		required := NewPluginCapabilities().WithValidate()
		if caps.IsCompatibleWith(required) {
			t.Error("should not be compatible")
		}
	})

	t.Run("compatible types", func(t *testing.T) {
		caps := NewPluginCapabilities().WithGenerate().WithSupportedTypes("struct", "interface")
		required := NewPluginCapabilities().WithGenerate().WithSupportedTypes("struct")
		if !caps.IsCompatibleWith(required) {
			t.Error("should be compatible")
		}
	})

	t.Run("incompatible types", func(t *testing.T) {
		caps := NewPluginCapabilities().WithGenerate().WithSupportedTypes("struct")
		required := NewPluginCapabilities().WithGenerate().WithSupportedTypes("interface")
		if caps.IsCompatibleWith(required) {
			t.Error("should not be compatible")
		}
	})
}

func TestCapability_String(t *testing.T) {
	tests := []struct {
		cap      Capability
		expected string
	}{
		{CapabilityGenerate, "generate"},
		{CapabilityValidate, "validate"},
		{CapabilityTransform, "transform"},
		{CapabilityAnalyze, "analyze"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			if tt.cap.String() != tt.expected {
				t.Errorf("expected '%s', got '%s'", tt.expected, tt.cap.String())
			}
		})
	}
}
