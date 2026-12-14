---
name: investigate
description: Trace a tie bug or proposed change through Go and Bubble Tea before editing. Use for reproduction, root-cause analysis and deciding where a fix belongs.
---

# Investigate

Read [the project guide](../../../AGENTS.md). Check the working tree and identify changes already present in the relevant files.

1. State the expected and observed result. Record the smallest input sequence, document state and terminal dimensions that matter.
2. Follow the actual path. For a shortcut, check the keymap and action registration. For a click, trace layout, capture and hit testing. For a background result, find who started it and which document or query now owns it.
3. Compare a working sibling path. Locate the first point where the state or message becomes wrong. Check other callers before deciding which package owns the fix.
4. Prove the explanation with a focused failing case or a repeatable terminal interaction. Identify a nearby case that must keep working.

If asked only to investigate, report the evidence and proposed scope without editing. Otherwise proceed with the smallest supported change.
