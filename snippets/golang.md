---
name: golang
description: Go project conventions for coding agents.
version: 0.1.0
tags:
  - go
  - backend
dependencies: []
---

## Go

- Run `gofmt` on every edited Go file before finishing. Use `goimports` as well when imports are added, removed, or reorganized.
- Keep package APIs small, explicit, and focused. Avoid exporting identifiers unless they are needed outside the package.
- Return contextual errors instead of swallowing failures. Prefer wrapping errors with `%w` when callers may need to inspect the underlying cause.
- Keep error messages lowercase and without trailing punctuation unless the message includes a proper noun or formatted sentence.
- Prefer table-driven tests for branching behavior, edge cases, and input/output variations.
- Add or update tests when changing public behavior, bug fixes, parsing logic, validation rules, concurrency behavior, or error handling.
- Verify changes with `go test ./...` when tests are available. If the repository defines a narrower documented test command, use that command instead.
- Run `go test -race ./...` when editing goroutines, channels, shared state, locks, caches, or other concurrency-sensitive code.
- Avoid introducing new dependencies unless the standard library is insufficient or the dependency is already used in the project.
- Keep `context.Context` as the first parameter after the receiver for request-scoped operations, cancellation, deadlines, or external calls.
- Do not store `context.Context` in structs unless the project already follows that pattern for a documented reason.
- Prefer clear, simple code over clever abstractions. Follow existing package structure and naming conventions before introducing new patterns.
