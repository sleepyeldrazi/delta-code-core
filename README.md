# delta-code-core

`delta-code-core` is a thin public extraction of the deterministic planner inside `delta-code`.

It keeps the part that is easiest to show publicly:

- prompt classification
- lightweight repo fingerprinting
- high-impact clarification questions
- default slot inference
- bounded work-order generation

It intentionally does not include:

- provider credentials
- gateway/runtime code
- auth, sessions, approvals, or web control surfaces
- benchmark harnesses tied to private environments

## Why This Exists

The original private project is broader than what makes sense to publish as-is.
This repo isolates the planning core so the public version is small, runnable, and reviewable.

## What It Does

Given a prompt and an optional workspace path, it produces a structured plan:

- task kind
- repo signals
- inferred slots
- clarification questions
- defaults and assumptions
- ordered work items with acceptance criteria

## Quick Start

```bash
go test ./...

go run ./cmd/delta-code-core plan \
  --prompt "make an idle clicker game in react with a forest theme" \
  --format markdown
```

Against an existing repo:

```bash
go run ./cmd/delta-code-core plan \
  --prompt "fix the failing tests in internal/app and keep the patch minimal" \
  --workdir /path/to/repo \
  --format json
```

## Example Output

```bash
go run ./cmd/delta-code-core plan \
  --prompt "read the README and perform Phase 1 from TODO.md as one batch" \
  --workdir /path/to/repo \
  --format brief
```

## Repo Layout

```text
cmd/delta-code-core/   CLI entrypoint
internal/planner/      deterministic planning and repo fingerprinting
```

## Status

This is a demo/core cut, not the full private system.
The goal is to show the planning approach in isolation.

## License

MIT
