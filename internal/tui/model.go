package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"

	"github.com/loicalleyne/fletchy-mcfletchface/generator"
	"github.com/loicalleyne/fletchy-mcfletchface/wordlist"
)

// phase tracks which screen the TUI is showing.
type phase int

const (
	phaseForm    phase = iota // Configuration form
	phaseResults              // Generated names list
)

// model is the Bubble Tea model for the name generator TUI.
type model struct {
	phase  phase
	form   *huh.Form
	width  int
	height int

	// Form field bindings.
	wordCount string
	maxLength string
	caseStyle string
	count     string
	affinity  string

	// Results state.
	results  []string
	cursor   int
	status   string // flash message like "Copied!"
	wl       *wordlist.WordList
	quitting bool
}

// initialModel creates the starting model with the huh form.
func initialModel(wl *wordlist.WordList) model {
	m := model{
		phase:     phaseForm,
		wl:        wl,
		wordCount: "2",
		maxLength: "0",
		caseStyle: generator.CaseKebab,
		count:     "10",
		affinity:  "0",
	}

	labels := generator.CaseStyleLabels()
	caseOptions := make([]huh.Option[string], 0, len(generator.CaseStyles()))
	for _, s := range generator.CaseStyles() {
		caseOptions = append(caseOptions, huh.NewOption(labels[s], s))
	}

	affinityPresets := generator.AffinityPresets()
	affinityOptions := make([]huh.Option[string], 0, len(affinityPresets))
	for _, p := range affinityPresets {
		affinityOptions = append(affinityOptions, huh.NewOption(p.Label, p.Value))
	}

	m.form = huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Words per name").
				Description("How many words to combine (1-5)").
				Value(&m.wordCount).
				Validate(validateIntRange(1, 5)),

			huh.NewInput().
				Title("Max length").
				Description("Maximum name length, 0 = no limit").
				Value(&m.maxLength).
				Validate(validateIntRange(0, 100)),

			huh.NewSelect[string]().
				Title("Case style").
				Description("Naming convention for generated names").
				Options(caseOptions...).
				Value(&m.caseStyle),

			huh.NewSelect[string]().
				Title("Language affinity").
				Description("Prefer combining words from the same language family").
				Options(affinityOptions...).
				Value(&m.affinity),

			huh.NewInput().
				Title("Number of names").
				Description("How many names to generate (1-50)").
				Value(&m.count).
				Validate(validateIntRange(1, 50)),
		),
	).WithTheme(huh.ThemeFunc(huh.ThemeDracula)).
		WithShowHelp(true)

	return m
}

func (m model) Init() tea.Cmd {
	return m.form.Init()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyPressMsg:
		key := msg.String()

		// Global quit.
		if key == "ctrl+c" {
			m.quitting = true
			return m, tea.Quit
		}

		if m.phase == phaseResults {
			return m.updateResults(key)
		}
	}

	// In form phase, delegate to huh.
	if m.phase == phaseForm {
		form, cmd := m.form.Update(msg)
		if f, ok := form.(*huh.Form); ok {
			m.form = f
		}

		// Check if form completed.
		if m.form.State == huh.StateCompleted {
			m.phase = phaseResults
			m.generateNames()
		}

		return m, cmd
	}

	return m, nil
}

// updateResults handles keypresses in the results phase.
func (m model) updateResults(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
			m.status = ""
		}
	case "down", "j":
		if m.cursor < len(m.results)-1 {
			m.cursor++
			m.status = ""
		}
	case "enter", "y":
		// Copy selected name to clipboard.
		if m.cursor < len(m.results) {
			m.status = fmt.Sprintf("Copied: %s", m.results[m.cursor])
			return m, tea.SetClipboard(m.results[m.cursor])
		}
	case "r":
		// Regenerate with same options.
		m.generateNames()
		m.cursor = 0
		m.status = "Regenerated!"
	case "b":
		// Back to form.
		m.phase = phaseForm
		m.status = ""
		m.cursor = 0
		return m, m.form.Init()
	case "q", "esc":
		m.quitting = true
		return m, tea.Quit
	}
	return m, nil
}

// generateNames calls the generator with current form values.
func (m *model) generateNames() {
	opts := generator.Options{
		WordCount: mustAtoi(m.wordCount, 2),
		MaxLength: mustAtoi(m.maxLength, 0),
		CaseStyle: m.caseStyle,
		Count:     mustAtoi(m.count, 10),
		Affinity:  mustAtof(m.affinity, 0.0),
	}

	gen := generator.New(m.wl, nil)
	m.results = gen.Generate(opts)
}

func (m model) View() tea.View {
	if m.quitting {
		v := tea.NewView(AppStyle.Render("🏹 Goodbye!\n"))
		return v
	}

	var b strings.Builder

	title := TitleStyle.Render("🏹 fletchy-mcfletchface")
	b.WriteString(title)
	b.WriteString("\n")

	switch m.phase {
	case phaseForm:
		b.WriteString(SubtitleStyle.Render("Configure your Arrow project name"))
		b.WriteString("\n")
		b.WriteString(m.form.View())

	case phaseResults:
		b.WriteString(SubtitleStyle.Render("Generated Names"))
		b.WriteString("\n")

		if len(m.results) == 0 {
			b.WriteString(ErrorStyle.Render("No names could be generated with these settings. Try increasing max length or reducing word count."))
		} else {
			var items strings.Builder
			for i, name := range m.results {
				cursor := "  "
				style := ResultStyle
				if i == m.cursor {
					cursor = "▸ "
					style = SelectedResultStyle
				}
				items.WriteString(fmt.Sprintf("%s%s\n", cursor, style.Render(name)))
			}
			b.WriteString(ResultBoxStyle.Render(items.String()))
		}

		b.WriteString("\n")
		if m.status != "" {
			b.WriteString(StatusStyle.Render(m.status))
			b.WriteString("\n")
		}

		help := []string{
			"↑/↓ navigate",
			"enter copy",
			"r regenerate",
			"b back",
			"q quit",
		}
		helpLine := lipgloss.NewStyle().
			Foreground(subtleColor).
			MarginTop(1).
			Render(strings.Join(help, " • "))
		b.WriteString(helpLine)
	}

	v := tea.NewView(AppStyle.Render(b.String()))
	v.AltScreen = true
	return v
}
