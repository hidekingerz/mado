package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// A warning is about the key that was just pressed; it should not
// still be on the bar after the next one (#85).
func TestWarningClearsOnTheNextKey(t *testing.T) {
	stubClipboard(t)
	m := testModel(t, map[string]string{"a.md": "# A", "b.md": "# B"})

	m = update(t, m, keyRune('y'))
	if !strings.Contains(m.renderStatusBar(), "no file open to copy") {
		t.Fatalf("status bar should say there is nothing to copy: %q", m.renderStatusBar())
	}
	m = update(t, m, keyRune('j'))
	if strings.Contains(m.renderStatusBar(), "no file open to copy") {
		t.Errorf("the warning outlived the next key: %q", m.renderStatusBar())
	}
}

// Watching being off although it was asked for is a state, not an
// event: it stays on the bar while it is true.
func TestWatchDisabledStaysWhileItIsTrue(t *testing.T) {
	m := testModel(t, map[string]string{"a.md": "# A", "b.md": "# B"}, "a.md")
	m.watchErr = "too many open files"

	m = update(t, m, keyRune('j'))
	m = update(t, m, keyRune('k'))

	if bar := m.renderStatusBar(); !strings.Contains(bar, "watch disabled: too many open files") {
		t.Errorf("status bar dropped the watch warning: %q", bar)
	}
}

func TestSettingsRejectionClearsWhenTheEditIsCancelled(t *testing.T) {
	m := settingsModel(t, map[string]string{"a.md": "# A"}, "a.md")
	m = update(t, m, keyRune(','))
	m = moveTo(t, m, "accent_color")
	m = update(t, m, enter())
	m = update(t, m, tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl})
	m = typeText(t, m, "red")
	m = update(t, m, enter())
	if !strings.Contains(m.renderStatusBar(), "accent_color must be") {
		t.Fatalf("status bar should say why red was refused: %q", m.renderStatusBar())
	}

	m = update(t, m, esc())

	if m.settings.editing != editNone {
		t.Fatal("esc should end the edit")
	}
	if strings.Contains(m.renderStatusBar(), "accent_color must be") {
		t.Errorf("the refusal outlived the edit it was about: %q", m.renderStatusBar())
	}
}

func TestSettingsRejectionDoesNotOutliveThePanel(t *testing.T) {
	m := settingsModel(t, map[string]string{"a.md": "# A"}, "a.md")
	m = update(t, m, keyRune(','))
	m = moveTo(t, m, "reload")
	m = update(t, m, enter())
	m = update(t, m, keyRune('q'))
	if !strings.Contains(m.renderStatusBar(), "already bound") {
		t.Fatalf("status bar should say q is taken: %q", m.renderStatusBar())
	}

	m = update(t, m, esc())

	if m.settings.open {
		t.Fatal("esc should close the panel")
	}
	if strings.Contains(m.renderStatusBar(), "already bound") {
		t.Errorf("the refusal followed the user out of the panel: %q", m.renderStatusBar())
	}
}

func TestWatchWarningGoesWhenWatchIsTurnedOff(t *testing.T) {
	m := testModel(t, map[string]string{"a.md": "# A"}, "a.md")
	m.cfg.General.Watch = true
	m.watchErr = "too many open files"

	next := m.cfg
	next.General.Watch = false
	m.applyConfig(next)

	if bar := m.renderStatusBar(); strings.Contains(bar, "watch disabled") {
		t.Errorf("status bar still warns about watching nobody asked for: %q", bar)
	}
}
