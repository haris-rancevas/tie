# Working on tie

**tie** is a mouse-friendly terminal IDE for macOS, written in Go with Bubble Tea. These rules apply to every change, whether a person or a coding agent makes it.

## Scope

- Make the smallest complete change that solves the task. One fix or feature per pull request.
- No features, options, abstractions or refactors the task didn't ask for.
- Finish everything the change touches: callers, tests, config, docs.
- Features that change behaviour need an agreed issue first; see [CONTRIBUTING.md](CONTRIBUTING.md).

## Layout

- Each feature owns its view, input and commands in its own package under `internal/` (explorer, tabs, palette, preview, settings, langserver, git, …).
- `internal/app` is a thin shell: layout, focus, routing and the update loop. Don't add feature logic there.
- Reuse what exists before adding anything: a helper in `internal/ui`, the theme in `internal/theme`, an existing config field.

## No magic values

- Icon glyphs go in `config/icons.json`, with a plain stand-in in `config/icons-plain.json`.
- Sizes, gaps and other numbers become named constants.
- New settings go in `config/settings.json` and `config/settings_schema.json`, so they appear in the settings panel.

## Code style

- Names should explain the code. Small functions with one job.
- No comments, except one line for a "why" the code can't show.
- Run `gofmt`. `go vet ./...` must be clean.

## Tests

- Write the failing test first, see it fail for the right reason, then make it pass.
- Test what a user sees: drive the model with keys and mouse messages and check the rendered view, not private details.
- Keep tests readable at a glance; prefer named helpers over dense table rows.

## Interface rules

- No F1–F12 bindings; they don't work on Mac keyboards. The Mac delete key arrives as `backspace`.
- Keyboard shortcuts show only in menus (dimmed, right-aligned) and in Settings → Keybindings; never in the status bar or hints.
- Menu labels never end in `…`.
- Design means layout: spacing and gaps before borders or colours.
- Supported terminals: Ghostty, cmux and iTerm2 on macOS.

## Done means

- `go vet ./...` and `go test ./...` pass.
- You ran **tie** (`make install`) and saw the change work.
- Commits use conventional subjects (`feat(scope): …`, `fix(scope): …`) and say why, what changed and how it was checked.
