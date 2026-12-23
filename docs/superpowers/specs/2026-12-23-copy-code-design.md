# Copy code — design

Date: 2026-12-23
Status: approved

## Problem

mado is where notes get read, and notes hold commands: a setup
sequence, a release step, a one-liner worth keeping. Getting one of
them into a shell means retyping it. mado reports the mouse to itself,
so a drag does not select; with the terminal's override key it does,
but the selection runs across the sidebar and the pane borders, and a
wrapped line comes out broken in two. The only thing mado copies today
is the open file's path (`y`).

## Goal

A panel over the content pane, opened with a key, that lists the code
blocks of the open file and copies a whole block or one line of it,
exactly as written in the file.

```
 Code  2 blocks
 sh · Setup                              ← enter copies the block
   brew install mado
   mado --watch TASKS.md                 ← enter copies this line
 sh · Release
   gh workflow run release.yml -f tag=v1.16.0
```

- New action `copy_code`, default key `c`, rebindable under `[keys]`
  and in the settings panel, listed in the help and the README.
- The list is every fenced and indented code block of the markdown
  source, in document order. Each block is a heading row followed by
  one row per non-blank line.
- A block's heading row shows its language and the nearest heading
  above it in the document (`sh · Setup`); `line 12` stands in when no
  heading precedes it.
- `enter` on a heading row copies the block; on a line row, that line.
  Clicking a row does the same.
- The panel stays open after a copy, so the next line of a sequence is
  one `↓` `enter` away, and the status bar confirms what went to the
  clipboard (`✓ copied 1 line` / `✓ copied 3 lines`). `esc`, the
  panel's own key or `esc`/`h` (back) close it. Reopening it on the
  same file returns to the row it was on.
- Movement is the shared list movement (`listMoveOf`): arrows, the
  page keys, `home`/`end`, and the keys bound to up, down, half page,
  top and bottom.
- The text comes from the file, not from the screen: no wrapping, no
  reader-view margin, no border characters, the same in reader and
  source mode.
- What is copied:
  - a block: its lines as written, without the fence and without a
    trailing newline;
  - a line: without leading and trailing whitespace, and without a
    leading `$ ` prompt, so a line written as `$ git status` pastes
    as `git status`.
  - Either way, no control character other than tab and the newlines
    between a block's lines reaches the clipboard. A file being viewed
    must not be able to end a bracketed paste early or type into the
    shell. mado already holds a file's text with its control
    characters written out in caret notation (`^[`), and that is the
    text copied; what is copied is filtered once more on the way out.
    A carriage return at the end of a line (a CRLF file) is dropped
    rather than copied as `^M`.
- A text file that is not markdown is listed as one block holding the
  whole file, so a line of a script or a plain-text note can be copied
  the same way.
- With nothing to list — a markdown file without code, an image, a
  binary file, no tab — the panel does not open and the status bar
  says so, as `o` does when a file has no links.
- Rows are displayed through `termsafe`, like every other string from
  disk. `[CODE]` is the mode tag in the status bar; the panel's text
  is in English and Japanese.
- Copying uses the existing `copyToClipboard` (OSC 52 plus the
  platform's copy command).

Out of scope: inline code spans (`` `like this` ``) — in prose most of
them are key names and file names, not commands; selecting arbitrary
prose lines; mouse drag selection; joining a command continued over
several lines with `\` into one row (copy the block instead); opening
the panel at the block nearest the scroll position.

## Approaches

1. **A list of the file's code (chosen).** Built like the links panel:
   parse the source with goldmark, list, pick. Copies the source text,
   so nothing from the layout gets in. Reaches only what is written as
   code.
2. **A line cursor in the content pane** (`v`, move, `y`). Reaches any
   line, prose included. The pane has no cursor today, only scrolling,
   and in reader mode a row on screen is not a line of the file, so it
   would either be a source-mode-only feature or copy text broken by
   wrapping and list markers.
3. **Mouse drag selection inside mado.** The most familiar gesture and
   the most to build: drawing a selection over styled text and joining
   wrapped rows back together, and a single command still has to be
   dragged over exactly.

The commands to copy live in code blocks in the user's notes, which is
what approach 1 serves in the fewest steps: key, pick, paste.

## Calls made by the author of this document

Not decided in conversation; correct any of them:

- the key (`c`) and the action's name (`copy_code`);
- the panel staying open after a copy;
- stripping a leading `$ ` from a copied line, and no trailing newline
  on a copied block;
- dropping control characters from what is copied;
- leaving inline code out;
- listing a non-markdown text file as one block;
- skipping blank lines in the list.

## Left to the builder

- The file layout (a `code.go` beside `links.go`, sharing its
  `parseMarkdown`) and the panel's state on the model.
- How the nearest heading is found while walking the tree.
- Where the panel's row cursor is remembered per tab.
- The exact wording of the notices and hints in both languages.
