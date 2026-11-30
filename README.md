# ide

A terminal IDE written in Go with [Bubble Tea](https://github.com/charmbracelet/bubbletea) and the Charm libraries. It is inspired by [Fresh](https://github.com/sinelaw/fresh), and deliberately has no AI features: it is a fast, mouse-friendly editor that lives in your terminal.

![Opening a Bun API project, jumping to a file from the palette, switching to the Nord theme and opening the rendered README](docs/media/hero.gif)

## Features

- **Editor** with syntax highlighting (Chroma), soft wrap, undo/redo, find, mouse selection and double/triple click.
- **File explorer** with Nerd Font icons, git status badges, hidden and gitignored files dimmed or hidden, and create / rename / delete / copy path from the right-click menu.
- **Tabs** with drag to reorder, smooth horizontal scrolling with fading edges, and **preview tabs**: a single click in the explorer opens a tab that the next single click replaces; double-click or start typing to keep it.
- **Language servers** (LSP): diagnostics, hover documentation, go to definition (ctrl+click or `ctrl+d`) and document symbols. Servers start automatically when they are installed.
- **Command palette** (`ctrl+p`):
  - type to find files (recent files first)
  - `>` commands and settings
  - `#` open tabs
  - `@` symbols in the current file
  - `:` go to line
- **Markdown and JSON preview** rendered with Glamour; these files open rendered and switch to code with one click, and their links open files or your browser.
- **Git**: file and line change markers, current branch in the footer, and a diff view (`ctrl+g`).
- **Settings modal** (`ctrl+o`) with live theme preview, a code sample, and editable keybindings.
- **Themes**: Default, Dark, Light, Nord and High Contrast, plus any Chroma syntax theme.
- Footer path you can click to copy, a resize handle for the explorer, and pointer shapes in terminals that support them.

### Command palette

Find files, run commands, change settings and jump to symbols without leaving the keyboard.

![Finding the router, browsing settings commands and jumping to a symbol with @](docs/media/palette.gif)

### Language servers

Hover documentation and go to definition, here with `typescript-language-server`.

![Hover documentation for userRoutes, then jumping to its definition](docs/media/lsp.gif)

### Settings

Themes apply live while you browse them, with a code sample to compare syntax colors.

![Opening settings, previewing themes from the dropdown and comparing syntax themes](docs/media/settings.gif)

### Markdown preview

Markdown and JSON open rendered; one key switches between the preview and the code.

![The demo API README rendered, scrolled, then toggled to code and back](docs/media/markdown.gif)

The recordings use the small Bun + SQLite API in [`examples/bun-api`](examples/bun-api). They are made with [VHS](https://github.com/charmbracelet/vhs) from the scripts in [`docs/tapes`](docs/tapes); run `make demos` to record them again.

## Requirements

- Go 1.27 or newer to build.
- A [Nerd Font](https://www.nerdfonts.com/) in your terminal, for the icons.
- Optional: language servers on your `PATH`:

  | Language | Server |
  |---|---|
  | Go | `gopls` |
  | Rust | `rust-analyzer` |
  | TypeScript / JavaScript | `typescript-language-server` |
  | Python | `pyright-langserver` |
  | C / C++ | `clangd` |
  | Lua | `lua-language-server` |
  | Zig | `zls` |

- Optional: a terminal that understands pointer shapes (OSC 22), such as Ghostty, Kitty, WezTerm or foot, for hand and text cursors on hover. Other terminals simply ignore it.

## Install

```sh
make install
```

This builds the editor and puts an `ide` binary in `~/.local/bin`. Use `make install BIN_DIR=/some/dir` to install elsewhere. Re-run it after pulling changes.

## Usage

```sh
ide                      # open the current folder
ide ~/code/project       # open a folder
ide ~/code/project/main.go   # open a file; its folder becomes the project
```

### Default keys

| Key | Action |
|---|---|
| `ctrl+p` | Command palette |
| `ctrl+o` | Settings |
| `ctrl+s` | Save |
| `ctrl+w` | Close tab |
| `ctrl+]` | Next tab |
| `ctrl+f` | Find in file |
| `ctrl+d` / ctrl+click | Go to definition |
| `ctrl+k` | Show documentation |
| `ctrl+g` | Git diff |
| `ctrl+e` | Toggle Markdown / JSON preview |
| `ctrl+b` | Switch focus between explorer and editor |
| `ctrl+q` | Quit (asks again if anything is unsaved) |

All keys can be changed in Settings → Keybindings. Function keys are never used.

## Configuration

Your settings live in `~/.config/ide/` (or `$XDG_CONFIG_HOME/ide/`). The settings modal writes them for you, but you can also edit them by hand. Each file only needs the values you want to change; everything else falls back to the built-in defaults in [`config/`](config/).

| File | Holds |
|---|---|
| `settings.json` | theme, syntax theme, tab width, explorer width, hover delay, status bar layout, … |
| `keymap.json` | keybindings for global, editor and explorer contexts |
| `icons.json` | file icons by name and extension, and every interface glyph |
| `languages.json` | language servers and which file extensions use them |
| `menus.json` | menu bar, right-click menus and the command palette's command list |
| `themes/*.json` | your own themes; they start from the Dark theme and override what they set |

## Project layout

```
cmd/ide          entry point
config           built-in configuration, themes and loading/saving
internal/
  app            the shell: layout, focus, mouse routing and the update loop
  buffer         text buffer, cursor, selection, undo
  editor         the code editor view
  filetree       file explorer
  files          create / rename / trash files
  git            git status, line changes and diffs
  icons          icon lookup and rendering
  langserver     language server sessions, diagnostics, hover, definition, symbols
  lsp            the LSP protocol client
  menu           dropdown and context menus
  palette        command palette
  preview        Markdown / JSON preview
  prompt         one-line input prompts
  settings       settings modal and keybinding editor
  statusbar      the footer
  tabs           the tab strip
  theme          the active theme's colors and styles
  toast          short floating messages
  ui             shared helpers: hit areas, mouse, overlays, labels
tools/
  ptyshot        runs the app in a virtual terminal and prints the screen
  ifcount        lists functions with many if statements
  crap.sh        lists complex functions that lack tests
```

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).
