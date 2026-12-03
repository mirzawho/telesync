---
name: tdd-go
description: Write behavior-first Go tests using telesync's existing seams.
---

# TDD in Go

For Direct Change, reuse an existing meaningful failing regression, or add a
focused regression before changing behavior. Run it, implement the smallest
change in small increments, and refactor with tests green. Add necessary
internal APIs and test seams during implementation; complete boundary coverage
as the patch develops. Not every future acceptance test must execute before
its production API is implemented. A temporary `panic("not implemented")`
body is acceptable when an exported signature is needed to make a real red
test.

Distinguish an executed behavioral failure from a missing-API compile failure
and an environment failure; none is evidence of the others. Never weaken
assertions, hide failures with new skips, or leave critical coverage
permanently excluded behind preparation-only build tags to claim success.
For preparation only, follow the missing-API exception and mandatory stop in
`.agents/workflows/prepare-change.md`; neither prevents normal Red → Green
iteration in Direct Change.

Use external test packages where practical, table tests with `t.Run`,
`t.TempDir()`, and user-visible behavior assertions. Do not add a mocking
framework. The existing seam list is in `references/test-seams.md`.
