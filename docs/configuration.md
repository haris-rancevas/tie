# Configuration

Settings live in `~/.config/tie/` (or `$XDG_CONFIG_HOME/tie/`). The settings modal writes them for you, but you can also edit them by hand. Each file only needs the values you want to change; everything else keeps its default.

| File | Holds |
|---|---|
| `settings.json` | syntax theme, tab width, word wrap, explorer width, hidden files, media quality, status bar layout, … |
| `keymap.json` | keybindings for the editor, explorer and everywhere else |
| `icons.json` | interface labels and optional file and folder icons |
| `languages.json` | language servers, how to install them, which file extensions use them and settings sent to each server |
| `snippets.json` | your own snippets, per language, in the VS Code format, e.g. `"typescript": { "log": { "prefix": "lg", "body": "console.log($1)" } }`; they add to the bundled [friendly-snippets](https://github.com/rafamadriz/friendly-snippets) and replace any with the same prefix |
| `menus.json` | menu bar, right-click menus and the command palette's commands |
| `theme.json` | editor colors; set only the ones you want to change |

The defaults are in [`config/`](../config).

## Language servers

Any language server that speaks LSP over standard input and output works. When a file has no server, the footer shows `LSP` with a red dot: click it to add a server by its command, or to open `languages.json`. Click a running server's name and choose Replace to swap it for another. You can also add one to `languages.json` in your settings folder by hand. Your file adds to the bundled servers; it does not replace them. For example, this runs ElixirLS for `.ex` and `.exs` files:

```json
{
  "servers": { "elixir": ["elixir-ls"] },
  "roots": { "elixir": ["mix.exs"] },
  "install": { "elixir": ["brew", "install", "elixir-ls"] },
  "extensions": {
    ".ex": { "server": "elixir", "languageId": "elixir" },
    ".exs": { "server": "elixir", "languageId": "elixir" }
  }
}
```

`servers` is the command and its arguments. `extensions` picks the server and the LSP language ID for each extension, and `files` does the same for whole file names such as `Dockerfile`. `roots` lists files that mark a project's root, `install` is the command tie offers when the server is missing, and `settings` holds settings sent to the server. Pointing a bundled extension such as `.py` at another server replaces the default for it. The footer names the running server, in green while it works and red when it fails.

## Icons

In `icons.json`, use a one-cell symbol or `@name:fallback` for a [bundled SVG](../internal/ui/media/assets) with a one-cell text alternative. For example, `{"ui": {"back": "@arrow:←"}}` uses the arrow image, and `←` if the image can't be drawn. An empty fallback, as in `"githubLink": "@brand-github:"`, shows nothing then.

Rendered Markdown uses `ui.githubLink`, `ui.folderLink` and `ui.fileLink` before links, `ui.copy` on code blocks, `ui.copyHover` under the pointer, `ui.copied` after a click and `ui.alerts` for note, tip, important, warning and caution alerts. The status bar shows a hovered link after the file name and `ui.breadcrumb`, with `ui.externalLink`, `ui.anchorLink`, `ui.fileLink` or `ui.folderLink` for where it goes. Set any of them to `""` to leave it out. `ui.rounded` draws the rounded ends of inline code, badges, code blocks and menu rows; where images are not available they stay square. Above the editor, `ui.breadcrumb` separates the folders of the open file: click a folder to show it in the explorer, or a separator to list that folder.

Files show the icon for their name in `byName`, else their longest extension in `byExtension`, so `app.test.ts` matches `.test.ts` before `.ts`, else `file`. For example, `{"byExtension": {".go": {"glyph": "@file-go:", "color": "#68cdf2"}}}` sets the Go icon and its colour. Folders show `ui.collapsed` or `ui.expanded` in the same column, plus `folder` and `folderOpen` when you set them. While the pointer is over the explorer, `ui.indentGuide` draws a line under each folder. A hovered tab shows `ui.tabClose` in place of its icon. `ui.preview` and `ui.code` draw the switch above Markdown and JSON. The command palette's search field starts with `ui.palette`. The status bar shows `ui.branch`, then commits ahead and behind with `ui.ahead` and `ui.behind`, then added, modified and deleted files with `ui.added`, `ui.changed` and `ui.deleted`.
