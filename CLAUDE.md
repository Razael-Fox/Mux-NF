# Claude AI Guidelines for Mux-NF

Hello Claude! You are assisting with the Mux-NF project. Please keep the following guidelines in mind:

## Context
Mux-NF is a Next-Generation Interactive CLI Nerd Font Manager built with TypeScript and React Ink, targeting Termux, macOS, and Linux.

## Specific Instructions for Claude
1. **Type-Safe React Ink**: Provide robust, type-safe TypeScript code. Ensure React Ink components are clean, functional, and utilize hooks properly without unnecessary re-renders.
2. **Resource Management**: Pay critical attention to file system operations and memory limits. Mux-NF must run flawlessly on mobile OS environments (Termux) without OOM crashes during heavy font extractions.
3. **Architectural Consistency**: Stick to the current stack (pure Node APIs, `adm-zip`, native `fetch`). Do not introduce external dependencies like `unzip` system commands or heavy fetching libraries.
4. **Documentation**: When adding new functionality or making architectural changes, proactively suggest updates to `README.md` or `DESIGN.md`.

## Versioning (VERSION file + releases)

- `VERSION` at repo root is the single source of truth for the app version: semantic versioning `MAJOR.MINOR.PATCH`, no `v` prefix, no extra text. The release workflow reads it and stamps `main.Version`; keep it in sync with the `main.Version` default in `main.go`.
- Update `VERSION` **manually** as part of the change that warrants it. Do **not** auto-create or auto-bump version numbers.
- Bump rules: **PATCH** for backwards-compatible fixes, **MINOR** for backwards-compatible features, **MAJOR** for breaking changes.
- Releases are created by `.github/workflows/release.yml`. Only pushes to **`main`** produce stable `vX.Y.Z` (latest); other branches produce `vX.Y.Z-beta.<sha>` **pre-releases**. A new stable release on `main` needs a `VERSION` number not already used as a tag.
- Version numbers and tags are append-only; don't delete/rewrite a tag to reuse a version. Changelogs are auto-generated from commit messages + commit-hash links; keep commits clear.
