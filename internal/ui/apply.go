package ui

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/hidekingerz/mado/internal/config"
	"github.com/hidekingerz/mado/internal/watch"
)

// WithConfigPath tells the model where the settings panel saves. An
// empty path keeps changes for the session only.
func (m Model) WithConfigPath(path string) Model {
	m.configPath = path
	return m
}

// Sidebar colors for a light terminal. The defaults in package config
// are picked for a dark one, where they have always been used; on a
// light background white file names cannot be read at all (#86).
const (
	lightFileColor   = "#1E1E2E"
	lightDirColor    = "#1E66F5"
	darkDimmedColor  = "245"
	lightDimmedColor = "241"
)

// lightUI reports whether mado's own colors should be the ones for a
// light terminal. A style that names the background decides without
// the terminal being asked; otherwise it is what the terminal said,
// or dark while nothing has asked it.
func lightUI(style string, darkBG bool) bool {
	switch style {
	case "light":
		return true
	case "dark", "dracula":
		return false
	}
	return !darkBG
}

// newStyles derives every lipgloss style the views use from the theme.
// On a light terminal the file and directory colors that are still at
// their defaults are swapped for ones that show up there; a color the
// user set is used as it is.
func newStyles(th config.Theme, light bool) styles {
	dimmed := darkDimmedColor
	if light {
		def := config.Default().Theme
		if strings.EqualFold(th.FileColor, def.FileColor) {
			th.FileColor = lightFileColor
		}
		if strings.EqualFold(th.DirColor, def.DirColor) {
			th.DirColor = lightDirColor
		}
		dimmed = lightDimmedColor
	}
	accent := lipgloss.Color(th.AccentColor)
	return styles{
		accent:    lipgloss.NewStyle().Foreground(accent),
		border:    lipgloss.NewStyle().Foreground(lipgloss.Color(th.BorderColor)),
		selection: lipgloss.NewStyle().Foreground(lipgloss.Color(th.SelectionFg)).Background(lipgloss.Color(th.SelectionBg)).Bold(true),
		cursor:    lipgloss.NewStyle().Foreground(lipgloss.Color(th.FileColor)).Bold(true),
		dir:       lipgloss.NewStyle().Foreground(lipgloss.Color(th.DirColor)).Bold(true),
		file:      lipgloss.NewStyle().Foreground(lipgloss.Color(th.FileColor)),
		dimmed:    lipgloss.NewStyle().Foreground(lipgloss.Color(dimmed)),
		status:    lipgloss.NewStyle().Foreground(lipgloss.Color(th.StatusFg)).Background(lipgloss.Color(th.StatusBg)),
		tabActive: lipgloss.NewStyle().Foreground(lipgloss.Color(th.SelectionFg)).Background(accent).Bold(true),
		tabInactive: lipgloss.NewStyle().Foreground(lipgloss.Color(th.StatusFg)).
			Background(lipgloss.Color(th.StatusBg)),
	}
}

// applyConfig makes next the running configuration, re-deriving what
// New derived at startup from whichever parts changed: theme fields
// rebuild the styles and re-render every tab, sidebar fields reload
// the tree and the layout, watch starts or stops the watcher, and the
// key map is always rebuilt. The command, if any, waits on a watcher
// that was just started.
func (m *Model) applyConfig(next config.Config) tea.Cmd {
	prev := m.cfg
	m.cfg = next
	if next.General.Language != prev.General.Language {
		m.text = textFor(next.General.Language)
	}
	m.keys = newKeyMap(next.Keys, m.text)

	var bgCmd tea.Cmd
	if next.Theme != prev.Theme {
		m.style = resolveStyle(next.Theme.Style, m.darkBG)
		m.styles = newStyles(next.Theme, lightUI(m.style, m.darkBG))
		m.sourceStyle = chromaStyleName(m.style, next.Theme.SourceStyle, m.darkBG)
		if needsBackground(next.Theme) && !m.bgKnown {
			// The program is running, so ask through Bubble Tea
			// rather than reading the tty under it; the answer
			// arrives as a BackgroundColorMsg (setBackground).
			bgCmd = tea.RequestBackgroundColor
		}
		if next.Theme.DefaultMode != prev.Theme.DefaultMode {
			m.mode = modeReader
			if next.Theme.DefaultMode == "source" {
				m.mode = modeSource
			}
		}
	}
	// Drawing mermaid blocks happens at render time, so switching it
	// is a re-render, like a theme change.
	if next.Theme != prev.Theme || next.General.Mermaid != prev.General.Mermaid {
		for _, t := range m.tabs {
			t.rendered = 0
		}
		m.ensureRendered(m.activeTab())
	}
	// treeOpts fields are compared and overwritten individually, not
	// wholesale on any Sidebar change: ShowAllFiles and ShowHidden can
	// also be flipped at runtime by the "a" and "." keys without touching
	// m.cfg, and a config change to a sibling field like Width must not
	// revert that.
	treeChanged := false
	if next.Sidebar.ShowAllFiles != prev.Sidebar.ShowAllFiles {
		m.treeOpts.ShowAllFiles = next.Sidebar.ShowAllFiles
		treeChanged = true
	}
	if next.Sidebar.ShowHidden != prev.Sidebar.ShowHidden {
		m.treeOpts.ShowHidden = next.Sidebar.ShowHidden
		treeChanged = true
	}
	if !slices.Equal(next.Search.Exclude, prev.Search.Exclude) {
		m.treeOpts.Exclude = next.Search.Exclude
		treeChanged = true
	}
	if treeChanged {
		m.reloadTree()
	}
	if treeChanged || next.Sidebar.Width != prev.Sidebar.Width {
		m.layoutTabs()
	}
	var cmd tea.Cmd
	if !next.General.Watch {
		m.watchErr = ""
	}
	switch {
	case next.General.Watch && m.watcher == nil:
		w, err := watch.New(watch.DefaultDebounce)
		if err != nil {
			m.watchErr = err.Error()
		} else {
			m.watcher = w
			m.watchErr = ""
			m.syncWatch()
			cmd = waitForChange(w)
		}
	case !next.General.Watch && m.watcher != nil:
		m.watcher.Close()
		m.watcher = nil
	}
	return tea.Batch(cmd, bgCmd)
}

// setBackground records the terminal's background, repaints mado's
// own colors for it and, when the style depends on it, re-renders the
// tabs in the style it now resolves to.
func (m *Model) setBackground(dark bool) {
	m.darkBG, m.bgKnown = dark, true
	style := resolveStyle(m.cfg.Theme.Style, dark)
	source := chromaStyleName(style, m.cfg.Theme.SourceStyle, dark)
	m.styles = newStyles(m.cfg.Theme, lightUI(style, dark))
	if style == m.style && source == m.sourceStyle {
		return
	}
	m.style, m.sourceStyle = style, source
	for _, t := range m.tabs {
		t.rendered = 0
	}
	m.ensureRendered(m.activeTab())
}

// needsBackground reports whether theme resolves differently on a dark
// and a light terminal: the auto style, or a custom style file without
// a source_style, whose highlighting follows the background.
func needsBackground(theme config.Theme) bool {
	switch theme.Style {
	case "", "auto":
		return true
	case "dark", "light", "dracula", "notty", "ascii":
		return false
	}
	return theme.SourceStyle == ""
}
