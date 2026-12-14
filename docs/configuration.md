# Configuration

Settings live in `~/.config/tie/` (or `$XDG_CONFIG_HOME/tie/`). The settings modal writes them for you, but you can also edit them by hand. Each file only needs the values you want to change; everything else keeps its default.

| File | Holds |
|---|---|
| `settings.json` | syntax theme, tab width, word wrap, explorer width, hidden files, media quality, status bar layout, … |
| `keymap.json` | keybindings for the editor, explorer and everywhere else |
| `icons.json` | file icons by name and extension, and interface glyphs |
| `languages.json` | language servers, how to install them, which file extensions use them, settings sent to each server, and `plainText`: file names and extensions that open as plain text when tie has no colours for them |
| `snippets.json` | your own snippets, per language, in the VS Code format, e.g. `"typescript": { "log": { "prefix": "lg", "body": "console.log($1)" } }`; they add to the bundled [friendly-snippets](https://github.com/rafamadriz/friendly-snippets) and replace any with the same prefix |
| `menus.json` | menu bar, right-click menus and the command palette's commands |
| `theme.json` | editor colors; set only the ones you want to change |

The defaults are in [`config/`](../config).

## Icons

In `icons.json`, use a single character for a literal icon or `@name:fallback` for a [bundled SVG](../internal/ui/media/assets) and a one-cell ASCII fallback. For example, `"glyph": "@go:G"` shows the Go logo when the terminal can display it and `G` otherwise. The color applies to text and monochrome icons. Multicolor logos keep their original colors.

If you previously copied font glyphs into `icons.json`, remove those overrides to use the bundled icons. The old `icons-plain.json` file is no longer read.
