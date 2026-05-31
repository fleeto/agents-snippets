---
name: python
description: Python project conventions for coding agents.
version: 0.1.0
tags:
  - python
  - backend
dependencies: []
---

## Python

- Use the project’s existing package manager and environment workflow first, such as `uv`, `poetry`, `pipenv`, `pip-tools`, or `venv` with `pip`.
- Prefer virtual environments and never commit generated environments, dependency folders, caches, build artifacts, or coverage outputs.
- Keep formatting, linting, typing, and test commands aligned with the project’s existing tooling. Do not introduce a new formatter, linter, type checker, or test runner unless asked.
- Run the narrowest relevant test command first, then broader suites when the change affects shared behavior, public APIs, configuration, packaging, or dependencies.
- Add or update tests when changing public behavior, bug fixes, parsing logic, validation rules, serialization, database access, concurrency, or error handling.
- Add type hints where they clarify public interfaces, complex data shapes, callbacks, async boundaries, or values crossing module/package boundaries.
- Preserve existing typing style. Do not convert a project between loose typing and strict typing unless explicitly requested.
- Prefer explicit exceptions with contextual messages. Avoid bare `except`, silent failure, and broad exception handling unless the code immediately re-raises or adds meaningful context.
- Keep imports organized according to the project’s existing toolchain. Remove unused imports and avoid import-time side effects when practical.
- Use `pathlib` for filesystem paths in new code unless the surrounding code consistently uses `os.path`.
- Avoid mutable default arguments. Use `None` sentinels or `default_factory` where appropriate.
- Prefer dataclasses, `TypedDict`, `NamedTuple`, or small plain classes for structured data when they improve clarity over untyped dictionaries.
- For async code, preserve cancellation behavior and avoid blocking the event loop with synchronous I/O, sleeps, or CPU-heavy work.
- Avoid adding new runtime dependencies unless the standard library or existing dependencies are insufficient.
- Follow existing module layout, naming conventions, and public API boundaries before introducing new abstractions.
