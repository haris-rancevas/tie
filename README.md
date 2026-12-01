<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/logo-dark.svg">
    <img src="docs/logo-light.svg" alt="tie" height="80">
  </picture>
</p>

<p align="center">A fast, mouse-friendly code editor for your terminal.</p>

<p align="center">
  <a href="https://github.com/haris-rancevas/tie/releases/latest"><img src="https://img.shields.io/github/v/release/haris-rancevas/tie" alt="Latest release"></a>
  <a href="https://github.com/haris-rancevas/tie/actions/workflows/test.yml"><img src="https://img.shields.io/github/actions/workflow/status/haris-rancevas/tie/test.yml?branch=main&label=tests" alt="Tests"></a>
  <img src="https://img.shields.io/github/go-mod/go-version/haris-rancevas/tie?logo=go&logoColor=white" alt="Go version">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-GPL--3.0-blue" alt="License: GPL-3.0"></a>
</p>

![Typing "tie ." in a terminal, clicking through the explorer to a file, then switching the syntax theme from the palette](docs/media/hero.gif)

**tie** is a minimal code editor for people who live in the terminal but miss the comforts of an IDE. It has a file explorer, tabs, a command palette, language servers and rendered previews, and you can drive all of it with the mouse or the keyboard.

## Install

**tie** only supports macOS for now.

### From source

You need Go 1.27 or newer.

```sh
git clone https://github.com/haris-rancevas/tie.git
cd tie
make install
```

This puts a `tie` binary in `~/.local/bin` and installs the [Nerd Font](https://www.nerdfonts.com/) symbols used for file icons. Use `make install BIN_DIR=/some/dir` to install somewhere else.

### Prebuilt binaries

Every [release](https://github.com/haris-rancevas/tie/releases/latest) has archives for Apple silicon and Intel Macs. Download the one for your machine and put the `tie` binary from it somewhere on your `PATH`. File icons need the Nerd Font symbols in your terminal.

### Terminals

| Terminal | Status |
|---|---|
| Ghostty | ![supported](https://img.shields.io/badge/supported-2ea44f) |
| cmux | ![supported](https://img.shields.io/badge/supported-2ea44f) |
| iTerm2 | ![unsupported](https://img.shields.io/badge/unsupported-d73a49) |
| Terminal.app | ![unsupported](https://img.shields.io/badge/unsupported-d73a49) |
| Kitty | ![not tested](https://img.shields.io/badge/not%20tested-lightgrey) |
| WezTerm | ![not tested](https://img.shields.io/badge/not%20tested-lightgrey) |
| Alacritty | ![not tested](https://img.shields.io/badge/not%20tested-lightgrey) |
| Warp | ![not tested](https://img.shields.io/badge/not%20tested-lightgrey) |
| Rio | ![not tested](https://img.shields.io/badge/not%20tested-lightgrey) |

### Optional extras

Autocomplete, errors and go to definition come from language servers. **tie** starts the right one when you open a file: `gopls` for Go, `rust-analyzer` for Rust, `typescript-language-server` for TypeScript and JavaScript, `pyright-langserver` for Python, `clangd` for C and C++, `lua-language-server` for Lua and `zls` for Zig. If one is missing, **tie** prompts you to install it.

Videos play when `ffmpeg` is installed.

## Getting started

```sh
tie                          # open the current folder
tie ~/code/project           # open a folder
tie ~/code/project/main.go   # open a file; its folder becomes the project
```

Press <kbd>ctrl</kbd> + <kbd>p</kbd> to find a file or run any command, and <kbd>ctrl</kbd> + <kbd>o</kbd> for settings. Everything in the menus also works with the mouse.

## Features

### Command palette

One box to find files, run commands, change settings, and jump to symbols, tabs or lines.

![Opening the palette from its button to find a file, browse settings commands and jump to a symbol with @](docs/media/palette.gif)

### Language servers

Suggestions with signatures and snippets as you type, errors in the gutter, documentation on hover and go to definition.

![Hovering MoveTo with the mouse for its documentation, then ctrl+clicking to its definition](docs/media/lsp.gif)

![Clicking at the end of a line, typing m.Buf.Ins and accepting Insert from the suggestions](docs/media/complete.gif)

![Typing two broken lines; errors appear in the gutter, on the tab, in the explorer and in the footer, and hovering one shows its message](docs/media/problems.gif)

### Explorer

Browse the project from the keyboard or mouse, with file icons and git status.

![Clicking folders open, opening and scrolling editor.go, then creating notes.md from the right-click menu](docs/media/explorer.gif)

### Git

Changed lines show in the gutter, and one key opens the diff of the current file.

![Editing editor.go, saving from the File menu, then opening its diff from the View menu](docs/media/diff.gif)

### Themes and settings

Syntax themes apply live while you browse them, and every keybinding can be changed from the same panel.

![Opening settings from the File menu and previewing syntax themes by hovering the dropdown](docs/media/settings.gif)

### Previews

Markdown and JSON open rendered, and one key switches between the preview and the code.

![Opening the configuration guide from the explorer, then switching between code and preview from the tab bar](docs/media/markdown.gif)

### Feature overview

| Area | Features |
|---|---|
| **Editing** | syntax highlighting, word wrap, undo/redo, find, mouse selection, snippets |
| **Language servers** | suggestions with docs, errors and warnings, hover documentation, go to definition |
| **Explorer** | file icons, git status, problem counts, live updates, right-click actions |
| **Tabs** | drag to reorder, preview tabs, problem counts |
| **Command palette** | files, `>` commands and settings, `@` symbols, `#` tabs, `:` line |
| **Previews** | Markdown and JSON rendered; images, GIFs and SVG; video with `ffmpeg` |
| **Git** | changed lines in the gutter, branch in the footer, diff view |
| **Settings** | live theme preview, editable keybindings |

## Keys

The ones you will reach for most:

| Key | Action |
|---|---|
| <kbd>ctrl</kbd> + <kbd>p</kbd> | Command palette |
| <kbd>ctrl</kbd> + <kbd>o</kbd> | Settings |
| <kbd>ctrl</kbd> + <kbd>s</kbd> | Save |
| <kbd>ctrl</kbd> + <kbd>w</kbd> | Close tab |
| <kbd>ctrl</kbd> + <kbd>]</kbd> | Next tab |
| <kbd>ctrl</kbd> + <kbd>f</kbd> | Find in file |
| <kbd>ctrl</kbd> + <kbd>space</kbd> | Suggestions |
| <kbd>ctrl</kbd> + <kbd>d</kbd> or <kbd>ctrl</kbd> + <kbd>click</kbd> | Go to definition (at the cursor, or where you click) |
| <kbd>ctrl</kbd> + <kbd>k</kbd> | Show documentation |
| <kbd>ctrl</kbd> + <kbd>g</kbd> | Git diff |
| <kbd>ctrl</kbd> + <kbd>e</kbd> | Toggle Markdown / JSON preview |
| <kbd>ctrl</kbd> + <kbd>b</kbd> | Switch focus between explorer and editor |
| <kbd>ctrl</kbd> + <kbd>q</kbd> | Quit (asks first if anything is unsaved) |

In the explorer: arrows or <kbd>h</kbd> <kbd>j</kbd> <kbd>k</kbd> <kbd>l</kbd> to move, <kbd>n</kbd> new file, <kbd>N</kbd> new folder, <kbd>r</kbd> rename, <kbd>delete</kbd> to delete.

All keys can be changed in Settings → Keybindings.

## Configuration

Settings live in `~/.config/tie/`. The settings modal writes them for you; see [docs/configuration.md](docs/configuration.md) to edit them by hand.

## Credits

**tie** is built on [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Bubbles](https://github.com/charmbracelet/bubbles) and [Lip Gloss](https://github.com/charmbracelet/lipgloss) for the interface, [Glamour](https://github.com/charmbracelet/glamour) for Markdown, [Chroma](https://github.com/alecthomas/chroma) for syntax highlighting, [Nerd Fonts](https://www.nerdfonts.com/) for icons, [fsnotify](https://github.com/fsnotify/fsnotify) for live file updates, [sahilm/fuzzy](https://github.com/sahilm/fuzzy) for palette search and [oksvg](https://github.com/srwiley/oksvg) for SVG.

## License

[GPL-3.0](LICENSE)
