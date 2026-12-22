package ui

import (
	"image/color"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// The default file and directory colors are picked for a dark
// terminal: white file names on a white background cannot be read
// (#86). On a light one the defaults give way to colors that can.
func TestDefaultSidebarColorsFollowALightBackground(t *testing.T) {
	m := testModel(t, map[string]string{"a.md": "# A"})
	if got := hexOf(m.styles.file.GetForeground()); got != "#FFFFFF" {
		t.Fatalf("file color before the background is known = %s, want the dark default #FFFFFF", got)
	}

	m = update(t, m, tea.BackgroundColorMsg{Color: color.White})

	// The dimmed gray of the dark theme is too pale on white.
	if got := hexOf(m.styles.dimmed.GetForeground()); got == "#8A8A8A" {
		t.Errorf("dimmed color on a light background = %s, the dark theme's", got)
	}
	for name, got := range map[string]string{
		"file":   hexOf(m.styles.file.GetForeground()),
		"cursor": hexOf(m.styles.cursor.GetForeground()),
		"dir":    hexOf(m.styles.dir.GetForeground()),
	} {
		if got == "#FFFFFF" || got == "#89B4FA" {
			t.Errorf("%s color on a light background = %s, still the dark default", name, got)
		}
	}
}

// The light style says what the terminal looks like without asking.
func TestLightStyleUsesTheLightSidebarColors(t *testing.T) {
	cfg := testConfig()
	cfg.Theme.Style = "light"
	m := testModelWithConfig(t, cfg, map[string]string{"a.md": "# A"})

	if got := hexOf(m.styles.file.GetForeground()); got == "#FFFFFF" {
		t.Errorf("file color with style = light is %s, the dark default", got)
	}
}

func TestDarkBackgroundKeepsTheDefaultSidebarColors(t *testing.T) {
	m := testModel(t, map[string]string{"a.md": "# A"})

	m = update(t, m, tea.BackgroundColorMsg{Color: color.Black})

	if got := hexOf(m.styles.file.GetForeground()); got != "#FFFFFF" {
		t.Errorf("file color on a dark background = %s, want #FFFFFF", got)
	}
	if got := hexOf(m.styles.dir.GetForeground()); got != "#89B4FA" {
		t.Errorf("dir color on a dark background = %s, want #89B4FA", got)
	}
}

// A color the user chose is theirs, whatever the background.
func TestChosenSidebarColorsIgnoreTheBackground(t *testing.T) {
	cfg := testConfig()
	cfg.Theme.FileColor = "#00AA00"
	cfg.Theme.DirColor = "#AA0000"
	m := testModelWithConfig(t, cfg, map[string]string{"a.md": "# A"})

	m = update(t, m, tea.BackgroundColorMsg{Color: color.White})

	if got := hexOf(m.styles.file.GetForeground()); got != "#00AA00" {
		t.Errorf("file color = %s, want the configured #00AA00", got)
	}
	if got := hexOf(m.styles.dir.GetForeground()); got != "#AA0000" {
		t.Errorf("dir color = %s, want the configured #AA0000", got)
	}
}
