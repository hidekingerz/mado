package ui

import (
	"bytes"
	"fmt"
	"strings"
	"unicode"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/yuin/goldmark/ast"

	"github.com/hidekingerz/mado/internal/filetree"
	"github.com/hidekingerz/mado/internal/termsafe"
)

// codeHeaderRows is the title and a blank line above the list in the
// code panel.
const codeHeaderRows = 2

// codeBlock is one code block of a file.
type codeBlock struct {
	lang    string   // first word of the fence's info string; "" for none
	heading string   // text of the nearest heading above the block; "" for none
	line    int      // 1-based line in the file of the block's first line
	lines   []string // the block's lines as written, without line endings
}

// codeRow is one row of the panel: a block's heading row when line is
// -1, otherwise line `line` of block `block`.
type codeRow struct{ block, line int }

// codeState is the code panel: the code blocks of the active tab,
// listed in the content pane to copy from.
type codeState struct {
	open      bool
	tab       *tab // the tab the blocks are from
	blocks    []codeBlock
	rows      []codeRow
	cursor    int // index into rows
	off       int
	prevFocus focusArea // where to return when the panel closes
}

// unixLines ends the lines of a CRLF file the way the parser expects.
// termsafe has written each carriage return as ^M, and a closing fence
// with that after it would not close.
func unixLines(raw string) string {
	return strings.TrimSuffix(strings.ReplaceAll(raw, "^M\n", "\n"), "^M")
}

// isBlank reports whether a line holds nothing but whitespace.
func isBlank(line string) bool {
	return strings.TrimSpace(line) == ""
}

// trimBlankEnd drops the blank lines at the end. Nothing is left of
// lines that are all blank.
func trimBlankEnd(lines []string) []string {
	for len(lines) > 0 && isBlank(lines[len(lines)-1]) {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// collectCode lists the fenced and indented code blocks of the markdown
// raw, in document order. A block with nothing to copy is left out.
func collectCode(raw string) []codeBlock {
	doc, src := parseMarkdown(unixLines(raw))
	var blocks []codeBlock
	heading := ""
	line, counted := 1, 0 // the line that byte counted of src is on
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		lang := ""
		switch n := n.(type) {
		case *ast.Heading:
			heading = nodeText(n, src)
			return ast.WalkContinue, nil
		case *ast.FencedCodeBlock:
			// Language cuts at a space only; a tab ends the word too.
			if words := strings.Fields(string(n.Language(src))); len(words) > 0 {
				lang = words[0]
			}
		case *ast.CodeBlock:
		default:
			return ast.WalkContinue, nil
		}
		segments := n.Lines()
		lines := make([]string, segments.Len())
		for i := range lines {
			segment := segments.At(i)
			lines[i] = strings.TrimRight(string(segment.Value(src)), "\r\n")
		}
		if lines = trimBlankEnd(lines); len(lines) == 0 {
			return ast.WalkContinue, nil
		}
		// Blocks come in document order, so only the bytes since the
		// one before are counted.
		start := segments.At(0).Start
		line += bytes.Count(src[counted:start], []byte("\n"))
		counted = start
		blocks = append(blocks, codeBlock{lang: lang, heading: heading, line: line, lines: lines})
		return ast.WalkContinue, nil
	})
	return blocks
}

// wholeFile takes a text file that is not markdown as one block, headed
// by its name. A file of blank lines has none.
func wholeFile(raw, name string) []codeBlock {
	lines := trimBlankEnd(strings.Split(unixLines(raw), "\n"))
	if len(lines) == 0 {
		return nil
	}
	return []codeBlock{{heading: name, line: 1, lines: lines}}
}

// codeRows lays the blocks out as the panel lists them: for each, a
// heading row and then a row per line that is not blank.
func codeRows(blocks []codeBlock) []codeRow {
	var rows []codeRow
	for i, b := range blocks {
		rows = append(rows, codeRow{i, -1})
		for j, line := range b.lines {
			if !isBlank(line) {
				rows = append(rows, codeRow{i, j})
			}
		}
	}
	return rows
}

// dropControls removes the control characters from s, all but the tab:
// pasted into a terminal they could act instead of being typed.
func dropControls(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\t' {
			return -1
		}
		return r
	}, s)
}

// blockText is what copying the block puts on the clipboard: its lines
// as written, without the blank ones at the end or a final newline.
func blockText(b codeBlock) string {
	lines := make([]string, len(b.lines))
	for i, line := range b.lines {
		lines[i] = dropControls(line)
	}
	return strings.Join(trimBlankEnd(lines), "\n")
}

// lineText is what copying one line puts on the clipboard: the line
// without the whitespace around it or a leading "$ " prompt.
func lineText(line string) string {
	line = strings.TrimSpace(dropControls(line))
	return strings.TrimSpace(strings.TrimPrefix(line, "$ "))
}

// ── the panel ───────────────────────────────────────────────────────

// tabCode lists the code of a tab: the blocks of a markdown file, or
// the whole of any other text file. An image or a binary has none.
func tabCode(t *tab) []codeBlock {
	if t == nil || t.img != nil || t.binary {
		return nil
	}
	if filetree.IsMarkdown(t.path) {
		return collectCode(t.raw)
	}
	return wholeFile(t.raw, t.title)
}

// openCode shows the active tab's code, on the row the panel was last
// on for that tab. With none to show it says so instead of opening an
// empty panel.
func (m *Model) openCode() {
	t := m.activeTab()
	blocks := tabCode(t)
	if len(blocks) == 0 {
		m.notice = m.text.NoCode
		return
	}
	m.showHelp = false
	m.code = codeState{open: true, tab: t, blocks: blocks, rows: codeRows(blocks), cursor: t.codeCursor, prevFocus: m.focus}
	m.moveCodeCursor(0) // the file may be shorter than it was
}

// closeCode hides the panel and returns the focus to where it was. The
// row is kept on the tab the panel listed, which a remote command may
// already have replaced as the active one.
func (m *Model) closeCode() {
	if !m.code.open {
		return
	}
	m.code.open = false
	m.code.tab.codeCursor = m.code.cursor
	m.restoreFocus(m.code.prevFocus)
}

// refreshCode re-reads the code after the file changed on disk. A file
// left without any closes the panel.
func (m *Model) refreshCode() {
	if !m.code.open {
		return
	}
	m.code.blocks = tabCode(m.code.tab)
	m.code.rows = codeRows(m.code.blocks)
	if len(m.code.rows) == 0 {
		m.closeCode()
		return
	}
	m.clampCode()
}

func (m Model) handleCodeKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	k := m.keys
	switch s := msg.String(); {
	case key.Matches(msg, k.Quit):
		return m, m.quit()
	case s == "esc" || key.Matches(msg, k.Back) || key.Matches(msg, k.CopyCode):
		m.closeCode()
	case s == "enter" || key.Matches(msg, k.Open):
		return m, m.copyCode()
	default:
		if d := m.listMoveOf(msg).rows(m.codeListHeight(), len(m.code.rows)); d != 0 {
			m.moveCodeCursor(d)
		}
	}
	return m, nil
}

// handleCodeMouse scrolls or copies from the list. Clicks outside the
// panel close it and act as they would without it.
func (m Model) handleCodeMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	at := msg.Mouse()
	inSidebar := m.sidebar && at.X < m.sidebarWidth()
	switch msg := msg.(type) {
	case tea.MouseWheelMsg:
		if step, ok := wheelStepOf(msg); ok {
			if inSidebar {
				m.scrollTree(step)
			} else {
				m.code.off += step
				m.clampCode()
				// Enter copies the selected row, so the cursor stays among
				// the rows on screen.
				if h := m.codeListHeight(); h > 0 {
					m.code.cursor = max(m.code.off, min(m.code.cursor, m.code.off+h-1))
				}
			}
		}
	case tea.MouseClickMsg:
		if msg.Button != tea.MouseLeft {
			return m, nil
		}
		switch {
		case at.Y < tabBarHeight:
			m.closeCode()
			m.clickTabBar(at.X)
		case inSidebar:
			m.closeCode()
			m.clickSidebar(at.X, at.Y)
		default:
			// Below the last row on screen are the border and the status
			// bar: a click there must not copy a row that is out of view.
			row := at.Y - tabBarHeight - 1 - codeHeaderRows
			if idx := m.code.off + row; row >= 0 && row < m.codeListHeight() && idx < len(m.code.rows) {
				m.code.cursor = idx
				return m, m.copyCode()
			}
		}
	}
	return m, nil
}

// copyCode puts the selected row on the clipboard: the block for a
// heading row, otherwise the line. The panel stays open for the next
// one, and the status bar says how much was copied.
func (m *Model) copyCode() tea.Cmd {
	s := m.code
	if s.cursor < 0 || s.cursor >= len(s.rows) {
		return nil
	}
	row := s.rows[s.cursor]
	block := s.blocks[row.block]
	var text string
	if row.line < 0 {
		text = blockText(block)
	} else {
		text = lineText(block.lines[row.line])
	}
	if text == "" {
		return nil
	}
	m.notice = m.text.CopiedLine
	if n := strings.Count(text, "\n") + 1; n > 1 {
		m.notice = fmt.Sprintf(m.text.CopiedLinesF, n)
	}
	return copyToClipboard(text)
}

func (m *Model) codeListHeight() int {
	return maxInt(m.contentInnerHeight()-codeHeaderRows, 0)
}

// moveCodeCursor moves the cursor by delta rows and scrolls it into
// view; a delta of 0 only does the latter.
func (m *Model) moveCodeCursor(delta int) {
	m.code.cursor += delta
	m.clampCode()
	h := m.codeListHeight()
	if h <= 0 {
		return
	}
	if m.code.cursor < m.code.off {
		m.code.off = m.code.cursor
	}
	if m.code.cursor >= m.code.off+h {
		m.code.off = m.code.cursor - h + 1
	}
}

func (m *Model) clampCode() {
	n := len(m.code.rows)
	m.code.cursor = max(0, min(m.code.cursor, n-1))
	m.code.off = max(0, min(m.code.off, n-m.codeListHeight()))
}

// ── rendering ───────────────────────────────────────────────────────

func (m Model) renderCode(w, h int) string {
	s := m.code
	rows := make([]string, 0, h)

	count := fmt.Sprintf(m.text.BlocksF, len(s.blocks))
	if len(s.blocks) == 1 {
		count = m.text.OneBlock
	}
	title := m.styles.accent.Bold(true).Render(m.text.CodeTitle) + "  " + m.styles.dimmed.Render(count)
	rows = append(rows, clip(" "+title, w), "")

	for i := 0; i < h-codeHeaderRows; i++ {
		idx := s.off + i
		if idx >= len(s.rows) {
			rows = append(rows, "")
			continue
		}
		rows = append(rows, m.renderCodeRow(s.rows[idx], w, idx == s.cursor))
	}
	return strings.Join(rows, "\n")
}

// renderCodeRow lays out one row in w columns: a block's language and
// heading, or one of its lines set in under them.
func (m Model) renderCodeRow(r codeRow, w int, selected bool) string {
	block := m.code.blocks[r.block]
	var line string
	style := m.styles.file
	if r.line < 0 {
		line = " " + m.codeLabel(block)
		style = m.styles.dir
	} else {
		line = "   " + block.lines[r.line]
	}
	// The text comes from the file: display it, do not obey it. A tab
	// has no width of its own, so it is drawn as spaces.
	line = strings.ReplaceAll(termsafe.String(line), "\t", "    ")
	// clip rather than truncate, whose time grows with the square of the
	// length: a minified file is one very long line.
	line = clip(line, w)
	if selected {
		return m.styles.selection.Render(padLine(line, w))
	}
	return style.Render(line)
}

// codeLabel names a block by its language and the heading above it. The
// block's line in the file stands in for a heading it does not have. A
// file name can hold a newline; the label is one line all the same.
func (m Model) codeLabel(b codeBlock) string {
	label := b.heading
	if label == "" {
		label = fmt.Sprintf(m.text.CodeLineF, b.line)
	}
	if b.lang != "" {
		label = b.lang + " · " + label
	}
	return strings.Join(strings.Fields(label), " ")
}
