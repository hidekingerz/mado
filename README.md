# mado

[日本語](README.ja.md)

**mado** (窓, "window") is a terminal reader for the Markdown in a
directory — a project's docs, a notes folder — written in Go on
[Bubble Tea](https://github.com/charmbracelet/bubbletea) and
[Glamour](https://github.com/charmbracelet/glamour). It renders the
files as you browse them, with a file tree, tabs, search, and diagrams
to help you find your way around.

![mado screenshot](docs/assets/screenshot.png)

## Features

### Reading

- **Markdown rendering** in the terminal via Glamour
- **Reader / source modes** — toggle between a clean document view and syntax-highlighted raw markdown with one key
- **Line numbers** in source view (and for non-markdown files), like vi's `:set nu`
- **Mermaid diagrams** — ```mermaid blocks are drawn as box-character diagrams in the reader view, no browser needed
- **Inline image preview** — PNG/JPEG/GIF files render as half-block pixel art fitted to the pane

### Finding your way

- **Sidebar file tree** rooted at the current directory (lazy-loaded, collapsible; `a` toggles between markdown-only and all files, `.` shows or hides dotfiles). The tree follows the file being viewed: opening a file or switching tabs expands its directories and moves the cursor onto it
- **Multiple open files** — each file opens in its own tab
- **File search** — `/` finds files by name, `ctrl+f` by content, as you type; a content hit opens the file scrolled to its line. Directories such as `node_modules` are skipped, and the list is configurable
- **Follow local links** — `o` lists the links to local files in the open markdown file and opens the one you pick in a tab; a link to a `#heading` scrolls there
- **Copy code** — `c` lists the code blocks of the open file; `enter` copies a block or one line of it, as written
- **Mouse support** — click files to open, click tabs to switch, click `✕` to close, scroll wheel in both panes

### Alongside other tools

- **Auto-reload** — `--watch` re-renders open files as they change on disk, so mado can sit in a pane as a live view
- **Remote commands** — `mado --remote open FILE` adds a tab to the instance already on screen instead of starting a second one
- **herdr plugins** — [herdr-plugin-mado](https://github.com/hidekingerz/herdr-plugin-mado) opens the markdown an agent is writing in a mado pane beside it
- **Content is shown, never obeyed** — control characters render in caret notation rather than being passed to the terminal, so a file being viewed can't hijack your clipboard, window title, or cursor

### Making it yours

- **TOML configuration** — `~/.config/mado/config.toml`
- **Configurable keyboard shortcuts** — every action can be rebound
- **Settings panel** — `,` opens every setting for editing in place; changes apply at once and are written back to the config file, one key at a time, leaving comments alone
- **English and Japanese** — help, hints, panels and messages follow the locale, or `language = "en"` / `"ja"`; so does `mado -h`
- **Theme customization** — Glamour styles (`auto`, `dark`, `light`, `dracula`, or your own style JSON) plus UI colors and a `source_style` for source-mode highlighting

## Install

Download a prebuilt binary for Linux, macOS, or Windows from the
[releases page](https://github.com/hidekingerz/mado/releases), or
install with Go:

```sh
go install github.com/hidekingerz/mado@latest
```

Or build from source:

```sh
git clone https://github.com/hidekingerz/mado.git
cd mado
go build -o mado .
```

## Usage

```sh
mado                  # browse markdown files under the current directory
mado docs/            # root the sidebar at docs/
mado README.md a.md   # open files in tabs immediately
mado --watch TASKS.md # reload automatically when the file changes
mado --remote open notes.md   # add a tab to a running mado
mado -style dracula   # override the markdown theme
mado -config my.toml  # use an alternate config file
mado -version         # print the version
```

### View modes

There are two ways to look at a file, switched with `m`:

- **Reader** (default) — markdown rendered as a clean document. Heading
  markers (`##`) are hidden; levels are distinguished by color,
  underline, and italics.
- **Source** — the raw markdown text, for checking the syntax itself.

![reader and source modes](docs/assets/modes.png)

The startup mode can be set with `default_mode = "source"` in the
config.

In source view (and for non-markdown text files, which always render as
source), `n` toggles line numbers, like vi's `:set nu`. Wrapped
continuation rows get a blank gutter, so the numbers track the file's
lines rather than the fold.

### Mermaid diagrams

In reader mode a fenced ```mermaid block is drawn as a diagram made of
box characters, in place of the source — flowcharts (with subgraphs),
sequence diagrams and ER diagrams, courtesy of
[mermaid-ascii](https://github.com/AlexanderGrooff/mermaid-ascii).
Japanese and other wide text is fine in node and edge labels. Source
mode shows the block as written. A diagram that cannot be drawn — a
class or state diagram, say — or that is wider than the content pane,
falls back to the source, so nothing is ever cut off or wrapped. A
line above the source says which of the two it was, with the widths
when it is the width, and names the key that hides the sidebar when
that would make room.
Flowchart edge labels draw best in the `A -->|yes| B` form, and a
decision node `B{…}` is drawn as a plain box. Only a fence written as
```` ```mermaid ```` at the
start of a line is recognised — not an indented one inside a list, a
`~~~` fence, or one with extra words after the language — and files
with CRLF line endings are shown as source. Set `mermaid = false`
under `[general]` to turn this off.

### Search

`/` opens the search panel over the content pane and finds files by
name; `ctrl+f` opens it for file contents. Results appear as you type.
`tab` switches between the two targets without losing the query,
`↑`/`↓` move through the results, `enter` opens the selected file and
`esc` puts the panel away. Content hits are listed under a heading for
each file, by line number; a hit opens the file scrolled to its line. Typed letters go to the query, so `q` and `?` do
not act while the prompt is open; `ctrl+c` still quits.

Matching is a plain substring — case-insensitive unless the query
contains an upper-case letter, and against the path relative to the
root, so `docs/plan` narrows by directory as well as name. The search
sees what the sidebar could show: markdown files only unless `a` has
switched to all files, and no dotfiles unless `.` or `show_hidden` has
turned them on. The panel's header names that scope, and from inside
the panel `ctrl+a` and `ctrl+d` do what `a` and `.` do outside it,
keeping the query. While either is on, the status bar shows `[ALL]` or
`[DOTFILES]`.
Binary files and files over 8 MB are skipped for content search, and
the list stops at 1000 hits.

Directories that are never worth searching are left out through
`[search] exclude` in the config — by default `node_modules`, `.git`,
`vendor`, `dist`, `build` and `target`. A pattern without a slash
matches a name at any depth (`node_modules`, `*.log`); one with a
slash matches a path relative to the root (`docs/drafts`). Setting the
key replaces the default list, so `exclude = []` searches everything.
The sidebar leaves out the same entries, so `.git` stays hidden even
when dotfiles are shown.

### Links

Press `o` to list the local links of the open markdown file over the
content pane. `↑`/`↓` (or `k`/`j`) select, `enter` opens the target in
a tab, `esc` closes the list. Clicking a row opens it too.

Only links to files on disk are listed: inline links such as
`[text](other.md)`, reference-style links, and local images (which
open as a preview tab). URLs such as `https://…` are left out. A
relative path starts at the directory of the file it is written in; a
path with a leading `/` starts at the root (the directory mado was
started in). A link to a directory opens its `README.md` or
`index.md`, and a name without an extension opens the `.md` file of
that name. A link that names a heading — `other.md#setup`, or `#setup`
within the same file — scrolls to that heading. Links whose target is
not found are dimmed.

### Copying code

Press `c` to list the code blocks of the open file over the content
pane:

```
 Code  2 blocks
 sh · Setup
   brew install mado
   mado --watch TASKS.md
 sh · Release
   gh workflow run release.yml -f tag=v1.16.0
```

Each block starts with a row naming its language and the nearest
heading above it (`line 12` when there is no heading), followed by its
lines; blank lines are not listed. `↑`/`↓` (or `k`/`j`) select. `enter`
on the first row of a block copies the whole block, and on a line
copies that line. Clicking a row does the same. The status bar confirms
how many lines were copied, and the list stays open so you can go on to
the next line; `esc` or `c` closes it. Pressing `c` again in the same
file returns to the row you were on.

The text is copied from the file, not from the screen, so a long line
that is cut off in the list is copied whole. A block is copied as
written, without its fence and without a newline at the end. A line
loses the whitespace around it and a leading `$ `, so `$ git status`
pastes as `git status`.

Fenced and indented blocks are listed; inline code is not. A text file
that is not markdown, such as a shell script, is listed as one block
holding the whole file.

Control characters other than tabs, and the newlines between a block's
lines, are never copied: pasted into a shell, they could run a command
you did not mean to run. An escape character in the file is copied as
the text `^[`, the way mado shows it.

### Mouse

- Click a file in the sidebar to open it; click a directory to expand or collapse it.
- Click a tab to switch to it; click the `✕` on a tab to close it.
- Scroll wheel scrolls whichever pane is under the pointer.

### Auto-reload

By default files are re-read only when you press `r` / `F5`. With
`--watch` (or `watch = true` in the config) mado watches the open files
and the sidebar directories and reloads them as soon as they change,
keeping your scroll position. `[WATCH]` in the status bar shows it is
on.

This is what makes mado usable as a live dashboard: leave it open on a
plan or a log file that another process keeps rewriting, and the pane
follows along. Rapid successive writes are coalesced, so a burst of
saves costs one reload.

What a file says is shown, never obeyed: control characters are drawn
in caret notation (`^[` for escape) rather than passed to the terminal,
so a file cannot set your clipboard, rewrite the window title, or move
the cursor to overwrite what is on screen. That holds for file names in
the sidebar too. It is why an ANSI-coloured log shows its escape codes
as text instead of colours.

### Remote commands

A running mado accepts commands from other processes, so a script, an
editor hook, or a terminal multiplexer plugin can put a file in front
of you without opening a second viewer:

```sh
mado --remote open docs/plan.md    # add a tab (or switch to it if already open)
mado --remote focus docs/plan.md   # switch to the file's tab; fails if it is not open
```

If no instance is running, `--remote open` starts one with those files
— so it is safe to use unconditionally. `--remote focus` never opens a
file in an existing instance; it only moves between what is already
there.

Each instance listens on a Unix socket named after its pid, under
`$XDG_RUNTIME_DIR/mado` (a private directory under the system temp dir
when `XDG_RUNTIME_DIR` is unset). Commands go to the most recently
started instance that answers; set `MADO_SOCKET` to a socket path to
pin both ends to one instance:

```sh
MADO_SOCKET=/tmp/mado-notes.sock mado notes/     # this instance…
MADO_SOCKET=/tmp/mado-notes.sock mado --remote open notes/today.md   # …gets the file
```

The socket directory is a trust boundary: anything a command opens, it
opens as you. mado creates it private and, if it is already there,
checks that it belongs to you and that no other user can write to it —
on a shared machine with no `XDG_RUNTIME_DIR`, the directory name is
predictable enough for someone else to create first and plant a socket
in. A directory that does not pass turns remote commands off for that
instance, with a line on stderr saying why; everything else about mado
still works.

### With herdr

[herdr](https://herdr.dev) runs coding agents in panes, and
[herdr-plugin-mado](https://github.com/hidekingerz/herdr-plugin-mado)
is a set of herdr plugins that put mado beside them, built on `--watch`
and `--remote open`. An agent writing a plan, a report or a log leaves
you reading markdown in a pager or scrolling back through its pane;
these open it in mado instead, in a split next to the agent, and keep
it in step as the agent rewrites it.

| Plugin | What it does |
| ------ | ------------ |
| `docs-peek` | On a key, opens the focused pane's `docs/` (or its whole tree) in mado to the right |
| `agent-report-viewer` | When an agent run finishes, opens the markdown it produced — the uncommitted `*.md` files in its work tree, newest first — as tabs in one pane per workspace |
| `loop-dash` | On a key, opens a `loop/` agent loop's `MEMORY.md`, `VISION.md`, `ARCHITECTURE.md` and `RULES.md` in a pane that follows them |

```sh
herdr plugin install hidekingerz/herdr-plugin-mado/docs-peek
herdr plugin install hidekingerz/herdr-plugin-mado/agent-report-viewer
herdr plugin install hidekingerz/herdr-plugin-mado/loop-dash
```

They need herdr 0.8.0 or newer and mado v1.2.0 or newer on your
`PATH`, on Linux or macOS. Keys, requirements and the details of each
plugin are in that repository's README.

### Settings

`,` opens a settings panel over the content pane listing every key
from `config.toml` under its table. `↑`/`↓` (or `k`/`j`) move between
them, and so do the other movement keys — `g`/`G`, `ctrl+d`/`ctrl+u`,
the page keys, `home`/`end` — as they are bound under `[keys]`. The
footer describes the selected one with its default.
Editing depends on the kind of value: `enter` or `space` flips a
switch, `←`/`→` step through a choice while `enter` lists its options
to pick from (`↑`/`↓` choose, `enter` applies, `esc` cancels), `enter`
opens an inline prompt for text, numbers and lists (`enter` applies,
`esc` cancels), and for a key binding `enter` captures the next key you
press — whatever it is, `esc` included — while `backspace` removes the
action's last key. `u` takes back the last change. `esc` or `,` closes
the panel. `ctrl+c` still quits.

A change takes effect the moment it is made: colors repaint, a new
style re-renders the open tabs, the tree reloads, the watcher starts
or stops, and a rebound key works from the next press. It is also
written to the config file at once — only that key, so a hand-written
file keeps its comments and order. A value that will not do (a color
that is not `#RRGGBB` or `0`–`255`, a key another action already has)
is refused with a note in the status bar and nothing changes.

### Default key bindings

| Key                | Action                          |
| ------------------ | ------------------------------- |
| `↑`/`k`, `↓`/`j`   | move cursor / scroll            |
| `enter`/`l`        | open file / expand directory    |
| `esc`/`h`          | focus the sidebar               |
| `tab`/`]`          | next tab                        |
| `shift+tab`/`[`    | previous tab                    |
| `x`/`ctrl+w`       | close tab                       |
| `b`/`ctrl+b`       | toggle sidebar                  |
| `ctrl+d`/`ctrl+u`  | half page down / up             |
| `g`/`G`            | go to top / bottom              |
| `r`/`F5`           | reload tree and current file    |
| `m`                | toggle reader / source mode     |
| `a`                | show all files / markdown only  |
| `.`                | show / hide dotfiles            |
| `n`                | toggle line numbers (source)    |
| `y`                | copy the open file's path       |
| `c`                | copy code from the file         |
| `o`                | open a link in the file         |
| `/`                | search file names               |
| `ctrl+f`           | search file contents            |
| `,`                | settings                        |
| `?`                | help                            |
| `q`/`ctrl+c`       | quit                            |

`esc`/`h` moves the focus to the sidebar; `tab` or `shift+tab` brings
it back to the file, even when only one tab is open.

## Configuration

mado reads `$XDG_CONFIG_HOME/mado/config.toml` (default
`~/.config/mado/config.toml`). Every key is optional; unset values fall
back to the defaults. The settings panel (`,`) edits this file in
place. See [`config.example.toml`](config.example.toml) for the full
annotated reference.

```toml
[general]
watch = false              # true = auto-reload files when they change
mermaid = true             # draw ```mermaid blocks in the reader view
language = "auto"          # "en", "ja", or "auto" to follow the locale

[theme]
style = "dracula"          # glamour style name or path to a style JSON
accent_color = "#7C6AEF"
dir_color = "#89B4FA"      # sidebar directory names
file_color = "#FFFFFF"     # sidebar text files (known binaries are dimmed)

[sidebar]
width = 32
show_all_files = false     # true = list non-markdown files too
show_hidden = false

[search]
exclude = ["node_modules", ".git", "vendor", "dist", "build", "target"]

[keys]
quit = ["q", "ctrl+c"]
open = ["enter", "l"]
next_tab = ["tab", "]"]
# … any action from config.example.toml
```

The default `dir_color` and `file_color` are picked for a dark
terminal. On a light one — as the terminal reports it under
`style = "auto"`, or with `style = "light"` — values left at those
defaults are swapped for darker ones, so the sidebar stays readable; a
color you set yourself is used as it is.

## License

[Apache-2.0](LICENSE)
