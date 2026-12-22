package ui

import (
	"io"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/sirupsen/logrus"

	"github.com/hidekingerz/mado/internal/config"
)

const flowchart = "```mermaid\nflowchart TD\n    A[Start] --> B[End]\n```"

func TestRenderMermaidBlocksReplacesFenceWithDiagram(t *testing.T) {
	md := "# Title\n\nbefore\n\n" + flowchart + "\n\nafter\n"
	got := renderMermaidBlocks(md, 80, nil)
	if strings.Contains(got, "```mermaid") {
		t.Errorf("the mermaid fence should be replaced:\n%s", got)
	}
	if !strings.Contains(got, "```text\n") || !strings.Contains(got, "┌") || !strings.Contains(got, "Start") {
		t.Errorf("expected a text fence holding the drawn diagram:\n%s", got)
	}
	if !strings.HasPrefix(got, "# Title\n\nbefore\n\n") || !strings.HasSuffix(got, "\n\nafter\n") {
		t.Errorf("the surrounding text must be untouched:\n%s", got)
	}
}

func TestRenderMermaidBlocksLeavesADiagramItCannotDraw(t *testing.T) {
	md := "```mermaid\nthis is not a diagram\n```\n"
	if got := renderMermaidBlocks(md, 80, nil); got != md {
		t.Errorf("an undrawable block should stay as it is:\n%s", got)
	}
}

func TestRenderMermaidBlocksLeavesADiagramWiderThanThePane(t *testing.T) {
	md := flowchart + "\n"
	if got := renderMermaidBlocks(md, 8, nil); got != md {
		t.Errorf("a diagram wider than the pane should stay as source:\n%s", got)
	}
}

func TestRenderMermaidBlocksHandlesSeveralFences(t *testing.T) {
	md := flowchart + "\n\n```go\nfmt.Println()\n```\n\n" + flowchart + "\n\n```mermaid\nflowchart TD\n    X --> Y\n"
	got := renderMermaidBlocks(md, 80, nil)
	if n := strings.Count(got, "```text\n"); n != 2 {
		t.Errorf("both closed mermaid fences should be drawn, got %d text fences:\n%s", n, got)
	}
	if !strings.Contains(got, "```go\nfmt.Println()\n```") {
		t.Errorf("other fences must be untouched:\n%s", got)
	}
	if !strings.HasSuffix(got, "```mermaid\nflowchart TD\n    X --> Y\n") {
		t.Errorf("an unclosed fence must be left alone:\n%s", got)
	}
}

func TestRenderMermaidBlocksAcceptsTrailingSpaceOnTheFence(t *testing.T) {
	md := "```mermaid  \nflowchart TD\n    A --> B\n```  \n"
	if got := renderMermaidBlocks(md, 80, nil); strings.Contains(got, "```mermaid") {
		t.Errorf("a fence with trailing spaces is still a mermaid fence:\n%s", got)
	}
}

const mermaidDoc = "# Doc\n\n" + flowchart + "\n"

func TestReaderModeDrawsMermaidBlocks(t *testing.T) {
	m := testModel(t, map[string]string{"a.md": mermaidDoc}, "a.md")
	if c := m.tabs[0].content; !strings.Contains(c, "┌") || strings.Contains(c, "flowchart TD") {
		t.Errorf("reader mode should show the drawing, not the source:\n%s", c)
	}
	m = update(t, m, keyRune('m'))
	if c := m.tabs[0].content; strings.Contains(c, "┌") || !strings.Contains(c, "flowchart TD") {
		t.Errorf("source mode shows the source as written:\n%s", c)
	}
}

func TestMermaidOffKeepsTheSource(t *testing.T) {
	cfg := config.Default()
	cfg.Theme.Style = "notty"
	cfg.General.Mermaid = false
	m := testModelWithConfig(t, cfg, map[string]string{"a.md": mermaidDoc}, "a.md")
	if c := m.tabs[0].content; strings.Contains(c, "┌") || !strings.Contains(c, "flowchart TD") {
		t.Errorf("with mermaid off the block stays a code block:\n%s", c)
	}
	next := m.cfg
	next.General.Mermaid = true
	m.applyConfig(next)
	if c := m.tabs[0].content; !strings.Contains(c, "┌") {
		t.Errorf("turning mermaid on re-renders the open tab:\n%s", c)
	}
}

// drawnWidth is the widest line of the test flowchart once drawn.
func drawnWidth(t *testing.T) int {
	t.Helper()
	drawn, ok := drawMermaid("flowchart TD\n    A[Start] --> B[End]")
	if !ok {
		t.Fatal("the test flowchart should draw")
	}
	w := 0
	for _, l := range strings.Split(drawn, "\n") {
		if n := lipgloss.Width(l); n > w {
			w = n
		}
	}
	return w
}

func TestRenderMermaidBlocksFitBoundMatchesGlamour(t *testing.T) {
	// Glamour indents the document by 2 on each side and the code block
	// by 2 more, so a drawing needs width-6 columns to survive wrapping.
	d := drawnWidth(t)
	if got := renderMermaidBlocks(flowchart, d+6, nil); !strings.Contains(got, "```text") {
		t.Errorf("a drawing of %d columns fits a wrap width of %d:\n%s", d, d+6, got)
	}
	if got := renderMermaidBlocks(flowchart, d+5, nil); got != flowchart {
		t.Errorf("a drawing of %d columns does not fit a wrap width of %d and must stay source:\n%s", d, d+5, got)
	}
}

func TestReaderModeNeverWrapsADrawnDiagram(t *testing.T) {
	// A window exactly as wide as the drawing needs — the pane's two
	// border columns, glamour's wrap width two inside that, and the six
	// columns of margin and indent — so the boxes must come through
	// glamour intact, one drawn line per rendered line.
	d := drawnWidth(t)
	m := testModel(t, map[string]string{"a.md": mermaidDoc}, "a.md")
	m = update(t, m, tea.KeyPressMsg{Code: 'b', Mod: tea.ModCtrl}) // hide the sidebar: content = full width
	m = update(t, m, tea.WindowSizeMsg{Width: d + 10, Height: 40})
	c := m.tabs[0].content
	if !strings.Contains(c, "┌") {
		t.Fatalf("the diagram should be drawn at width %d:\n%s", d+10, c)
	}
	drawn, _ := drawMermaid("flowchart TD\n    A[Start] --> B[End]")
	want := strings.Count(strings.TrimRight(drawn, "\n"), "\n") + 1
	got := 0
	for _, l := range strings.Split(c, "\n") {
		if strings.ContainsAny(l, "┌│└▼┐┘") {
			got++
		}
	}
	if got != want {
		t.Errorf("drawn lines in the rendered content = %d, want %d (a wrapped diagram adds lines):\n%s", got, want, c)
	}
	m = update(t, m, tea.WindowSizeMsg{Width: d + 9, Height: 40})
	if strings.Contains(m.tabs[0].content, "┌") {
		t.Errorf("one column narrower the drawing no longer fits and the source must show:\n%s", m.tabs[0].content)
	}
}

func TestMermaidRendererCannotWriteToTheTerminal(t *testing.T) {
	// The drawing library logs through logrus's global logger, which
	// would print straight to stderr underneath the TUI.
	if logrus.StandardLogger().Out != io.Discard {
		t.Error("logrus output should be discarded")
	}
}

func TestFlowchartWithJapaneseTextDraws(t *testing.T) {
	src := "```mermaid\nflowchart TD\n    A[開始] -->|はい| B[終了]\n```\n"
	got := renderMermaidBlocks(src, 200, nil)
	if !strings.Contains(got, "```text") {
		t.Fatalf("a flowchart with Japanese text should draw:\n%s", got)
	}
	for _, want := range []string{"開始", "はい", "終了"} {
		if !strings.Contains(got, want) {
			t.Errorf("drawing should contain %q intact:\n%s", want, got)
		}
	}
	// Every row of the drawing is the same width: wide characters
	// were measured as two columns, not one.
	rows := strings.Split(strings.SplitN(strings.SplitN(got, "```text\n", 2)[1], "\n```", 2)[0], "\n")
	w := lipgloss.Width(rows[0])
	for i, r := range rows {
		if lipgloss.Width(r) != w {
			t.Errorf("row %d is %d wide, row 0 is %d: box drawing misaligned:\n%s", i, lipgloss.Width(r), w, got)
			break
		}
	}
}

func TestSequenceWithNonASCIITextStillDraws(t *testing.T) {
	src := "```mermaid\nsequenceDiagram\n    利用者->>mado: 起動\n    mado-->>利用者: 描画\n```\n"
	got := renderMermaidBlocks(src, 200, nil)
	if !strings.Contains(got, "```text") || !strings.Contains(got, "利用者") || !strings.Contains(got, "起動") {
		t.Errorf("the sequence renderer handles wide text and should draw:\n%s", got)
	}
}

// Nodes stacked top to bottom are three rows apart, not five, so a
// small flowchart fits a screen (#49).
func TestMermaidStacksNodesCompactly(t *testing.T) {
	drawn, ok := drawMermaid("graph TD\n  A[Start] --> B[Check]\n  B --> C[Done]")
	if !ok {
		t.Fatal("diagram should draw")
	}
	if lines := strings.Count(drawn, "\n") + 1; lines > 21 {
		t.Errorf("3 stacked nodes take %d rows, want at most 21:\n%s", lines, drawn)
	}
}

const wideFlowchart = "```mermaid\nflowchart LR\n    A[aaaaaaaaaaaaaaaaaa] --> B[bbbbbbbbbbbbbbbbbb] --> C[cccccccccccccccccc]\n```\n"

func tabText(m Model) string { return ansi.Strip(m.tabs[m.active].content) }

// A diagram left as source in the reader view looked like a mistake
// in the file. The view now says the pane is too narrow for it (#91).
func TestTooWideDiagramSaysWhyTheSourceIsShown(t *testing.T) {
	m := testModel(t, map[string]string{"a.md": "# A\n\n" + wideFlowchart}, "a.md")
	m = update(t, m, tea.WindowSizeMsg{Width: 60, Height: 30})

	text := tabText(m)

	if !strings.Contains(text, "flowchart LR") {
		t.Fatalf("setup: the diagram should be too wide to draw at 60 columns:\n%s", text)
	}
	if !strings.Contains(joined(text), "columns wide") {
		t.Errorf("the view does not say the diagram is too wide:\n%s", text)
	}
	if strings.Contains(joined(text), "sidebar") {
		t.Errorf("hiding the sidebar would not make room at 60 columns, so it should not be offered:\n%s", text)
	}
}

func TestTooWideDiagramOffersToHideTheSidebarWhenThatMakesRoom(t *testing.T) {
	m := testModel(t, map[string]string{"a.md": "# A\n\n" + wideFlowchart}, "a.md")
	m = update(t, m, tea.WindowSizeMsg{Width: 100, Height: 30})

	text := tabText(m)
	if !strings.Contains(text, "flowchart LR") {
		t.Fatalf("setup: the diagram should not fit beside the sidebar at 100 columns:\n%s", text)
	}
	if !strings.Contains(joined(text), "b hides the sidebar") {
		t.Errorf("the view should say b makes room:\n%s", text)
	}

	m = update(t, m, keyRune('b'))

	text = tabText(m)
	if strings.Contains(text, "flowchart LR") || !strings.Contains(text, "┌") {
		t.Errorf("with the sidebar hidden the diagram should be drawn:\n%s", text)
	}
	if strings.Contains(joined(text), "columns wide") {
		t.Errorf("a drawn diagram needs no note:\n%s", text)
	}
}

func TestUndrawableDiagramSaysSo(t *testing.T) {
	md := "# A\n\n```mermaid\nclassDiagram\n    Animal <|-- Duck\n```\n"
	m := testModel(t, map[string]string{"a.md": md}, "a.md")

	text := tabText(m)

	if !strings.Contains(text, "classDiagram") {
		t.Fatalf("setup: a class diagram is left as source:\n%s", text)
	}
	if !strings.Contains(joined(text), "cannot draw this diagram") {
		t.Errorf("the view does not say the diagram could not be drawn:\n%s", text)
	}
}

func TestMermaidNotesFollowTheLanguage(t *testing.T) {
	m := japaneseModel(t, map[string]string{"a.md": "# A\n\n" + wideFlowchart}, "a.md")
	m = update(t, m, tea.WindowSizeMsg{Width: 60, Height: 30})

	if text := tabText(m); !strings.Contains(joined(text), "ソースを表示しています") {
		t.Errorf("the note should be in Japanese:\n%s", text)
	}
}

// Source mode shows the file as written: a note is not part of it.
func TestSourceModeHasNoMermaidNote(t *testing.T) {
	m := testModel(t, map[string]string{"a.md": "# A\n\n" + wideFlowchart}, "a.md")
	m = update(t, m, tea.WindowSizeMsg{Width: 60, Height: 30})
	m = update(t, m, keyRune('m'))

	if text := tabText(m); strings.Contains(joined(text), "columns wide") {
		t.Errorf("source mode should show only the file:\n%s", text)
	}
}
