package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"

	"github.com/loicalleyne/fletchy-mcfletchface/generator"
	"github.com/loicalleyne/fletchy-mcfletchface/internal/tui"
	"github.com/loicalleyne/fletchy-mcfletchface/wordlist"
)

func main() {
	// Non-interactive flags.
	nonInteractive := flag.Bool("I", false, "Non-interactive mode (also auto-detected when stdout is not a TTY)")
	words := flag.Int("w", 2, "Number of words per name (1-5)")
	maxLen := flag.Int("l", 0, "Maximum name length (0 = no limit)")
	caseStyle := flag.String("c", "kebab", "Case style: kebab, pascal, snake, camel")
	count := flag.Int("n", 10, "Number of names to generate (1-50)")
	affinity := flag.Float64("a", 0.75, "Language affinity 0.0-1.0 (0=random, 1=same language/family)")
	flag.Parse()

	// Auto-detect non-interactive mode if stdout is piped.
	isTTY := term.IsTerminal(int(os.Stdout.Fd()))
	if !isTTY {
		*nonInteractive = true
	}

	if *nonInteractive {
		if err := runNonInteractive(*words, *maxLen, *caseStyle, *count, *affinity); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// Interactive TUI mode.
	if err := tui.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func runNonInteractive(wordCount, maxLen int, caseStyle string, count int, affinity float64) error {
	// Validate case style.
	validStyles := generator.CaseStyles()
	styleValid := false
	for _, s := range validStyles {
		if s == caseStyle {
			styleValid = true
			break
		}
	}
	if !styleValid {
		return fmt.Errorf("invalid case style %q, must be one of: %s", caseStyle, strings.Join(validStyles, ", "))
	}

	if affinity < 0 || affinity > 1 {
		return fmt.Errorf("affinity must be between 0.0 and 1.0, got %f", affinity)
	}

	wl, err := wordlist.Load()
	if err != nil {
		return fmt.Errorf("loading word list: %w", err)
	}

	opts := generator.Options{
		WordCount: wordCount,
		MaxLength: maxLen,
		CaseStyle: caseStyle,
		Count:     count,
		Affinity:  affinity,
	}

	gen := generator.New(wl, nil)
	names := gen.Generate(opts)

	for _, name := range names {
		fmt.Println(name)
	}
	return nil
}
