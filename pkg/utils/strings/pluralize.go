package strings

import (
	"strings"
	"unicode"
)

// Irregular plurals mapping
var irregularPlurals = map[string]string{
	"person":      "people",
	"man":         "men",
	"woman":       "women",
	"child":       "children",
	"tooth":       "teeth",
	"foot":        "feet",
	"mouse":       "mice",
	"goose":       "geese",
	"ox":          "oxen",
	"sheep":       "sheep",
	"deer":        "deer",
	"fish":        "fish",
	"moose":       "moose",
	"series":      "series",
	"species":     "species",
	"quiz":        "quizzes",
	"axis":        "axes",
	"analysis":    "analyses",
	"basis":       "bases",
	"crisis":      "crises",
	"diagnosis":   "diagnoses",
	"ellipsis":    "ellipses",
	"hypothesis":  "hypotheses",
	"oasis":       "oases",
	"paralysis":   "paralyses",
	"parenthesis": "parentheses",
	"synopsis":    "synopses",
	"thesis":      "theses",
	"cactus":      "cacti",
	"focus":       "foci",
	"fungus":      "fungi",
	"nucleus":     "nuclei",
	"radius":      "radii",
	"stimulus":    "stimuli",
	"datum":       "data",
	"medium":      "media",
	"bacterium":   "bacteria",
	"curriculum":  "curricula",
	"memorandum":  "memoranda",
}

// Irregular singulars mapping (reverse of plurals)
var irregularSingulars = map[string]string{}

// Uncountable words (same in singular and plural)
var uncountableWords = map[string]bool{
	"equipment":   true,
	"information": true,
	"rice":        true,
	"money":       true,
	"species":     true,
	"series":      true,
	"fish":        true,
	"sheep":       true,
	"deer":        true,
	"moose":       true,
	"aircraft":    true,
	"spacecraft":  true,
	"hovercraft":  true,
	"advice":      true,
	"bread":       true,
	"butter":      true,
	"cheese":      true,
	"electricity": true,
	"furniture":   true,
	"fruit":       true,
	"luggage":     true,
	"meat":        true,
	"news":        true,
	"software":    true,
	"hardware":    true,
	"weather":     true,
}

func init() {
	// Build reverse mapping for singulars
	for singular, plural := range irregularPlurals {
		irregularSingulars[plural] = singular
	}
}

// Pluralize converts a singular word to its plural form.
//
// Handles:
//   - Regular plurals (cat → cats, box → boxes)
//   - Irregular plurals (person → people, child → children)
//   - Words ending in 'y' (city → cities, boy → boys)
//   - Words ending in 'o' (hero → heroes, photo → photos)
//   - Words ending in 'f' or 'fe' (knife → knives, roof → roofs)
//   - Uncountable words (equipment → equipment)
//
// Example:
//
//	Pluralize("user")   // returns "users"
//	Pluralize("person") // returns "people"
//	Pluralize("box")    // returns "boxes"
//	Pluralize("city")   // returns "cities"
//	Pluralize("")       // returns ""
func Pluralize(word string) string {
	if word == "" {
		return ""
	}

	lower := strings.ToLower(word)

	// Check if uncountable
	if uncountableWords[lower] {
		return word
	}

	// Check for irregular plurals
	if plural, ok := irregularPlurals[lower]; ok {
		return matchCase(word, plural)
	}

	// Apply regular pluralization rules
	if strings.HasSuffix(lower, "s") ||
		strings.HasSuffix(lower, "ss") ||
		strings.HasSuffix(lower, "sh") ||
		strings.HasSuffix(lower, "ch") ||
		strings.HasSuffix(lower, "x") ||
		strings.HasSuffix(lower, "z") {
		return word + "es"
	}

	// Words ending in 'y' preceded by consonant → 'ies'
	if strings.HasSuffix(lower, "y") && len(lower) > 1 {
		penultimate := lower[len(lower)-2]
		if !isVowel(penultimate) {
			return word[:len(word)-1] + "ies"
		}
	}

	// Words ending in 'o' preceded by consonant → 'oes'
	// Exception: photos, pianos, etc. (just add 's')
	if strings.HasSuffix(lower, "o") && len(lower) > 1 {
		penultimate := lower[len(lower)-2]
		if !isVowel(penultimate) {
			// Common exceptions that just add 's'
			exceptions := []string{"photo", "piano", "halo", "zoo"}
			isException := false
			for _, exc := range exceptions {
				if lower == exc {
					isException = true
					break
				}
			}
			if !isException {
				return word + "es"
			}
		}
	}

	// Words ending in 'f' or 'fe' → 'ves'
	if strings.HasSuffix(lower, "f") {
		return word[:len(word)-1] + "ves"
	}
	if strings.HasSuffix(lower, "fe") {
		return word[:len(word)-2] + "ves"
	}

	// Words ending in 'us' → 'i' (cactus → cacti)
	if strings.HasSuffix(lower, "us") {
		return word[:len(word)-2] + "i"
	}

	// Words ending in 'is' → 'es' (analysis → analyses)
	if strings.HasSuffix(lower, "is") {
		return word[:len(word)-2] + "es"
	}

	// Words ending in 'on' → 'a' (phenomenon → phenomena)
	if strings.HasSuffix(lower, "on") {
		return word[:len(word)-2] + "a"
	}

	// Default: add 's'
	return word + "s"
}

// Singularize converts a plural word to its singular form.
//
// Handles:
//   - Regular plurals (cats → cat, boxes → box)
//   - Irregular plurals (people → person, children → child)
//   - Words ending in 'ies' (cities → city)
//   - Words ending in 'ves' (knives → knife)
//   - Uncountable words (equipment → equipment)
//
// Example:
//
//	Singularize("users")   // returns "user"
//	Singularize("people")  // returns "person"
//	Singularize("boxes")   // returns "box"
//	Singularize("cities")  // returns "city"
//	Singularize("")        // returns ""
func Singularize(word string) string {
	if word == "" {
		return ""
	}

	lower := strings.ToLower(word)

	// Check if uncountable
	if uncountableWords[lower] {
		return word
	}

	// Check for irregular singulars
	if singular, ok := irregularSingulars[lower]; ok {
		return matchCase(word, singular)
	}

	// Remove 'es' suffix from words ending in s, sh, ch, x, z
	if strings.HasSuffix(lower, "sses") {
		return word[:len(word)-2] // glasses -> glass
	}
	if strings.HasSuffix(lower, "shes") ||
		strings.HasSuffix(lower, "ches") ||
		strings.HasSuffix(lower, "xes") {
		return word[:len(word)-2]
	}
	if strings.HasSuffix(lower, "ses") && len(lower) > 3 {
		// buses -> bus, but not ses -> s
		penultimate := lower[len(lower)-3]
		if penultimate == 's' || penultimate == 'z' {
			return word[:len(word)-2]
		}
	}

	// Words ending in 'ies' → 'y'
	if strings.HasSuffix(lower, "ies") && len(lower) > 3 {
		return word[:len(word)-3] + "y"
	}

	// Words ending in 'ves' → 'f' or 'fe'
	if strings.HasSuffix(lower, "ves") {
		// Try 'fe' first (knife, wife)
		return word[:len(word)-3] + "fe"
	}

	// Words ending in 'oes' → 'o'
	if strings.HasSuffix(lower, "oes") {
		return word[:len(word)-2]
	}

	// Words ending in 'i' → 'us' (cacti → cactus)
	if strings.HasSuffix(lower, "i") && len(lower) > 1 {
		return word[:len(word)-1] + "us"
	}

	// Words ending in 'es' after 'is' → 'is' (analyses → analysis)
	if strings.HasSuffix(lower, "es") && len(lower) > 2 {
		return word[:len(word)-2] + "is"
	}

	// Words ending in 'a' → 'on' (phenomena → phenomenon)
	if strings.HasSuffix(lower, "a") && len(lower) > 1 {
		return word[:len(word)-1] + "on"
	}

	// Default: remove 's'
	if strings.HasSuffix(lower, "s") && !strings.HasSuffix(lower, "ss") {
		return word[:len(word)-1]
	}

	return word
}

// IsPlural returns true if the word appears to be in plural form.
//
// This is a heuristic check based on common plural patterns.
//
// Example:
//
//	IsPlural("users")   // returns true
//	IsPlural("user")    // returns false
//	IsPlural("people")  // returns true
//	IsPlural("sheep")   // returns false (uncountable)
func IsPlural(word string) bool {
	if word == "" {
		return false
	}

	lower := strings.ToLower(word)

	// Check if it's uncountable first (neither singular nor plural)
	if uncountableWords[lower] {
		return false
	}

	// Check if it's a known irregular plural
	if _, ok := irregularSingulars[lower]; ok {
		return true
	}

	// Check common plural endings
	if strings.HasSuffix(lower, "ses") ||
		strings.HasSuffix(lower, "shes") ||
		strings.HasSuffix(lower, "ches") ||
		strings.HasSuffix(lower, "xes") ||
		strings.HasSuffix(lower, "zes") ||
		strings.HasSuffix(lower, "ies") ||
		strings.HasSuffix(lower, "ves") ||
		strings.HasSuffix(lower, "oes") {
		return true
	}

	// Check if it ends in 's' but isn't a singular word ending in 's'
	if strings.HasSuffix(lower, "s") && !strings.HasSuffix(lower, "ss") {
		return true
	}

	return false
}

// matchCase preserves the case pattern of the original word.
// Used for irregular plurals to maintain capitalization.
func matchCase(original, result string) string {
	if len(original) == 0 {
		return result
	}

	// If original is all uppercase, make result uppercase
	if strings.ToUpper(original) == original {
		return strings.ToUpper(result)
	}

	// If original is capitalized, capitalize result
	if unicode.IsUpper(rune(original[0])) {
		return capitalize(result)
	}

	// Otherwise keep result as-is (lowercase)
	return result
}

// isVowel checks if a byte represents a vowel.
func isVowel(c byte) bool {
	c = byte(unicode.ToLower(rune(c)))
	return c == 'a' || c == 'e' || c == 'i' || c == 'o' || c == 'u'
}
