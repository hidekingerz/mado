package ui

import (
	"reflect"
	"strings"
	"testing"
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
