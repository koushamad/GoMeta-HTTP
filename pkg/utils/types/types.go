// Package types provides type conversion and manipulation utilities for GoMeta.
package types

import (
	"fmt"
	"strconv"
	"strings"
)

// ToString converts any value to a string.
func ToString(v interface{}) string {
	if v == nil {
		return ""
	}

	switch val := v.(type) {
	case string:
		return val
	case int, int8, int16, int32, int64:
		return fmt.Sprintf("%d", val)
	case uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", val)
	case float32, float64:
		return fmt.Sprintf("%f", val)
	case bool:
		return strconv.FormatBool(val)
	default:
		return fmt.Sprintf("%v", val)
	}
}

// ToInt converts a value to int.
func ToInt(v interface{}) (int, error) {
	switch val := v.(type) {
	case int:
		return val, nil
	case int64:
		return int(val), nil
	case float64:
		return int(val), nil
	case string:
		i, err := strconv.Atoi(val)
		if err != nil {
			return 0, fmt.Errorf("cannot convert %q to int: %w", val, err)
		}
		return i, nil
	case bool:
		if val {
			return 1, nil
		}
		return 0, nil
	default:
		return 0, fmt.Errorf("cannot convert %T to int", v)
	}
}

// ToBool converts a value to bool.
func ToBool(v interface{}) (bool, error) {
	switch val := v.(type) {
	case bool:
		return val, nil
	case string:
		lower := strings.ToLower(strings.TrimSpace(val))
		switch lower {
		case "true", "1", "yes", "y", "on":
			return true, nil
		case "false", "0", "no", "n", "off", "":
			return false, nil
		default:
			return false, fmt.Errorf("cannot convert %q to bool", val)
		}
	case int, int64:
		return val != 0, nil
	default:
		return false, fmt.Errorf("cannot convert %T to bool", v)
	}
}

// DefaultString returns the value or a default if empty.
func DefaultString(value, defaultValue string) string {
	if strings.TrimSpace(value) == "" {
		return defaultValue
	}
	return value
}

// DefaultInt returns the value or a default if zero.
func DefaultInt(value, defaultValue int) int {
	if value == 0 {
		return defaultValue
	}
	return value
}

// IsNil checks if a value is nil.
func IsNil(v interface{}) bool {
	if v == nil {
		return true
	}

	// Check for typed nil
	switch v.(type) {
	case *string, *int, *bool, *float64:
		return v == nil
	}

	return false
}

// IsZero checks if a value is its zero value.
func IsZero(v interface{}) bool {
	if v == nil {
		return true
	}

	switch val := v.(type) {
	case string:
		return val == ""
	case int, int8, int16, int32, int64:
		return val == 0
	case uint, uint8, uint16, uint32, uint64:
		return val == 0
	case float32, float64:
		return val == 0
	case bool:
		return !val
	default:
		return false
	}
}

// StringToGoType maps a string type name to Go type string.
func StringToGoType(typeName string) string {
	typeMap := map[string]string{
		"string":   "string",
		"int":      "int",
		"int64":    "int64",
		"float":    "float64",
		"float64":  "float64",
		"bool":     "bool",
		"boolean":  "bool",
		"datetime": "time.Time",
		"date":     "time.Time",
		"time":     "time.Time",
		"uuid":     "string",
		"json":     "interface{}",
		"text":     "string",
		"varchar":  "string",
		"integer":  "int",
		"bigint":   "int64",
		"decimal":  "float64",
	}

	if goType, ok := typeMap[strings.ToLower(typeName)]; ok {
		return goType
	}

	return "interface{}"
}

// GoTypeToSQL maps a Go type to SQL type.
func GoTypeToSQL(goType string) string {
	typeMap := map[string]string{
		"string":    "VARCHAR(255)",
		"int":       "INTEGER",
		"int64":     "BIGINT",
		"float64":   "DOUBLE",
		"bool":      "BOOLEAN",
		"time.Time": "TIMESTAMP",
	}

	if sqlType, ok := typeMap[goType]; ok {
		return sqlType
	}

	return "TEXT"
}
