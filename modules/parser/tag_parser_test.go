package parser

import (
	"testing"
)

func TestNewTagParser(t *testing.T) {
	parser := NewTagParser()

	if parser == nil {
		t.Fatal("expected parser, got nil")
	}

	if len(parser.SupportedKeys) == 0 {
		t.Fatal("expected supported keys, got empty")
	}

	// Verify common keys are supported
	expectedKeys := []string{"json", "db", "validate", "xml", "yaml"}
	for _, key := range expectedKeys {
		found := false
		for _, supported := range parser.SupportedKeys {
			if supported == key {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected key %s to be supported", key)
		}
	}
}

func TestParseTagString(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectError bool
		expectCount int
	}{
		{
			name:        "empty tag",
			input:       "",
			expectError: false,
			expectCount: 0,
		},
		{
			name:        "single json tag",
			input:       `json:"name"`,
			expectError: false,
			expectCount: 1,
		},
		{
			name:        "json with omitempty",
			input:       `json:"name,omitempty"`,
			expectError: false,
			expectCount: 1,
		},
		{
			name:        "multiple tags",
			input:       `json:"name" db:"user_name" validate:"required"`,
			expectError: false,
			expectCount: 3,
		},
		{
			name:        "complex tags",
			input:       `json:"email,omitempty" db:"email_addr" validate:"required,email" xml:"Email"`,
			expectError: false,
			expectCount: 4,
		},
		{
			name:        "skip field",
			input:       `json:"-"`,
			expectError: false,
			expectCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ParseTagString(tt.input)

			if (err != nil) != tt.expectError {
				t.Errorf("got error %v, want error %v", err, tt.expectError)
			}

			if !tt.expectError && len(result) != tt.expectCount {
				t.Errorf("got %d tags, want %d", len(result), tt.expectCount)
			}
		})
	}
}

func TestParseSingleTag(t *testing.T) {
	tests := []struct {
		name           string
		key            string
		value          string
		expectError    bool
		expectPrimary  string
		expectFlags    int
		checkFlag      string
		expectFlagSet  bool
	}{
		{
			name:          "empty value",
			key:           "json",
			value:         "",
			expectError:   false,
			expectPrimary: "",
			expectFlags:   0,
		},
		{
			name:          "simple value",
			key:           "json",
			value:         "name",
			expectError:   false,
			expectPrimary: "name",
			expectFlags:   0,
		},
		{
			name:          "value with omitempty",
			key:           "json",
			value:         "name,omitempty",
			expectError:   false,
			expectPrimary: "name",
			expectFlags:   1,
			checkFlag:     "omitempty",
			expectFlagSet: true,
		},
		{
			name:          "multiple flags",
			key:           "json",
			value:         "name,omitempty,string",
			expectError:   false,
			expectPrimary: "name",
			expectFlags:   2,
		},
		{
			name:        "empty key",
			key:         "",
			value:       "name",
			expectError: true,
		},
		{
			name:          "skip field",
			key:           "json",
			value:         "-",
			expectError:   false,
			expectPrimary: "-",
			expectFlags:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ParseSingleTag(tt.key, tt.value)

			if (err != nil) != tt.expectError {
				t.Errorf("got error %v, want error %v", err, tt.expectError)
			}

			if tt.expectError {
				return
			}

			if result.Key != tt.key {
				t.Errorf("got key %s, want %s", result.Key, tt.key)
			}

			if result.PrimaryValue != tt.expectPrimary {
				t.Errorf("got primary %s, want %s", result.PrimaryValue, tt.expectPrimary)
			}

			if len(result.Flags) != tt.expectFlags {
				t.Errorf("got %d flags, want %d", len(result.Flags), tt.expectFlags)
			}

			if tt.checkFlag != "" && result.HasFlag(tt.checkFlag) != tt.expectFlagSet {
				t.Errorf("flag %s: got %v, want %v", tt.checkFlag, result.HasFlag(tt.checkFlag), tt.expectFlagSet)
			}
		})
	}
}

func TestValidateTag(t *testing.T) {
	tests := []struct {
		name        string
		key         string
		value       string
		expectError bool
	}{
		{
			name:        "valid json tag",
			key:         "json",
			value:       "name,omitempty",
			expectError: false,
		},
		{
			name:        "valid db tag",
			key:         "db",
			value:       "user_name",
			expectError: false,
		},
		{
			name:        "valid validate tag",
			key:         "validate",
			value:       "required,email",
			expectError: false,
		},
		{
			name:        "empty key",
			key:         "",
			value:       "name",
			expectError: true,
		},
		{
			name:        "tag value with quotes",
			key:         "json",
			value:       "\"name\"",
			expectError: true,
		},
		{
			name:        "skip field json",
			key:         "json",
			value:       "-",
			expectError: false,
		},
		{
			name:        "skip field db",
			key:         "db",
			value:       "-",
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateTag(tt.key, tt.value)

			if (err != nil) != tt.expectError {
				t.Errorf("got error %v, want error %v", err, tt.expectError)
			}
		})
	}
}

func TestValidateJSONTag(t *testing.T) {
	tests := []struct {
		name        string
		value       string
		expectError bool
	}{
		{
			name:        "empty",
			value:       "",
			expectError: false,
		},
		{
			name:        "skip",
			value:       "-",
			expectError: false,
		},
		{
			name:        "simple name",
			value:       "name",
			expectError: false,
		},
		{
			name:        "with omitempty",
			value:       "name,omitempty",
			expectError: false,
		},
		{
			name:        "with string",
			value:       "id,string",
			expectError: false,
		},
		{
			name:        "invalid flag",
			value:       "name,invalid",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateJSONTag(tt.value)

			if (err != nil) != tt.expectError {
				t.Errorf("got error %v, want error %v", err, tt.expectError)
			}
		})
	}
}

func TestValidateDBTag(t *testing.T) {
	tests := []struct {
		name        string
		value       string
		expectError bool
	}{
		{
			name:        "empty",
			value:       "",
			expectError: true,
		},
		{
			name:        "skip",
			value:       "-",
			expectError: false,
		},
		{
			name:        "valid column name",
			value:       "user_name",
			expectError: false,
		},
		{
			name:        "valid with underscore",
			value:       "created_at",
			expectError: false,
		},
		{
			name:        "invalid with space",
			value:       "user name",
			expectError: true,
		},
		{
			name:        "invalid with hyphen",
			value:       "user-name",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateDBTag(tt.value)

			if (err != nil) != tt.expectError {
				t.Errorf("got error %v, want error %v", err, tt.expectError)
			}
		})
	}
}

func TestValidateValidateTag(t *testing.T) {
	tests := []struct {
		name        string
		value       string
		expectError bool
	}{
		{
			name:        "empty",
			value:       "",
			expectError: false,
		},
		{
			name:        "required",
			value:       "required",
			expectError: false,
		},
		{
			name:        "email",
			value:       "email",
			expectError: false,
		},
		{
			name:        "multiple rules",
			value:       "required,email",
			expectError: false,
		},
		{
			name:        "with parameters",
			value:       "min=5,max=100",
			expectError: false,
		},
		{
			name:        "invalid rule",
			value:       "invalid_rule",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateValidateTag(tt.value)

			if (err != nil) != tt.expectError {
				t.Errorf("got error %v, want error %v", err, tt.expectError)
			}
		})
	}
}

func TestIsValidIdentifier(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{name: "empty", input: "", expected: false},
		{name: "simple", input: "name", expected: true},
		{name: "with underscore", input: "user_name", expected: true},
		{name: "starts with underscore", input: "_name", expected: true},
		{name: "with number", input: "name1", expected: true},
		{name: "starts with number", input: "1name", expected: false},
		{name: "with space", input: "user name", expected: false},
		{name: "with hyphen", input: "user-name", expected: false},
		{name: "uppercase", input: "UserName", expected: true},
		{name: "camelCase", input: "userName", expected: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidIdentifier(tt.input)
			if result != tt.expected {
				t.Errorf("got %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestExtractTagValue(t *testing.T) {
	tests := []struct {
		name     string
		tags     map[string]string
		key      string
		expected string
	}{
		{
			name:     "empty tags",
			tags:     map[string]string{},
			key:      "json",
			expected: "",
		},
		{
			name:     "simple value",
			tags:     map[string]string{"json": "name"},
			key:      "json",
			expected: "name",
		},
		{
			name:     "with omitempty",
			tags:     map[string]string{"json": "name,omitempty"},
			key:      "json",
			expected: "name",
		},
		{
			name:     "key not found",
			tags:     map[string]string{"db": "user_name"},
			key:      "json",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ExtractTagValue(tt.tags, tt.key)
			if result != tt.expected {
				t.Errorf("got %s, want %s", result, tt.expected)
			}
		})
	}
}

func TestHasTagFlag(t *testing.T) {
	tests := []struct {
		name     string
		tags     map[string]string
		key      string
		flag     string
		expected bool
	}{
		{
			name:     "flag present",
			tags:     map[string]string{"json": "name,omitempty"},
			key:      "json",
			flag:     "omitempty",
			expected: true,
		},
		{
			name:     "flag not present",
			tags:     map[string]string{"json": "name"},
			key:      "json",
			flag:     "omitempty",
			expected: false,
		},
		{
			name:     "key not found",
			tags:     map[string]string{"db": "user_name"},
			key:      "json",
			flag:     "omitempty",
			expected: false,
		},
		{
			name:     "multiple flags",
			tags:     map[string]string{"json": "name,omitempty,string"},
			key:      "json",
			flag:     "string",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := HasTagFlag(tt.tags, tt.key, tt.flag)
			if result != tt.expected {
				t.Errorf("got %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestGetTagFlags(t *testing.T) {
	tests := []struct {
		name          string
		tags          map[string]string
		key           string
		expectedCount int
	}{
		{
			name:          "no flags",
			tags:          map[string]string{"json": "name"},
			key:           "json",
			expectedCount: 0,
		},
		{
			name:          "one flag",
			tags:          map[string]string{"json": "name,omitempty"},
			key:           "json",
			expectedCount: 1,
		},
		{
			name:          "multiple flags",
			tags:          map[string]string{"json": "name,omitempty,string"},
			key:           "json",
			expectedCount: 2,
		},
		{
			name:          "key not found",
			tags:          map[string]string{"db": "user_name"},
			key:           "json",
			expectedCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetTagFlags(tt.tags, tt.key)
			if len(result) != tt.expectedCount {
				t.Errorf("got %d flags, want %d", len(result), tt.expectedCount)
			}
		})
	}
}

func TestTagInfo_String(t *testing.T) {
	ti := &TagInfo{
		Key:   "json",
		Value: "name,omitempty",
		Flags: map[string]bool{"omitempty": true},
	}

	str := ti.String()
	if str == "" {
		t.Error("expected non-empty string")
	}

	// Should contain key info
	if !contains(str, "json") {
		t.Error("expected string to contain key")
	}
}

func TestTagInfo_Validate(t *testing.T) {
	tests := []struct {
		name        string
		tagInfo     *TagInfo
		expectError bool
	}{
		{
			name: "valid",
			tagInfo: &TagInfo{
				Key:   "json",
				Value: "name",
			},
			expectError: false,
		},
		{
			name: "empty key",
			tagInfo: &TagInfo{
				Key:   "",
				Value: "name",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.tagInfo.Validate()

			if (err != nil) != tt.expectError {
				t.Errorf("got error %v, want error %v", err, tt.expectError)
			}
		})
	}
}

func TestTagInfo_HasFlag(t *testing.T) {
	ti := &TagInfo{
		Flags: map[string]bool{
			"omitempty": true,
			"string":    true,
		},
	}

	if !ti.HasFlag("omitempty") {
		t.Error("expected omitempty flag to be set")
	}

	if ti.HasFlag("invalid") {
		t.Error("expected invalid flag to not be set")
	}
}

func TestTagInfo_GetOption(t *testing.T) {
	ti := &TagInfo{
		Options: []string{"name", "omitempty", "string"},
	}

	tests := []struct {
		name     string
		index    int
		expected string
	}{
		{name: "first", index: 0, expected: "name"},
		{name: "second", index: 1, expected: "omitempty"},
		{name: "third", index: 2, expected: "string"},
		{name: "out of bounds", index: 3, expected: ""},
		{name: "negative", index: -1, expected: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ti.GetOption(tt.index)
			if result != tt.expected {
				t.Errorf("got %s, want %s", result, tt.expected)
			}
		})
	}
}

func TestMergeTagInfo(t *testing.T) {
	map1 := map[string]*TagInfo{
		"json": {Key: "json", Value: "name"},
	}
	map2 := map[string]*TagInfo{
		"db": {Key: "db", Value: "user_name"},
	}
	map3 := map[string]*TagInfo{
		"validate": {Key: "validate", Value: "required"},
	}

	result := MergeTagInfo(map1, map2, map3)

	if len(result) != 3 {
		t.Errorf("got %d entries, want 3", len(result))
	}

	if _, ok := result["json"]; !ok {
		t.Error("expected json key")
	}
	if _, ok := result["db"]; !ok {
		t.Error("expected db key")
	}
	if _, ok := result["validate"]; !ok {
		t.Error("expected validate key")
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && containsSubstring(s, substr))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
