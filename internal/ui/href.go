package ui

import (
	"regexp"
	"strings"
)

var (
	osc8Open  = regexp.MustCompile("\x1b\\]8;id=([^;\a]*);[^\a]*\a")
	osc8Close = "\x1b]8;;\a"
	sgr       = regexp.MustCompile("\x1b\\[[0-9;]*m")
	// inlineLink matches an inline link or image: "[text](url "title")".
	inlineLink = regexp.MustCompile(`!?\[[^\]]*\]\([^)\s]*(?:\s+"[^"]*")?\)`)
)

// dropLinkHrefs removes the URL Glamour prints after each link's text,
// so the reader view shows "Bubble Tea" rather than "Bubble Tea
// https://github.com/…" (#76). The text keeps its OSC 8 hyperlink, so a
// terminal that supports them still opens it, and the links list (o)
// and the source view still show the URL.
//
// Glamour writes the two parts as OSC 8 hyperlinks with the same id,
// separated by a space and nothing else visible. A hyperlink that
// follows one with its own id in that way is the URL part and is cut,
// along with the space. An autolink (<https://…>) is a single
// hyperlink whose text is the URL, and stays.
func dropLinkHrefs(s string) string {
	var b strings.Builder
	prevID, prevEnd := "", -1 // the last hyperlink copied and where it ended in s
	pos := 0
	for {
		loc := osc8Open.FindStringSubmatchIndex(s[pos:])
		if loc == nil {
			break
		}
		start, id := pos+loc[0], s[pos+loc[2]:pos+loc[3]]
		closeAt := strings.Index(s[pos+loc[1]:], osc8Close)
		if closeAt < 0 {
			break
		}
		end := pos + loc[1] + closeAt + len(osc8Close)
		if id != "" && id == prevID && sgr.ReplaceAllString(s[prevEnd:start], "") == " " {
			// The URL part: skip it and the gap before it.
			prevID = ""
		} else {
			b.WriteString(s[pos:end])
			prevID, prevEnd = id, end
		}
		pos = end
	}
	b.WriteString(s[pos:])
	return b.String()
}

// stripLinkDests removes the "(url)" of each inline link in a source
// line, leaving "[text]": what the reader view shows of it. Images keep
// theirs, since the reader view shows an image's path.
func stripLinkDests(line string) string {
	return inlineLink.ReplaceAllStringFunc(line, func(l string) string {
		if strings.HasPrefix(l, "!") {
			return l
		}
		return l[:strings.Index(l, "](")+1]
	})
}
