package ui

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/hidekingerz/mado/internal/filetree"
	"github.com/hidekingerz/mado/internal/search"
	"github.com/hidekingerz/mado/internal/termsafe"
)

// searchHeaderRows is the title, the prompt and a blank line above the
// result list in the search panel.
const searchHeaderRows = 3

// searchState is the search panel: a query typed at a prompt and the
// files (or lines) matching it, listed in the content pane. Each
// change to the query starts a new search in the background; results
// carry the generation they answer, so a slow search that finishes
// after the query moved on is dropped rather than shown.
type searchState struct {
	open      bool
	target    search.Target
	query     string
	results   []search.Match
	truncated bool
	err       string
	cursor    int
	off       int
	gen       int  // generation of the query the results belong to, or in flight
	pending   bool // the search for gen has not answered yet
	cancel    context.CancelFunc
	prevFocus focusArea // where to return when the panel closes
}

// searchResultMsg delivers the outcome of one background search.
type searchResultMsg struct {
	gen int
	res search.Result
}

// searchOptions applies the sidebar's file filter and the configured
// exclusions to a search.
func (m *Model) searchOptions() search.Options {
	return search.Options{
		Tree:    m.treeOpts,
		Exclude: m.cfg.Search.Exclude,
	}
}

// The keys that change what a search looks through from inside the
// panel. a and . do it everywhere else, but there they are letters of
// the query; these cannot be typed, and they keep the query (#88).
const (
	searchAllFilesKey = "ctrl+a"
	searchDotfilesKey = "ctrl+d"
)

// openSearch shows the panel for target. A query left from last time
// (esc clears it; opening a result does not) is searched again, so the
// list never shows results from before the tree changed.
func (m *Model) openSearch(target search.Target) tea.Cmd {
	if !m.search.open {
		m.search.open = true
		m.search.prevFocus = m.focus
		m.showHelp = false
	}
	m.search.target = target
	return m.runSearch()
}

// closeSearch hides the panel and returns the focus to where it was.
func (m *Model) closeSearch() {
	if !m.search.open {
		return
	}
	m.search.open = false
	m.cancelSearch()
	m.restoreFocus(m.search.prevFocus)
}

func (m *Model) cancelSearch() {
	if m.search.cancel != nil {
		m.search.cancel()
		m.search.cancel = nil
	}
	m.search.pending = false
}

// runSearch starts a search for the current query and target,
// abandoning any search still running. The previous results stay on
// screen until the new ones arrive, so typing does not flicker.
func (m *Model) runSearch() tea.Cmd {
	m.cancelSearch()
	m.search.gen++
	m.search.cursor, m.search.off = 0, 0
	m.search.err = ""
	if m.search.query == "" {
		m.search.results, m.search.truncated = nil, false
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.search.cancel = cancel
	m.search.pending = true
	gen, root := m.search.gen, m.root.Path
	target, query, opts := m.search.target, m.search.query, m.searchOptions()
	return func() tea.Msg {
		res := search.Run(ctx, root, target, query, opts)
		if ctx.Err() != nil {
			return nil
		}
		return searchResultMsg{gen: gen, res: res}
	}
}

// handleSearchResult shows the results of a search, unless the query
// has moved on since it started.
func (m *Model) handleSearchResult(msg searchResultMsg) {
	if msg.gen != m.search.gen {
		return
	}
	m.search.pending = false
	m.search.results = msg.res.Matches
	m.search.truncated = msg.res.Truncated
	if msg.res.Err != nil {
		m.search.err = msg.res.Err.Error()
	}
	m.clampSearch()
}

// handleSearchKey edits the query or moves through the results. Keys
// that type a character go to the query, so only keys that cannot be
// typed act on the panel.
func (m Model) handleSearchKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if msg.Text == "" {
		switch {
		case key.Matches(msg, m.keys.Search):
			return m, m.openSearch(search.Names)
		case key.Matches(msg, m.keys.SearchContent):
			return m, m.openSearch(search.Contents)
		}
	}
	switch msg.String() {
	case "esc":
		m.closeSearch()
		m.clearSearch()
	case "enter":
		m.openSearchResult()
	case "up", "ctrl+p":
		m.moveSearchCursor(-1)
	case "down", "ctrl+n":
		m.moveSearchCursor(1)
	case "pgup":
		m.moveSearchCursor(-maxInt(m.searchListHeight(), 1))
	case "pgdown":
		m.moveSearchCursor(maxInt(m.searchListHeight(), 1))
	case "home":
		m.moveSearchCursor(-len(m.search.results))
	case "end":
		m.moveSearchCursor(len(m.search.results))
	case "tab":
		return m, m.openSearch(m.search.target.Toggle())
	case searchAllFilesKey:
		m.toggleAllFiles()
		return m, m.runSearch()
	case searchDotfilesKey:
		m.toggleHidden()
		return m, m.runSearch()
	default:
		if next, ok := editPrompt(m.search.query, msg); ok && next != m.search.query {
			m.search.query = next
			return m, m.runSearch()
		}
	}
	return m, nil
}

// editPrompt applies one editing key to a prompt's text: backspace
// removes a rune, ctrl+w a word, ctrl+u everything; space and typed
// characters (alt-combinations ignored) are appended. It reports
// whether msg was such a key, so callers can treat every other key as
// a command.
func editPrompt(s string, msg tea.KeyPressMsg) (string, bool) {
	switch msg.String() {
	case "backspace":
		if s != "" {
			_, size := utf8.DecodeLastRuneInString(s)
			s = s[:len(s)-size]
		}
		return s, true
	case "ctrl+w":
		q := strings.TrimRightFunc(s, unicode.IsSpace)
		if i := strings.LastIndexFunc(q, unicode.IsSpace); i >= 0 {
			q = q[:i+1]
		} else {
			q = ""
		}
		return q, true
	case "ctrl+u":
		return "", true
	}
	if msg.Text == "" {
		return s, false
	}
	if msg.Mod.Contains(tea.ModAlt) {
		return s, true
	}
	return appendText(s, msg.Text), true
}

// appendText adds typed or pasted text to a prompt's value, dropping
// control characters: a pasted newline or escape has no place in a
// value.
func appendText(s, text string) string {
	var b strings.Builder
	for _, r := range text {
		if !unicode.IsControl(r) {
			b.WriteRune(r)
		}
	}
	return s + b.String()
}

// handlePaste puts pasted text into whichever prompt has the keyboard.
// With no prompt open, a paste is not something mado acts on.
func (m Model) handlePaste(content string) (tea.Model, tea.Cmd) {
	switch {
	case m.settings.open:
		if m.settings.editing == editText {
			m.settings.input = appendText(m.settings.input, content)
		}
	case m.search.open:
		if next := appendText(m.search.query, content); next != m.search.query {
			m.search.query = next
			return m, m.runSearch()
		}
	}
	return m, nil
}

// handleSearchMouse scrolls or picks from the result list. Clicks
// outside the panel close it and act as they would without it.
func (m Model) handleSearchMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	at := msg.Mouse()
	inSidebar := m.sidebar && at.X < m.sidebarWidth()
	switch msg := msg.(type) {
	case tea.MouseWheelMsg:
		if step, ok := wheelStepOf(msg); ok {
			if inSidebar {
				m.scrollTree(step)
			} else {
				m.scrollSearch(step)
			}
		}
	case tea.MouseClickMsg:
		if msg.Button != tea.MouseLeft {
			return m, nil
		}
		switch {
		case at.Y < tabBarHeight:
			m.closeSearch()
			m.clickTabBar(at.X)
		case inSidebar:
			m.closeSearch()
			m.clickSidebar(at.X, at.Y)
		default:
			row := at.Y - tabBarHeight - 1 - searchHeaderRows
			idx := m.search.off + row
			if rows := m.searchRows(); row >= 0 && idx < len(rows) {
				// A file heading opens the file at its first match.
				m.search.cursor = rows[idx].result
				m.openSearchResult()
			}
		}
	}
	return m, nil
}

// openSearchResult opens the selected match in a tab and closes the
// panel. A content match also scrolls the tab to its line.
// clearSearch forgets the query and its results, so the panel opens
// empty next time (#81). A search still answering is for an older
// generation and is dropped.
func (m *Model) clearSearch() {
	s := &m.search
	s.gen++
	s.query, s.results, s.truncated, s.err = "", nil, false, ""
	s.cursor, s.off = 0, 0
}

func (m *Model) openSearchResult() {
	s := m.search
	if s.cursor < 0 || s.cursor >= len(s.results) {
		return
	}
	r := s.results[s.cursor]
	m.closeSearch()
	if err := m.openFile(r.Path); err != nil {
		return
	}
	m.focus = focusContent
	if r.Line > 0 {
		m.scrollToMatch(m.activeTab(), r, s.query)
	}
}

func (m *Model) searchListHeight() int {
	return maxInt(m.contentInnerHeight()-searchHeaderRows, 0)
}

// searchRow is one line of the result list: a match, or the heading
// above a file's content matches.
type searchRow struct {
	result  int // index into results; for a heading, the file's first match
	heading bool
	count   int // a heading's number of matches
	numW    int // width of the widest line number under the heading
}

// searchRows lays the results out as list rows. Name matches are one
// row each. Content matches are grouped under a heading per file, so
// the path is shown once and the rows below it have the width for the
// matching text (#43). The search reports a file's matches together.
func (m Model) searchRows() []searchRow {
	res := m.search.results
	rows := make([]searchRow, 0, len(res))
	for i := 0; i < len(res); i++ {
		if res[i].Line == 0 {
			rows = append(rows, searchRow{result: i})
			continue
		}
		j := i
		numW := 0
		for j < len(res) && res[j].Path == res[i].Path && res[j].Line > 0 {
			numW = maxInt(numW, len(strconv.Itoa(res[j].Line)))
			j++
		}
		rows = append(rows, searchRow{result: i, heading: true, count: j - i, numW: numW})
		for k := i; k < j; k++ {
			rows = append(rows, searchRow{result: k, numW: numW})
		}
		i = j - 1
	}
	return rows
}

// searchRowOf is the list row of result i.
func searchRowOf(rows []searchRow, i int) int {
	for r, row := range rows {
		if !row.heading && row.result == i {
			return r
		}
	}
	return 0
}

func (m *Model) moveSearchCursor(delta int) {
	m.search.cursor += delta
	m.clampSearch()
	h := m.searchListHeight()
	if h <= 0 {
		return
	}
	rows := m.searchRows()
	r := searchRowOf(rows, m.search.cursor)
	// The first match of a file brings its heading into view with it.
	top := r
	if r > 0 && rows[r-1].heading {
		top = r - 1
	}
	if top < m.search.off {
		m.search.off = top
	}
	if r >= m.search.off+h {
		m.search.off = r - h + 1
	}
}

func (m *Model) scrollSearch(delta int) {
	m.search.off += delta
	m.clampSearch()
}

func (m *Model) clampSearch() {
	n := len(m.search.results)
	if m.search.cursor >= n {
		m.search.cursor = n - 1
	}
	if m.search.cursor < 0 {
		m.search.cursor = 0
	}
	maxOff := len(m.searchRows()) - m.searchListHeight()
	if maxOff < 0 {
		maxOff = 0
	}
	if m.search.off > maxOff {
		m.search.off = maxOff
	}
	if m.search.off < 0 {
		m.search.off = 0
	}
}

// ── jumping to a content match ──────────────────────────────────────

// scrollToMatch puts the line of a content match at the top of the
// tab's viewport. Source-rendered text maps a file line to a viewport
// row exactly; a rendered markdown document is searched for the
// match's text instead, since rendering rewraps and drops syntax.
// Neither can fail visibly: when the row cannot be found the tab is
// left where it is.
func (m *Model) scrollToMatch(t *tab, r search.Match, query string) {
	if t == nil || t.img != nil || t.binary || r.Line < 1 {
		return
	}
	var row int
	if m.mode == modeSource || !filetree.IsMarkdown(t.path) {
		row = sourceRow(t.raw, r.Line, t.vp.Width()-2, m.showLineNums)
	} else {
		row = readerRow(t.raw, t.content, r.Line, query)
	}
	if row >= 0 {
		t.vp.SetYOffset(row)
	}
}

// sourceRow returns the viewport row where file line `line` (1-based)
// starts when raw is shown as source at width, wrapped the way
// ensureRendered wraps it. Highlighting adds only escape sequences,
// which take no width, so wrapping the plain text lands on the same
// rows.
func sourceRow(raw string, line, width int, lineNums bool) int {
	lines := strings.Split(raw, "\n")
	if line > len(lines) {
		return -1
	}
	if width <= 0 {
		return line - 1
	}
	textW := width
	if lineNums {
		n := len(lines)
		if n > 1 && lines[n-1] == "" {
			n--
		}
		if w := width - len(strconv.Itoa(n)) - 1; w >= 1 {
			textW = w
		}
	}
	row := 0
	for _, l := range lines[:line-1] {
		row += strings.Count(wrapText(l, textW), "\n") + 1
	}
	return row
}

// readerRow finds the viewport row of a content match in a rendered
// markdown document. The match is the k-th occurrence of query in the
// file up to its line; the k-th occurrence in the rendered text is
// taken to be the same one. When the rendered text has fewer
// occurrences (the match was in syntax the renderer dropped), the row
// is estimated from the line's position in the file.
func readerRow(raw, rendered string, line int, query string) int {
	rawLines := strings.Split(raw, "\n")
	if line > len(rawLines) || query == "" {
		return -1
	}
	k := 0
	for _, l := range rawLines[:line] {
		// The reader view does not show link URLs (#76), so a match
		// inside one has no row to count.
		k += countMatches(stripLinkDests(l), query)
	}
	rows := strings.Split(rendered, "\n")
	seen := 0
	for i, r := range rows {
		seen += countMatches(ansi.Strip(r), query)
		if seen >= k {
			return i
		}
	}
	return len(rows) * (line - 1) / maxInt(len(rawLines), 1)
}

// countMatches counts the non-overlapping occurrences of query in s.
func countMatches(s, query string) int {
	n := 0
	for {
		_, end := search.Find(s, query)
		if end < 0 {
			return n
		}
		n++
		s = s[end:]
	}
}

// ── rendering ───────────────────────────────────────────────────────

// targetName names what a search looks through, as the hints say it.
func (m Model) targetName(t search.Target) string {
	if t == search.Contents {
		return m.text.TargetContents
	}
	return m.text.TargetNames
}

// searchSummary describes the state of the result list in a few words.
// searchScope names the files a search looks through, which is what
// the sidebar could list.
func (m Model) searchScope() string {
	switch o := m.treeOpts; {
	case o.ShowAllFiles && o.ShowHidden:
		return m.text.ScopeNameAllDot
	case o.ShowAllFiles:
		return m.text.ScopeNameAll
	case o.ShowHidden:
		return m.text.ScopeNameMarkdownDot
	}
	return m.text.ScopeNameMarkdown
}

func (m Model) searchSummary() string {
	s := m.search
	switch {
	case s.query == "":
		return ""
	case s.pending && len(s.results) == 0:
		return m.text.Searching
	case s.truncated:
		return fmt.Sprintf(m.text.MatchesMoreF, len(s.results))
	case len(s.results) == 0:
		return m.text.NoMatches
	case len(s.results) == 1:
		return m.text.OneMatch
	default:
		return fmt.Sprintf(m.text.MatchesF, len(s.results))
	}
}

func (m Model) renderSearch(w, h int) string {
	s := m.search
	rows := make([]string, 0, h)

	heading := m.text.SearchNames
	if s.target == search.Contents {
		heading = m.text.SearchContents
	}
	// The count comes before the scope, so it is the scope that a
	// narrow pane cuts.
	title := m.styles.accent.Bold(true).Render(heading)
	detail := m.searchScope()
	if sum := m.searchSummary(); sum != "" {
		detail = sum + " · " + detail
	}
	title += "  " + m.styles.dimmed.Render(detail)
	hint := m.styles.dimmed.Render(fmt.Sprintf(m.text.TabHintF, m.targetName(s.target.Toggle())))
	gap := w - 1 - lipgloss.Width(title) - lipgloss.Width(hint)
	if gap < 1 {
		hint = ""
		gap = 0
	}
	rows = append(rows, clip(" "+title+strings.Repeat(" ", gap)+hint, w))

	prompt := " " + m.styles.accent.Render("> ")
	query := truncate(termsafe.String(s.query), maxInt(w-lipgloss.Width(prompt)-1, 0))
	rows = append(rows, prompt+query+m.styles.selection.Render(" "))
	rows = append(rows, "")

	listH := h - searchHeaderRows
	if s.query == "" && listH > 0 {
		// What tab, enter and esc do is in the status bar; here is
		// only what is said nowhere else, wrapped rather than cut (#90).
		hint := m.text.SearchHintNames
		if s.target == search.Contents {
			hint = m.text.SearchHintContents
		}
		lines := indentWrapped(hint, 1, w)
		lines = append(lines, indentWrapped(fmt.Sprintf(m.text.ScopeKeysF, searchAllFilesKey, searchDotfilesKey), 1, w)...)
		for _, l := range lines {
			if listH == 0 {
				break
			}
			rows = append(rows, clip(m.styles.dimmed.Render(l), w))
			listH--
		}
	} else if s.err != "" && listH > 0 {
		rows = append(rows, clip(m.styles.dimmed.Render(" ⚠ "+termsafe.String(s.err)), w))
		listH--
	} else if !s.pending && len(s.results) == 0 {
		for _, l := range m.emptySearchLines(w) {
			if listH == 0 {
				break
			}
			rows = append(rows, l)
			listH--
		}
	}
	list := m.searchRows()
	for i := 0; i < listH; i++ {
		idx := s.off + i
		if idx >= len(list) {
			rows = append(rows, "")
			continue
		}
		row := list[idx]
		if row.heading {
			rows = append(rows, m.renderSearchHeading(s.results[row.result], row.count, w))
			continue
		}
		rows = append(rows, m.renderSearchRow(s.results[row.result], row.numW, w, row.result == s.cursor))
	}
	return strings.Join(rows, "\n")
}

// renderSearchRow lays out one match in w columns: the file's path for
// a name match; the line number, padded to numW, and the matching text
// for a content match. The selected row is drawn in the selection style, others get
// the hit itself emphasized.
// emptySearchLines explains a search that found nothing: what was
// looked for, which files were left out and how to bring them in, and
// the other kind of search (#78).
func (m Model) emptySearchLines(w int) []string {
	s := m.search
	q := termsafe.String(s.query)
	head := fmt.Sprintf(m.text.NoMatchNamesF, q)
	if s.target == search.Contents {
		head = fmt.Sprintf(m.text.NoMatchContentsF, q)
	}
	notes := []string{}
	if !m.treeOpts.ShowAllFiles {
		notes = append(notes, fmt.Sprintf(m.text.ScopeMarkdownF, searchAllFilesKey))
	}
	if !m.treeOpts.ShowHidden {
		notes = append(notes, fmt.Sprintf(m.text.ScopeHiddenF, searchDotfilesKey))
	}
	if ex := m.cfg.Search.Exclude; len(ex) > 0 {
		notes = append(notes, fmt.Sprintf(m.text.ScopeExcludeF, strings.Join(ex, ", ")))
	}
	notes = append(notes, fmt.Sprintf(m.text.TrySwitchF, m.targetName(s.target.Toggle())))

	var out []string
	for _, l := range indentWrapped(head, 1, w) {
		out = append(out, clip(l, w))
	}
	out = append(out, "")
	for _, n := range notes {
		for _, l := range indentWrapped(n, 1, w) {
			out = append(out, clip(m.styles.dimmed.Render(l), w))
		}
	}
	return out
}

func (m Model) renderSearchRow(r search.Match, numW, w int, selected bool) string {
	// Paths and lines come from disk: display them, do not obey them.
	rel := termsafe.String(r.Rel)
	if r.Line == 0 {
		text := truncateLeft(rel, w-1)
		if selected {
			return m.styles.selection.Render(padLine(" "+text, w))
		}
		return " " + m.emphasize(text, m.search.query, m.styles.file)
	}
	// The file is named by the heading above; the row is the line
	// number, right-aligned within its file, and the text.
	num := strconv.Itoa(r.Line)
	lead := "   " + strings.Repeat(" ", maxInt(numW-len(num), 0))
	snipW := w - lipgloss.Width(lead) - len(num) - 2
	snippet := searchSnippet(termsafe.String(r.Text), m.search.query, snipW)
	if selected {
		return m.styles.selection.Render(padLine(clip(lead+num+"  "+snippet, w), w))
	}
	return clip(lead+m.styles.dimmed.Render(num)+"  "+m.emphasize(snippet, m.search.query, lipgloss.NewStyle()), w)
}

// renderSearchHeading names the file a group of content matches is in,
// and how many there are.
func (m Model) renderSearchHeading(r search.Match, count, w int) string {
	// Spelled out, so the count does not read as a line number.
	tail := "  " + fmt.Sprintf(m.text.MatchesF, count)
	if count == 1 {
		tail = "  " + m.text.OneMatch
	}
	rel := truncateLeft(termsafe.String(r.Rel), maxInt(w-1-lipgloss.Width(tail), 1))
	return clip(" "+m.styles.dir.Render(rel)+m.styles.dimmed.Render(tail), w)
}

// truncateLeft fits plain text into w columns by cutting from the
// left, so the end of a path — the file name — stays readable.
func truncateLeft(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= w {
		return s
	}
	runes := []rune(s)
	for len(runes) > 0 && lipgloss.Width(string(runes))+1 > w {
		runes = runes[1:]
	}
	return "…" + string(runes)
}

// clip cuts an already styled string to w columns, keeping its escape
// sequences whole. truncate is for plain text.
func clip(s string, w int) string {
	if w <= 0 {
		return ""
	}
	return ansi.Truncate(s, w, "…")
}

// emphasize renders text in base with the first hit of query in the
// accent color.
func (m Model) emphasize(text, query string, base lipgloss.Style) string {
	start, end := search.Find(text, query)
	if start < 0 {
		return base.Render(text)
	}
	return base.Render(text[:start]) + m.styles.accent.Bold(true).Render(text[start:end]) + base.Render(text[end:])
}

// searchSnippet fits a matching line into w columns, keeping the hit
// in view: runs of whitespace collapse to one space, and a line whose
// hit sits far to the right is cut from the left with an ellipsis.
func searchSnippet(line, query string, w int) string {
	if w <= 0 {
		return ""
	}
	line = strings.Join(strings.Fields(line), " ")
	start, _ := search.Find(line, query)
	if start > 0 && lipgloss.Width(line[:start]) > w/2 {
		runes := []rune(line[:start])
		keep := w / 3
		if keep > len(runes) {
			keep = len(runes)
		}
		line = "…" + string(runes[len(runes)-keep:]) + line[start:]
	}
	return truncate(line, w)
}
