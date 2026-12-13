package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// Markdown turns a line break inside a paragraph into a space, which
// is right between English words and wrong between Japanese ones: the
// reader view showed "で 切り替え" for a sentence wrapped after "で"
// (#75).
func TestJoinCJKSoftBreaks(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"kana and kanji", "リーダーモード（`m` で\n切り替え）で描く。", "リーダーモード（`m` で切り替え）で描く。"},
		{"after punctuation", "一文目。\n二文目。", "一文目。二文目。"},
		{"indented continuation", "- 項目の\n  続き", "- 項目の続き"},
		{"english stays", "one\ntwo", "one\ntwo"},
		{"mixed edge stays", "日本語 and\nEnglish", "日本語 and\nEnglish"},
		{"cjk then latin stays", "日本語\nEnglish", "日本語\nEnglish"},
		{"hangul stays", "한국어\n문장", "한국어\n문장"},
		{"heading stays", "# 見出し\n本文", "# 見出し\n本文"},
		{"blank line stays", "段落一\n\n段落二", "段落一\n\n段落二"},
		{"hard break stays", "改行  \n次の行", "改行  \n次の行"},
		{"fenced code stays", "```\nコード\nブロック\n```\n地の\n文", "```\nコード\nブロック\n```\n地の文"},
		{"tilde fence stays", "~~~mermaid\nA[起動]\nB[設定]\n~~~", "~~~mermaid\nA[起動]\nB[設定]\n~~~"},
	}
	for _, c := range cases {
		if got := joinCJKSoftBreaks(c.in); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestReaderJoinsAJapaneseSentenceWrappedInTheSource(t *testing.T) {
	m := testModel(t, map[string]string{"a.md": "リーダーモードで\n切り替えます。\n"}, "a.md")
	out := ansi.Strip(m.tabs[0].content)
	if !strings.Contains(out, "リーダーモードで切り替えます。") {
		t.Errorf("reader view should join the sentence without a space:\n%s", out)
	}
}
