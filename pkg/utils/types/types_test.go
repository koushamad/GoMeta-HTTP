package types

import "testing"

func TestToString(t *testing.T) {
	tests := []struct {
		name  string
		input interface{}
		want  string
	}{
		{"string", "hello", "hello"},
		{"int", 42, "42"},
		{"bool", true, "true"},
		{"nil", nil, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ToString(tt.input); got != tt.want {
				t.Errorf("ToString(%v) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestToInt(t *testing.T) {
	tests := []struct {
		name    string
		input   interface{}
		want    int
		wantErr bool
	}{
		{"int", 42, 42, false},
		{"string", "42", 42, false},
		{"bool true", true, 1, false},
		{"bool false", false, 0, false},
		{"invalid string", "abc", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ToInt(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ToInt(%v) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("ToInt(%v) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestToBool(t *testing.T) {
	tests := []struct {
		name    string
		input   interface{}
		want    bool
		wantErr bool
	}{
		{"bool true", true, true, false},
		{"string true", "true", true, false},
		{"string 1", "1", true, false},
		{"string false", "false", false, false},
		{"string 0", "0", false, false},
		{"int 1", 1, true, false},
		{"int 0", 0, false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ToBool(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ToBool(%v) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("ToBool(%v) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestDefaultString(t *testing.T) {
	if got := DefaultString("", "default"); got != "default" {
		t.Errorf("DefaultString(\"\", \"default\") = %q, want \"default\"", got)
	}

	if got := DefaultString("value", "default"); got != "value" {
		t.Errorf("DefaultString(\"value\", \"default\") = %q, want \"value\"", got)
	}
}

func TestStringToGoType(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"string", "string"},
		{"int", "int"},
		{"integer", "int"},
		{"bigint", "int64"},
		{"datetime", "time.Time"},
		{"unknown", "interface{}"},
	}

	for _, tt := range tests {
		if got := StringToGoType(tt.input); got != tt.want {
			t.Errorf("StringToGoType(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
