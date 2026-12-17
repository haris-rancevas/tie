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
  <br>
  <img src="https://img.shields.io/badge/platform-macOS-black?logo=apple&logoColor=white" alt="Platform: macOS">
  <a href="#terminals"><img src="https://img.shields.io/badge/supported-Ghostty%20%C2%B7%20cmux%20%C2%B7%20Rex-3551F3" alt="Supported: Ghostty, cmux and Rex"></a>
</p>

<p align="center"><img src="docs/media/hero.gif" width="75%" alt="Opening the bun-api example with tie ., previewing its README, adding a GET /users/count route with suggestions, then asking Claude Code in a split pane to write its test"></p>

<picture><source media="(prefers-color-scheme: dark)" srcset="docs/icon-dark.svg"><img src="docs/icon-light.svg" height="22" align="absmiddle" alt="tie"></picture> is an IDE for people who live in the terminal but don’t want to learn Vim. Tabs, a file explorer, autocomplete, go to definition and the rest of the basics work out of the box, all with mouse support. One small binary, nothing to configure.

## Features

<table>
<tr>
<td width="50%" valign="top">
<h3>Command palette</h3>
<p>One box for files, <kbd>%</kbd> text in every file, <kbd>@</kbd> symbols, <kbd>&gt;</kbd> commands and settings, <kbd>#</kbd> tabs and <kbd>:</kbd> lines.</p>
<img src="docs/media/palette.gif" alt="Searching the project for uptime with %, adding a version field to the health route, then jumping to the delete route with @">
</td>
<td width="50%" valign="top">
<h3>Language servers</h3>
<p>Documentation and signatures on hover, and go to definition with <kbd>ctrl</kbd> + click, from any language server.</p>
<img src="docs/media/lsp.gif" alt="Hovering withLogging in app.ts for its signature, ctrl+clicking to its definition in logger.ts, then hovering its next parameter">
</td>
</tr>
<tr>
<td width="50%" valign="top">
<h3>Suggestions</h3>
<p>Suggestions, argument hints and snippets as you type, with their docs beside them.</p>
<img src="docs/media/complete.gif" alt="Renaming candidate in three places at once with ctrl+n, then adding a /ping route with Response suggested and its signature shown">
</td>
<td width="50%" valign="top">
<h3>Problems</h3>
<p>Errors and warnings in the gutter and as counts on tabs, the explorer and the footer, with the message on hover.</p>
<img src="docs/media/problems.gif" alt="app.ts opens with two errors and a warning in the gutter, on the tab, in the explorer and the footer; hovering explains an error, and fixing handel and the extra argument clears both">
</td>
</tr>
<tr>
<td width="50%" valign="top">
<h3>Explorer</h3>
<p>Folders with git status, problem counts and live updates; create, rename and delete from the right-click menu, or drag to move.</p>
<img src="docs/media/explorer.gif" alt="Opening src and routes, creating version.ts from the right-click menu, then writing a /version route that shows as untracked">
</td>
<td width="50%" valign="top">
<h3>Git</h3>
<p>The diff of the current file, changed lines in the gutter and the branch in the footer.</p>
<img src="docs/media/diff.gif" alt="Changing the default port in config.ts, saving from the File menu, then opening its diff from the View menu">
</td>
</tr>
<tr>
<td width="50%" valign="top">
<h3>Settings</h3>
<p>Themes, editor, suggestions, files, layout, updates and keybindings in one panel; syntax themes apply live as you browse them.</p>
<img src="docs/media/settings.gif" alt="Opening settings from the File menu, previewing syntax themes by hovering the dropdown, picking dracula, then the Editor and Keybindings sections">
</td>
<td width="50%" valign="top">
<h3>Previews</h3>
<p>Markdown and JSON open rendered, with a switch to the code; images, GIFs and SVG show inline.</p>
<img src="docs/media/markdown.gif" alt="Adding a /users/count row to the README endpoint table, then switching to the rendered preview to see it">
</td>
</tr>
</table>

## Install

### Terminals

<picture><source media="(prefers-color-scheme: dark)" srcset="docs/icon-dark.svg"><img src="docs/icon-light.svg" height="22" align="absmiddle" alt="tie"></picture> runs in [Ghostty](https://ghostty.org), [cmux](https://cmux.com) and [Rex](https://superlogical.com/rex).

### Prebuilt binary

```sh
mkdir -p ~/.local/bin && curl -fsSL "https://github.com/haris-rancevas/tie/releases/latest/download/tie_Darwin_$(uname -m).tar.gz" | tar -xz -C ~/.local/bin tie
```

This downloads the latest [release](https://github.com/haris-rancevas/tie/releases/latest) for your Mac into `~/.local/bin`. The [icons](#icons) are bundled with tie.

### From source

You need Go 1.27 or newer.

```sh
tmp=$(mktemp -d) && git clone --depth 1 https://github.com/haris-rancevas/tie.git "$tmp" && make -C "$tmp" install; rm -rf "$tmp"
```

This builds tie in a temporary folder, puts the `tie` binary in `~/.local/bin`, then removes the folder. Add `BIN_DIR=/some/dir` after `install` to install somewhere else.

### Optional extras

Autocomplete, errors and go to definition come from language servers. tie starts the right one when you open a file:

- <img src="https://img.shields.io/badge/-555?logo=go&logoColor=white" alt="Go" align="absmiddle"> [gopls](https://github.com/golang/tools/tree/master/gopls)
- <img src="https://img.shields.io/badge/-555?logo=rust&logoColor=white" alt="Rust" align="absmiddle"> [rust-analyzer](https://github.com/rust-lang/rust-analyzer)
- <img src="https://img.shields.io/badge/-555?logo=typescript&logoColor=white" alt="TypeScript" align="absmiddle"> <img src="https://img.shields.io/badge/-555?logo=javascript&logoColor=white" alt="JavaScript" align="absmiddle"> [typescript-language-server](https://github.com/typescript-language-server/typescript-language-server)
- <img src="https://img.shields.io/badge/-555?logo=python&logoColor=white" alt="Python" align="absmiddle"> [pyright](https://github.com/microsoft/pyright)
- <img src="https://img.shields.io/badge/-555?logo=c&logoColor=white" alt="C" align="absmiddle"> <img src="https://img.shields.io/badge/-555?logo=cplusplus&logoColor=white" alt="C++" align="absmiddle"> [clangd](https://github.com/clangd/clangd)
- <img src="https://img.shields.io/badge/-555?logo=lua&logoColor=white" alt="Lua" align="absmiddle"> [lua-language-server](https://github.com/LuaLS/lua-language-server)
- <img src="https://img.shields.io/badge/-555?logo=zig&logoColor=white" alt="Zig" align="absmiddle"> [zls](https://github.com/zigtools/zls)

If one is missing, tie prompts you to install it. Any other language server works too: click `LSP` in the footer to add one, or add it to `languages.json` as shown in [docs/configuration.md](docs/configuration.md#language-servers).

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

## Media files

Supported image formats:

- PNG, JPEG, GIF, WebP, BMP, TIFF, SVG
- HEIC, AVIF, JPEG XL, JPEG 2000, ICO, ICNS, PSD, TGA, OpenEXR, camera RAW (through macOS)

## Icons

tie uses [Pierre](https://pierre.computer) icons, drawn as images, so no icon font is needed. Their licences and notice are in [internal/ui/media/assets](internal/ui/media/assets) and in the `licenses` folder of every release archive.

## Credits

<picture><source media="(prefers-color-scheme: dark)" srcset="docs/icon-dark.svg"><img src="docs/icon-light.svg" height="22" align="absmiddle" alt="tie"></picture> is built on [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Bubbles](https://github.com/charmbracelet/bubbles) and [Lip Gloss](https://github.com/charmbracelet/lipgloss) for the interface, [Glamour](https://github.com/charmbracelet/glamour) for Markdown, [Chroma](https://github.com/alecthomas/chroma) for syntax highlighting, [Pierre Trees](https://github.com/pierrecomputer/pierre/tree/main/packages/trees) (Apache 2.0), [Pierre VS Code Icons](https://github.com/pierrecomputer/vscode-icons) (MIT) and [Pierre Icons](https://github.com/pierrecomputer/icons) (Apache 2.0) for icons, [fsnotify](https://github.com/fsnotify/fsnotify) for live file updates, [sahilm/fuzzy](https://github.com/sahilm/fuzzy) for palette search and suggestions, [oksvg](https://github.com/srwiley/oksvg) and [scanFT](https://github.com/srwiley/scanFT) for SVG and [friendly-snippets](https://github.com/rafamadriz/friendly-snippets) for snippets. Every release archive has their licences in its `licenses` folder.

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
