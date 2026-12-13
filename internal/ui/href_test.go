package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// The reader view shows a link's text only; Glamour also printed the
// URL after it, which broke up the sentence and, in a narrow pane, was
// itself split across lines (#76). The text keeps its OSC 8 hyperlink,
// and a bare URL (an autolink) is still shown, since it is the text.
func TestReaderShowsLinkTextWithoutTheURL(t *testing.T) {
	for _, style := range []string{"notty", "dark"} {
		cfg := testConfig()
		cfg.Theme.Style = style
		m := testModelWithConfig(t, cfg, map[string]string{
			"a.md": "[Bubble Tea](https://github.com/charmbracelet/bubbletea) と [ローカル](docs/a.md) と <https://example.com> 。\n",
		}, "a.md")
		raw := m.tabs[0].content
		out := ansi.Strip(raw)
		if !strings.Contains(out, "Bubble Tea と ローカル と https://example.com 。") {
			t.Errorf("%s: want link texts and the autolink only:\n%s", style, out)
		}
		if strings.Contains(out, "bubbletea") || strings.Contains(out, "docs/a.md") {
			t.Errorf("%s: a link's URL is still shown:\n%s", style, out)
		}
		if !strings.Contains(raw, "\x1b]8;id=") || !strings.Contains(raw, "https://github.com/charmbracelet/bubbletea\a") {
			t.Errorf("%s: the link text lost its OSC 8 hyperlink: %q", style, raw)
		}
	}
}

// A content-search hit in the reader view is found by counting matches
// before it; URLs the reader view no longer shows must not be counted,
// or the jump lands past the hit.
func TestReaderRowIgnoresHiddenLinkURLs(t *testing.T) {
	var src strings.Builder
	src.WriteString("[リンク](https://github.com/a)\n\ngithub の話\n\n")
	for range 40 {
		src.WriteString("段落\n\n")
	}
	src.WriteString("github ふたたび\n")
	m := testModel(t, map[string]string{"a.md": src.String()}, "a.md")
	tb := m.tabs[0]
	row := readerRow(tb.raw, tb.content, 3, "github") // the hit on line 3
	rows := strings.Split(ansi.Strip(tb.content), "\n")
	if row < 0 || row >= len(rows) || !strings.Contains(rows[row], "github の話") {
		t.Errorf("readerRow = %d, want the row with the hit on line 3", row)
	}
}

func TestStripLinkDests(t *testing.T) {
	cases := map[string]string{
		"[a](https://x.y) と [b](c.md \"t\")": "[a] と [b]",
		"![図](assets/a.png) は残る":             "![図](assets/a.png) は残る",
		"<https://x.y> も残る":                  "<https://x.y> も残る",
	}
	for in, want := range cases {
		if got := stripLinkDests(in); got != want {
			t.Errorf("stripLinkDests(%q) = %q, want %q", in, got, want)
		}
	}
}
