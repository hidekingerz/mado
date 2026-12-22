package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func ctrl(r rune) tea.KeyMsg { return tea.KeyPressMsg{Code: r, Mod: tea.ModCtrl} }

// What a and . have switched on decides what the tree lists and what a
// search looks through, so the bar says which of them are on (#88).
func TestStatusBarTagsTheTreeFilters(t *testing.T) {
	m := testModel(t, map[string]string{"a.md": "# A"})
	if bar := m.renderStatusBar(); strings.Contains(bar, "[ALL]") || strings.Contains(bar, "[DOTFILES]") {
		t.Fatalf("no filter is on yet: %q", bar)
	}

	m = update(t, m, keyRune('a'))
	if bar := m.renderStatusBar(); !strings.Contains(bar, "[ALL]") || strings.Contains(bar, "[DOTFILES]") {
		t.Errorf("after a: %q, want [ALL] alone", bar)
	}
	m = update(t, m, keyRune('.'))
	if bar := m.renderStatusBar(); !strings.Contains(bar, "[ALL]") || !strings.Contains(bar, "[DOTFILES]") {
		t.Errorf("after a and .: %q, want both tags", bar)
	}
	m = update(t, m, keyRune('a'))
	if bar := m.renderStatusBar(); strings.Contains(bar, "[ALL]") || !strings.Contains(bar, "[DOTFILES]") {
		t.Errorf("after a again: %q, want [DOTFILES] alone", bar)
	}
}

// Widening a search should not cost the query: ctrl+a brings in the
// files that are not markdown without leaving the panel (#88).
func TestSearchCtrlAWidensToAllFilesKeepingTheQuery(t *testing.T) {
	m := testModel(t, map[string]string{"a.md": "# A", "notes.txt": "plain"})
	m = update(t, m, keyRune('/'))
	m = typeQuery(t, m, "notes")
	if got := resultRels(m); got != "" {
		t.Fatalf("markdown only: results = %q, want none", got)
	}

	m, cmd := updateCmd(t, m, ctrl('a'))
	m = runCmd(t, m, cmd)

	if !m.search.open || m.search.query != "notes" {
		t.Errorf("open = %v, query = %q; want the panel open with the query kept", m.search.open, m.search.query)
	}
	if got := resultRels(m); got != "notes.txt" {
		t.Errorf("all files: results = %q, want notes.txt", got)
	}
	if !strings.Contains(m.renderStatusBar(), "[ALL]") {
		t.Errorf("the bar should show the filter the search turned on: %q", m.renderStatusBar())
	}

	m, cmd = updateCmd(t, m, ctrl('a'))
	m = runCmd(t, m, cmd)
	if got := resultRels(m); got != "" {
		t.Errorf("markdown only again: results = %q, want none", got)
	}
}

func TestSearchCtrlDBringsInDotfilesKeepingTheQuery(t *testing.T) {
	m := testModel(t, map[string]string{"a.md": "# A", ".hidden.md": "# H"})
	m = update(t, m, keyRune('/'))
	m = typeQuery(t, m, "hidden")
	if got := resultRels(m); got != "" {
		t.Fatalf("dotfiles left out: results = %q, want none", got)
	}

	m, cmd := updateCmd(t, m, ctrl('d'))
	m = runCmd(t, m, cmd)

	if m.search.query != "hidden" {
		t.Errorf("query = %q, want it kept", m.search.query)
	}
	if got := resultRels(m); got != ".hidden.md" {
		t.Errorf("with dotfiles: results = %q, want .hidden.md", got)
	}
}

// The panel says what it is looking through, not only when it found
// nothing.
func TestSearchHeaderNamesTheScope(t *testing.T) {
	m := testModel(t, map[string]string{"a.md": "# A"})
	m = update(t, m, keyRune('/'))
	header := func(m Model) string {
		return strings.SplitN(m.renderSearch(m.contentInnerWidth(), m.contentInnerHeight()), "\n", 2)[0]
	}
	if h := header(m); !strings.Contains(h, "markdown only") {
		t.Errorf("header = %q, want it to say markdown only", h)
	}
	m = update(t, m, ctrl('a'))
	if h := header(m); !strings.Contains(h, "all files") || strings.Contains(h, "dotfiles") {
		t.Errorf("header after ctrl+a = %q, want all files", h)
	}
	m = update(t, m, ctrl('d'))
	if h := header(m); !strings.Contains(h, "all files + dotfiles") {
		t.Errorf("header after ctrl+d = %q, want all files + dotfiles", h)
	}
}

// The way to widen a search that found nothing is a key that works
// from the panel, not one that needs the query thrown away first.
func TestEmptySearchNamesTheKeysThatWidenIt(t *testing.T) {
	m := testModel(t, map[string]string{"a.md": "# A"})
	m = update(t, m, keyRune('/'))
	m = typeQuery(t, m, "zzz")

	s := m.renderSearch(m.contentInnerWidth(), m.contentInnerHeight())

	for _, want := range []string{"ctrl+a", "ctrl+d"} {
		if !strings.Contains(s, want) {
			t.Errorf("empty search should name %s:\n%s", want, s)
		}
	}
	if strings.Contains(s, "esc, then") {
		t.Errorf("empty search still sends the user out of the panel:\n%s", s)
	}
}
