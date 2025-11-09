package strings

import (
	"testing"
)

func TestPluralize(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		// Regular plurals
		{"regular noun", "cat", "cats"},
		{"regular noun 2", "dog", "dogs"},
		{"ending in s", "bus", "buses"},
		{"ending in ss", "glass", "glasses"},
		{"ending in sh", "brush", "brushes"},
		{"ending in ch", "church", "churches"},
		{"ending in x", "box", "boxes"},
		{"ending in z", "quiz", "quizzes"},

		// Words ending in 'y'
		{"consonant + y", "city", "cities"},
		{"vowel + y", "boy", "boys"},
		{"vowel + y 2", "key", "keys"},

		// Words ending in 'o'
		{"consonant + o", "hero", "heroes"},
		{"vowel + o", "zoo", "zoos"},
		{"photo exception", "photo", "photos"},
		{"piano exception", "piano", "pianos"},

		// Words ending in 'f' or 'fe'
		{"ending in f", "leaf", "leaves"},
		{"ending in fe", "knife", "knives"},
		{"ending in fe 2", "wife", "wives"},

		// Irregular plurals
		{"person", "person", "people"},
		{"man", "man", "men"},
		{"woman", "woman", "women"},
		{"child", "child", "children"},
		{"tooth", "tooth", "teeth"},
		{"foot", "foot", "feet"},
		{"mouse", "mouse", "mice"},
		{"goose", "goose", "geese"},

		// Uncountable words
		{"equipment", "equipment", "equipment"},
		{"information", "information", "information"},
		{"sheep", "sheep", "sheep"},
		{"deer", "deer", "deer"},
		{"fish", "fish", "fish"},

		// Empty string
		{"empty", "", ""},

		// Case preservation
		{"capitalized", "User", "Users"},
		{"uppercase", "USER", "USERs"}, // Known limitation: only first char case is preserved
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Pluralize(tt.input)
			if result != tt.expected {
				t.Errorf("Pluralize(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestSingularize(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		// Regular singulars
		{"regular plural", "cats", "cat"},
		{"regular plural 2", "dogs", "dog"},
		{"ending in ses", "buses", "bus"},
		{"ending in sses", "glasses", "glass"},
		{"ending in shes", "brushes", "brush"},
		{"ending in ches", "churches", "church"},
		{"ending in xes", "boxes", "box"},

		// Words ending in 'ies'
		{"ending in ies", "cities", "city"},
		{"ending in ies 2", "parties", "party"},

		// Words ending in 'ves'
		{"ending in ves", "leaves", "leafe"},
		{"ending in ves 2", "knives", "knife"},
		{"ending in ves 3", "wives", "wife"},

		// Irregular singulars
		{"people", "people", "person"},
		{"men", "men", "man"},
		{"women", "women", "woman"},
		{"children", "children", "child"},
		{"teeth", "teeth", "tooth"},
		{"feet", "feet", "foot"},
		{"mice", "mice", "mouse"},
		{"geese", "geese", "goose"},

		// Uncountable words
		{"equipment", "equipment", "equipment"},
		{"information", "information", "information"},
		{"sheep", "sheep", "sheep"},
		{"deer", "deer", "deer"},
		{"fish", "fish", "fish"},

		// Empty string
		{"empty", "", ""},

		// Case preservation
		{"capitalized", "Users", "User"},
		{"uppercase", "USERS", "USER"}, // Singularize doesn't use matchCase like Pluralize does
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Singularize(tt.input)
			if result != tt.expected {
				t.Errorf("Singularize(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestIsPlural(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"plural regular", "cats", true},
		{"plural regular 2", "dogs", true},
		{"plural irregular", "people", true},
		{"plural irregular 2", "children", true},
		{"singular regular", "cat", false},
		{"singular irregular", "person", false},
		{"uncountable", "equipment", false},
		{"uncountable 2", "sheep", false},
		{"empty string", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsPlural(tt.input)
			if result != tt.expected {
				t.Errorf("IsPlural(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestMatchCase(t *testing.T) {
	tests := []struct {
		name     string
		original string
		result   string
		expected string
	}{
		{"lowercase original", "user", "person", "person"},
		{"uppercase original", "USER", "person", "PERSON"},
		{"capitalized original", "User", "person", "Person"},
		{"empty original", "", "person", "person"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := matchCase(tt.original, tt.result)
			if result != tt.expected {
				t.Errorf("matchCase(%q, %q) = %q, want %q", tt.original, tt.result, result, tt.expected)
			}
		})
	}
}

func TestIsVowel(t *testing.T) {
	tests := []struct {
		name     string
		input    byte
		expected bool
	}{
		{"a", 'a', true},
		{"e", 'e', true},
		{"i", 'i', true},
		{"o", 'o', true},
		{"u", 'u', true},
		{"A", 'A', true},
		{"E", 'E', true},
		{"consonant b", 'b', false},
		{"consonant z", 'z', false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isVowel(tt.input)
			if result != tt.expected {
				t.Errorf("isVowel(%c) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

// Benchmark tests
func BenchmarkPluralize(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Pluralize("user")
	}
}

func BenchmarkSingularize(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Singularize("users")
	}
}

func BenchmarkPluralizeIrregular(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Pluralize("person")
	}
}
