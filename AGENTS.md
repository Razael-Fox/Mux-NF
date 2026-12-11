# Mux-NF Project Guidelines for AI Agents

Welcome to the Mux-NF project. You are an AI Coding Agent assisting with the development of this codebase.

## Project Overview
**Mux-NF** is a Next-Generation Interactive CLI Nerd Font Manager for Termux, macOS, and Linux. It is a single-binary **Go** application built with the **Charmbracelet** TUI ecosystem (**Bubbletea**, **Bubbles**, **Lipgloss**), providing a premium terminal experience with a Tokyo Night aesthetic. No Node.js runtime or `node_modules` is required.

### Key Features
- **Memory-Safe (Anti-OOM)**: Streams downloads to disk through a `.part` file and extracts archives without loading them fully into RAM, suitable for constrained environments like Termux.
- **Async Extraction**: Extracts zip files in the background without freezing TUI animations.
- **Premium UI**: Full-screen navigation powered by Bubbletea (alternate screen).
- **Smart Caching**: Allows instant switching of active fonts from a local cache.
- **Dynamic Navigation**: A shared screen-navigation handler (`internal/tui/navigation.go`) routes Esc/cancel and process completion back to the origin screen, not always the main menu.

### Core Architecture
- **UI Engine**: Bubbletea (Elm-style `Model`/`Update`/`View`), Bubbles components, Lipgloss styling.
- **Platform Manager**: Pure Go standard library (`os`, `os/exec`, `path/filepath`).
- **GitHub Client**: `net/http`.
- **Extractor**: `archive/zip`.
- **Language**: Go 1.27+; cgo enabled on Termux for DNS.

### General Rules for AI Coding Agents
1. **Go**: Write clean, modern Go. Follow idiomatic structure; keep TUI screens as Bubbletea models with `Init`/`Update`/`View` (Elm-style value semantics). No unnecessary abstractions. Screen navigation and Esc/cancel handling are centralized in `internal/tui/navigation.go`.
2. **Resource Constraints**: Always prioritize memory-safe operations. Stream file handling (`io.Reader`/`io.Writer`) to prevent Out-Of-Memory errors on mobile OS (Termux).
3. **UI/UX Aesthetics**: Maintain the premium Tokyo Night theme and smooth terminal animations/progress bars.
4. **No Unnecessary Dependencies**: Rely on the Go standard library whenever possible, honoring the existing stack. Do not add external dependencies, shell out to external `unzip` binaries, or pull in heavy fetching libraries.
5. **Cross-Platform**: Ensure changes work across Termux (Android, cgo for DNS), macOS, and Linux, respecting their different font installation paths and reload commands (`termux-reload-settings` on Termux vs `fc-cache -f` elsewhere).
6. **Documentation**: When adding functionality or making architectural changes, proactively suggest updates to `README.md`.

## Versioning (VERSION file + releases)

- `VERSION` at repo root is the single source of truth for the application version: semantic versioning `MAJOR.MINOR.PATCH`, no `v` prefix, no extra text. The release workflow reads it and stamps `main.Version`; keep it in sync with the `main.Version` default in `main.go`.
- Update `VERSION` **manually** as part of the change that warrants it. Do **not** auto-create or auto-bump version numbers.
- Bump rules: **PATCH** for backwards-compatible fixes, **MINOR** for backwards-compatible new features, **MAJOR** for breaking changes.
- Releases are created by `.github/workflows/release.yml`. Only pushes to **`main`** produce a stable `vX.Y.Z` (marked latest); pushes to any other branch produce `vX.Y.Z-beta.<sha>` **pre-releases**. A new stable release on `main` requires a `VERSION` number not already used as a tag — bump it.
- Version numbers and release tags are append-only; never delete/rewrite a tag to reuse a version.
- Release changelogs are auto-generated from commit messages with commit-hash links; keep commit messages clear and descriptive.

### Version bumping policy (Option B): one bump per release cycle

- **One bump per release cycle — not per change, feature, fix, or commit.** A release cycle is the span between two stable releases on `main`. The number counts *releases*, not the changes inside one: 19 bug fixes shipped together = a single **PATCH** bump (`2.5.19` would mean 19 separate releases); 5 (or 50) new features shipped together = a single **MINOR** bump. Adding more features/fixes mid-cycle never bumps again.
- **Branching:** `main` is release-only — no direct feature commits there, only merges from `beta` (plus hotfix branches cut from a stable tag, cherry-picked back to `beta`). `beta` is the development branch; keep cycles short and merge to `main` as soon as the cycle is releasable instead of accumulating changes (and version numbers) on `beta`.
- **Automatic agent behavior:** when starting work on `beta`, compare `VERSION` with the last stable tag on `main`. If they are equal, a new cycle is starting: set `VERSION` **once** (in its own `chore: bump version to X.Y.Z` commit, `main.Version` in sync) to the next unused number. If `VERSION` is already ahead of the last stable tag, the cycle is in progress: **never bump again**, no matter what is added. After a stable `vX.Y.Z` on `main`, `VERSION` must never be `X.Y.Z` again within that cycle's successor — the next cycle bumps exactly once.
- Choose the bump from the **whole cycle** versus the last stable: **PATCH** `X.Y.(Z+1)` for fixes only, **MINOR** `X.(Y+1).0` if the cycle contains compatible new features, **MAJOR** `(X+1).0.0` for breaking changes. If the cycle's scope changes kind mid-cycle (e.g. features join a patch cycle), adjust the target number once before merging — still a single number for the cycle, since no stable tag exists for it yet.
- **Work-branch pushes** produce pre-releases `vX.Y.Z-beta.<sha>`; uniqueness comes from `<sha>`, not extra version bumps; pre-releases are not *latest*. **On merge to `main`** with `VERSION=X.Y.Z`, stable `vX.Y.Z` is produced. **Don't bump again** until the next release cycle starts.
- Never delete/rewrite/reuse a tag or recreate a stable release; if a number is already used, move up to the next free one.
- There is a `bump-version` skill (`.agents/skills/bump-version`) that applies this policy; use it when bumping/releasing.


## Language

- **Everything inside this repository must be in English**: source code, code comments, commit messages, Markdown documentation, and any other files. Do not use any other language inside the repository.
- The only exception is **responses to the user during a work session**, which may use the user's language. This restriction applies to what is written into the repository, not to chat replies.

## Agent skills

### Issue tracker

Issues live in GitHub Issues for Razael-Fox/Mux-NF. See `docs/agents/issue-tracker.md`.

### Triage labels

Default five-role vocabulary (needs-triage, needs-info, ready-for-agent, ready-for-human, wontfix). See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `GLOSSARY.md` + `docs/adr/` at the repo root. See `docs/agents/domain.md`.
