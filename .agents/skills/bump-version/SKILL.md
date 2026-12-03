---
name: bump-version
description: Bump the project version correctly per this repo's "Option B" policy. Use whenever bumping, setting, or releasing the version number, editing VERSION or main.Version, preparing a change on a work branch (e.g. v2) before commits, creating a pre-release, or merging a work branch to main. Enforces semver MAJOR.MINOR.PATCH, a single bump once per change (not per commit), keeping VERSION in sync with main.Version, append-only tags, and correct pre-release (vX.Y.Z-beta.<sha>) vs stable (vX.Y.Z on main) behavior.
---

# Bump Version (Option B)

Use this skill whenever you need to choose, set, bump, or release the project version for Mux-NF. It implements the repository policy **"Option B"**: **bump once per change, keep the number stable across commits until merge to `main`.**

## Source of truth

- `VERSION` at repo root is the single source of truth: **semver `MAJOR.MINOR.PATCH`, no `v` prefix, no extra text**.
- Keep it **in sync** with the `main.Version` default in `main.go`. The release workflow (`.github/workflows/release.yml`) reads `VERSION` and stamps binaries with `-X main.Version=<version>`. Never edit only one of them.
- Bump **manually**. Do **not** auto-create or auto-bump version numbers in scripts/CI.

## The rule (Option B)

> After `vX.Y.Z` is released on `main`, `VERSION` must never be `X.Y.Z` again. On a work branch, **set `VERSION` once** to the next unused semver number, **do not re-bump it for every commit**, and **let the commit `sha` make pre-releases unique**. Bump again only for the next distinct change, and only after releasing.

### Step 1 — pick the next number

Read current `VERSION` and check existing tags (`git tag --list 'v*'`, `gh release list`). Choose the **smallest unused** next number:

| Change since last stable `vX.Y.Z` | Next version |
| --- | --- |
| backwards-compatible **bug fix** | `X.Y.(Z+1)` **PATCH** |
| backwards-compatible **new feature** | `X.(Y+1).0` **MINOR** |
| **breaking change** (API/CLI/config/data) | `(X+1).0.0` **MAJOR** |

`vX.Y.Z-beta.<sha>` pre-releases don't count against append-only as long as base `X.Y.Z` is still free for the eventual stable tag.

### Step 2 — set it once on the work branch

On your work branch (e.g. `v2`), **before the first commit of the change**:

```sh
printf 'X.Y.Z\n' > VERSION                      # semver, no v prefix
# keep main.go in sync:
# var Version = "X.Y.Z"
```

Update `main.go`'s `var Version = "X.Y.Z"`. Then **make your commits; do not touch `VERSION` again** for those commits.

### Step 3 — pre-releases on the work branch

Pushing the work branch (not `main`) produces a **pre-release** automatically:

```
vX.Y.Z-beta.<sha7>
```

- base `X.Y.Z` is what you'll ship stable later;
- `<sha7>` = first 7 of `GITHUB_SHA`, so every commit yields a unique tag;
- `prerelease=true`, `make_latest=false`;
- **no per-commit version bump is needed.**

### Step 4 — merge to `main`

Merge the work branch into `main` **with `VERSION=X.Y.Z`**. Pushing `main` produces a **stable release** `vX.Y.Z` (`prerelease=false`, `make_latest=true`). The workflow **validates** semver and **fails if `vX.Y.Z` is already a tag**. `prev_tag` = latest **stable** `vX.Y.Z` for changelog. **Don't bump again** until starting the next change.

## Append-only (hard rules)

- Version numbers and release tags are **append-only**. **Never delete or rewrite a tag to reuse a version.**
- If `X.Y.Z` is already used (tag/release exists), **move up** to the next free number (`X.Y.(Z+1)` / `X.(Y+1).0` / `(X+1).0.0`); never lower it, never re-tag it.
- Don't recreate an existing stable release. (If a recreate was explicitly requested, note the append-only tension to the user.)

## Commits & docs

- Commit messages, code, comments, and docs are **English** (repo rule).
- `VERSION` change is its own clear commit, e.g. `chore: bump version to X.Y.Z`.
- Release changelogs are auto-generated from commit messages + commit-hash links; keep commits clear and descriptive.

## Verification

```sh
# version sync
grep -n '^' VERSION; grep -n 'var Version' main.go
# semver check
printf '%s\n' "$(cat VERSION)" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$' && echo semver-ok
# tag collision check
git tag --list "v$(cat VERSION)"; gh release view "v$(cat VERSION)" 2>/dev/null || echo "tag v$(cat VERSION) free"
# build
go build ./... && go test ./...
```

## Worked example (current repo state)

- `v2.0.0` already released on `main`. `VERSION=2.0.0`.
- New backwards-compatible feature work on `v2`: **set `VERSION=2.1.0` once** (+ `main.Version`), don't re-bump per commit.
- Pushes on `v2` → `v2.1.0-beta.<sha>`.
- Merge `v2`→`main` → stable **`v2.1.0`**; then start next change by bumping again (e.g. `2.1.1` / `2.2.0` / `3.0.0`).
