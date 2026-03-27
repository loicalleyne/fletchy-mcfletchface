package generator

import (
	"strings"
	"unicode"
)

// ApplyCase transforms a slice of words into a single string
// using the specified case style.
func ApplyCase(words []string, style string) string {
	switch style {
	case CasePascal:
		return toPascal(words)
	case CaseSnake:
		return toSnake(words)
	case CaseCamel:
		return toCamel(words)
	case CaseKebab:
		return toKebab(words)
	default:
		return toKebab(words)
	}
}

// toKebab joins words with hyphens, all lowercase.
// e.g. ["Swift", "Arrow"] → "swift-arrow"
func toKebab(words []string) string {
	lower := make([]string, len(words))
	for i, w := range words {
		lower[i] = strings.ToLower(w)
	}
	return strings.Join(lower, "-")
}

// toSnake joins words with underscores, all lowercase.
// e.g. ["Swift", "Arrow"] → "swift_arrow"
func toSnake(words []string) string {
	lower := make([]string, len(words))
	for i, w := range words {
		lower[i] = strings.ToLower(w)
	}
	return strings.Join(lower, "_")
}

// toPascal capitalizes the first letter of each word and joins them.
// e.g. ["swift", "arrow"] → "SwiftArrow"
func toPascal(words []string) string {
	var b strings.Builder
	for _, w := range words {
		if len(w) == 0 {
			continue
		}
		runes := []rune(strings.ToLower(w))
		runes[0] = unicode.ToUpper(runes[0])
		b.WriteString(string(runes))
	}
	return b.String()
}

// toCamel is like PascalCase but the first word stays lowercase.
// e.g. ["swift", "arrow"] → "swiftArrow"
func toCamel(words []string) string {
	if len(words) == 0 {
		return ""
	}
	var b strings.Builder
	// First word: all lowercase
	b.WriteString(strings.ToLower(words[0]))
	// Remaining words: capitalize first letter
	for _, w := range words[1:] {
		if len(w) == 0 {
			continue
		}
		runes := []rune(strings.ToLower(w))
		runes[0] = unicode.ToUpper(runes[0])
		b.WriteString(string(runes))
	}
	return b.String()
}
