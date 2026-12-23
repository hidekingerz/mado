package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

const codeDoc = "# Notes\n\nIntro.\n\n```sh\nbrew install mado\n\n$ mado --watch TASKS.md\n```\n\n## Release\n\n```\ngh workflow run release.yml\n```\n\n    indented one\n    indented two\n"

func TestCollectCodeListsFencedAndIndentedBlocks(t *testing.T) {
	got := collectCode(codeDoc)
	want := []codeBlock{
		{lang: "sh", heading: "Notes", line: 6, lines: []string{"brew install mado", "", "$ mado --watch TASKS.md"}},
		{lang: "", heading: "Release", line: 14, lines: []string{"gh workflow run release.yml"}},
		{lang: "", heading: "Release", line: 17, lines: []string{"indented one", "indented two"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("collectCode =\n%#v\nwant\n%#v", got, want)
	}
}

func TestCollectCodeBeforeAnyHeadingHasNone(t *testing.T) {
	got := collectCode("```sh\nls\n```\n")
	if len(got) != 1 || got[0].heading != "" || got[0].line != 2 {
		t.Errorf("collectCode = %#v, want one block at line 2 with no heading", got)
	}
}

func TestCollectCodeInACRLFFile(t *testing.T) {
	// As tab.raw holds it: termsafe has written each \r as ^M.
	got := collectCode("# A^M\n^M\n```sh^M\nls -l^M\n```^M\n")
	if len(got) != 1 || !reflect.DeepEqual(got[0].lines, []string{"ls -l"}) || got[0].lang != "sh" {
		t.Errorf("collectCode = %#v, want one sh block holding \"ls -l\"", got)
	}
}

func TestCollectCodeInsideAListAndAQuote(t *testing.T) {
	got := collectCode("- step\n\n  ```sh\n  make build\n  ```\n\n> ```sh\n> make test\n> ```\n")
	if len(got) != 2 || got[0].lines[0] != "make build" || got[1].lines[0] != "make test" {
		t.Errorf("collectCode = %#v, want \"make build\" and \"make test\" without their containers' markers", got)
	}
}

func TestCollectCodeSkipsEmptyBlocks(t *testing.T) {
	if got := collectCode("```sh\n```\n\n```\n\n   \n```\n"); len(got) != 0 {
		t.Errorf("collectCode = %#v, want nothing for blocks with nothing to copy", got)
	}
}

func TestCollectCodeTakesAnUnclosedFenceToTheEnd(t *testing.T) {
	got := collectCode("```sh\none\ntwo\n")
	if len(got) != 1 || !reflect.DeepEqual(got[0].lines, []string{"one", "two"}) {
		t.Errorf("collectCode = %#v, want the lines up to the end of the file", got)
	}
}

func TestWholeFileIsOneBlock(t *testing.T) {
	got := wholeFile("#!/bin/sh\n\necho hi\n", "run.sh")
	want := []codeBlock{{heading: "run.sh", line: 1, lines: []string{"#!/bin/sh", "", "echo hi"}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("wholeFile = %#v, want %#v", got, want)
	}
	if got := wholeFile("\n  \n", "empty.txt"); len(got) != 0 {
		t.Errorf("wholeFile of blank lines = %#v, want nothing", got)
	}
}

func TestCodeRowsSkipBlankLines(t *testing.T) {
	rows := codeRows(collectCode(codeDoc))
	want := []codeRow{{0, -1}, {0, 0}, {0, 2}, {1, -1}, {1, 0}, {2, -1}, {2, 0}, {2, 1}}
	if !reflect.DeepEqual(rows, want) {
		t.Errorf("codeRows = %v, want %v", rows, want)
	}
}

func TestBlockTextIsTheBlockAsWritten(t *testing.T) {
	b := codeBlock{lines: []string{"  a", "", "$ b", "", ""}}
	if got := blockText(b); got != "  a\n\n$ b" {
		t.Errorf("blockText = %q, want the lines as written, without the blank lines at the end or a final newline", got)
	}
}

func TestLineTextIsReadyToPaste(t *testing.T) {
	for in, want := range map[string]string{
		"  git status  ": "git status",
		"$ git status":   "git status",
		"\t$ make  -j4":  "make  -j4",
		"$HOME/bin/tool": "$HOME/bin/tool", // a variable, not a prompt
		"echo $ 1":       "echo $ 1",
	} {
		if got := lineText(in); got != want {
			t.Errorf("lineText(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCopiedTextCarriesNoControlCharacters(t *testing.T) {
	// Defence in depth: tab.raw is already termsafe, but nothing that
	// reaches the clipboard may hold a control character.
	if got := lineText("ls\x1b[201~; rm -rf x\r"); strings.ContainsAny(got, "\x1b\r") {
		t.Errorf("lineText kept a control character: %q", got)
	}
	if got := blockText(codeBlock{lines: []string{"a\x1bb", "c\td"}}); got != "ab\nc\td" {
		t.Errorf("blockText = %q, want the escape dropped and the tab kept", got)
	}
}

func TestCollectCodeTakesTheFirstWordOfTheInfoString(t *testing.T) {
	for info, want := range map[string]string{"sh\tfoo": "sh", "sh foo": "sh", "sh": "sh", "": ""} {
		got := collectCode("```" + info + "\nls\n```\n")
		if len(got) != 1 || got[0].lang != want {
			t.Errorf("info string %q: collectCode = %#v, want one block with lang %q", info, got, want)
		}
	}
}

func TestWholeFileInACRLFFile(t *testing.T) {
	// As tab.raw holds it: termsafe has written each \r as ^M.
	got := wholeFile("a^M\nb^M\n^M", "x.sh")
	if len(got) != 1 || !reflect.DeepEqual(got[0].lines, []string{"a", "b"}) {
		t.Errorf("wholeFile = %#v, want one block holding \"a\" and \"b\"", got)
	}
}

func codeModel(t *testing.T) (Model, *[]string) {
	t.Helper()
	copied := stubClipboard(t)
	m := testModel(t, map[string]string{"notes.md": codeDoc, "plain.md": "# No code here\n", "run.sh": "#!/bin/sh\necho hi\n"}, "notes.md")
	return m, copied
}

// runCopy checks that a copy returned a command. The stubbed clipboard
// has recorded the text by then; without the command, the real one
// would never be written.
func runCopy(t *testing.T, cmd tea.Cmd) {
	t.Helper()
	if cmd == nil {
		t.Fatal("the copy returned no command; nothing would reach the clipboard")
	}
}

func codeKey() tea.KeyMsg { return keyRune('c') }
func down() tea.KeyMsg    { return tea.KeyPressMsg{Code: tea.KeyDown} }

func TestCodeKeyOpensThePanel(t *testing.T) {
	m, _ := codeModel(t)
	m = update(t, m, codeKey())
	if !m.code.open {
		t.Fatal("c should open the code panel")
	}
	s := screen(m)
	for _, want := range []string{"Code", "3 blocks", "sh · Notes", "brew install mado", "Release", "indented two", "[CODE]", "enter copy"} {
		if !strings.Contains(s, want) {
			t.Errorf("screen lacks %q:\n%s", want, s)
		}
	}
}

func TestCodeEnterOnAHeadingCopiesTheBlock(t *testing.T) {
	m, copied := codeModel(t)
	m = update(t, m, codeKey())
	m, cmd := updateCmd(t, m, enter())
	runCopy(t, cmd)
	if want := []string{"brew install mado\n\n$ mado --watch TASKS.md"}; !reflect.DeepEqual(*copied, want) {
		t.Errorf("copied = %q, want %q", *copied, want)
	}
	if !m.code.open {
		t.Error("the panel should stay open after a copy")
	}
	if bar := ansi.Strip(m.renderStatusBar()); !strings.Contains(bar, "✓ copied 3 lines") {
		t.Errorf("status bar = %q, want it to confirm 3 lines", bar)
	}
}

func TestCodeEnterOnALineCopiesThatLine(t *testing.T) {
	m, copied := codeModel(t)
	m = update(t, m, codeKey())
	m = update(t, m, down()) // brew install mado
	m = update(t, m, down()) // $ mado --watch TASKS.md (the blank line is not a row)
	m, cmd := updateCmd(t, m, enter())
	runCopy(t, cmd)
	if want := []string{"mado --watch TASKS.md"}; !reflect.DeepEqual(*copied, want) {
		t.Errorf("copied = %q, want %q", *copied, want)
	}
	if bar := ansi.Strip(m.renderStatusBar()); !strings.Contains(bar, "✓ copied 1 line") {
		t.Errorf("status bar = %q, want it to confirm 1 line", bar)
	}
}

func TestCodePanelClosesAndRemembersItsRow(t *testing.T) {
	for name, closeKey := range map[string]tea.KeyMsg{"esc": esc(), "c": codeKey(), "h": keyRune('h')} {
		m, _ := codeModel(t)
		m = update(t, m, codeKey())
		m = update(t, m, down())
		m = update(t, m, closeKey)
		if m.code.open || m.focus != focusContent {
			t.Errorf("%s: open = %v, focus = %v; want the panel closed and the focus back on the file", name, m.code.open, m.focus)
		}
		m = update(t, m, codeKey())
		if m.code.cursor != 1 {
			t.Errorf("%s: reopened on row %d, want row 1 where it was left", name, m.code.cursor)
		}
	}
}

func TestCodeWithNothingToListSaysSoWithoutAPanel(t *testing.T) {
	m, _ := codeModel(t)
	m.openFile(filepath.Join(m.root.Path, "plain.md"))
	m = update(t, m, codeKey())
	if m.code.open || !strings.Contains(ansi.Strip(m.renderStatusBar()), "no code blocks in this file") {
		t.Errorf("open = %v, bar = %q; want no panel and the reason", m.code.open, ansi.Strip(m.renderStatusBar()))
	}
}

func TestCodePanelListsATextFileAsOneBlock(t *testing.T) {
	m, copied := codeModel(t)
	m.openFile(filepath.Join(m.root.Path, "run.sh"))
	m = update(t, m, codeKey())
	if !m.code.open || !strings.Contains(screen(m), "run.sh") {
		t.Fatalf("a text file should be listed under its name:\n%s", screen(m))
	}
	m = update(t, m, down())
	m = update(t, m, down())
	_, cmd := updateCmd(t, m, enter())
	runCopy(t, cmd)
	if want := []string{"echo hi"}; !reflect.DeepEqual(*copied, want) {
		t.Errorf("copied = %q, want %q", *copied, want)
	}
}

func TestCodePanelMovesWithTheListKeys(t *testing.T) {
	m, _ := codeModel(t)
	m = update(t, m, codeKey())
	m = update(t, m, keyRune('G'))
	if m.code.cursor != len(m.code.rows)-1 {
		t.Errorf("G: row %d, want the last row", m.code.cursor)
	}
	m = update(t, m, keyRune('g'))
	m = update(t, m, keyRune('j'))
	if m.code.cursor != 1 {
		t.Errorf("g then j: row %d, want row 1", m.code.cursor)
	}
}

func TestCodePanelClickCopiesTheRow(t *testing.T) {
	m, copied := codeModel(t)
	m = update(t, m, codeKey())
	// Rows start under the tab bar, the pane's border and the header.
	y := tabBarHeight + 1 + codeHeaderRows + 1 // the first line row
	m, cmd := updateCmd(t, m, tea.MouseClickMsg{X: m.sidebarWidth() + 3, Y: y, Button: tea.MouseLeft})
	runCopy(t, cmd)
	if want := []string{"brew install mado"}; !reflect.DeepEqual(*copied, want) {
		t.Errorf("copied = %q, want %q", *copied, want)
	}
}

func TestCodePanelFollowsTheFileOnReload(t *testing.T) {
	m, _ := codeModel(t)
	path := filepath.Join(m.root.Path, "notes.md")
	m = update(t, m, codeKey())
	m = update(t, m, keyRune('G'))
	os.WriteFile(path, []byte("```sh\nonly\n```\n"), 0o644)
	m.reload() // what the watcher calls; r is not a key of the panel
	if !m.code.open || len(m.code.rows) != 2 || m.code.cursor != 1 {
		t.Errorf("after the file shrank: open = %v, rows = %d, cursor = %d; want the panel on the last of 2 rows", m.code.open, len(m.code.rows), m.code.cursor)
	}
	os.WriteFile(path, []byte("no code now\n"), 0o644)
	m.reload()
	if m.code.open {
		t.Error("a file left without code should close the panel")
	}
}

func TestCodePanelRowsFitThePane(t *testing.T) {
	copied := stubClipboard(t)
	long := "echo " + strings.Repeat("日本語 ", 40) + "\tend"
	m := testModel(t, map[string]string{"a.md": "```sh\n" + long + "\n```\n"}, "a.md")
	m = update(t, m, tea.WindowSizeMsg{Width: 60, Height: 20})
	m = update(t, m, codeKey())
	rowsFit := func(when string) {
		t.Helper()
		w := m.contentInnerWidth()
		for _, l := range strings.Split(m.renderCode(w, m.contentInnerHeight()), "\n") {
			if lw := lipgloss.Width(l); lw > w {
				t.Errorf("%s: a row is %d wide in a pane of %d: %q", when, lw, w, ansi.Strip(l))
			}
		}
	}
	rowsFit("long row not selected")
	m = update(t, m, down())
	rowsFit("long row selected")
	_, cmd := updateCmd(t, m, enter())
	runCopy(t, cmd)
	if want := []string{long}; !reflect.DeepEqual(*copied, want) {
		t.Errorf("copied = %q, want the whole line", *copied)
	}
}

func TestJapaneseCodePanel(t *testing.T) {
	stubClipboard(t)
	m := japaneseModel(t, map[string]string{"a.md": codeDoc}, "a.md")
	m = update(t, m, codeKey())
	m, _ = updateCmd(t, m, enter())
	s := screen(m)
	for _, want := range []string{"コード", "3 件", "[CODE]", "3 行コピーしました"} {
		if !strings.Contains(s, want) {
			t.Errorf("screen lacks %q:\n%s", want, s)
		}
	}
}

func TestRemoteOpenClosesTheCodePanel(t *testing.T) {
	m, _ := codeModel(t)
	m, srv := serveModel(t, m)
	notes := m.activeTab()
	m = update(t, m, codeKey())
	m = update(t, m, down())
	m, err := sendRemote(t, m, srv, "open", filepath.Join(m.root.Path, "run.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if m.code.open {
		t.Error("a remotely opened file should replace the code panel")
	}
	// By then the other file's tab is the active one.
	if got := m.activeTab(); notes.codeCursor != 1 || got == notes || got.codeCursor != 0 {
		t.Errorf("rows kept: %d for the listed file, %d for the opened one; want 1 and 0", notes.codeCursor, got.codeCursor)
	}
	m, err = sendRemote(t, m, srv, "focus", notes.path)
	if err != nil {
		t.Fatal(err)
	}
	m = update(t, m, codeKey())
	if m, err = sendRemote(t, m, srv, "focus", filepath.Join(m.root.Path, "run.sh")); err != nil {
		t.Fatal(err)
	}
	if m.code.open {
		t.Error("focusing another file remotely should close the code panel")
	}
}

func TestSettingsCloseTheCodePanel(t *testing.T) {
	m, _ := codeModel(t)
	m = update(t, m, codeKey())
	m.openSettings()
	if m.code.open || !m.settings.open {
		t.Errorf("code = %v, settings = %v; want the settings in place of the code panel", m.code.open, m.settings.open)
	}
}

func TestCodePanelReopensOnARowThatExists(t *testing.T) {
	m, _ := codeModel(t)
	m = update(t, m, codeKey())
	m = update(t, m, keyRune('G'))
	m = update(t, m, esc())
	os.WriteFile(filepath.Join(m.root.Path, "notes.md"), []byte("```sh\nonly\n```\n"), 0o644)
	m.reload()
	m = update(t, m, codeKey())
	if len(m.code.rows) != 2 || m.code.cursor != 1 {
		t.Errorf("rows = %d, cursor = %d; want the last of 2 rows", len(m.code.rows), m.code.cursor)
	}
}

func TestCodePanelKeepsTheCursorInView(t *testing.T) {
	stubClipboard(t)
	m := testModel(t, map[string]string{"a.md": "```\n" + strings.Repeat("line\n", 100) + "```\n"}, "a.md")
	inView := func(when string) {
		t.Helper()
		if c, off, h := m.code.cursor, m.code.off, m.codeListHeight(); c != 100 || c < off || c >= off+h {
			t.Errorf("%s: cursor = %d, off = %d, height = %d; want row 100 on screen", when, c, off, h)
		}
	}
	m = update(t, m, codeKey())
	m = update(t, m, keyRune('G'))
	inView("after G")
	m = update(t, m, esc())
	m = update(t, m, codeKey())
	inView("reopened")
	m = update(t, m, tea.WindowSizeMsg{Width: 80, Height: 12})
	inView("in a shorter window")
}

func TestCodePanelClickOutsideTheRowsCopiesNothing(t *testing.T) {
	copied := stubClipboard(t)
	m := testModel(t, map[string]string{"a.md": "```\n" + strings.Repeat("line\n", 100) + "```\n"}, "a.md")
	m = update(t, m, codeKey())
	for _, y := range []int{tabBarHeight, tabBarHeight + 1, m.height - 2, m.height - 1} { // borders, title, status bar
		m = update(t, m, tea.MouseClickMsg{X: m.sidebarWidth() + 3, Y: y, Button: tea.MouseLeft})
	}
	if len(*copied) != 0 || !m.code.open {
		t.Errorf("copied = %q, open = %v; want nothing copied from outside the rows", *copied, m.code.open)
	}
}

func TestCodePanelHeadings(t *testing.T) {
	stubClipboard(t)
	m := testModel(t, map[string]string{"a.md": "```sh\none\n```\n\n```\ntwo\n```\n\n# Top\n\n```\nthree\n```\n"}, "a.md")
	m = update(t, m, codeKey())
	var got []string
	for _, l := range strings.Split(ansi.Strip(m.renderCode(40, 8)), "\n") {
		got = append(got, strings.TrimRight(l, " "))
	}
	want := []string{" Code  3 blocks", "", " sh · line 2", "   one", " line 6", "   two", " Top", "   three"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("rows = %q, want %q", got, want)
	}
}

func TestCodePanelDrawsAVeryLongLine(t *testing.T) {
	// A minified file is one line: cutting it must not take time that
	// grows with the square of its length.
	stubClipboard(t)
	m := testModel(t, map[string]string{"a.json": "{}"}, "a.json")
	m.activeTab().raw = strings.Repeat("x", 1<<20) // set here: rendering the file itself is slow
	m.openCode()
	done := make(chan string, 1)
	go func() { done <- m.renderCode(40, 4) }()
	select {
	case s := <-done:
		if !strings.Contains(ansi.Strip(s), "xxx…") {
			t.Errorf("the line should be cut with an ellipsis: %q", ansi.Strip(s))
		}
	case <-time.After(5 * time.Second):
		t.Fatal("drawing the panel took over 5 seconds")
	}
}

func TestCodePanelWheelKeepsTheCursorOnScreen(t *testing.T) {
	copied := stubClipboard(t)
	var long strings.Builder
	for i := 1; i <= 100; i++ {
		fmt.Fprintf(&long, "echo %d\n", i)
	}
	m := testModel(t, map[string]string{"a.md": "```\nrm -rf first-block\n```\n\n```\n" + long.String() + "```\n"}, "a.md")
	m = update(t, m, codeKey())
	wheel := func(b tea.MouseButton, steps int) {
		t.Helper()
		for range steps {
			m = update(t, m, tea.MouseWheelMsg{X: m.sidebarWidth() + 3, Y: 5, Button: b})
			if c, off, h := m.code.cursor, m.code.off, m.codeListHeight(); c < off || c >= off+h {
				t.Fatalf("cursor = %d with rows %d to %d on screen", c, off, off+h-1)
			}
		}
	}
	wheel(tea.MouseWheelDown, 5)
	m, cmd := updateCmd(t, m, enter())
	runCopy(t, cmd)
	row := m.code.rows[m.code.cursor]
	if want := []string{m.code.blocks[row.block].lines[row.line]}; !reflect.DeepEqual(*copied, want) || want[0] == "rm -rf first-block" {
		t.Errorf("copied = %q, want the selected row %q, which is on screen", *copied, want)
	}
	m = update(t, m, keyRune('G'))
	wheel(tea.MouseWheelUp, 50)
	if m.code.off != 0 {
		t.Errorf("off = %d after scrolling back up, want 0", m.code.off)
	}
}

func TestCodeCopyIsConfirmedInANarrowPane(t *testing.T) {
	stubClipboard(t)
	for _, tt := range []struct {
		lang      string
		all       bool // [ALL] and [DOTFILES] on as well as [WATCH]
		tags      string
		confirmed string
		hint      string
	}{
		{"ja", false, "[WATCH] [CODE]", "✓ 3 行コピーしました", "enter コピー │ esc 閉じる"},
		{"en", true, "[WATCH] [ALL] [DOTFILES] [CODE]", "✓ copied 3 lines", "enter copy │ esc close"},
	} {
		cfg := testConfig()
		cfg.General.Language = tt.lang
		cfg.General.Watch = true
		cfg.Sidebar.ShowAllFiles, cfg.Sidebar.ShowHidden = tt.all, tt.all
		m := testModelWithConfig(t, cfg, map[string]string{"notes.md": codeDoc}, "notes.md")
		m = update(t, m, tea.WindowSizeMsg{Width: 60, Height: 20})
		m = update(t, m, codeKey())
		m = update(t, m, enter())
		bar := ansi.Strip(m.renderStatusBar())
		if !strings.Contains(bar, tt.tags) || !strings.Contains(bar, tt.confirmed) || lipgloss.Width(bar) != 60 {
			t.Errorf("%s: bar = %q, want %q and %q in 60 columns", tt.lang, bar, tt.tags, tt.confirmed)
		}
		m = update(t, m, down())
		if bar := ansi.Strip(m.renderStatusBar()); !strings.Contains(bar, tt.hint) || strings.Contains(bar, "✓") {
			t.Errorf("%s: bar = %q after the next key, want the hint %q back", tt.lang, bar, tt.hint)
		}
	}
}

func TestCodeCopiesFromACRLFFileOnDisk(t *testing.T) {
	copied := stubClipboard(t)
	m := testModel(t, map[string]string{"a.md": "```sh\r\nls -l\r\n```\r\n"}, "a.md")
	m = update(t, m, codeKey())
	m = update(t, m, down())
	_, cmd := updateCmd(t, m, enter())
	runCopy(t, cmd)
	if want := []string{"ls -l"}; !reflect.DeepEqual(*copied, want) {
		t.Errorf("copied = %q, want %q", *copied, want)
	}
}

func TestCodePanelHeadingIsOneRow(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a file name cannot hold a newline")
	}
	stubClipboard(t)
	m := testModel(t, map[string]string{"a\nb.sh": "ls\n"}, "a\nb.sh")
	m = update(t, m, codeKey())
	h := m.contentInnerHeight()
	rows := strings.Split(ansi.Strip(m.renderCode(m.contentInnerWidth(), h)), "\n")
	if len(rows) != h || strings.TrimSpace(rows[codeHeaderRows]) != "a b.sh" {
		t.Errorf("%d rows in a pane of %d, the heading row %q; want them equal and \"a b.sh\"", len(rows), h, rows[codeHeaderRows])
	}
}
