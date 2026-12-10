# Configuration

Settings live in `~/.config/tie/` (or `$XDG_CONFIG_HOME/tie/`). The settings modal writes them for you, but you can also edit them by hand. Each file only needs the values you want to change; everything else keeps its default.

| File | Holds |
|---|---|
| `settings.json` | syntax theme, tab width, word wrap, explorer width, hidden files, media quality, status bar layout, … |
| `keymap.json` | keybindings for the editor, explorer and everywhere else |
| `icons.json` | file icons by name and extension, and interface glyphs |
| `icons-plain.json` | the plain symbol drawn for each icon in terminals without Nerd Font symbols (see [Icons](../README.md#icons)) |
| `languages.json` | language servers, how to install them, which file extensions use them, settings sent to each server, and `plainText`: file names and extensions that open as plain text when tie has no colours for them |
| `snippets.json` | your own snippets, per language, in the VS Code format, e.g. `"typescript": { "log": { "prefix": "lg", "body": "console.log($1)" } }`; they add to the bundled [friendly-snippets](https://github.com/rafamadriz/friendly-snippets) and replace any with the same prefix |
| `menus.json` | menu bar, right-click menus and the command palette's commands |
| `theme.json` | editor colors; set only the ones you want to change |

The defaults are in [`config/`](../config).

## init.lua

`~/.config/tie/init.lua` is optional. tie loads the JSON files first, then runs `init.lua` on top of them, so a value set in `init.lua` wins.

```lua
tie.opt.tabWidth = 2
tie.opt.wordWrap = true
tie.opt.statusBar = { left = { "file", "diagnostics" } }

tie.keymap.set("editor", "ctrl+l", "lineEnd")
tie.keymap.set("global", "<C-s>", "save")

require("keys")
```

- `tie.opt.<name>` takes the same names and values as `settings.json`. A nested value like `statusBar` only changes the fields you give it.
- Reading `tie.opt.<name>` gives the current value. Lists are set whole: `tie.opt.statusBar.left` can be read with `#`, `[i]` and `ipairs`, but changing it in place (an item, `table.insert`, `table.remove`) is an error. Copy it into a new table and set `tie.opt.statusBar = {left = copy}` instead.
- `tie.keymap.set(scope, key, action)` binds a key. The scope is `global`, `editor` or `tree`, and the action is one from the default [`keymap.json`](../config/keymap.json) for that scope or from [`menus.json`](../config/menus.json).
- Keys are written the tie way (`ctrl+s`, `alt+x`, `shift+tab`) or the Neovim way (`<C-s>`, `<M-x>`, `<S-Tab>`, `<CR>`, `<Esc>`, `<Tab>`, `<BS>`, `<Space>`, `<Up>`, `<Down>`, `<Left>`, `<Right>`, `<Home>`, `<End>`, `<PageUp>`, `<PageDown>`). `<leader>` and other keys aren't supported.
- `require("keys")` loads `~/.config/tie/lua/keys.lua`. Lua's `io`, `os`, `dofile` and `loadfile` aren't available.

If `init.lua` has a mistake, tie starts with only the JSON settings, applies nothing from `init.lua`, and shows the error in the status bar, e.g. `init.lua:3: … (init.lua not applied)`.

In the settings modal, a setting or keybinding set in `init.lua` shows its value with an `init.lua` label and can't be changed there. Edit it in `init.lua` instead. Changes you make to other settings in the modal are still saved to the JSON files, and the values from `init.lua` are never written into them.
