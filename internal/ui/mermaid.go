package ui

import (
	"fmt"
	"io"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/diagram"
	"github.com/AlexanderGrooff/mermaid-ascii/pkg/render"
	"github.com/sirupsen/logrus"

	"github.com/hidekingerz/mado/internal/i18n"
)

// Glamour lays a document out inside a margin of documentMargin
// columns on each side, and indents a code block's lines by a further
// codeBlockIndent before wrapping the whole to the requested width; a
// drawing must fit in what is left or it wraps and falls apart.
const (
	documentMargin  = 2
	codeBlockIndent = 2
)

// mermaidNote is what the reader view says above a block it left as
// source, so that the source does not look like a mistake in the file
// (#91). nil says nothing.
type mermaidNote struct {
	text *i18n.Text
	// wideWidth is the wrap width the document would have with the
	// sidebar hidden, and sidebarKey the key that hides it. Zero when
	// the sidebar is hidden already or has no key.
	wideWidth  int
	sidebarKey string
}

// lines is the note as markdown to put above the fence: a paragraph
// in emphasis, which sets mado's words apart from the file's.
func (n *mermaidNote) lines(text string) []string {
	if n == nil {
		return nil
	}
	return []string{"*" + text + "*", ""}
}

// notDrawn says the block is something mado cannot draw.
func (n *mermaidNote) notDrawn() []string {
	if n == nil {
		return nil
	}
	return n.lines(n.text.MermaidNotDrawn)
}

// tooWide says a drawing of the given width does not fit in room
// columns, and that hiding the sidebar helps when it would.
func (n *mermaidNote) tooWide(drawing, room int) []string {
	if n == nil {
		return nil
	}
	text := fmt.Sprintf(n.text.MermaidTooWideF, drawing, room)
	if n.sidebarKey != "" && drawing <= mermaidRoom(n.wideWidth) {
		text += fmt.Sprintf(n.text.MermaidHideSidebarF, escapeMarkdown(n.sidebarKey))
	}
	return n.lines(text)
}

// escapeMarkdown keeps a key's name from being read as markdown: a
// key can be rebound to * or _.
func escapeMarkdown(s string) string {
	var b strings.Builder
	for _, r := range s {
		if strings.ContainsRune("\\`*_[]<>", r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// mermaidRoom is the width a drawing may have in a document wrapped
// at width.
func mermaidRoom(width int) int {
	return width - 2*documentMargin - codeBlockIndent
}

// mermaidRowGap is the number of rows between vertically adjacent nodes.
const mermaidRowGap = 3

// The drawing library reports layout trouble through logrus's global
// logger, which by default writes to stderr — straight onto the
// screen underneath the TUI. mado has nothing to say through logrus,
// so silence it.
func init() {
	logrus.SetOutput(io.Discard)
}

// renderMermaidBlocks replaces every closed ```mermaid fence in md
// with a ```text fence holding the diagram drawn in box characters,
// so the reader view shows the picture instead of the source. width
// is the wrap width the document will be rendered at. A block that
// cannot be drawn, or whose drawing would not fit a code block at
// that width, is left as it is — the source is still readable, a
// wrapped drawing is not — under a line from note saying why.
func renderMermaidBlocks(md string, width int, note *mermaidNote) string {
	lines := strings.Split(md, "\n")
	var out []string
	for i := 0; i < len(lines); i++ {
		if !isMermaidFence(lines[i]) {
			out = append(out, lines[i])
			continue
		}
		end := closingFence(lines, i+1)
		if end < 0 {
			out = append(out, lines[i:]...)
			break
		}
		drawn, ok := drawMermaid(strings.Join(lines[i+1:end], "\n"))
		var why []string
		switch room := mermaidRoom(width); {
		case !ok:
			why = note.notDrawn()
		case blockWidth(drawn) > room:
			ok = false
			why = note.tooWide(blockWidth(drawn), room)
		}
		if ok {
			out = append(out, "```text", drawn, "```")
		} else {
			if len(why) > 0 && len(out) > 0 && strings.TrimSpace(out[len(out)-1]) != "" {
				out = append(out, "") // the note is a paragraph of its own
			}
			out = append(out, why...)
			out = append(out, lines[i:end+1]...)
		}
		i = end
	}
	return strings.Join(out, "\n")
}

func isMermaidFence(line string) bool {
	return strings.TrimRight(line, " \t") == "```mermaid"
}

// closingFence returns the index of the first line at or after from
// that closes a fence, or -1.
func closingFence(lines []string, from int) int {
	for i := from; i < len(lines); i++ {
		if strings.TrimRight(lines[i], " \t") == "```" {
			return i
		}
	}
	return -1
}

// blockWidth is the width of the widest line of a drawing.
func blockWidth(drawn string) int {
	w := 0
	for _, l := range strings.Split(drawn, "\n") {
		w = max(w, lipgloss.Width(l))
	}
	return w
}

// drawMermaid draws src, reporting false when it cannot be drawn.
func drawMermaid(src string) (string, bool) {
	cfg := diagram.DefaultConfig()
	// The library leaves five rows between stacked nodes, which with
	// three-row boxes makes even a small flowchart taller than a
	// screen. Three rows hold an arrow with its label, and an edge
	// that bends on its way down; with two, a bent edge runs into the
	// top of the box below (#49).
	// Columns stay as they are: the horizontal gap carries edge labels
	// in LR diagrams, and the box padding is shared by both axes.
	cfg.PaddingBetweenY = mermaidRowGap
	drawn, err := render.RenderDiagram(src, cfg)
	if err != nil {
		return "", false
	}
	drawn = strings.TrimRight(drawn, "\n")
	if drawn == "" {
		return "", false
	}
	return drawn, true
}
