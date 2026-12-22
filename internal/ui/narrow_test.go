package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// joined is the text of a block with its line breaks and indents taken
// out, so a sentence that was wrapped can be looked for whole.
func joined(block string) string {
	var b strings.Builder
	for _, l := range strings.Split(ansi.Strip(block), "\n") {
		b.WriteString(strings.TrimSpace(l))
	}
	return b.String()
}

// In a pane as narrow as a split beside an agent, the description of
// the selected setting was cut to its first few words (#90). It wraps
// instead, with the default on a line of its own.
func TestSettingsFooterWrapsInANarrowPane(t *testing.T) {
	m := japaneseModel(t, map[string]string{"a.md": "# A"}, "a.md")
	m = update(t, m, tea.WindowSizeMsg{Width: 60, Height: 24})
	m = update(t, m, keyRune(','))

	panel := m.renderSettings(m.contentInnerWidth(), m.contentInnerHeight())

	text := joined(panel)
	for _, want := range []string{
		"ディスク上で変更されたら、開いているファイルとツリーを読み直す",
		"既定値: false",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("settings panel lacks %q:\n%s", want, ansi.Strip(panel))
		}
	}
	checkSettingsFitsPane(t, m)
}

// The format a color must have is the part of its description the
// user needs while typing one; at 110 columns it was cut off.
func TestSettingsFooterShowsTheWholeColorDescription(t *testing.T) {
	m := settingsModel(t, map[string]string{"a.md": "# A"}, "a.md")
	m = update(t, m, tea.WindowSizeMsg{Width: 110, Height: 32})
	m = update(t, m, keyRune(','))
	m = moveTo(t, m, "accent_color")

	panel := m.renderSettings(m.contentInnerWidth(), m.contentInnerHeight())

	text := joined(panel)
	for _, want := range []string{"(#RRGGBB or 0-255)", "default: #7C6AEF"} {
		if !strings.Contains(text, want) {
			t.Errorf("settings panel lacks %q:\n%s", want, ansi.Strip(panel))
		}
	}
}

// The list must not change height as the cursor moves from a setting
// with a short description to one with a long one.
func TestSettingsListKeepsItsHeightAsTheCursorMoves(t *testing.T) {
	m := japaneseModel(t, map[string]string{"a.md": "# A"}, "a.md")
	m = update(t, m, tea.WindowSizeMsg{Width: 60, Height: 24})
	m = update(t, m, keyRune(','))
	m = moveTo(t, m, "quit") // "終了": the shortest description
	short := m.settingsListHeight()
	m = moveTo(t, m, "accent_color")
	if long := m.settingsListHeight(); long != short {
		t.Errorf("list height = %d on accent_color, %d on quit; want them equal", long, short)
	}
}

func TestSearchEmptyHintIsNotCut(t *testing.T) {
	for name, m := range map[string]Model{
		"en": testModel(t, map[string]string{"a.md": "# A"}),
		"ja": japaneseModel(t, map[string]string{"a.md": "# A"}),
	} {
		m = update(t, m, tea.WindowSizeMsg{Width: 60, Height: 20})
		m = update(t, m, keyRune('/'))
		panel := ansi.Strip(m.renderSearch(m.contentInnerWidth(), m.contentInnerHeight()))
		if strings.Contains(panel, "…") {
			t.Errorf("%s: the hint under an empty query is cut:\n%s", name, panel)
		}
		if !strings.Contains(panel, "ctrl+a") || !strings.Contains(panel, "ctrl+d") {
			t.Errorf("%s: the hint should name the keys that change the scope:\n%s", name, panel)
		}
	}
}

// The file's name and how far it is scrolled change with what the
// user does; "q quit" never does. When there is no room for both, the
// hints go first, quit before help (#90).
func TestNarrowStatusBarKeepsTheFileNameOverTheHints(t *testing.T) {
	m := japaneseModel(t, map[string]string{"mermaid-japanese.md": "# M"}, "mermaid-japanese.md")

	m = update(t, m, tea.WindowSizeMsg{Width: 40, Height: 12})
	bar := ansi.Strip(m.renderStatusBar())
	if !strings.Contains(bar, "mermaid-japanese.md") || !strings.Contains(bar, "%") {
		t.Errorf("40 columns: %q, want the file name and the scroll position", bar)
	}
	if strings.Contains(bar, "終了") {
		t.Errorf("40 columns: %q, the quit hint took the room", bar)
	}
	if w := ansi.StringWidth(bar); w != 40 {
		t.Errorf("40 columns: the bar is %d wide", w)
	}

	m = update(t, m, tea.WindowSizeMsg{Width: 52, Height: 12})
	bar = ansi.Strip(m.renderStatusBar())
	if !strings.Contains(bar, "mermaid-japanese.md") || !strings.Contains(bar, "ヘルプ") || strings.Contains(bar, "終了") {
		t.Errorf("52 columns: %q, want the file name and the help hint without the quit hint", bar)
	}

	m = update(t, m, tea.WindowSizeMsg{Width: 100, Height: 12})
	bar = ansi.Strip(m.renderStatusBar())
	if !strings.Contains(bar, "ヘルプ") || !strings.Contains(bar, "終了") {
		t.Errorf("100 columns: %q, want both hints", bar)
	}
}
