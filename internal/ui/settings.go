package ui

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/hidekingerz/mado/internal/config"
	"github.com/hidekingerz/mado/internal/termsafe"
)

// settingsHeaderRows is the title and the blank line above the list.
// Below it come a blank line and the description of the selected
// setting, on as many rows as the longest description needs at this
// width — up to settingsFooterMax — so the list keeps its height as
// the cursor moves (#90).
const (
	settingsHeaderRows = 2
	settingsFooterMax  = 4
)

type settingsEdit int

const (
	editNone    settingsEdit = iota
	editText                 // an inline prompt holds the value
	editCapture              // the next key press is the value
	editPick                 // choosing one of a field's options
)

// settingsUndo is the value a field had before the last change.
type settingsUndo struct {
	field config.Field
	value string
}

// settingsRow is one line of the panel: a table heading or a field.
type settingsRow struct {
	heading string // "[theme]"; "" for a field row
	field   int    // index into settingsState.fields; -1 for a heading
}

// settingsState is the settings panel: every config field listed
// under its table, a cursor on one of them, and an edit in progress.
type settingsState struct {
	open      bool
	fields    []config.Field
	rows      []settingsRow
	cursor    int // index into rows; always a field row
	off       int
	editing   settingsEdit
	input     string // the text prompt's contents
	pick      int    // the option under the picker's cursor
	undo      *settingsUndo
	prevFocus focusArea
}

// openSettings shows the panel over whatever the content pane held,
// search and help included.
func (m *Model) openSettings() {
	if m.settings.open {
		return
	}
	m.closeSearch()
	m.closeLinks()
	m.closeCode()
	m.showHelp = false
	s := &m.settings
	s.open = true
	s.prevFocus = m.focus
	s.editing = editNone
	s.fields = config.Fields()
	s.rows = s.rows[:0]
	table := ""
	for i, f := range s.fields {
		if f.Table != table {
			table = f.Table
			s.rows = append(s.rows, settingsRow{heading: "[" + table + "]", field: -1})
		}
		s.rows = append(s.rows, settingsRow{field: i})
	}
	s.cursor, s.off = 0, 0
	m.moveSettingsCursor(1) // off the first heading, onto the first field
	m.statusMsg = ""
}

// closeSettings hides the panel and returns the focus to where it was.
func (m *Model) closeSettings() {
	if !m.settings.open {
		return
	}
	m.settings.open = false
	m.settings.editing = editNone
	// Why a value was refused is no use once the panel is gone (#85).
	m.statusMsg = ""
	m.restoreFocus(m.settings.prevFocus)
}

// restoreFocus puts the focus back on prev after a panel closes,
// unless that pane is gone: a hidden sidebar hands to the content,
// an empty content pane hands to the sidebar.
func (m *Model) restoreFocus(prev focusArea) {
	m.focus = prev
	if m.focus == focusSidebar && !m.sidebar {
		m.focus = focusContent
	}
	if m.focus == focusContent && len(m.tabs) == 0 && m.sidebar {
		m.focus = focusSidebar
	}
}

// selectedSetting returns the field under the cursor.
func (m *Model) selectedSetting() (config.Field, bool) {
	s := m.settings
	if !s.open || s.cursor < 0 || s.cursor >= len(s.rows) || s.rows[s.cursor].field < 0 {
		return config.Field{}, false
	}
	return s.fields[s.rows[s.cursor].field], true
}

func (m *Model) settingsListHeight() int {
	h := m.contentInnerHeight()
	return maxInt(h-settingsHeaderRows-m.settingsFooterRows(m.contentInnerWidth(), h), 0)
}

// settingsFooterRows is the height of the footer in a pane of w by h:
// the blank line and the rows of the longest description.
func (m *Model) settingsFooterRows(w, h int) int {
	n := 1
	for _, f := range m.settings.fields {
		n = max(n, len(m.settingsFooterLines(f, w)))
	}
	// A short pane is for the list first.
	limit := min(settingsFooterMax, max((h-settingsHeaderRows-1)/3, 1))
	return 1 + min(n, limit)
}

// settingsFooterLines describes f in lines no wider than w: the
// description and the default on one line when they fit, otherwise
// the description wrapped and the default under it.
func (m *Model) settingsFooterLines(f config.Field, w int) []string {
	def := f.Default()
	if def == "" {
		def = m.text.Empty
	}
	desc := m.text.FieldDesc(f.Table, f.Key, f.Desc)
	if one := " " + desc + "  ·  " + m.text.DefaultLabel + def; lipgloss.Width(one) <= w {
		return []string{one}
	}
	return append(indentWrapped(desc, 1, w), indentWrapped(m.text.DefaultLabel+def, 1, w)...)
}

// moveSettingsCursor moves delta field rows, stepping over headings,
// and keeps the cursor on screen.
func (m *Model) moveSettingsCursor(delta int) {
	s := &m.settings
	step := 1
	if delta < 0 {
		step, delta = -1, -delta
	}
	for ; delta > 0; delta-- {
		next := s.cursor
		for {
			next += step
			if next < 0 || next >= len(s.rows) || s.rows[next].field >= 0 {
				break
			}
		}
		if next < 0 || next >= len(s.rows) {
			break
		}
		s.cursor = next
	}
	m.clampSettings()
}

// scrollSettings moves the list without moving the cursor.
func (m *Model) scrollSettings(delta int) {
	s := &m.settings
	s.off += delta
	if max := maxInt(len(s.rows)-m.settingsListHeight(), 0); s.off > max {
		s.off = max
	}
	if s.off < 0 {
		s.off = 0
	}
}

// clampSettings keeps the cursor in range and on screen.
func (m *Model) clampSettings() {
	s := &m.settings
	n := len(s.rows)
	if s.cursor >= n {
		s.cursor = n - 1
	}
	if s.cursor < 0 {
		s.cursor = 0
	}
	h := m.settingsListHeight()
	if max := maxInt(n-h, 0); s.off > max {
		s.off = max
	}
	if s.off < 0 {
		s.off = 0
	}
	if h <= 0 {
		return
	}
	if s.cursor < s.off {
		s.off = s.cursor
	}
	if s.cursor >= s.off+h {
		s.off = s.cursor - h + 1
	}
}

// handleSettingsKey runs the panel's fixed keys. The keys that edit a
// field are dispatched by its kind.
func (m Model) handleSettingsKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	s := &m.settings
	if s.editing == editText {
		return m.handleSettingsTextKey(msg)
	}
	if s.editing == editCapture {
		return m.handleSettingsCaptureKey(msg)
	}
	if s.editing == editPick {
		return m.handleSettingsPickKey(msg)
	}
	if key.Matches(msg, m.keys.Settings) {
		m.closeSettings()
		return m, nil
	}
	switch msg.String() {
	case "esc":
		m.closeSettings()
	case "enter", "space", "left", "right", "backspace":
		return m.editSetting(msg)
	case "u":
		return m.undoSetting()
	default:
		// The panel's own keys above come first; what is left moves
		// through the list like the tree's movement keys do (#89).
		if d := m.listMoveOf(msg).rows(m.settingsListHeight(), len(s.rows)); d != 0 {
			m.moveSettingsCursor(d)
		}
	}
	return m, nil
}

// handleSettingsMouse selects the row under a click and scrolls with
// the wheel. Clicks outside the panel close it and act as they would
// without it.
func (m Model) handleSettingsMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	at := msg.Mouse()
	inSidebar := m.sidebar && at.X < m.sidebarWidth()
	switch msg := msg.(type) {
	case tea.MouseWheelMsg:
		if step, ok := wheelStepOf(msg); ok {
			if inSidebar {
				m.scrollTree(step)
			} else {
				m.scrollSettings(step)
			}
		}
	case tea.MouseClickMsg:
		if msg.Button != tea.MouseLeft {
			return m, nil
		}
		switch {
		case at.Y < tabBarHeight:
			m.closeSettings()
			m.clickTabBar(at.X)
		case inSidebar:
			m.closeSettings()
			m.clickSidebar(at.X, at.Y)
		default:
			row := at.Y - tabBarHeight - 1 - settingsHeaderRows
			idx := m.settings.off + row
			if row >= 0 && row < m.settingsListHeight() && idx < len(m.settings.rows) && m.settings.rows[idx].field >= 0 {
				m.settings.editing = editNone
				m.settings.cursor = idx
			}
		}
	}
	return m, nil
}

// ── rendering ───────────────────────────────────────────────────────

func (m Model) renderSettings(w, h int) string {
	s := m.settings
	rows := make([]string, 0, h)

	title := m.styles.accent.Bold(true).Render(m.text.SettingsTitle)
	where := m.text.NotSavedNoPath
	if m.configPath != "" {
		// The path came from a flag or the environment: show it, do
		// not obey it.
		where = termsafe.String(tildePath(m.configPath))
	}
	// A long path is cut from the left so its file name stays readable.
	where = truncateLeft(where, maxInt(w-1-lipgloss.Width(title)-2, 0))
	gap := maxInt(w-1-lipgloss.Width(title)-lipgloss.Width(where), 1)
	rows = append(rows, clip(" "+title+strings.Repeat(" ", gap)+m.styles.dimmed.Render(where), w))
	rows = append(rows, "")

	keyW := 0
	for _, f := range s.fields {
		if lw := lipgloss.Width(f.Key); lw > keyW {
			keyW = lw
		}
	}
	footerRows := m.settingsFooterRows(w, h)
	listH := maxInt(h-settingsHeaderRows-footerRows, 0)
	for i := 0; i < listH; i++ {
		idx := s.off + i
		if idx >= len(s.rows) {
			rows = append(rows, "")
			continue
		}
		rows = append(rows, m.renderSettingsRow(s.rows[idx], keyW, w, idx == s.cursor))
	}
	if len(rows)+footerRows <= h {
		rows = append(rows, "")
		for _, l := range m.renderSettingsFooter(w, footerRows-1) {
			rows = append(rows, clip(l, w))
		}
	}
	return strings.Join(rows, "\n")
}

// renderSettingsRow lays out one row in w columns: the key, then the
// value — in the accent color when it is not the default, in the
// selection style under the cursor, and as a prompt or a capture
// notice while that field is being edited.
func (m Model) renderSettingsRow(r settingsRow, keyW, w int, selected bool) string {
	if r.field < 0 {
		return clip(m.styles.accent.Bold(true).Render(r.heading), w)
	}
	f := m.settings.fields[r.field]
	// Style paths and chroma names are strings from the config file.
	value := termsafe.String(f.Get(&m.cfg))
	name := " " + f.Key + strings.Repeat(" ", keyW-lipgloss.Width(f.Key)) + "  "
	valueW := maxInt(w-lipgloss.Width(name), 0)
	switch {
	case selected && m.settings.editing == editText:
		// At a pane narrower than the key column even the name does
		// not fit: show as much of it as there is room for and drop
		// the text, rather than let the row escape w.
		if lipgloss.Width(name) >= w {
			return clip(truncate(name, maxInt(w-1, 0)), w)
		}
		text := truncateLeft(termsafe.String(m.settings.input), maxInt(valueW-1, 0))
		return clip(name+text+m.styles.selection.Render(" "), w)
	case selected && m.settings.editing == editPick:
		return clip(name+m.renderSettingsPicker(f, valueW), w)
	case selected && m.settings.editing == editCapture:
		return m.styles.selection.Render(padLine(truncate(name+value+"  "+m.text.PressAKey, w), w))
	case selected:
		return m.styles.selection.Render(padLine(truncate(name+value, w), w))
	case value != f.Default():
		return renderSettingsPlainRow(name, value, w, m.styles.accent)
	default:
		return renderSettingsPlainRow(name, value, w, m.styles.file)
	}
}

// renderSettingsPicker lists f's options in w columns with the one
// under the picker's cursor highlighted. When they do not all fit, it
// shows the highlighted one alone with its place in the list.
func (m Model) renderSettingsPicker(f config.Field, w int) string {
	parts := make([]string, len(f.Options))
	for i, o := range f.Options {
		if i == m.settings.pick {
			parts[i] = m.styles.selection.Render(" " + o + " ")
		} else {
			parts[i] = m.styles.dimmed.Render(" " + o + " ")
		}
	}
	line := strings.Join(parts, " ")
	if lipgloss.Width(line) <= w {
		return line
	}
	one := fmt.Sprintf(" %s  %d/%d", parts[m.settings.pick], m.settings.pick+1, len(f.Options))
	return truncate(one, w)
}

// renderSettingsPlainRow lays out name+value in w columns for a
// non-selected row: value is styled and truncated to what is left
// after name, but when name itself does not fit in w (a long key
// name in a narrow pane) name is truncated instead, so the row never
// exceeds w and wraps onto a second line.
func renderSettingsPlainRow(name, value string, w int, style lipgloss.Style) string {
	if lipgloss.Width(name) > w {
		return truncate(name, w)
	}
	valueW := maxInt(w-lipgloss.Width(name), 0)
	return name + style.Render(truncate(value, valueW))
}

// renderSettingsFooter describes the selected field and its default,
// in w columns. The description is cut short, never the default: a
// clipped default would misreport what "default" means for a long
// description.
// renderSettingsFooter describes the selected setting on at most
// rows lines. One that still does not fit ends in an ellipsis.
func (m Model) renderSettingsFooter(w, rows int) []string {
	f, ok := m.selectedSetting()
	if !ok || rows <= 0 {
		return nil
	}
	lines := m.settingsFooterLines(f, w)
	if len(lines) > rows {
		lines = lines[:rows]
		lines[rows-1] = truncate(lines[rows-1], maxInt(w-1, 0)) + "…"
	}
	for i, l := range lines {
		lines[i] = m.styles.dimmed.Render(l)
	}
	return lines
}

// settingsHint is the status bar's right side while the panel is
// open: what the keys do for the selected field.
func (m Model) settingsHint() string {
	switch m.settings.editing {
	case editText:
		return m.text.HintApply
	case editCapture:
		return m.text.HintCapturing
	case editPick:
		return m.text.HintPick
	}
	tail := m.text.HintClose
	if m.settings.undo != nil {
		tail = m.text.HintUndo + tail
	}
	f, ok := m.selectedSetting()
	if !ok {
		return tail
	}
	switch f.Kind {
	case config.KindBool:
		return m.text.HintToggle + tail
	case config.KindEnum:
		return m.text.HintChoose + tail
	case config.KindKeys:
		return m.text.HintCapture + tail
	default:
		return m.text.HintEdit + tail
	}
}

// ── editing ─────────────────────────────────────────────────────────

// editSetting starts or performs the edit msg asks for on the
// selected field, by its kind.
func (m Model) editSetting(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	f, ok := m.selectedSetting()
	if !ok {
		return m, nil
	}
	cur := f.Get(&m.cfg)
	k := msg.String()
	switch f.Kind {
	case config.KindBool:
		if k == "enter" || k == "space" {
			cmd, _ := m.commitSetting(f, func(c *config.Config) error {
				return f.Set(c, strconv.FormatBool(cur != "true"))
			})
			return m, cmd
		}
	case config.KindEnum:
		if k == "enter" {
			// enter opens a picker rather than changing the value on
			// the spot, so it never applies a change by surprise (#45).
			m.settings.editing = editPick
			m.settings.pick = optionIndex(f.Options, cur)
			return m, nil
		}
		var step int
		switch k {
		case "right":
			step = 1
		case "left":
			step = -1
		default:
			return m, nil
		}
		next := cycleOption(f.Options, cur, step)
		if next == config.CustomOption {
			m.startSettingsText(cur, f.Options)
			return m, nil
		}
		cmd, _ := m.commitSetting(f, func(c *config.Config) error { return f.Set(c, next) })
		return m, cmd
	case config.KindText, config.KindInt, config.KindList:
		if k == "enter" {
			m.startSettingsText(cur, nil)
		}
	case config.KindKeys:
		switch k {
		case "enter":
			m.settings.editing = editCapture
		case "backspace":
			cmd, _ := m.commitSetting(f, f.RemoveLastKey)
			return m, cmd
		}
	}
	return m, nil
}

// cycleOption returns the option step places from cur, wrapping. A
// value that is not an option (a custom style path) counts as the
// custom slot, which is the last option.
func cycleOption(options []string, cur string, step int) string {
	n := len(options)
	return options[((optionIndex(options, cur)+step)%n+n)%n]
}

// optionIndex is cur's place in options; a value that is not one of
// them (a custom style path) is in the custom slot, the last.
func optionIndex(options []string, cur string) int {
	for j, o := range options {
		if o == cur {
			return j
		}
	}
	return len(options) - 1
}

// handleSettingsPickKey moves the picker and applies or drops its
// choice. Nothing changes until enter.
func (m Model) handleSettingsPickKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	s := &m.settings
	f, ok := m.selectedSetting()
	if !ok || len(f.Options) == 0 {
		s.editing = editNone
		return m, nil
	}
	n := len(f.Options)
	mv := m.listMoveOf(msg)
	switch k := msg.String(); {
	case k == "esc":
		s.editing = editNone
		m.statusMsg = ""
	case k == "left" || mv == moveUp:
		s.pick = (s.pick - 1 + n) % n
	case k == "right" || mv == moveDown:
		s.pick = (s.pick + 1) % n
	case k == "enter":
		s.editing = editNone
		cur := f.Get(&m.cfg)
		choice := f.Options[s.pick]
		if choice == config.CustomOption {
			m.startSettingsText(cur, f.Options)
			return m, nil
		}
		if choice == cur {
			return m, nil
		}
		cmd, _ := m.commitSetting(f, func(c *config.Config) error { return f.Set(c, choice) })
		return m, cmd
	}
	return m, nil
}

// undoSetting puts back the value the last change replaced. There is
// one level of undo; undoing is not itself undoable.
func (m Model) undoSetting() (tea.Model, tea.Cmd) {
	u := m.settings.undo
	if u == nil {
		return m, nil
	}
	cmd, ok := m.commitSetting(u.field, func(c *config.Config) error { return u.field.Set(c, u.value) })
	if ok {
		m.settings.undo = nil
	}
	return m, cmd
}

// startSettingsText opens the inline prompt holding value. A value
// that is one of options (a built-in style, not a path) is not worth
// editing, so the prompt starts empty then.
func (m *Model) startSettingsText(value string, options []string) {
	for _, o := range options {
		if o == value {
			value = ""
			break
		}
	}
	m.settings.editing = editText
	m.settings.input = value
}

// handleSettingsTextKey edits the prompt. enter commits, esc cancels;
// every other key edits the text the way the search prompt does.
func (m Model) handleSettingsTextKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	s := &m.settings
	switch msg.String() {
	case "esc":
		// The value that was refused goes with the edit (#85).
		s.editing = editNone
		m.statusMsg = ""
	case "enter":
		f, ok := m.selectedSetting()
		if !ok {
			s.editing = editNone
			return m, nil
		}
		input := s.input
		cmd, ok := m.commitSetting(f, func(c *config.Config) error { return f.Set(c, input) })
		if ok {
			s.editing = editNone
		}
		return m, cmd
	default:
		if next, ok := editPrompt(s.input, msg); ok {
			s.input = next
		}
	}
	return m, nil
}

// handleSettingsCaptureKey binds the pressed key to the selected
// action. Whatever the key is, it is the value — so esc can be bound
// — except ctrl+c, which handleKey turned into quit before this.
func (m Model) handleSettingsCaptureKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	m.settings.editing = editNone
	f, ok := m.selectedSetting()
	if !ok {
		return m, nil
	}
	k := msg.String()
	cmd, _ := m.commitSetting(f, func(c *config.Config) error { return f.AddKey(c, k) })
	return m, cmd
}

// commitSetting applies change to a copy of the config, then puts the
// result on screen and saves it. A rejected change is reported in the
// status bar and nothing else happens. The command, if any, waits on
// a watcher the change started.
func (m *Model) commitSetting(f config.Field, change func(*config.Config) error) (tea.Cmd, bool) {
	next := m.cfg
	prev := f.Get(&m.cfg)
	if err := change(&next); err != nil {
		m.statusMsg = err.Error()
		return nil, false
	}
	m.settings.undo = &settingsUndo{field: f, value: prev}
	m.statusMsg = ""
	cmd := m.applyConfig(next)
	// A change of language changes how tall the footer is.
	m.clampSettings()
	m.saveSetting(f)
	return cmd, true
}

// saveSetting writes the field's current value to the config file.
// Failing to save does not undo the change on screen; the status bar
// says what happened.
func (m *Model) saveSetting(f config.Field) {
	if m.configPath == "" {
		m.statusMsg = m.text.NotSavedNoPath
		return
	}
	if err := config.Update(m.configPath, f.Table, f.Key, f.Value(&m.cfg)); err != nil {
		m.statusMsg = m.text.SaveFailed + err.Error()
	}
}
