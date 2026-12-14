---
name: self-review
description: Critically review a tie change for correctness, clarity and unnecessary complexity. Use after implementation, before handoff, or when asked to grill a diff.
---

# Self-review

Inspect the actual patch, including relevant new files. Separate the requested work from pre-existing edits.

1. For a bug, trace the failing path and other entry points. For a refactor, compare the same interaction before and after. Check folders with more than six Go files, including tests for responsibilities that can move with their tests. Challenge any new exports or wrappers needed by the split.
2. Pick the most plausible way to break this change. Examples include closing a tab before a result returns, releasing a drag outside its pane, resizing after a scroll or failing a save. Exercise only relevant cases.
3. Read the changed functions from the caller down. Can a better name remove a comment? Can a guard disappear by fixing state ownership? Can an existing operation replace a new helper? Remove unnecessary complexity without weakening error handling.
4. Review existing and new tests in scope. For each deletion, identify the surviving proof or the retired requirement. Check moved tests still run in their new package and exercise the same behaviour.
5. For implementation work, fix verified issues, re-run affected checks and read the revised diff again. Stop when no concrete issue remains. For review-only requests, report findings with locations and reproduction steps without editing.

Finish with the evidence and remaining limitations. Avoid speculative findings and unrelated cleanup.
