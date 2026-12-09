# Contributing to tie

Thanks for helping. tie stays small on purpose, so contributions are welcome when they are small too.

## Before you start

- Small fixes (a typo, an obvious bug): open a pull request straight away.
- Anything else (a feature, a change in behaviour, a new setting): [open an issue](https://github.com/haris-rancevas/tie/issues/new) first and agree on it, so your work isn't wasted.

## Keep it small

One fix or one feature per pull request. Split bigger work into steps that each make sense on their own, and leave out refactors, renames or extras the change doesn't need. A reviewer should be able to read the whole diff in one sitting.

## Coding standards

The standards live in [docs/STANDARDS.md](docs/STANDARDS.md), written so both people and coding agents can follow them. Read it before your first change. In short:

- Test-driven development: write a failing test first, then the code.
- Vertical slice architecture: each feature lives in its own package under `internal/feature/` (see [Architecture](#architecture)).
- Small, complete changes with no extras.

## Architecture

tie is built from vertical slices on the [Elm Architecture](https://guide.elm-lang.org/architecture/). Each feature is its own package with a model, an `Update` and a `View`, and features talk to each other only through messages.

```
cmd/tie/            starts the program
config/             built-in defaults (JSON) and loading of your overrides
internal/
  app/              the shell: layout, focus, and routing messages between features
  feature/          one package per thing you see: editor, explorer, tabs, palette, preview, find, assist, settings, menubar, statusbar
  core/             no UI: text buffer, language server client, git, file operations and watching, search, snippets, updates
  ui/               shared UI pieces: theme, icons, menu, prompt, confirm, toast, media, pointer
```

Imports only go down this map:

| A package in | may import |
|---|---|
| `app` | anything |
| `feature/x` | `core`, `ui`, `config`, and `feature/editor` |
| `core/x` | `core`, `config` |
| `ui/x` | `ui`, `ui/theme`, `ui/icons`, `config` |

Where does my change go?

- A new feature: a new package under `internal/feature/`. It exports `New`, its `Model` with `Update` and `View`, and the messages it sends or accepts; everything else stays unexported.
- Two features need to work together: one sends a message and `app` routes it to the other. A feature never imports another feature, except `editor`.
- Logic with no screen (parsing, files, processes): `internal/core/`.
- A UI piece two or more features use: `internal/ui/`.
- `app` only wires things together. If you are writing a feature rule there, it belongs in the feature.

The full rules are in [docs/STANDARDS.md](docs/STANDARDS.md).

## Using an AI agent

Agents are welcome: AI helps build tie too, so a pull request made with an agent is judged like any other. Coding agents read [AGENTS.md](AGENTS.md) automatically, which points them to [docs/STANDARDS.md](docs/STANDARDS.md). You stay responsible for the result:

- run the change yourself, in the app and with the checks below;
- read and understand every line before you open the pull request.

## Run it locally

You need macOS and Go (version in `go.mod`).

```sh
make install       # builds tie into ~/.local/bin
go vet ./...       # the same checks CI runs
go test ./...
```

Try your change in Ghostty, cmux or iTerm2. If it changes something shown in the README previews, re-record them with `make demos`.

## Pull requests

- Title: plain words describing the fix or feature, e.g. "Palette finds files by folder name" or "Fix cursor jumping after undo".
- Commits: [Conventional Commits](https://www.conventionalcommits.org), e.g. `feat(palette): …`, `fix(editor): …`, `docs: …`.
- Description: what changed, why, and how you checked it. Add a screenshot for anything visible.
- Checks: CI runs `go vet` and `go test` on every pull request, and they must pass.

## License

By contributing you agree that your work is released under [GPL-3.0](LICENSE), like the rest of tie.
