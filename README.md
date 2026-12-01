<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/logo-dark.svg">
    <img src="docs/logo-light.svg" alt="tie" height="80">
  </picture>
</p>

<p align="center">A fast, mouse-friendly code editor that lives in your terminal.</p>

<p align="center">
  <img src="https://img.shields.io/github/go-mod/go-version/haris-rancevas/tie?logo=go&logoColor=white" alt="Go version">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-GPL--3.0-blue" alt="License: GPL-3.0"></a>
</p>

![Opening the tie repository, jumping to a file from the palette and switching the syntax theme](docs/media/hero.gif)

## Install

With the [GitHub CLI](https://cli.github.com/):

```sh
gh release download -R haris-rancevas/tie -p "tie_$(uname -s)_$(uname -m).tar.gz" -O - | tar -xz -C ~/.local/bin tie
```

Run the same command again to update to the latest release. File icons need the [Nerd Font](https://www.nerdfonts.com/) symbols in your terminal.

From source (Go 1.27 or newer), which also installs the Nerd Font symbols:

```sh
make install
```

This puts a `tie` binary in `~/.local/bin`. Use `make install BIN_DIR=/some/dir` to install elsewhere.

### Terminals

| Terminal | Status |
|---|---|
| Ghostty | ![supported](https://img.shields.io/badge/supported-2ea44f) |
| cmux | ![supported](https://img.shields.io/badge/supported-2ea44f) |
| iTerm2 | ![unsupported](https://img.shields.io/badge/unsupported-d73a49) |
| Terminal.app | ![not tested](https://img.shields.io/badge/not%20tested-lightgrey) |
| Kitty | ![not tested](https://img.shields.io/badge/not%20tested-lightgrey) |
| WezTerm | ![not tested](https://img.shields.io/badge/not%20tested-lightgrey) |
| Alacritty | ![not tested](https://img.shields.io/badge/not%20tested-lightgrey) |
| Warp | ![not tested](https://img.shields.io/badge/not%20tested-lightgrey) |
| Rio | ![not tested](https://img.shields.io/badge/not%20tested-lightgrey) |

### Optional

- **Language servers** for autocomplete, errors and go to definition. When one is missing, click the red dot in the footer to install it.

  | Language | Server |
  |---|---|
  | Go | `gopls` |
  | Rust | `rust-analyzer` |
  | TypeScript / JavaScript | `typescript-language-server` |
  | Python | `pyright-langserver` |
  | C / C++ | `clangd` |
  | Lua | `lua-language-server` |
  | Zig | `zls` |

- **`ffmpeg`** to play videos.

## Features

| | |
|---|---|
| **Editor** | Syntax highlighting, wrap, undo, find, mouse selection |
| **Explorer** | Icons, git status, live updates, right-click actions |
| **Tabs** | Drag to reorder, preview tabs |
| **Language servers** | Autocomplete, errors and warnings, hover docs, go to definition |
| **Command palette** | Files, `>` commands, `#` tabs, `@` symbols, `:` line |
| **Preview** | Markdown and JSON rendered, toggle to code |
| **Media** | Images, GIFs, SVG; video with `ffmpeg` |
| **Git** | Changed lines, branch, diff view |
| **Settings** | Live theme preview, editable keys |

### Command palette

Find files, run commands, change settings and jump to symbols without leaving the keyboard.

![Finding the status bar, browsing settings commands and jumping to a symbol with @](docs/media/palette.gif)

### Language servers

Hover documentation and go to definition, here with `gopls`.

![Hover documentation for Buf, then jumping to its definition](docs/media/lsp.gif)

### Settings

Syntax themes apply live while you browse them, with a code sample to compare colors.

![Opening settings and previewing syntax themes from the dropdown](docs/media/settings.gif)

### Markdown preview

Markdown and JSON open rendered; one key switches between the preview and the code.

![This README rendered, scrolled, then toggled to code and back](docs/media/markdown.gif)

## Usage

```sh
tie                          # open the current folder
tie ~/code/project           # open a folder
tie ~/code/project/main.go   # open a file; its folder becomes the project
```

## Keys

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

Settings live in `~/.config/tie/` (or `$XDG_CONFIG_HOME/tie/`). The settings modal writes them for you, but you can also edit them by hand. Each file only needs the values you want to change; everything else keeps its default.

| File | Holds |
|---|---|
| `settings.json` | syntax theme, tab width, word wrap, explorer width, hidden files, media quality, status bar layout, … |
| `keymap.json` | keybindings for the editor, explorer and everywhere else |
| `icons.json` | file icons by name and extension, and interface glyphs |
| `languages.json` | language servers, how to install them and which file extensions use them |
| `menus.json` | menu bar, right-click menus and the command palette's commands |
| `theme.json` | editor colors; set only the ones you want to change |

## Built with

- [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Bubbles](https://github.com/charmbracelet/bubbles) and [Lip Gloss](https://github.com/charmbracelet/lipgloss) for the interface
- [Glamour](https://github.com/charmbracelet/glamour) for Markdown preview
- [Chroma](https://github.com/alecthomas/chroma) for syntax highlighting and themes
- [Nerd Fonts](https://www.nerdfonts.com/) for icons
- [fsnotify](https://github.com/fsnotify/fsnotify) for live file updates
- [sahilm/fuzzy](https://github.com/sahilm/fuzzy) for palette search
- [oksvg](https://github.com/srwiley/oksvg) for SVG rendering

## License

[GPL-3.0](LICENSE)
