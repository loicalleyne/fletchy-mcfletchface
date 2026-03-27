package wordlist

import (
	_ "embed"
	"sort"

	"github.com/BurntSushi/toml"
)

//go:embed words.toml
var wordsData string

// LangWords holds words for a single language within a category.
type LangWords struct {
	Words []string `toml:"words"`
}

// WordList holds the parsed TOML word data with language-keyed categories.
type WordList struct {
	Families  map[string][]string  `toml:"families"`
	Synonyms  map[string]LangWords `toml:"synonyms"`
	Parts     map[string]LangWords `toml:"parts"`
	Archery   map[string]LangWords `toml:"archery"`
	Modifiers map[string]LangWords `toml:"modifiers"`
}

// TaggedWord is a word annotated with its language and family metadata.
type TaggedWord struct {
	Word     string
	Language string
	Family   string
	Category string
}

// Load parses the embedded TOML word list.
func Load() (*WordList, error) {
	var wl WordList
	if _, err := toml.Decode(wordsData, &wl); err != nil {
		return nil, err
	}
	return &wl, nil
}

// FamilyOf returns the family a language belongs to, or "" if unknown.
func (wl *WordList) FamilyOf(lang string) string {
	for family, langs := range wl.Families {
		for _, l := range langs {
			if l == lang {
				return family
			}
		}
	}
	return ""
}

// AllWords returns all unique words from every category, flattened.
func (wl *WordList) AllWords() []string {
	seen := make(map[string]struct{})
	var all []string
	for _, cat := range wl.categories() {
		for _, lw := range cat {
			for _, w := range lw.Words {
				if _, ok := seen[w]; !ok {
					seen[w] = struct{}{}
					all = append(all, w)
				}
			}
		}
	}
	return all
}

// AllTaggedWords returns all words with language/family metadata, deduplicated.
func (wl *WordList) AllTaggedWords() []TaggedWord {
	return wl.taggedWordsFromCategories(wl.categoryMap())
}

// TaggedWordsByCategories returns tagged words filtered to specific categories.
func (wl *WordList) TaggedWordsByCategories(categories []string) []TaggedWord {
	cm := wl.categoryMap()
	filtered := make(map[string]map[string]LangWords)
	for _, name := range categories {
		if cat, ok := cm[name]; ok {
			filtered[name] = cat
		}
	}
	return wl.taggedWordsFromCategories(filtered)
}

func (wl *WordList) taggedWordsFromCategories(cats map[string]map[string]LangWords) []TaggedWord {
	seen := make(map[string]struct{})
	var all []TaggedWord
	// Sort category names for deterministic output.
	catNames := make([]string, 0, len(cats))
	for name := range cats {
		catNames = append(catNames, name)
	}
	sort.Strings(catNames)
	for _, catName := range catNames {
		cat := cats[catName]
		// Sort languages for deterministic output.
		langs := make([]string, 0, len(cat))
		for lang := range cat {
			langs = append(langs, lang)
		}
		sort.Strings(langs)
		for _, lang := range langs {
			lw := cat[lang]
			family := wl.FamilyOf(lang)
			for _, w := range lw.Words {
				if _, ok := seen[w]; !ok {
					seen[w] = struct{}{}
					all = append(all, TaggedWord{
						Word:     w,
						Language: lang,
						Family:   family,
						Category: catName,
					})
				}
			}
		}
	}
	return all
}

// Languages returns all unique language names found across categories.
func (wl *WordList) Languages() []string {
	seen := make(map[string]struct{})
	var langs []string
	for _, cat := range wl.categories() {
		for lang := range cat {
			if _, ok := seen[lang]; !ok {
				seen[lang] = struct{}{}
				langs = append(langs, lang)
			}
		}
	}
	sort.Strings(langs)
	return langs
}

// FamilyNames returns all family names.
func (wl *WordList) FamilyNames() []string {
	names := make([]string, 0, len(wl.Families))
	for name := range wl.Families {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// CategoryNames returns the available category names.
func CategoryNames() []string {
	return []string{"synonyms", "parts", "archery", "modifiers"}
}

// ByCategory returns all words for a specific category name (flat, no language info).
func (wl *WordList) ByCategory(name string) []string {
	cat := wl.categoryByName(name)
	if cat == nil {
		return nil
	}
	var all []string
	for _, lw := range cat {
		all = append(all, lw.Words...)
	}
	return all
}

// categories returns all category maps in order.
func (wl *WordList) categories() []map[string]LangWords {
	return []map[string]LangWords{wl.Synonyms, wl.Parts, wl.Archery, wl.Modifiers}
}

// categoryMap returns a name→category mapping.
func (wl *WordList) categoryMap() map[string]map[string]LangWords {
	return map[string]map[string]LangWords{
		"synonyms":  wl.Synonyms,
		"parts":     wl.Parts,
		"archery":   wl.Archery,
		"modifiers": wl.Modifiers,
	}
}

// categoryByName returns a specific category map.
func (wl *WordList) categoryByName(name string) map[string]LangWords {
	switch name {
	case "synonyms":
		return wl.Synonyms
	case "parts":
		return wl.Parts
	case "archery":
		return wl.Archery
	case "modifiers":
		return wl.Modifiers
	default:
		return nil
	}
}

