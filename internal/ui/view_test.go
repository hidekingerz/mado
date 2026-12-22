package ui

import (
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// The help overlay is a two-column table: every key must start in the
// same column, however wide the pane is and however long each row's
// description happens to be (#46).
func TestHelpKeysShareOneColumn(t *testing.T) {
	m := testModel(t, map[string]string{"a.md": "# A"})
	m = update(t, m, tea.WindowSizeMsg{Width: 160, Height: 50})
	m = update(t, m, keyRune('?'))
	starts := map[int][]string{}
	for _, l := range strings.Split(ansi.Strip(m.render()), "\n") {
		for _, key := range []string{"up/k ", "m  ", "ctrl+f ", "q/ctrl+c "} {
			if i := strings.Index(l, " "+key); i >= 0 && strings.HasPrefix(l, "│") {
				starts[ansi.StringWidth(l[:i])] = append(starts[ansi.StringWidth(l[:i])], strings.TrimSpace(key))
			}
		}
	}
	if len(starts) != 1 {
		t.Errorf("help keys start in %d different columns: %v", len(starts), starts)
	}
}

func TestStatusBarShowsFilePathRelativeToRoot(t *testing.T) {
	m := testModel(t, map[string]string{"docs/guide/plan.md": "# P"}, "docs/guide/plan.md")
	bar := ansi.Strip(m.renderStatusBar())
	if !strings.Contains(bar, "docs/guide/plan.md") {
		t.Errorf("status bar should name the file from the root: %q", bar)
	}
	if strings.Contains(bar, m.root.Path) {
		t.Errorf("status bar should not repeat the root's absolute path: %q", bar)
	}
}

func TestStatusBarCutsThePathBeforeTheScrollPercent(t *testing.T) {
	m := testModel(t, map[string]string{"docs/guide/a-rather-long-file-name.md": "# P"}, "docs/guide/a-rather-long-file-name.md")
	m = update(t, m, tea.WindowSizeMsg{Width: 50, Height: 24})
	bar := ansi.Strip(m.renderStatusBar())
	if !strings.Contains(bar, "%") || !strings.Contains(bar, "[READER]") {
		t.Errorf("mode and scroll percent should survive a narrow bar: %q", bar)
	}
	// The hints on the right are the same on every screen: they go
	// before the file's name is cut into (#90).
	if !strings.Contains(bar, "a-rather-long-file-name.md") {
		t.Errorf("the file name should survive whole: %q", bar)
	}
	if strings.Contains(bar, "docs/guide/") {
		t.Errorf("the directories are what a narrow bar cuts: %q", bar)
	}
}

func TestStatusBarShortensRootWithTilde(t *testing.T) {
	m := testModel(t, map[string]string{"a.md": "# A"})
	t.Setenv("HOME", filepath.Dir(m.root.Path))
	bar := ansi.Strip(m.renderStatusBar())
	want := "~" + string(filepath.Separator) + filepath.Base(m.root.Path)
	if !strings.Contains(bar, want) {
		t.Errorf("status bar = %q, want %q", bar, want)
	}
}

func TestSearchStatusBarKeepsCountInHeaderOnly(t *testing.T) {
	m := testModel(t, map[string]string{"a.md": "# A", "docs/plan.md": "# P"})
	m = update(t, m, tea.WindowSizeMsg{Width: 200, Height: 30})
	m, _ = updateCmd(t, m, keyRune('/'))
	m = typeQuery(t, m, "plan")
	if bar := ansi.Strip(m.renderStatusBar()); strings.Contains(bar, "match") {
		t.Errorf("the match count already sits in the panel header: %q", bar)
	}
}

// The help overlay must stay inside the content pane however short the
// terminal is: the frame's height is the terminal's, and the status bar
// stays on the last row (#73).
func TestHelpFitsAShortTerminal(t *testing.T) {
	for _, size := range []tea.WindowSizeMsg{{Width: 110, Height: 32}, {Width: 60, Height: 20}} {
		m := testModel(t, map[string]string{"a.md": "# A"})
		m = update(t, m, size)
		m = update(t, m, keyRune('?'))
		lines := strings.Split(ansi.Strip(m.render()), "\n")
		if len(lines) != size.Height {
			t.Errorf("%dx%d: help frame is %d rows tall, want %d", size.Width, size.Height, len(lines), size.Height)
			continue
		}
		if last := lines[len(lines)-1]; !strings.Contains(last, "quit") {
			t.Errorf("%dx%d: last row should be the status bar, got %q", size.Width, size.Height, last)
		}
	}
}

// When the help is taller than the pane, j scrolls it instead of
// closing it, so the rows below the fold can be read (#73).
func TestHelpScrollsWhenTallerThanThePane(t *testing.T) {
	m := testModel(t, map[string]string{"a.md": "# A"})
	m = update(t, m, tea.WindowSizeMsg{Width: 110, Height: 20})
	m = update(t, m, keyRune('?'))
	if strings.Contains(ansi.Strip(m.render()), "q/ctrl+c       quit") {
		t.Fatal("the last help row should be below the fold at this height")
	}
	for range 30 {
		m = update(t, m, keyRune('j'))
	}
	if !m.showHelp {
		t.Fatal("j should scroll the help, not close it")
	}
	if !strings.Contains(ansi.Strip(m.render()), "Mouse:") {
		t.Error("scrolling to the end should bring the last help line into view")
	}
	m = update(t, m, keyRune('g'))
	if !strings.Contains(ansi.Strip(m.render()), "Keyboard shortcuts") {
		t.Error("g should scroll the help back to its top")
	}
	m = update(t, m, keyRune('x'))
	if m.showHelp {
		t.Error("a key that does not scroll should still close the help")
	}
}

// A help that fits the pane has nothing to scroll, so j keeps closing
// it as any other key does.
func TestHelpThatFitsClosesOnJ(t *testing.T) {
	m := testModel(t, map[string]string{"a.md": "# A"})
	m = update(t, m, tea.WindowSizeMsg{Width: 160, Height: 60})
	m = update(t, m, keyRune('?'))
	m = update(t, m, keyRune('j'))
	if m.showHelp {
		t.Error("j should close a help that fits the pane")
	}
}

// A clipped help says that it continues and how to get there.
func TestClippedHelpShowsAScrollCue(t *testing.T) {
	m := testModel(t, map[string]string{"a.md": "# A"})
	m = update(t, m, tea.WindowSizeMsg{Width: 110, Height: 20})
	m = update(t, m, keyRune('?'))
	if !strings.Contains(ansi.Strip(m.render()), "↓ j/k") {
		t.Error("the top of a clipped help should show a ↓ j/k cue")
	}
	m = update(t, m, keyRune('G'))
	out := ansi.Strip(m.render())
	if !strings.Contains(out, "↑ j/k") || !strings.Contains(out, "Mouse:") {
		t.Error("the end of a clipped help should show a ↑ j/k cue and the last line")
	}
}

// On a narrow terminal the sidebar gives way so the document keeps
// room to be read: the content pane keeps 64 columns, or two thirds of
// the width when even that is too much (#77).
func TestSidebarGivesWayOnANarrowTerminal(t *testing.T) {
	for _, c := range []struct{ width, configured, want int }{
		{60, 32, 20},   // a third
		{80, 32, 26},   // a third
		{90, 32, 30},   // leaves 64 for the document
		{160, 32, 32},  // the configured width fits
		{160, 100, 80}, // still no more than half
	} {
		m := testModel(t, map[string]string{"a.md": "# A"})
		m.cfg.Sidebar.Width = c.configured
		m = update(t, m, tea.WindowSizeMsg{Width: c.width, Height: 24})
		if got := m.sidebarWidth(); got != c.want {
			t.Errorf("width %d, configured %d: sidebar = %d, want %d", c.width, c.configured, got, c.want)
		}
	}
}

// Expanding a directory with nothing to show draws a dim note under it
// rather than nothing at all (#79), and enter on that note collapses the
// directory again.
func TestSidebarNotesAnEmptyDirectory(t *testing.T) {
	m := testModel(t, map[string]string{"scripts/gen.sh": "#!/bin/sh", "a.md": "# A"})
	m = update(t, m, tea.KeyPressMsg{Code: tea.KeyEnter}) // expand scripts/
	if s := screen(m); !strings.Contains(s, "(no markdown files)") {
		t.Fatalf("expanded scripts/ should note it has no markdown:\n%s", s)
	}
	m = update(t, m, keyRune('j'))
	m = update(t, m, tea.KeyPressMsg{Code: tea.KeyEnter})
	if s := screen(m); strings.Contains(s, "(no markdown files)") {
		t.Errorf("enter on the note should collapse scripts/:\n%s", s)
	}
}
