# Configuration

Settings live in `~/.config/tie/` (or `$XDG_CONFIG_HOME/tie/`). The settings modal writes them for you, but you can also edit them by hand. Each file only needs the values you want to change; everything else keeps its default.

| File | Holds |
|---|---|
| `settings.json` | syntax theme, tab width, word wrap, explorer width, hidden files, media quality, status bar layout, … |
| `keymap.json` | keybindings for the editor, explorer and everywhere else |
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
