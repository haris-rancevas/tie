# Configuration

Settings live in `~/.config/tie/` (or `$XDG_CONFIG_HOME/tie/`). The settings modal writes them for you, but you can also edit them by hand. Each file only needs the values you want to change; everything else keeps its default.

| File | Holds |
|---|---|
| `settings.json` | syntax theme, tab width, word wrap, explorer width, hidden files, media quality, status bar layout, … |
| `keymap.json` | keybindings for the editor, explorer and everywhere else |
| `icons.json` | interface labels and optional file and folder icons |
| `languages.json` | language servers, how to install them, which file extensions use them, settings sent to each server, and `plainText`: file names and extensions that open as plain text when tie has no colours for them |
| `snippets.json` | your own snippets, per language, in the VS Code format, e.g. `"typescript": { "log": { "prefix": "lg", "body": "console.log($1)" } }`; they add to the bundled [friendly-snippets](https://github.com/rafamadriz/friendly-snippets) and replace any with the same prefix |
| `menus.json` | menu bar, right-click menus and the command palette's commands |
| `theme.json` | editor colors; set only the ones you want to change |

The defaults are in [`config/`](../config).

## Icons

In `icons.json`, use a one-cell symbol or `@name:fallback` for a [bundled SVG](../internal/ui/media/assets) with a one-cell text alternative. For example, `{"ui": {"back": "@arrow-left:←"}}` uses the arrow image with Kitty graphics and `←` elsewhere.

The default explorer shows only the disclosure marks `ui.collapsed` and `ui.expanded` beside folders. To restore plain names after customizing icons, remove `file`, `folder`, `folderOpen`, `byName` and `byExtension` overrides. For example, `{"byExtension": {".go": {"glyph": "@go:G", "color": "#00add8"}}}` opts Go files into icons.
