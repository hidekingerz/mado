package ui

import (
	"strings"
	"unicode"

	"github.com/yuin/goldmark/ast"
)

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
			lang = string(n.Language(src))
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
		line := strings.Count(string(src[:segments.At(0).Start]), "\n") + 1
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
