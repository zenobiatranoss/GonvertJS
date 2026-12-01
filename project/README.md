# Project Structure

This directory is a non-invasive blueprint for organizing compiler work.
It does not move or replace the existing Go packages. Add notes, plans,
templates, and reports to the folders below as the project grows.

## Top-level folders

- `architecture/` - Records the long-lived design of the compiler and the reasons behind it.
- `compiler-core/` - Describes the front half of the compiler, from source text to lowered forms.
- `frontend/` - Covers everything a user touches before compilation starts.
- `backend/` - Covers JavaScript generation and target-specific output.
- `runtime/` - Documents the generated program runtime and its host adapters.
- `stdlib/` - Tracks Go standard library support and shim ownership.
- `type-system/` - Documents how Go types are modeled and checked in the compiler.
- `api/` - Defines public and internal interfaces between components.
- `testing/` - Organizes all verification strategies and test artifacts.
- `benchmarks/` - Holds repeatable performance measurements and their inputs.
- `documentation/` - Contains human-facing guides and reference material.
- `examples/` - Provides small programs that demonstrate supported features.
- `tooling/` - Describes developer tools that support the compiler workflow.
- `automation/` - Describes repeatable automated workflows.
- `quality/` - Holds quality engineering material and release readiness checks.
- `release/` - Documents how versions are planned and published.
- `security/` - Records security expectations and review material.
- `operations/` - Describes day-to-day project operation and maintenance.
- `research/` - Tracks investigations that are not yet ready for implementation.
- `community/` - Holds contribution and governance material.

## Conventions

- Keep every folder useful by adding a `README.md` that states its scope.
- Prefer small tracked files over empty directories.
- Keep new documentation in English.
- Put executable checks under `tooling/` and describe them in `automation/`.
- Record decisions in `architecture/decisions/` and results in `quality/`.
