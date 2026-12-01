# Configuration

Settings live in `~/.config/tie/` (or `$XDG_CONFIG_HOME/tie/`). The settings modal writes them for you, but you can also edit them by hand. Each file only needs the values you want to change; everything else keeps its default.

| File | Holds |
|---|---|
| `settings.json` | syntax theme, tab width, word wrap, explorer width, hidden files, media quality, status bar layout, … |
| `keymap.json` | keybindings for the editor, explorer and everywhere else |
| `icons.json` | file icons by name and extension, and interface glyphs |
| `languages.json` | language servers, how to install them, which file extensions use them, and settings sent to each server |
| `snippets.json` | snippets offered in suggestions, per language server, e.g. `"typescript": { "try": "try {\n\t$1\n} catch (${2:error}) {\n\t$0\n}" }` |
| `menus.json` | menu bar, right-click menus and the command palette's commands |
| `theme.json` | editor colors; set only the ones you want to change |

The defaults are in [`config/`](../config).
