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
	// In words, with the keys as they are bound: "↓ j/k" left both
	// that there is more and how to get there to be guessed (#92).
	if out := ansi.Strip(m.render()); !strings.Contains(out, "↓ more below") || !strings.Contains(out, "down/j") {
		t.Errorf("the top of a clipped help should say there is more and name the key:\n%s", out)
	}
	m = update(t, m, keyRune('G'))
	out := ansi.Strip(m.render())
	if !strings.Contains(out, "↑") || !strings.Contains(out, "up/k") || !strings.Contains(out, "Mouse:") {
		t.Errorf("the end of a clipped help should name the key that scrolls back, under the last line:\n%s", out)
	}
}

// columnOf is the screen column at which sub starts, on the first row
// of the screen that has it.
func columnOf(t *testing.T, m Model, sub string) int {
	t.Helper()
	for _, l := range strings.Split(ansi.Strip(m.render()), "\n") {
		if i := strings.Index(l, sub); i >= 0 {
			return ansi.StringWidth(l[:i])
		}
	}
	t.Fatalf("%q is not on screen:\n%s", sub, ansi.Strip(m.render()))
	return 0
}

// The help is centered as a block. Centering only the rows on screen
// moved the whole block sideways when a longer row scrolled in (#92).
func TestHelpDoesNotShiftSidewaysWhenScrolled(t *testing.T) {
	m := testModel(t, map[string]string{"a.md": "# A"})
	m = update(t, m, tea.WindowSizeMsg{Width: 110, Height: 32})
	m = update(t, m, keyRune('?'))
	top := columnOf(t, m, "toggle sidebar")

	m = update(t, m, keyRune('G'))

	if end := columnOf(t, m, "toggle sidebar"); end != top {
		t.Errorf("\"toggle sidebar\" is at column %d at the top of the help and %d at its end", top, end)
	}
}

// helpRows is the help as plain rows, without the space around them.
func helpRows(m Model) []string {
	var rows []string
	for _, l := range m.helpLines(m.contentInnerWidth()) {
		rows = append(rows, strings.TrimSpace(ansi.Strip(l)))
	}
	return rows
}

// rowWith is the index of the first help row for which match is true.
func rowWith(t *testing.T, rows []string, what string, match func(string) bool) int {
	t.Helper()
	for i, r := range rows {
		if match(r) {
			return i
		}
	}
	t.Fatalf("the help has no row %s:\n%s", what, strings.Join(rows, "\n"))
	return -1
}

// Twenty-four keys in one run have to be read from the top to find
// one. They are grouped by what they act on (#92). Where the pane is
// wide enough the group's name stands beside its first key, so the
// help is no taller than the plain list was.
func TestWideHelpNamesEachGroupBesideItsFirstKey(t *testing.T) {
	m := testModel(t, map[string]string{"a.md": "# A"})
	rows := helpRows(m)
	for _, c := range []struct{ group, first, last string }{
		{"Move", "up/k", "focus sidebar"},
		{"Tabs", "tab/]", "close tab"},
		{"View", "m ", "reload"},
		{"Files", "a ", "copy code from the file"},
		{"Other", ",", "quit"},
	} {
		head := rowWith(t, rows, "starting with "+c.group, func(r string) bool { return strings.HasPrefix(r, c.group+" ") })
		if !strings.Contains(rows[head], " "+c.first) {
			t.Errorf("the %s row should hold the group's first key, %q: %q", c.group, c.first, rows[head])
		}
		last := rowWith(t, rows, "ending in "+c.last, func(r string) bool { return strings.HasSuffix(r, c.last) })
		if last < head {
			t.Errorf("%q (row %d) should come under %s (row %d)", c.last, last, c.group, head)
		}
	}
	// One row for the title, one blank, one per key: naming the groups
	// costs no rows.
	quit := rowWith(t, rows, "ending in quit", func(r string) bool { return strings.HasSuffix(r, "quit") })
	if quit != 2+25-1 {
		t.Errorf("the last key is on row %d, want row 26 as in the ungrouped list:\n%s", quit, strings.Join(rows, "\n"))
	}
}

func TestHelpListsTheCopyCodeKey(t *testing.T) {
	m := testModel(t, map[string]string{"a.md": "# A"})
	rows := helpRows(m)
	i := rowWith(t, rows, "for copy code", func(r string) bool { return strings.HasSuffix(r, "copy code from the file") })
	if !strings.HasPrefix(rows[i], "c ") {
		t.Errorf("the copy code row should start with its key, c: %q", rows[i])
	}
}

// In a narrow pane there is no room for the group's name beside the
// keys; it gets a row of its own, set off from the group above.
func TestNarrowHelpPutsEachGroupUnderAHeading(t *testing.T) {
	m := testModel(t, map[string]string{"a.md": "# A"})
	m = update(t, m, tea.WindowSizeMsg{Width: 60, Height: 40})
	rows := helpRows(m)
	prev := -1
	for _, group := range []string{"Move", "Tabs", "View", "Files", "Other"} {
		i := rowWith(t, rows, "that is "+group, func(r string) bool { return r == group })
		if i <= prev {
			t.Errorf("%s is on row %d, want it below row %d", group, i, prev)
		}
		if rows[i-1] != "" {
			t.Errorf("no blank row above the heading %s", group)
		}
		prev = i
	}
}

func TestJapaneseHelpHasItsHeadingsAndCue(t *testing.T) {
	m := japaneseModel(t, map[string]string{"a.md": "# A"})
	m = update(t, m, tea.WindowSizeMsg{Width: 60, Height: 20})
	m = update(t, m, keyRune('?'))
	out := ansi.Strip(m.render())
	for _, want := range []string{"移動", "続きがあります"} {
		if !strings.Contains(out, want) {
			t.Errorf("help lacks %q:\n%s", want, out)
		}
	}
	for _, l := range strings.Split(out, "\n") {
		if w := ansi.StringWidth(l); w > 60 {
			t.Errorf("a help row is %d columns wide in a 60-column terminal: %q", w, l)
		}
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
