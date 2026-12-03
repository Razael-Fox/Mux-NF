# Claude AI Guidelines for Mux-NF

Hello Claude! You are assisting with the Mux-NF project. Please keep the following guidelines in mind:

## Context
Mux-NF is a Next-Generation Interactive CLI Nerd Font Manager for Termux, macOS, and Linux. It is a single-binary **Go** application built with the **Charmbracelet** TUI ecosystem (`bubbletea`, `bubbles`, `lipgloss`), with a Tokyo Night aesthetic. No Node.js runtime or `node_modules` is required.

## Specific Instructions for Claude
1. **Idiomatic Go + Bubbletea**: Provide robust, type-safe Go. Keep TUI screens as Bubbletea models (`Model` + `Init`/`Update`/`View`, Elm-style value semantics); no unnecessary abstractions. Screen navigation/Esc-cancel is centralized in `internal/tui/navigation.go`.
2. **Resource Management**: Pay critical attention to file system operations and memory limits. Mux-NF must run flawlessly on mobile OS environments (Termux) without OOM crashes during heavy font extractions. Stream downloads to disk and use `archive/zip`; never load whole archives into RAM.
3. **Architectural Consistency**: Stick to the current stack (Go standard library; `net/http`; `archive/zip`; `os`/`os/exec`). Do not introduce external dependencies like external `unzip` binaries or heavy fetching libraries. Termux requires cgo for DNS.
4. **Cross-Platform**: Works on Termux (Android), macOS, and Linux; respect distinct font installation directories and reload commands (`termux-reload-settings` vs `fc-cache -f`).
5. **Documentation**: When adding new functionality or making architectural changes, proactively suggest updates to `README.md` or `DESIGN.md`.

## Versioning (VERSION file + releases)

- `VERSION` at repo root is the single source of truth for the app version: semantic versioning `MAJOR.MINOR.PATCH`, no `v` prefix, no extra text. The release workflow reads it and stamps `main.Version`; keep it in sync with `main.Version` in `main.go`.
- Update `VERSION` **manually** as part of the change that warrants it. Do **not** auto-create or auto-bump version numbers.
- Bump rules: **PATCH** for backwards-compatible fixes, **MINOR** for backwards-compatible features, **MAJOR** for breaking changes.
- Releases are created by `.github/workflows/release.yml`. Only pushes to **`main`** produce stable `vX.Y.Z` (latest); other branches produce `vX.Y.Z-beta.<sha>` **pre-releases**. A new stable release on `main` needs a `VERSION` number not already used as a tag.
- Version numbers and tags are append-only; don't delete/rewrite a tag to reuse a version. Changelogs are auto-generated from commit messages + commit-hash links; keep commits clear.

## Language

- **Everything inside this repository must be in English**: source code, code comments, commit messages, Markdown documentation, and any other files. Do not use any other language inside the repository.
- The only exception is **responses to the user during a work session**, which may use the user's language. This restriction applies to what is written into the repository, not to chat replies.
