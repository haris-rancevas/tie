---
name: ui-review
description: Test visible changes to tie before pushing. Run in isolated Linux containers and show before and after terminal screenshots inline in chat on every run, including failed comparisons.
---

# Visual review for tie

Run this for each visible change and again after any fix that changes the candidate. A push or commit still requires the user's separate approval.

## Before editing

1. Use a disposable remote Docker host or explicitly authorized local Docker. Keep tie, Kitty, Xvfb, builds and tests inside containers. On a local host, limit work to preparing snapshots, managing Docker and reading the output. Never attach the host display, upload source without permission, or run the tests directly on the laptop.
2. Read AGENTS.md. Save the pre-edit source in an isolated snapshot, including existing edits. Use HEAD only when it represents the intended baseline and name that choice in chat. For an already modified checkout without a pre-edit snapshot, explain the comparison. Never reset the user's tree.
3. Pick a repeatable case showing the affected UI. Use identical fixture content, keys, sizes, fonts and terminal versions on both sides. Test the affected interaction and a neighboring case. Never use real documents or personal configuration.

## Before push

On the approved Docker host with Bash and realpath, run this from the candidate's skill folder. Supply two clean source directories including the Go module files, embedded assets and tests. Exclude credentials, .git, local settings, captures and unrelated untracked files. Use the same frozen snapshots throughout the run.

    TIE_UI_DOCKER=1 bash runner/run.sh BEFORE AFTER NEW_OUTPUT_DIRECTORY

The flag guards against mistakes. Verify the Docker context and share only the scratch directory with its VM. The [launcher](runner/run.sh) builds the [runner image](runner/Dockerfile) with only the dependency manifests and capture helper. Image creation needs access to package and Go module registries. Source snapshots mount read-only in separate disposable containers with networking disabled. Use a disposable Docker profile to isolate images and caches. Stop it after collecting results if you started it.

The [capture helper](runner/capture.py) requests 120×34 cells under Xvfb and captures the actual Kitty window. The explorer, Settings and Command Palette run with Kitty graphics and forced text icons. The legacy `ascii` switch forces text on both old and new builds. Add cases to `CASES` for other shortcuts returning to the explorer on Escape. Exercise mouse and resize changes with targeted interaction tests. A text-mode Kitty capture does not establish how T3 Code, iTerm2 or another renderer paints that screen.

Inspect the images even on nonzero exit. The output folder contains paired PNGs at its root, original PNGs under before/ and after/, the image ID and both logs. Candidate vet and tests run after capture. If an overlay failed to open or the wrong content appeared, fail the case even if pixel bounds changed. Check icon size and color, alignment, clipping, stale pixels and unexpected changes. Compare the candidate snapshot to the intended push contents and rerun after changes.

## Every run, including failures

Return images using the chat's supported attachment transport. Show the real PNGs inline, labeled Before and After for each case, with terminal, dimensions, source revisions or snapshot IDs, and a short verdict. Include failed cases. If a capture is missing, show available images, name the missing side and explain the failure. Never substitute a mockup or a link the user cannot open. Remote filesystem paths alone are not chat attachments.

Keep the pre-push review incomplete until the final candidate has passing checks, correct interactions, visually reviewed pairs and visible chat attachments. Do not silently bless new baselines, install git hooks, commit, push or reinstall.
