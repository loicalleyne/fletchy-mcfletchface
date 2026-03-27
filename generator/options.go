package generator

// CaseStyle constants for supported naming conventions.
const (
	CaseKebab  = "kebab"
	CasePascal = "pascal"
	CaseSnake  = "snake"
	CaseCamel  = "camel"
)

// Options configures name generation.
type Options struct {
	// WordCount is the number of words to combine into each name (default: 2).
	WordCount int
	// MaxLength is the maximum total character length of a generated name,
	// including separators. 0 means no limit.
	MaxLength int
	// CaseStyle is the naming convention: "kebab", "pascal", "snake", or "camel".
	CaseStyle string
	// Count is the number of names to generate (default: 10).
	Count int
	// Categories limits word selection to specific categories.
	// Empty means all categories.
	Categories []string
	// Affinity is the probability (0.0–1.0) that subsequent words in a name
	// will be drawn from the same language or language family as the first word.
	// 0.0 = fully random (default), 1.0 = always same language/family.
	Affinity float64
}

// DefaultOptions returns sensible defaults.
func DefaultOptions() Options {
	return Options{
		WordCount: 2,
		MaxLength: 0,
		CaseStyle: CaseKebab,
		Count:     10,
		Affinity:  0.0,
	}
}

// CaseStyles returns the list of supported case style names.
func CaseStyles() []string {
	return []string{CaseKebab, CasePascal, CaseSnake, CaseCamel}
}

// CaseStyleLabels returns human-friendly labels for case styles.
func CaseStyleLabels() map[string]string {
	return map[string]string{
		CaseKebab:  "kebab-case (swift-arrow)",
		CasePascal: "PascalCase (SwiftArrow)",
		CaseSnake:  "snake_case (swift_arrow)",
		CaseCamel:  "camelCase (swiftArrow)",
	}
}

// AffinityPresets returns ordered affinity presets for the TUI.
func AffinityPresets() []struct {
	Label string
	Value string
} {
	return []struct {
		Label string
		Value string
	}{
		{"None — fully random", "0"},
		{"Low — slight preference", "0.25"},
		{"Medium — balanced", "0.5"},
		{"High — strong preference", "0.75"},
		{"Maximum — same language/family", "1.0"},
	}
}
