---
name: verify
description: Verify a tie patch using focused Go tests, CI checks and applicable macOS terminal interactions. Use before handoff or submission.
---

# Verify

Run `go vet ./...` and `go test ./...` from the repository root for Go changes. Respect the user's execution boundary. For visible changes, use [ui-review](../ui-review/SKILL.md) in an isolated Docker environment before pushing and show paired screenshots in chat on every run. Local Docker requires explicit permission. Keep the application and tests inside the containers.

1. Match the changed behaviour to the smallest package that can observe it. Confirm the named test ran with `-v`. A successful command with no matching tests proves nothing.
2. Repeat the original reproduction and one relevant neighbouring case. For input changes, check the action reaches the intended pane and focus returns on exit. Use disposable files for writes.
3. Run the checks appropriate to the change after the final edit. For visible changes record terminal, dimensions and before/after evidence. Never claim a model test verified a real terminal.
4. Check `git diff --check`, the staged diff and relevant untracked files. Keep unrelated work intact. Report passed, failed and skipped checks with reasons.
