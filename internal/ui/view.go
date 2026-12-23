package ui

import (
	"fmt"
	"github.com/charmbracelet/x/ansi"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/hidekingerz/mado/internal/filetree"
	"github.com/hidekingerz/mado/internal/termsafe"
)

const maxTabTitleWidth = 20

// View implements tea.Model. The alternate screen and mouse reporting
// are declared here, on every frame, rather than requested once as
// program options: that is how Bubble Tea v2 is told what state the
// terminal should be in.
func (m Model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

// render draws the whole screen.
func (m Model) render() string {
	if m.width == 0 || m.height == 0 {
		return m.text.Loading
	}
	var b strings.Builder
	b.WriteString(m.renderTabBar())
	b.WriteString("\n")

	var main string
	content := m.renderContent()
	if m.sidebar {
		main = lipgloss.JoinHorizontal(lipgloss.Top, m.renderSidebar(), content)
	} else {
		main = content
	}
	b.WriteString(main)
	b.WriteString("\n")
	b.WriteString(m.renderStatusBar())
	return b.String()
}

// ── tab bar ─────────────────────────────────────────────────────────

// tabLabel returns the printable label for tab i.
func (m Model) tabLabel(i int) string {
	return " " + truncate(m.tabs[i].title, maxTabTitleWidth) + " ✕ "
}

// tabBarLayout is the tab bar as drawn. When the tabs are wider than
// the terminal it shows a run of them that always includes the active
// one, with markers counting the tabs hidden on each side. Drawing and
// mouse hit-testing both use it, so a click lands on the tab under the
// pointer.
type tabBarLayout struct {
	first, last int         // the tabs shown, inclusive
	left, right string      // "‹ 3 " and " 2 ›", or "" when none are hidden
	rightStart  int         // column where the right marker begins
	regions     []tabRegion // screen spans of tabs first..last
}

func (m Model) layoutTabBar() tabBarLayout {
	n := len(m.tabs)
	l := tabBarLayout{last: n - 1}
	if n == 0 {
		return l
	}
	widths := make([]int, n)
	total := 0
	for i := range m.tabs {
		widths[i] = lipgloss.Width(m.tabLabel(i))
		total += widths[i]
	}
	if m.width > 0 && total > m.width {
		avail := m.width - 2*(len(strconv.Itoa(n))+3) // room left by both markers
		// Keep the bar anchored at the first tab while the active one
		// fits from there; otherwise end the run at the active tab and
		// fill what room is left with the tabs on either side.
		l.first, l.last = 0, -1
		used := 0
		for l.last+1 < n && used+widths[l.last+1] <= avail {
			l.last++
			used += widths[l.last]
		}
		if l.last < m.active {
			l.first, l.last, used = m.active, m.active, widths[m.active]
			for l.first > 0 && used+widths[l.first-1] <= avail {
				l.first--
				used += widths[l.first]
			}
			for l.last+1 < n && used+widths[l.last+1] <= avail {
				l.last++
				used += widths[l.last]
			}
		}
		if l.first > 0 {
			l.left = fmt.Sprintf("‹ %d ", l.first)
		}
		if l.last < n-1 {
			l.right = fmt.Sprintf(" %d ›", n-1-l.last)
			l.rightStart = m.width - lipgloss.Width(l.right)
		}
	}
	x := lipgloss.Width(l.left)
	for i := l.first; i <= l.last; i++ {
		w := widths[i]
		l.regions = append(l.regions, tabRegion{index: i, start: x, end: x + w, closeX: x + w - 2})
		x += w
	}
	return l
}

// tabRegions returns the column span of every tab on screen.
func (m Model) tabRegions() []tabRegion {
	return m.layoutTabBar().regions
}

func (m Model) renderTabBar() string {
	if len(m.tabs) == 0 {
		title := m.styles.accent.Bold(true).Render(" mado ") +
			m.styles.dimmed.Render(m.text.Tagline)
		return padLine(title, m.width)
	}
	l := m.layoutTabBar()
	var b strings.Builder
	b.WriteString(m.styles.dimmed.Render(l.left))
	for i := l.first; i <= l.last; i++ {
		label := m.tabLabel(i)
		if i == m.active {
			b.WriteString(m.styles.tabActive.Render(label))
		} else {
			b.WriteString(m.styles.tabInactive.Render(label))
		}
	}
	line := b.String()
	if l.right != "" {
		line = padLine(line, l.rightStart) + m.styles.dimmed.Render(l.right)
	}
	// The active tab alone can be wider than a very narrow terminal.
	return padLine(clip(line, m.width), m.width)
}

// ── sidebar ─────────────────────────────────────────────────────────

func (m Model) renderSidebar() string {
	innerW := m.sidebarWidth() - 2
	innerH := m.treeInnerHeight()

	var rows []string
	for row := 0; row < innerH; row++ {
		idx := m.treeOff + row
		if row == 0 && len(m.items) == 0 {
			// An empty tree says why; the content pane has the keys.
			text := truncate(" "+m.emptyTreeTitle(), innerW)
			rows = append(rows, m.styles.dimmed.Render(text+strings.Repeat(" ", innerW-lipgloss.Width(text))))
			continue
		}
		if idx >= len(m.items) {
			rows = append(rows, strings.Repeat(" ", innerW))
			continue
		}
		it := m.items[idx]
		if it.Empty {
			// Under an expanded directory with nothing to show (#79).
			note := m.text.DirNoMarkdown
			if m.treeOpts.ShowAllFiles {
				note = m.text.DirEmpty
			}
			text := truncate(strings.Repeat("  ", it.Depth)+note, innerW)
			text += strings.Repeat(" ", innerW-lipgloss.Width(text))
			if idx == m.cursor && m.focus == focusSidebar && !m.panelOpen() {
				text = m.styles.selection.Render(text)
			} else {
				text = m.styles.dimmed.Render(text)
			}
			rows = append(rows, text)
			continue
		}
		icon := "•"
		if it.Node.IsDir {
			if it.Node.Expanded {
				icon = "▾"
			} else {
				icon = "▸"
			}
		}
		// A file name is chosen by whoever created the file, so it
		// gets the same treatment as file contents.
		name := termsafe.String(it.Node.Name)
		if it.Node.IsDir {
			name += "/"
		}
		text := strings.Repeat("  ", it.Depth) + icon + " " + name
		text = truncate(text, innerW)
		text += strings.Repeat(" ", innerW-lipgloss.Width(text))

		switch {
		case idx == m.cursor && m.focus == focusSidebar && !m.panelOpen():
			text = m.styles.selection.Render(text)
		case idx == m.cursor:
			text = m.styles.cursor.Render(text)
		case it.Node.IsDir:
			text = m.styles.dir.Render(text)
		case hasBinaryExt(it.Node.Path):
			text = m.styles.dimmed.Render(text)
		default:
			text = m.styles.file.Render(text)
		}
		rows = append(rows, text)
	}

	borderColor := m.cfg.Theme.BorderColor
	if m.focus == focusSidebar && !m.panelOpen() {
		borderColor = m.cfg.Theme.AccentColor
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(borderColor)).
		Width(innerW + 2). // Lip Gloss v2 sizes include the border
		Height(innerH + 2).
		Render(strings.Join(rows, "\n"))
}

// ── content ─────────────────────────────────────────────────────────

// panelOpen reports whether a panel covers the content pane and has the
// keyboard.
func (m Model) panelOpen() bool {
	return m.search.open || m.links.open || m.code.open || m.settings.open
}

func (m Model) renderContent() string {
	innerW := m.contentInnerWidth()
	innerH := m.contentInnerHeight()

	var body string
	switch {
	case m.settings.open:
		body = m.renderSettings(innerW, innerH)
	case m.search.open:
		body = m.renderSearch(innerW, innerH)
	case m.links.open:
		body = m.renderLinks(innerW, innerH)
	case m.code.open:
		body = m.renderCode(innerW, innerH)
	case m.showHelp:
		body = m.renderHelp(innerW, innerH)
	case len(m.tabs) == 0:
		body = m.renderWelcome(innerW, innerH)
	default:
		body = m.tabs[m.active].vp.View()
	}

	borderColor := m.cfg.Theme.BorderColor
	if m.focus == focusContent || m.panelOpen() {
		borderColor = m.cfg.Theme.AccentColor
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(borderColor)).
		Width(innerW + 2). // Lip Gloss v2 sizes include the border
		Height(innerH + 2).
		Render(body)
}

func (m Model) renderWelcome(w, h int) string {
	var text string
	var keys [][2]string
	if len(m.items) == 0 {
		// Nothing in the sidebar to select: say why, and offer the
		// filters that would show more (#44).
		text = m.emptyTreeTitle()
		if !m.treeOpts.ShowAllFiles {
			keys = append(keys, [2]string{m.keys.ToggleAllFiles.Help().Key, m.text.ShowAllFiles})
		}
		if !m.treeOpts.ShowHidden {
			keys = append(keys, [2]string{m.keys.ToggleHidden.Help().Key, m.text.ShowDotfiles})
		}
	} else {
		text = m.text.Welcome
		keys = [][2]string{
			{m.keys.Search.Help().Key, m.keys.Search.Help().Desc},
			{m.keys.SearchContent.Help().Key, m.keys.SearchContent.Help().Desc},
		}
	}
	keys = append(keys, [2]string{m.keys.Help.Help().Key, m.text.Help})
	keyW := 0
	for _, k := range keys {
		keyW = maxInt(keyW, lipgloss.Width(k[0]))
	}
	var b strings.Builder
	for _, k := range keys {
		b.WriteString("\n" + m.styles.accent.Render(padLine(k[0], keyW)) + "  " + m.styles.dimmed.Render(k[1]))
	}
	keyBlock := lipgloss.NewStyle().Align(lipgloss.Left).Render(strings.TrimPrefix(b.String(), "\n"))
	msg := m.styles.accent.Bold(true).Render("mado") + "\n\n" +
		m.styles.dimmed.Render(text) + "\n\n" + keyBlock
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, msg)
}

// emptyTreeTitle says why the sidebar has no rows, from the filters
// that are on.
func (m Model) emptyTreeTitle() string {
	switch {
	case !m.treeOpts.ShowAllFiles:
		return m.text.EmptyNoMarkdown
	case !m.treeOpts.ShowHidden:
		return m.text.EmptyNoFiles
	default:
		return m.text.EmptyNothing
	}
}

// helpLines lays out the help overlay as lines no wider than w: the
// keys in groups by what they act on, so one can be found without
// reading the list from the top (#92). Where there is room, a group's
// name stands to the left of its first key and the help is no taller
// than the keys; in a narrow pane the name gets a row of its own.
func (m Model) helpLines(w int) []string {
	k := m.keys
	groups := []struct {
		title string
		keys  []key.Binding
	}{
		{m.text.HelpMove, []key.Binding{k.Up, k.Down, k.HalfPageDown, k.HalfPageUp, k.Top, k.Bottom, k.Open, k.Back}},
		{m.text.HelpTabs, []key.Binding{k.NextTab, k.PrevTab, k.CloseTab}},
		{m.text.HelpView, []key.Binding{k.ToggleMode, k.ToggleLineNums, k.ToggleSidebar, k.Reload}},
		{m.text.HelpFiles, []key.Binding{k.ToggleAllFiles, k.ToggleHidden, k.Search, k.SearchContent, k.Links, k.CopyPath, k.CopyCode}},
		{m.text.HelpOther, []key.Binding{k.Settings, k.Help, k.Quit}},
	}
	titleW, keyW, descW := 0, 0, 0
	for _, g := range groups {
		titleW = max(titleW, lipgloss.Width(g.title))
		for _, b := range g.keys {
			keyW = max(keyW, lipgloss.Width(b.Help().Key))
			descW = max(descW, lipgloss.Width(b.Help().Desc))
		}
	}
	// The column of group names, when every description still fits
	// beside its key with that column in front.
	indent := strings.Repeat(" ", 2)
	beside := titleW+2+keyW+2+descW <= w
	if beside {
		indent = strings.Repeat(" ", titleW+2)
	}
	heading := lipgloss.NewStyle().Bold(true)

	lines := []string{ansi.Truncate(m.styles.accent.Bold(true).Render(m.text.HelpTitle), w, "…")}
	if beside {
		lines = append(lines, "")
	}
	// A description that does not fit beside its key goes on its own
	// lines, indented under the key, rather than wrapping from the
	// pane's left edge (#74).
	descCol := len(indent) + keyW + 2
	for _, g := range groups {
		lead := indent
		if beside {
			lead = heading.Render(g.title) + strings.Repeat(" ", len(indent)-lipgloss.Width(g.title))
		} else {
			lines = append(lines, "", ansi.Truncate(heading.Render(g.title), w, "…"))
		}
		for _, b := range g.keys {
			name, desc := b.Help().Key, b.Help().Desc
			label := m.styles.accent.Render(name)
			if lipgloss.Width(desc) > w-descCol {
				lines = append(lines, ansi.Truncate(lead+label, w, "…"))
				lines = append(lines, indentWrapped(desc, len(indent)+2, w)...)
			} else {
				pad := strings.Repeat(" ", keyW-lipgloss.Width(name))
				lines = append(lines, lead+label+pad+"  "+desc)
			}
			lead = indent
		}
	}
	for _, para := range []string{m.text.HelpSearch, m.text.HelpMouse} {
		lines = append(lines, "")
		for _, l := range indentWrapped(para, 0, w) {
			lines = append(lines, m.styles.dimmed.Render(l))
		}
	}
	return lines
}

// indentWrapped wraps text to fit width w after an indent of the given
// number of columns, and indents every resulting line. Lines already in
// text stay separate.
func indentWrapped(text string, indent, w int) []string {
	pad := strings.Repeat(" ", indent)
	var out []string
	for _, l := range strings.Split(text, "\n") {
		for _, wl := range strings.Split(ansi.Wrap(l, max(1, w-indent), ""), "\n") {
			out = append(out, pad+wl)
		}
	}
	return out
}

func (m Model) renderHelp(w, h int) string {
	lines := m.helpLines(w)
	place := lipgloss.Center
	if len(lines) > h {
		// Taller than the pane: show the window helpScroll points at,
		// top-aligned so the block does not shift as it scrolls, with a
		// row at the bottom saying that the help goes on and which key
		// scrolls it (#73).
		more := ansi.Truncate(fmt.Sprintf(m.text.HelpMoreF, m.keys.Down.Help().Key), w, "…")
		end := ansi.Truncate(fmt.Sprintf(m.text.HelpEndF, m.keys.Up.Help().Key), w, "…")
		body := h - 1
		top := clampHelpScroll(m.helpScroll, len(lines), body)
		cue := more
		if top+body >= len(lines) {
			cue = end
		}
		// The block is as wide as its widest row anywhere, not only
		// among the rows on screen, or it would move sideways when a
		// longer row scrolled in (#92). That takes both cues too.
		lines = append(lines, more, end)
		blockW := 0
		for _, l := range lines {
			blockW = max(blockW, lipgloss.Width(l))
		}
		lines = append(lines[top:top+body:top+body], padLine(m.styles.dimmed.Render(cue), blockW))
		place = lipgloss.Top
	}
	// Place centers each line of a multi-line string on its own, which
	// would scatter the key column; padding every line to the block's
	// width first makes the block move as one.
	block := lipgloss.NewStyle().Align(lipgloss.Left).Render(strings.Join(lines, "\n"))
	return lipgloss.Place(w, h, lipgloss.Center, place, block)
}

func clampHelpScroll(top, lines, h int) int {
	return max(0, min(top, lines-h))
}

// ── status bar ──────────────────────────────────────────────────────

func (m Model) renderStatusBar() string {
	// The bar is built from three parts: tags on the left that always
	// stay, a path that is the first thing to give way when the pane is
	// narrow, and details after it (scroll percent, errors) that should
	// outlast the path (#42).
	// The [MODE] tags are identifiers and stay English in every
	// language; see package i18n.
	prefix := " "
	if m.watcher != nil {
		prefix += "[WATCH] "
	}
	// What a and . have switched on: it decides what the tree lists
	// and what a search looks through, and nothing else shows it (#88).
	if m.treeOpts.ShowAllFiles {
		prefix += "[ALL] "
	}
	if m.treeOpts.ShowHidden {
		prefix += "[DOTFILES] "
	}
	var path, suffix string
	if m.settings.open {
		prefix += "[SETTINGS]  "
		// The panel's title row names the config file (#82); the bar
		// has room for the reason a change was rejected or not saved.
		switch {
		case m.warning() != "":
			suffix = "⚠ " + m.warning()
		case m.configPath == "":
			suffix = m.text.NotSaved
		}
	} else {
		if m.search.open {
			// The match count is in the panel's header row already.
			prefix += "[SEARCH " + strings.ToUpper(m.search.target.String()) + "]  "
			path = tildePath(m.root.Path)
		} else if t := m.activeTab(); t != nil && m.links.open {
			prefix += "[LINKS]  "
			path = m.displayPath(t.path)
		} else if t := m.activeTab(); t != nil && m.code.open {
			prefix += "[CODE]  "
			path = m.displayPath(t.path)
		} else if t := m.activeTab(); t != nil {
			label := m.mode.String()
			if !filetree.IsMarkdown(t.path) {
				// Plain text is shown as is in either mode.
				label = "TEXT"
			}
			prefix += "[" + label + "]  "
			path = m.displayPath(t.path)
			suffix = fmt.Sprintf("  %3.0f%%", t.vp.ScrollPercent()*100)
			if t.renderErr != "" {
				suffix += "  " + fmt.Sprintf(m.text.RenderErrorF, t.renderErr)
			}
		} else {
			path = tildePath(m.root.Path)
		}
		if w := m.warning(); w != "" {
			suffix += "  ⚠ " + w
		}
		if m.notice != "" {
			suffix += "  " + m.notice
		}
	}
	// path and suffix carry names from disk and error messages.
	path = termsafe.String(path)
	suffix = termsafe.String(suffix)
	// The right side, in the forms it can take from most to least
	// room. A panel's hint says how to use what is on screen and stays
	// whole; the help and quit hints are the same on every screen, so
	// they give way — quit first — before the file's name does (#90).
	// The code panel's hint does give way to the confirmation of a copy,
	// the only sign that one happened.
	help := m.keys.Help.Help().Key + " " + m.text.BarHelp
	rights := []string{help + " │ " + m.keys.Quit.Help().Key + " " + m.text.BarQuit + " ", help + " ", ""}
	if m.search.open {
		rights = []string{fmt.Sprintf(m.text.SearchBarHintF, m.targetName(m.search.target.Toggle()))}
	}
	if m.links.open {
		rights = []string{m.text.LinksBarHint}
	}
	if m.code.open {
		rights = []string{m.text.CodeBarHint}
		if m.notice != "" {
			rights = append(rights, "")
		}
	}
	if m.settings.open {
		rights = []string{m.settingsHint()}
	}
	// What the left side should still show: the tags, the name at the
	// end of the path, and what follows the path.
	name := path
	if b := baseName(path); b != path {
		name = "…" + b
	}
	need := lipgloss.Width(prefix) + lipgloss.Width(name) + lipgloss.Width(suffix)
	right := rights[len(rights)-1]
	for _, r := range rights {
		if need+1+lipgloss.Width(r) <= m.width {
			right = r
			break
		}
	}

	room := m.width - lipgloss.Width(right) - 1 - lipgloss.Width(prefix) - lipgloss.Width(suffix)
	if lipgloss.Width(path) > room {
		// Keep the end of the path: the file name says more than the
		// directories above it.
		path = truncateLeft(path, maxInt(room, 0))
	}
	left := prefix + path + suffix
	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		left = truncate(left, maxInt(m.width-lipgloss.Width(right)-1, 0))
		gap = m.width - lipgloss.Width(left) - lipgloss.Width(right)
	}
	if gap < 1 {
		// left alone (or emptied) still does not leave room: the right
		// side itself is wider than the pane, which the settings hint
		// can be in a narrow terminal. Cut it too, rather than overflow.
		right = truncate(right, maxInt(m.width-lipgloss.Width(left)-1, 0))
		gap = maxInt(m.width-lipgloss.Width(left)-lipgloss.Width(right), 1)
	}
	line := left + strings.Repeat(" ", gap) + right
	return m.styles.status.Render(padLine(line, m.width))
}

// warning is what the status bar warns about: the last action if it
// went wrong, otherwise watching being off although it was asked for.
func (m Model) warning() string {
	if m.statusMsg != "" {
		return m.statusMsg
	}
	if m.watchErr != "" {
		return m.text.WatchDisabled + m.watchErr
	}
	return ""
}

// displayPath names a file relative to the root when it sits under it,
// and with ~ for the home directory otherwise.
func (m Model) displayPath(p string) string {
	if rel, err := filepath.Rel(m.root.Path, p); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return rel
	}
	return tildePath(p)
}

// tildePath replaces a leading home directory with ~.
func tildePath(p string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return p
	}
	if p == home {
		return "~"
	}
	if strings.HasPrefix(p, home+string(filepath.Separator)) {
		return "~" + p[len(home):]
	}
	return p
}

func padLine(s string, w int) string {
	if gap := w - lipgloss.Width(s); gap > 0 {
		return s + strings.Repeat(" ", gap)
	}
	return s
}
