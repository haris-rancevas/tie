# Working on tie

tie is a mouse-friendly terminal IDE for macOS. Use the Go version in [go.mod](go.mod) and the existing Bubble Tea v1 API. Work from the current checkout. Check the diff and untracked files before editing so you preserve work already in progress.

## Working loop

1. **Investigate.** Describe one observable failure or desired outcome. Trace the input or background message to the owner of the state. Reproduce the failure before changing behaviour.
2. **Implement.** Fix the first incorrect decision. Follow an adjacent working path. Keep the diff to one problem and include every affected caller.
3. **Review.** Read your own diff as a reviewer. Try to break it with a realistic sequence, then look for code you can remove. Fix concrete findings and repeat until the result is correct and easy to follow.
4. **Verify.** Re-run the relevant checks after the last edit. Report what changed, the evidence and any unverified paths. Distinguish a pre-existing failure from one introduced here only when you have a baseline.

Use the local skills `investigate`, `self-review` and `verify` when available. The loop above also works in a fresh checkout without local skills.

For UI changes, follow [ui-review](.agents/skills/ui-review/SKILL.md) before pushing. Run checks in isolated Docker containers on a remote host or, with explicit permission, locally and show before-and-after screenshots in chat on every visual test run. Keep the push pending if the comparison is incomplete.

## Boundaries

- Keep personal settings, installed binaries and real documents intact. Use temporary files and an isolated project for destructive scenarios.
- Keep scratch notes, captures and temporary repros out of commits. Never discard someone else's edits to get a green run.
- Get explicit approval before committing, pushing, opening a PR or posting a comment. Show the proposed files and message before committing.
- Update the existing guide when a lasting constraint changes. Put user instructions in the README or [configuration guide](docs/configuration.md). Avoid repeating implementation details across documents.
