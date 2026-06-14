# AGENTS.md

This project values readable, direct Go code over cleverness.

## Engineering Principles

- Prefer simple control flow and concrete types.
- Avoid unnecessary abstractions. Add one only when it removes real complexity in code that already exists.
- Keep data flow easy to follow. A contributor should be able to command-click through the code and understand how input becomes output.
- Measure before optimizing. Avoid premature optimization, but also avoid designs that are obviously wasteful or hard to improve.
- Keep code close to Ebitengine concepts. Do not abstract Ebitengine away just to make code easier to unit test.
- Let the code document the behavior. Use comments only for complex algorithms, non-obvious tradeoffs, source attribution, or surprising constraints.
- Do not add comments solely to disable linter warnings. Fix the code instead.
- Keep public APIs small. Prefer one obvious way to do something.
- Preserve the renderer boundary: Shrimpgloss adapts Lip Gloss-style terminal strings to Ebitengine. General game drawing, transforms, shaders, and composition belong to Ebitengine.
- Keep a human in the loop. When implementation reveals an unexpected constraint, ambiguous failure, or external decision point, stop and ask for direction instead of choosing a policy and continuing.

## Verification

- Build, dependency, formatting, linting, and example commands should live in the `Makefile`.
- Prefer `make` targets over spelling out raw tool commands when a target exists.
- Always run formatting before handing work back.
- Always run the configured lint step before handing work back.
- Native and WASM examples are part of verification for renderer changes.
- Tests are not required by default. Add tests only when they improve confidence without forcing extra abstractions or hiding Ebitengine behavior behind mocks.
- Manual verification through examples is acceptable when behavior is visual, Ebitengine-coupled, or browser/WASM-specific.

## Review Standard

- Review code for clarity first.
- Prefer code that is easy to read in one pass over code that is theoretically more general.
- If performance is a concern, add a measurement path before changing architecture.
- If a linter flags something, treat it as a design prompt rather than something to suppress.
- If a contribution requires explaining a lot of hidden machinery, simplify the machinery first.
