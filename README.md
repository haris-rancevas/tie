<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/logo-dark.gif">
    <img src="docs/logo-light.gif" alt="tie" height="80">
  </picture>
</p>

<p align="center">A fast, mouse-friendly code editor for your terminal.</p>

<p align="center">
  <a href="https://github.com/haris-rancevas/tie/releases/latest"><img src="https://img.shields.io/github/v/release/haris-rancevas/tie" alt="Latest release"></a>
  <a href="https://github.com/haris-rancevas/tie/actions/workflows/test.yml"><img src="https://img.shields.io/github/actions/workflow/status/haris-rancevas/tie/test.yml?branch=main&label=tests" alt="Tests"></a>
  <img src="https://img.shields.io/github/go-mod/go-version/haris-rancevas/tie?logo=go&logoColor=white" alt="Go version">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-GPL--3.0-blue" alt="License: GPL-3.0"></a>
</p>

<p align="center"><img src="docs/media/hero.gif" width="75%" alt="Typing &quot;tie .&quot; in a terminal, clicking through the explorer to a file, then switching the syntax theme from the palette"></p>

**tie** is a minimal IDE for people who live in the terminal but don’t want to learn Vim. It has the basics without the bloat: explorer, tabs, command palette, language servers and previews.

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

## Install

> [!WARNING]
> **tie** currently supports the [Ghostty](https://ghostty.org) and [cmux](https://cmux.com) macOS terminals. Other terminals might not work as expected yet, but support will expand.

### Prebuilt binary

```sh
mkdir -p ~/.local/bin && curl -fsSL "https://github.com/haris-rancevas/tie/releases/latest/download/tie_Darwin_$(uname -m).tar.gz" | tar -xz -C ~/.local/bin tie
```

This downloads the latest [release](https://github.com/haris-rancevas/tie/releases/latest) for your Mac into `~/.local/bin`. File icons work out of the box in Ghostty and cmux; elsewhere **tie** draws plain symbols until you set up [file icons](#file-icons).

### From source

You need Go 1.27 or newer.

```sh
tmp=$(mktemp -d) && git clone --depth 1 https://github.com/haris-rancevas/tie.git "$tmp" && make -C "$tmp" install; rm -rf "$tmp"
```

This builds **tie** in a temporary folder, puts the `tie` binary in `~/.local/bin`, then removes the folder. Add `BIN_DIR=/some/dir` after `install` to install somewhere else.

### Optional extras

Autocomplete, errors and go to definition come from language servers. **tie** starts the right one when you open a file:

- <img src="https://img.shields.io/badge/-555?logo=go&logoColor=white" alt="Go" align="absmiddle"> [gopls](https://github.com/golang/tools/tree/master/gopls)
- <img src="https://img.shields.io/badge/-555?logo=rust&logoColor=white" alt="Rust" align="absmiddle"> [rust-analyzer](https://github.com/rust-lang/rust-analyzer)
- <img src="https://img.shields.io/badge/-555?logo=typescript&logoColor=white" alt="TypeScript" align="absmiddle"> <img src="https://img.shields.io/badge/-555?logo=javascript&logoColor=white" alt="JavaScript" align="absmiddle"> [typescript-language-server](https://github.com/typescript-language-server/typescript-language-server)
- <img src="https://img.shields.io/badge/-555?logo=python&logoColor=white" alt="Python" align="absmiddle"> [pyright](https://github.com/microsoft/pyright)
- <img src="https://img.shields.io/badge/-555?logo=c&logoColor=white" alt="C" align="absmiddle"> <img src="https://img.shields.io/badge/-555?logo=cplusplus&logoColor=white" alt="C++" align="absmiddle"> [clangd](https://github.com/clangd/clangd)
- <img src="https://img.shields.io/badge/-555?logo=lua&logoColor=white" alt="Lua" align="absmiddle"> [lua-language-server](https://github.com/LuaLS/lua-language-server)
- <img src="https://img.shields.io/badge/-555?logo=zig&logoColor=white" alt="Zig" align="absmiddle"> [zls](https://github.com/zigtools/zls)

If one is missing, **tie** prompts you to install it.

Videos play when [FFmpeg](https://ffmpeg.org) is installed.

#### File icons

File icons come from [Nerd Fonts](https://www.nerdfonts.com/). Terminals that cannot draw them get plain symbols instead. Restart **tie** after changing a font.

| Terminal | What to do |
| --- | --- |
| Ghostty, cmux, kitty, WezTerm | Nothing, they ship the icons. |
| iTerm2 | Run `brew install --cask font-symbols-only-nerd-font`, then in **Settings → Profiles → Text** tick **Use a different font for non-ASCII text** and pick **Symbols Nerd Font Mono**. Your text font stays as it is. |
| Terminal.app | Run `brew install --cask font-jetbrains-mono-nerd-font` (or the Nerd Font version of any font you like), then in **Settings → Profiles → Text → Font** pick **JetBrainsMono Nerd Font Mono**. Terminal.app has no separate icon font, so this changes your text font too. |

## Getting started

Open the current folder:

```sh
tie
```

Open another folder:

```sh
tie ~/code/project
```

Shortcuts match desktop IDEs, with <kbd>ctrl</kbd> instead of <kbd>cmd</kbd>. See them all in Settings → Keybindings.

## Configuration

Settings live in `~/.config/tie/`. The settings modal writes them for you; see [docs/configuration.md](docs/configuration.md) to edit them by hand.

## Credits

**tie** is built on [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Bubbles](https://github.com/charmbracelet/bubbles) and [Lip Gloss](https://github.com/charmbracelet/lipgloss) for the interface, [Glamour](https://github.com/charmbracelet/glamour) for Markdown, [Chroma](https://github.com/alecthomas/chroma) for syntax highlighting, [Nerd Fonts](https://www.nerdfonts.com/) for icons, [fsnotify](https://github.com/fsnotify/fsnotify) for live file updates, [sahilm/fuzzy](https://github.com/sahilm/fuzzy) for palette search, [oksvg](https://github.com/srwiley/oksvg) for SVG and [friendly-snippets](https://github.com/rafamadriz/friendly-snippets) for snippets.

---

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/logo-dark.gif">
    <img src="docs/logo-light.gif" alt="tie" height="72">
  </picture>
</p>

<p align="center">
  <a href="https://github.com/haris-rancevas/tie/issues/new">Report a bug</a> ·
  <a href="https://github.com/haris-rancevas/tie/issues/new">Request a feature</a> ·
  <a href="https://github.com/haris-rancevas/tie/releases">Releases</a>
</p>

<p align="center">Released under <a href="LICENSE">GPL-3.0</a>.</p>
