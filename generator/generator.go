package generator

import (
	"math/rand/v2"
	"time"

	"github.com/loicalleyne/fletchy-mcfletchface/wordlist"
)

// Generator produces arrow-themed project names.
type Generator struct {
	rng      *rand.Rand
	pool     []wordlist.TaggedWord
	byLang   map[string][]int // language → indices in pool
	byFamily map[string][]int // family → indices in pool
}

// New creates a Generator seeded with the current nanosecond timestamp.
// The pool is shuffled once on creation so sequential draws avoid duplicates
// within a single run without persisting any state.
func New(wl *wordlist.WordList, categories []string) *Generator {
	// Build the word pool from selected categories (or all).
	var pool []wordlist.TaggedWord
	if len(categories) == 0 {
		pool = wl.AllTaggedWords()
	} else {
		pool = wl.TaggedWordsByCategories(categories)
	}

	// Seed with nanosecond timestamp — each run gets a different shuffle.
	now := uint64(time.Now().UnixNano())
	src := rand.NewPCG(now, now^0x5DEECE66D)
	rng := rand.New(src)

	// Fisher-Yates shuffle the entire pool.
	rng.Shuffle(len(pool), func(i, j int) {
		pool[i], pool[j] = pool[j], pool[i]
	})

	// Build language and family indices for affinity-based picking.
	byLang := make(map[string][]int)
	byFamily := make(map[string][]int)
	for i, tw := range pool {
		byLang[tw.Language] = append(byLang[tw.Language], i)
		if tw.Family != "" {
			byFamily[tw.Family] = append(byFamily[tw.Family], i)
		}
	}

	return &Generator{
		rng:      rng,
		pool:     pool,
		byLang:   byLang,
		byFamily: byFamily,
	}
}

// Generate produces a list of project names according to the given options.
func (g *Generator) Generate(opts Options) []string {
	if opts.WordCount < 1 {
		opts.WordCount = 2
	}
	if opts.Count < 1 {
		opts.Count = 10
	}

	names := make([]string, 0, opts.Count)
	seen := make(map[string]struct{})
	maxAttempts := opts.Count * 20 // avoid infinite loop on small pools

	for len(names) < opts.Count && maxAttempts > 0 {
		maxAttempts--

		words := g.pickWords(opts.WordCount, opts.Affinity)
		name := ApplyCase(words, opts.CaseStyle)

		// Enforce max length if set.
		if opts.MaxLength > 0 && len(name) > opts.MaxLength {
			continue
		}

		// Deduplicate within this generation batch.
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		names = append(names, name)
	}

	return names
}

// pickWords selects n random words from the pool with optional language affinity.
// The first word is always random. Subsequent words are biased toward the same
// language (or language family as fallback) based on the affinity value.
func (g *Generator) pickWords(n int, affinity float64) []string {
	if n > len(g.pool) {
		n = len(g.pool)
	}

	words := make([]string, 0, n)
	used := make(map[int]struct{})

	// Pick first word randomly.
	firstIdx := g.pickRandomUnused(used)
	words = append(words, g.pool[firstIdx].Word)
	used[firstIdx] = struct{}{}

	anchorLang := g.pool[firstIdx].Language
	anchorFamily := g.pool[firstIdx].Family

	// Pick remaining words with affinity bias.
	for len(words) < n {
		var idx int
		if affinity > 0 && g.rng.Float64() < affinity {
			// Try same language first.
			candidates := filterUnused(g.byLang[anchorLang], used)
			if len(candidates) == 0 && anchorFamily != "" {
				// Fall back to same family.
				candidates = filterUnused(g.byFamily[anchorFamily], used)
			}
			if len(candidates) == 0 {
				// Fall back to full pool.
				idx = g.pickRandomUnused(used)
			} else {
				idx = candidates[g.rng.IntN(len(candidates))]
			}
		} else {
			idx = g.pickRandomUnused(used)
		}
		words = append(words, g.pool[idx].Word)
		used[idx] = struct{}{}
	}

	return words
}

// pickRandomUnused picks a random index from the full pool that isn't in used.
func (g *Generator) pickRandomUnused(used map[int]struct{}) int {
	for {
		idx := g.rng.IntN(len(g.pool))
		if _, ok := used[idx]; !ok {
			return idx
		}
	}
}

// filterUnused returns only indices that are not in the used set.
func filterUnused(indices []int, used map[int]struct{}) []int {
	var result []int
	for _, idx := range indices {
		if _, ok := used[idx]; !ok {
			result = append(result, idx)
		}
	}
	return result
}
