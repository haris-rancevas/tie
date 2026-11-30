# Contributing

Thanks for helping. This page covers how to build, test and check your work, and the conventions the code follows.

## Build and run

```sh
go build -o ide ./cmd/ide   # build into the project folder (ignored by git)
./ide .                     # run it on this repository
make install                # install the `ide` command into ~/.local/bin
```

## Tests

```sh
go test ./...
```

Every change comes with tests, written first where possible (red, green, refactor). Tests read like sentences: the name says the behavior (`TestSingleClicksInTheTreeShareOnePreviewTab`), and failures say what went wrong in plain words.

- Test behavior through the public surface of a package: key presses, mouse events and the rendered screen.
- Use temporary folders (`t.TempDir()`) for anything that touches the disk. Tests must never read or write your real `~/.config/ide`.
- The gopls test runs only when `gopls` is installed; `go test -short ./...` skips it.

## Seeing the UI without a terminal

`tools/ptyshot` runs the app in a virtual terminal, sends input, and prints the screen as text:

```sh
go build -o /tmp/ptyshot ./tools/ptyshot
/tmp/ptyshot -cols 120 -rows 30 ./ide . -- key:$'\x0f'   # open settings and print the screen
/tmp/ptyshot -svg shot.svg ./ide .                       # also save a colored SVG
```

Steps after `--` are `key:TEXT`, `click:X,Y` and `move:X,Y`. Nerd Font icons may show up as missing or shifted characters in the text output; that is a limit of the virtual terminal, not the app.

Running ptyshot against `./ide` uses your real config folder. Point `XDG_CONFIG_HOME` at a temporary folder if the steps change settings.

## Demo recordings

The GIFs in the README are recorded with [VHS](https://github.com/charmbracelet/vhs) (`brew install vhs`) from the scripts in `docs/tapes/`, against the demo project in `examples/bun-api` (which needs [Bun](https://bun.sh)). `docs/tapes/shared.tape` holds the common window size, font and setup; each other tape is one recording.

```sh
make demos   # rebuild ./ide and re-record every tape into docs/media
```

VHS can only send keys, so demos are keyboard driven. Recordings use a fresh config folder (`/tmp/ide-demo-config`), so your own settings never show up in them. Re-record after changing anything visible.

## Code health checks

```sh
sh tools/crap.sh       # complex functions with low test coverage (needs gocyclo)
go run ./tools/ifcount # functions with three or more if statements
go vet ./...
```

`crap.sh` scores each function as `complexity² × (1 − coverage)³ + complexity` and lists scores of 10 or more (pass a number to change the threshold). Install its dependency with `go install github.com/fzipp/gocyclo/cmd/gocyclo@latest`. Keep new code off both lists.

## Conventions

### Vertical slices

Each feature lives in its own package under `internal/` and owns its state, view, input handling and tests: `tabs`, `statusbar`, `preview`, `langserver`, `palette`, `settings`, `toast` and so on.

`internal/app` is the shell. It lays out the screen, decides who gets focus and each mouse event, and runs the update loop. Do not add feature logic to it. If a feature needs something from the app, pass it in (a value, a callback) instead of reaching into `app` from the feature.

Some older features (the explorer actions, git refresh and the command table in `input.go`) still live in `internal/app` and are being moved out. New work should not add to them.

### No magic strings or numbers

- Glyphs and icons go in `config/icons.json` (the `ui` section for interface glyphs) and are read through `icons.UI()`.
- Text that users may want to change (menus, palette commands, setting labels and descriptions) goes in the JSON files under `config/`.
- Sizes, gaps and paddings are named constants next to the code that uses them.

### Clean code

- Names explain the code; comments are rare and only say *why*.
- Small functions, early returns, no dead code.
- Keep the structure that is already there; don't add layers or options nobody asked for.

### Interface rules

- Never bind function keys (F1–F12). On a Mac, delete arrives as backspace.
- Show keyboard shortcuts only in menus and settings, never in the status bar.
- No `...` at the end of menu labels.
- Design means layout first: spacing, alignment and grouping, then color.
- Everything should look right in every theme. Read colors from `internal/theme` at render time; never capture them in package-level variables, or they will not change with the theme.

## Commits

- One logical change per commit, with all tests passing.
- The subject says what changed for the user, in plain words: `Preview tabs: a single click in the explorer opens a replaceable preview tab`.
- Do not commit build output (`ide`, `*.test`, `coverage.out`) or anything from your personal config folder.
