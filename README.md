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

**tie** is a minimal IDE for people who live in the terminal and are tired of switching to a desktop IDE, but don't want to learn Vim keybindings either. It has the basics without the bloat: a file explorer, tabs, a command palette, language servers and rendered previews. It works out of the box with a simple config, and you can drive all of it with the mouse or the keyboard.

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

<p>
  <img src="https://img.shields.io/badge/Ghostty-supported-2ea44f" alt="Ghostty: supported">
  <img src="https://img.shields.io/badge/cmux-supported-2ea44f" alt="cmux: supported">
  <img src="https://img.shields.io/badge/iTerm2-unsupported-d73a49" alt="iTerm2: unsupported">
  <img src="https://img.shields.io/badge/Terminal.app-unsupported-d73a49" alt="Terminal.app: unsupported">
  <img src="https://img.shields.io/badge/Kitty-not%20tested-lightgrey" alt="Kitty: not tested">
  <img src="https://img.shields.io/badge/WezTerm-not%20tested-lightgrey" alt="WezTerm: not tested">
  <img src="https://img.shields.io/badge/Alacritty-not%20tested-lightgrey" alt="Alacritty: not tested">
  <img src="https://img.shields.io/badge/Warp-not%20tested-lightgrey" alt="Warp: not tested">
  <img src="https://img.shields.io/badge/Rio-not%20tested-lightgrey" alt="Rio: not tested">
</p>

### Optional extras

Autocomplete, errors and go to definition come from language servers. **tie** starts the right one when you open a file: `gopls` for Go, `rust-analyzer` for Rust, `typescript-language-server` for TypeScript and JavaScript, `pyright-langserver` for Python, `clangd` for C and C++, `lua-language-server` for Lua and `zls` for Zig. If one is missing, **tie** prompts you to install it.

Videos play when [FFmpeg](https://ffmpeg.org) is installed.

## Getting started

```sh
tie                          # open the current folder
tie ~/code/project           # open a folder
tie ~/code/project/main.go   # open a file; its folder becomes the project
```

Most shortcuts are the ones you know from desktop IDEs, with <kbd>ctrl</kbd> in place of <kbd>cmd</kbd>: <kbd>ctrl</kbd> + <kbd>p</kbd> finds a file or runs any command, <kbd>ctrl</kbd> + <kbd>s</kbd> saves. Every shortcut is listed, and can be changed, in Settings → Keybindings (<kbd>ctrl</kbd> + <kbd>o</kbd>). Everything in the menus also works with the mouse.

## Features

<table>
<tr>
<td width="50%" valign="top">
<h3>Command palette</h3>
<p>One box for files, <kbd>&gt;</kbd> commands and settings, <kbd>@</kbd> symbols, <kbd>#</kbd> tabs and <kbd>:</kbd> lines.</p>
<img src="docs/media/palette.gif" alt="Opening the palette from its button to find a file, browse settings commands and jump to a symbol with @">
</td>
<td width="50%" valign="top">
<h3>Language servers</h3>
<p>Documentation on hover and go to definition with <kbd>ctrl</kbd> + click.</p>
<img src="docs/media/lsp.gif" alt="Hovering MoveTo with the mouse for its documentation, then ctrl+clicking to its definition">
</td>
</tr>
<tr>
<td width="50%" valign="top">
<h3>Suggestions</h3>
<p>Suggestions with signatures and snippets as you type, alongside syntax highlighting, word wrap, undo/redo, find and mouse selection.</p>
<img src="docs/media/complete.gif" alt="Clicking at the end of a line, typing m.Buf.Ins and accepting Insert from the suggestions">
</td>
<td width="50%" valign="top">
<h3>Problems</h3>
<p>Errors and warnings in the gutter, at the end of the line, and as counts on tabs, the explorer and the footer.</p>
<img src="docs/media/problems.gif" alt="Typing two broken lines; errors appear in the gutter, on the tab, in the explorer and in the footer, and hovering one shows its message">
</td>
</tr>
<tr>
<td width="50%" valign="top">
<h3>Explorer and tabs</h3>
<p>File icons, git status, problem counts, live updates and right-click actions; tabs drag to reorder and open as previews.</p>
<img src="docs/media/explorer.gif" alt="Clicking folders open, opening and scrolling editor.go, then creating notes.md from the right-click menu">
</td>
<td width="50%" valign="top">
<h3>Git</h3>
<p>Changed lines in the gutter, the branch in the footer, and the diff of the current file.</p>
<img src="docs/media/diff.gif" alt="Editing editor.go, saving from the File menu, then opening its diff from the View menu">
</td>
</tr>
<tr>
<td width="50%" valign="top">
<h3>Themes and settings</h3>
<p>Syntax themes apply live while you browse them, and every keybinding can be changed from the same panel.</p>
<img src="docs/media/settings.gif" alt="Opening settings from the File menu and previewing syntax themes by hovering the dropdown">
</td>
<td width="50%" valign="top">
<h3>Previews</h3>
<p>Markdown and JSON open rendered; images, GIFs and SVG show inline, and video plays with <a href="https://ffmpeg.org">FFmpeg</a>.</p>
<img src="docs/media/markdown.gif" alt="Opening the configuration guide from the explorer, then switching between code and preview from the tab bar">
</td>
</tr>
</table>

## Configuration

Settings live in `~/.config/tie/`. The settings modal writes them for you; see [docs/configuration.md](docs/configuration.md) to edit them by hand.

## Credits

**tie** is built on [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Bubbles](https://github.com/charmbracelet/bubbles) and [Lip Gloss](https://github.com/charmbracelet/lipgloss) for the interface, [Glamour](https://github.com/charmbracelet/glamour) for Markdown, [Chroma](https://github.com/alecthomas/chroma) for syntax highlighting, [Nerd Fonts](https://www.nerdfonts.com/) for icons, [fsnotify](https://github.com/fsnotify/fsnotify) for live file updates, [sahilm/fuzzy](https://github.com/sahilm/fuzzy) for palette search and [oksvg](https://github.com/srwiley/oksvg) for SVG.

## License

[GPL-3.0](LICENSE)
