package tui

import (
	"charm.land/lipgloss/v2"
)

var (
	// Accent colors — arrow-green theme.
	accentColor   = lipgloss.Color("#25A065")
	subtleColor   = lipgloss.Color("#626262")
	textColor     = lipgloss.Color("#FFFDF5")
	errorColor    = lipgloss.Color("#FF4444")
	copiedColor   = lipgloss.Color("#FFD700")
	selectedColor = lipgloss.Color("#2196F3")

	// Title banner.
	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(textColor).
			Background(accentColor).
			Padding(0, 2).
			MarginBottom(1)

	// Subtitle / section headers.
	SubtitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(accentColor).
			MarginBottom(1)

	// Normal text.
	TextStyle = lipgloss.NewStyle().
			Foreground(textColor)

	// Subtle/help text.
	HelpStyle = lipgloss.NewStyle().
			Foreground(subtleColor).
			MarginTop(1)

	// Error messages.
	ErrorStyle = lipgloss.NewStyle().
			Foreground(errorColor).
			Bold(true)

	// Status messages (e.g. "Copied!").
	StatusStyle = lipgloss.NewStyle().
			Foreground(copiedColor).
			Bold(true)

	// Result item — normal.
	ResultStyle = lipgloss.NewStyle().
			Foreground(textColor).
			PaddingLeft(2)

	// Result item — selected/highlighted.
	SelectedResultStyle = lipgloss.NewStyle().
				Foreground(selectedColor).
				Bold(true).
				PaddingLeft(2)

	// Container for the whole app.
	AppStyle = lipgloss.NewStyle().
			Margin(1, 2)

	// Box around results.
	ResultBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(accentColor).
			Padding(1, 2).
			MarginTop(1)
)
