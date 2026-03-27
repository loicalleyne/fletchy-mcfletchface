# 🏹 fletchy-mcfletchface

<p align="center">
  <img src="fletchymcfletchface.png" alt="fletchy-mcfletchface" width="400"/>
</p>

<p align="center">
  <strong>A multilingual, arrow-themed project name generator for the Apache Arrow ecosystem.</strong>
</p>

<p align="center">
  <a href="https://pkg.go.dev/github.com/loicalleyne/fletchy-mcfletchface"><img src="https://pkg.go.dev/badge/github.com/loicalleyne/fletchy-mcfletchface.svg" alt="Go Reference"></a>
  <a href="https://goreportcard.com/report/github.com/loicalleyne/fletchy-mcfletchface"><img src="https://goreportcard.com/badge/github.com/loicalleyne/fletchy-mcfletchface" alt="Go Report Card"></a>
</p>

---

## Why?

Apache Arrow and ADBC have gotten so popular that the namespace is starting to look like a crowded quiver — everyone's reaching for `arrow-something` and coming back with someone else's project. There are only so many ways to spell "go-arrow-flight-sql-client" before GitHub starts filing noise complaints.

**fletchy-mcfletchface** solves this critical infrastructure problem by tapping into 30+ languages' worth of arrow, archery, and bow terminology. Why fight over `arrow-db` when you could be **SagittaVelox**, **tir-bodkin**, or **kyudo_pteron**? Your project name should fly as fast as your columnar data.

---

**fletchy-mcfletchface** generates creative project names by combining arrow, archery, and bow-related words from **30+ languages** — including English, French, Spanish, Italian, Japanese (romaji), Latin, Greek, Arabic, Sanskrit, Turkish, Korean, Chinese, and many more.

It features an **interactive Bubble Tea TUI** for browsing and copying names, plus a **non-interactive CLI** mode for scripting and piping.

## Features

- 🌍 **310+ multilingual words** across 4 categories: arrow synonyms, arrow parts, archery terms, and modifiers
- 🎨 **4 case styles**: `kebab-case`, `PascalCase`, `snake_case`, `camelCase`
- 🖥️ **Interactive TUI** with [Bubble Tea](https://github.com/charmbracelet/bubbletea) v2 — form-based config, navigable results, clipboard copy
- 📋 **Clipboard support** — press `enter` to copy a name (OSC52)
- ⚡ **Non-interactive mode** — auto-detected when stdout is piped, or via `-I` flag
- 🎲 **Nanosecond-seeded PCG** — different results every run, no state files needed
- 📦 **Zero runtime dependencies** — word list is embedded at compile time via `//go:embed`

## Installation

```bash
go install github.com/loicalleyne/fletchy-mcfletchface/cmd@latest
```

Or clone and build:

```bash
git clone https://github.com/loicalleyne/fletchy-mcfletchface.git
cd fletchy-mcfletchface
go build -o fletchy ./cmd
```

## Usage

### Interactive TUI (default)

Simply run with no arguments to launch the interactive interface:

```bash
./fletchy
```

The TUI will guide you through:

1. **Configure** — set word count, max length, case style, and number of names
2. **Browse** — navigate the generated names with arrow keys
3. **Copy** — press `enter` to copy a name to your clipboard
4. **Regenerate** — press `r` for a fresh batch

#### TUI Keybindings

| Key | Action |
|-----|--------|
| `↑`/`↓` or `j`/`k` | Navigate results |
| `enter` or `y` | Copy selected name to clipboard |
| `r` | Regenerate names |
| `b` | Back to configuration |
| `q` or `esc` | Quit |

### Non-Interactive Mode

Use the `-I` flag or pipe stdout:

```bash
# Explicit non-interactive mode
./fletchy -I -n 15 -w 2 -c kebab

# Auto-detected when piped
./fletchy -I -n 5 | head -3

# Generate PascalCase names with 3 words
./fletchy -I -w 3 -c pascal -n 10

# Short names in snake_case (max 15 chars)
./fletchy -I -c snake -l 15 -n 20
```

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-I` | `false` | Non-interactive mode (auto-detected when stdout is not a TTY) |
| `-w` | `2` | Number of words per name (1–5) |
| `-l` | `0` | Maximum name length including separators (0 = no limit) |
| `-c` | `kebab` | Case style: `kebab`, `pascal`, `snake`, `camel` |
| `-n` | `10` | Number of names to generate (1–50) |

## Example Output

```
$ ./fletchy -I -w 2 -c kebab -n 10
swift-sagitta
bodkin-velos
kyudo-fleche
deft-hwasal
pteron-arciere
golden-tsuru
vif-longbow
strela-keen
tir-fletching
pana-audax

$ ./fletchy -I -w 3 -c pascal -n 5
SteelBodkinKyudo
FierceVelosFaretra
SwiftSagittaFletch
KeenPfeilToxon
BraveYajiRiCarquois
```

## Word List

The embedded word list ([wordlist/words.toml](wordlist/words.toml)) contains **310+ unique terms** organized into four categories:

| Category | Examples | Description |
|----------|----------|-------------|
| **synonyms** | arrow, flèche, saeta, ya, sagitta, freccia, pfeil, strela, mshale | Words meaning "arrow" in 30+ languages |
| **parts** | nock, fletching, vane, broadhead, bodkin, empennage, yajiri, cuspis | Physical components of arrows and bows |
| **archery** | quiver, archer, kyūdō, toxophilite, carquois, sagittarius, gungdo | Archery equipment, roles, actions, and traditions |
| **modifiers** | swift, keen, velox, schnell, hayai, tivra, fierce, golden, silent | Adjectives across many languages |

### Languages Represented

English, French, Spanish, Italian, Portuguese, German, Dutch, Swedish, Norwegian, Danish, Finnish, Latin, Greek, Japanese, Korean, Chinese, Hindi, Sanskrit, Arabic, Turkish, Persian, Russian, Polish, Czech, Irish, Welsh, Scottish Gaelic, Swahili, Hawaiian, Māori

## Project Structure

```
fletchy-mcfletchface/
├── cmd/main.go              # CLI entry point + TTY detection
├── generator/
│   ├── casing.go            # Case style transforms
│   ├── generator.go         # PCG-seeded name composition engine
│   └── options.go           # Options, defaults, constants
├── internal/tui/
│   ├── model.go             # Bubble Tea v2 model (form → results)
│   ├── styles.go            # Lipgloss v2 arrow-green theme
│   └── tui.go               # TUI runner + helpers
├── wordlist/
│   ├── words.toml           # 310+ embedded multilingual terms
│   └── wordlist.go          # Embed + TOML loader
└── go.mod
```

## Built With

- [Bubble Tea v2](https://github.com/charmbracelet/bubbletea) — TUI framework
- [Huh v2](https://github.com/charmbracelet/huh) — interactive forms
- [Lip Gloss v2](https://github.com/charmbracelet/lipgloss) — terminal styling
- [BurntSushi/toml](https://github.com/BurntSushi/toml) — TOML parser
- [golang.org/x/term](https://pkg.go.dev/golang.org/x/term) — TTY detection

## Contributing

Contributions welcome! Some ideas:

- 🌍 **Add more words** — edit [wordlist/words.toml](wordlist/words.toml) and submit a PR
- 🏷️ **New case styles** — add transforms in [generator/casing.go](generator/casing.go)
- 🎯 **Category filtering** — the engine supports it, the TUI just needs the UI wired up

## License

MIT
