package ui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

// The settings panel is a list like the others: the keys that move
// through the tree and the links move through it too (#89).
func TestSettingsMovesWithTheMovementKeys(t *testing.T) {
	m := settingsModel(t, map[string]string{"a.md": "# A"}, "a.md")
	m = update(t, m, keyRune(','))
	if selectedField(m) != "watch" {
		t.Fatalf("setup: cursor on %q, want watch", selectedField(m))
	}

	m = update(t, m, keyRune('G'))
	if selectedField(m) != "help" {
		t.Errorf("G: cursor on %q, want the last field, help", selectedField(m))
	}
	m = update(t, m, keyRune('g'))
	if selectedField(m) != "watch" {
		t.Errorf("g: cursor on %q, want the first field, watch", selectedField(m))
	}

	m = update(t, m, ctrl('d'))
	down := m.settings.cursor
	if selectedField(m) == "watch" || selectedField(m) == "mermaid" {
		t.Errorf("ctrl+d: cursor on %q, want it several rows down", selectedField(m))
	}
	m = update(t, m, ctrl('u'))
	if m.settings.cursor >= down {
		t.Errorf("ctrl+u: cursor row %d, want it above row %d", m.settings.cursor, down)
	}
}

func TestSettingsMovesWithReboundKeys(t *testing.T) {
	cfg := testConfig()
	cfg.Keys.Down = []string{"s"}
	cfg.Keys.Up = []string{"w"}
	m := testModelWithConfig(t, cfg, map[string]string{"a.md": "# A"}, "a.md")
	m = update(t, m, keyRune(','))

	m = update(t, m, keyRune('s'))
	if selectedField(m) != "mermaid" {
		t.Errorf("s (down): cursor on %q, want mermaid", selectedField(m))
	}
	m = update(t, m, keyRune('w'))
	if selectedField(m) != "watch" {
		t.Errorf("w (up): cursor on %q, want watch", selectedField(m))
	}
}

// The panel's own keys come first: a movement key rebound onto one of
// them must not take undo away.
func TestSettingsOwnKeysWinOverMovementKeys(t *testing.T) {
	cfg := testConfig()
	cfg.Keys.Bottom = []string{"u"}
	m := testModelWithConfig(t, cfg, map[string]string{"a.md": "# A"}, "a.md")
	m = update(t, m, keyRune(','))
	m = update(t, m, enter()) // watch: false → true
	if !m.cfg.General.Watch {
		t.Fatal("setup: enter should switch watch on")
	}

	m = update(t, m, keyRune('u'))

	if m.cfg.General.Watch {
		t.Error("u should undo the change")
	}
	if selectedField(m) != "watch" {
		t.Errorf("u moved the cursor to %q", selectedField(m))
	}
}

// Arrows, page keys, home and end move through a list whatever the
// movement actions are bound to.
func TestListKeysWorkWhateverTheBindings(t *testing.T) {
	cfg := testConfig()
	cfg.Keys.Up = []string{"w"}
	cfg.Keys.Down = []string{"s"}
	cfg.Keys.Top = []string{"t"}
	cfg.Keys.Bottom = []string{"b"}
	cfg.Keys.HalfPageUp = []string{"<"}
	cfg.Keys.HalfPageDown = []string{">"}
	cfg.Keys.ToggleSidebar = []string{"ctrl+b"}
	m := testModelWithConfig(t, cfg, map[string]string{
		"index.md": "[a](a.md) [b](b.md) [c](c.md)",
		"a.md":     "# A", "b.md": "# B", "c.md": "# C",
	}, "index.md")
	m = update(t, m, keyRune('o'))
	if !m.links.open || len(m.links.items) != 3 {
		t.Fatalf("setup: links open = %v with %d items, want 3", m.links.open, len(m.links.items))
	}

	m = update(t, m, tea.KeyPressMsg{Code: tea.KeyEnd})
	if m.links.cursor != 2 {
		t.Errorf("end: cursor = %d, want the last link", m.links.cursor)
	}
	m = update(t, m, tea.KeyPressMsg{Code: tea.KeyHome})
	if m.links.cursor != 0 {
		t.Errorf("home: cursor = %d, want the first link", m.links.cursor)
	}
	m = update(t, m, tea.KeyPressMsg{Code: tea.KeyPgDown})
	if m.links.cursor == 0 {
		t.Error("pgdown: the cursor did not move")
	}
}

func TestHelpScrollsWithHomeAndEndWhateverTheBindings(t *testing.T) {
	cfg := testConfig()
	cfg.Keys.Top = []string{"t"}
	cfg.Keys.Bottom = []string{"B"}
	m := testModelWithConfig(t, cfg, map[string]string{"a.md": "# A"}, "a.md")
	m = update(t, m, tea.WindowSizeMsg{Width: 80, Height: 14})
	m = update(t, m, keyRune('?'))

	m = update(t, m, tea.KeyPressMsg{Code: tea.KeyEnd})
	if !m.showHelp || m.helpScroll == 0 {
		t.Errorf("end: help shown = %v, scroll = %d; want the help scrolled to its end", m.showHelp, m.helpScroll)
	}
	m = update(t, m, tea.KeyPressMsg{Code: tea.KeyHome})
	if !m.showHelp || m.helpScroll != 0 {
		t.Errorf("home: help shown = %v, scroll = %d; want the top", m.showHelp, m.helpScroll)
	}
}
