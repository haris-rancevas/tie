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

![Typing "tie ." in a terminal, then jumping to a file from the palette and switching the syntax theme](docs/media/hero.gif)

tie is a code editor for people who live in the terminal but miss the comforts of an IDE. It has a file explorer, tabs, a command palette, language servers and rendered previews, and you can drive all of it with the mouse or the keyboard. There are no AI features and nothing to set up first: open a folder and start editing.

## Install

tie runs on macOS for now.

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

tie is developed and tested in [Ghostty](https://ghostty.org) and cmux, and works best there. iTerm2 and Apple's Terminal are not supported. Kitty, WezTerm, Alacritty, Warp and Rio have not been tested yet; reports are welcome.

### Optional extras

Autocomplete, errors and go to definition come from language servers. tie starts the right one when you open a file: `gopls` for Go, `rust-analyzer` for Rust, `typescript-language-server` for TypeScript and JavaScript, `pyright-langserver` for Python, `clangd` for C and C++, `lua-language-server` for Lua and `zls` for Zig. If one is missing, click the red dot in the footer and tie offers to install it.

Videos play when `ffmpeg` is installed.

## Getting started

```sh
tie                          # open the current folder
tie ~/code/project           # open a folder
tie ~/code/project/main.go   # open a file; its folder becomes the project
```

Press `ctrl+p` to find a file or run any command, and `ctrl+o` for settings. Everything in the menus also works with the mouse.

## Features

### Command palette

One box for everything: type to find a file, start with `>` to run a command or change a setting, `@` to jump to a symbol, `#` to switch tabs and `:` to go to a line.

![Finding the status bar, browsing settings commands and jumping to a symbol with @](docs/media/palette.gif)

### Language servers

Suggestions appear as you type, with signatures, documentation and snippets for whole blocks like `try`/`catch`. Errors and warnings show in the gutter, on tabs and in the explorer. Hover a name for its documentation, or `ctrl`+click it to jump to its definition. This clip uses `gopls`.

![Hover documentation for Buf, then jumping to its definition](docs/media/lsp.gif)

### Themes and settings

Syntax themes apply live while you browse them, next to a code sample, and every keybinding can be changed from the same panel.

![Opening settings and previewing syntax themes from the dropdown](docs/media/settings.gif)

### Previews

Markdown and JSON open rendered, and one key switches between the preview and the code. Images, GIFs and SVGs open in place, and videos play with `ffmpeg`.

![The configuration guide rendered, scrolled, then toggled to code and back](docs/media/markdown.gif)

### Everything else

The explorer shows git status and problem counts and updates as files change on disk. Tabs can be dragged to reorder, and a file opened with a single click stays in a preview tab until you edit it. Changed lines are marked in the gutter, and `ctrl+g` shows the full diff.

## Keys

The ones you will reach for most:

| Key | Action |
|---|---|
| `ctrl+p` | Command palette |
| `ctrl+o` | Settings |
| `ctrl+s` | Save |
| `ctrl+w` | Close tab |
| `ctrl+]` | Next tab |
| `ctrl+f` | Find in file |
| `ctrl+space` | Suggestions |
| `ctrl+d` (at the cursor) / ctrl+click (at the mouse) | Go to definition |
| `ctrl+k` | Show documentation |
| `ctrl+g` | Git diff |
| `ctrl+e` | Toggle Markdown / JSON preview |
| `ctrl+b` | Switch focus between explorer and editor |
| `ctrl+q` | Quit (asks first if anything is unsaved) |

In the explorer: arrows or `h` `j` `k` `l` to move, `n` new file, `N` new folder, `r` rename, `delete` to delete.

All keys can be changed in Settings → Keybindings.

## Configuration

Settings live in `~/.config/tie/`. The settings modal writes them for you; see [docs/configuration.md](docs/configuration.md) to edit them by hand.

## Credits

tie is built on [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Bubbles](https://github.com/charmbracelet/bubbles) and [Lip Gloss](https://github.com/charmbracelet/lipgloss) for the interface, [Glamour](https://github.com/charmbracelet/glamour) for Markdown, [Chroma](https://github.com/alecthomas/chroma) for syntax highlighting, [Nerd Fonts](https://www.nerdfonts.com/) for icons, [fsnotify](https://github.com/fsnotify/fsnotify) for live file updates, [sahilm/fuzzy](https://github.com/sahilm/fuzzy) for palette search and [oksvg](https://github.com/srwiley/oksvg) for SVG.

## License

[GPL-3.0](LICENSE)
