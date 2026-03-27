package tui

import (
	"fmt"
	"strconv"

	tea "charm.land/bubbletea/v2"

	"github.com/loicalleyne/fletchy-mcfletchface/wordlist"
)

// Run starts the interactive TUI.
func Run() error {
	wl, err := wordlist.Load()
	if err != nil {
		return fmt.Errorf("loading word list: %w", err)
	}

	p := tea.NewProgram(initialModel(wl))
	_, err = p.Run()
	return err
}

// validateIntRange returns a huh Validate function that checks
// the input is an integer within [min, max].
func validateIntRange(min, max int) func(string) error {
	return func(s string) error {
		n, err := strconv.Atoi(s)
		if err != nil {
			return fmt.Errorf("must be a number")
		}
		if n < min || n > max {
			return fmt.Errorf("must be between %d and %d", min, max)
		}
		return nil
	}
}

// mustAtoi converts a string to int, returning fallback on error.
func mustAtoi(s string, fallback int) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return fallback
	}
	return n
}

// mustAtof converts a string to float64, returning fallback on error.
func mustAtof(s string, fallback float64) float64 {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return fallback
	}
	return f
}
