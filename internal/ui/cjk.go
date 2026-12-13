package ui

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// joinCJKSoftBreaks removes the line breaks inside a paragraph that
// fall between two Chinese or Japanese characters. Markdown renders such
// a soft break as a space, which is right between English words but
// puts a stray gap into a Japanese sentence wrapped in the source (#75).
// Korean is left alone, since it separates words with spaces.
//
// Fenced code blocks are copied unchanged. A break with a space or
// backslash before it (a hard break) never qualifies, because its last
// character is not CJK, and neither can a line that starts a new block:
// every Markdown block marker is ASCII. A "# heading" line is never
// joined to the line after it.
func joinCJKSoftBreaks(md string) string {
	lines := strings.Split(md, "\n")
	out := make([]string, 0, len(lines))
	fence := "" // the opening fence while inside a fenced block
	for _, line := range lines {
		trimmed := strings.TrimLeft(line, " ")
		if fence != "" {
			if strings.HasPrefix(trimmed, fence) && strings.Trim(trimmed, fence[:1]+" ") == "" {
				fence = ""
			}
			out = append(out, line)
			continue
		}
		if f := openingFence(trimmed); f != "" {
			fence = f
			out = append(out, line)
			continue
		}
		if n := len(out); n > 0 && endsWithCJK(out[n-1]) && startsWithCJK(trimmed) && !isATXHeading(out[n-1]) {
			out[n-1] += trimmed
			continue
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

// openingFence returns the run of backticks or tildes that opens a
// fenced code block on this (left-trimmed) line, or "".
func openingFence(trimmed string) string {
	for _, c := range []string{"`", "~"} {
		n := len(trimmed) - len(strings.TrimLeft(trimmed, c))
		if n >= 3 {
			return strings.Repeat(c, n)
		}
	}
	return ""
}

// isATXHeading reports whether line is a "# heading", which ends at its
// line: the next line starts a paragraph of its own.
func isATXHeading(line string) bool {
	t := strings.TrimLeft(line, " ")
	h := strings.TrimLeft(t, "#")
	n := len(t) - len(h)
	return n >= 1 && n <= 6 && (h == "" || h[0] == ' ' || h[0] == '\t')
}

func endsWithCJK(s string) bool {
	r, _ := utf8.DecodeLastRuneInString(s)
	return isCJK(r)
}

func startsWithCJK(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return isCJK(r)
}

// isCJK reports whether r is a Chinese or Japanese character or one of
// their punctuation marks: the scripts written without spaces between
// words.
func isCJK(r rune) bool {
	switch {
	case unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana):
		return true
	case r >= 0x3000 && r <= 0x303F: // CJK symbols and punctuation
		return true
	case r >= 0x30FC && r <= 0x30FE: // prolonged sound mark, iteration marks
		return true
	case r >= 0xFF01 && r <= 0xFF60, r >= 0xFFE0 && r <= 0xFFE6: // full-width forms
		return true
	}
	return false
}
