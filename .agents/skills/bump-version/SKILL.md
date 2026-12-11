---
name: bump-version
description: Bump the project version correctly per this repo's "Option B" policy. Use whenever bumping, setting, or releasing the version number, editing VERSION or main.Version, preparing work on the beta branch, creating a pre-release, or merging beta to main. Enforces semver MAJOR.MINOR.PATCH, a single bump once per release cycle (not per change, feature, fix, or commit), main as release-only and beta as the dev branch, keeping VERSION in sync with main.Version, append-only tags, and correct pre-release (vX.Y.Z-beta.<sha>) vs stable (vX.Y.Z on main) behavior.
---

# Bump Version (Option B)

Use this skill whenever you need to choose, set, bump, or release the project version for Mux-NF. It implements the repository policy **"Option B"**: **bump once per release cycle, keep the number stable for the whole cycle until merge to `main`.**

## Source of truth

- `VERSION` at repo root is the single source of truth: **semver `MAJOR.MINOR.PATCH`, no `v` prefix, no extra text**.
- Keep it **in sync** with the `main.Version` default in `main.go`. The release workflow (`.github/workflows/release.yml`) reads `VERSION` and stamps binaries with `-X main.Version=<version>`. Never edit only one of them.
- Bump **manually**. Do **not** auto-create or auto-bump version numbers in scripts/CI.

## The rule (Option B): one bump per release cycle

> The version number counts **releases**, not changes. A release cycle is the span between two stable releases on `main`. Set `VERSION` **once at the start of the cycle** on the dev branch (`beta`) to the next unused semver number, and **never change it again during the cycle** — no matter how many features, fixes, or commits land. 19 bug fixes shipped together are one **PATCH** bump (`2.5.19` would mean 19 separate releases); 5 or 50 features shipped together are one **MINOR** bump. Let the commit `sha` make pre-releases unique. The next bump happens only when the next cycle starts, after the current one has been released stable.

Branching that goes with it:

- **`main` is release-only.** No direct feature commits — only merges from `beta`, plus hotfix branches cut from a stable tag (cherry-picked back to `beta` afterwards).
- **`beta` is the dev branch.** Keep cycles short: merge to `main` as soon as the cycle is releasable instead of accumulating changes (and would-be version numbers) on `beta`.

### Automatic behavior (apply without being asked)

1. Starting work on `beta`: compare `VERSION` with the last stable tag reachable from `main`.
2. If equal → new cycle: bump **once** (own `chore: bump version to X.Y.Z` commit) before other work.
3. If `VERSION` is already ahead of the last stable tag → cycle in progress: **do not bump**, whatever is added.

### Step 1 — pick the next number (once per cycle)

Read current `VERSION` and check existing tags (`git tag --list 'v*'`, `gh release list`). If `VERSION` is already ahead of the last stable tag, the cycle is in progress — **keep it and stop**. Otherwise choose the **smallest unused** next number based on what the **whole cycle** will contain:

| Cycle contents vs last stable `vX.Y.Z` | Next version |
| --- | --- |
| bug fixes only (however many) | `X.Y.(Z+1)` **PATCH** |
| any compatible new features | `X.(Y+1).0` **MINOR** |
| breaking change (API/CLI/config/data) | `(X+1).0.0` **MAJOR** |

If the cycle's scope changes kind mid-cycle (e.g. features join a patch cycle), adjust the target once before merging — still a single number for the cycle.

`vX.Y.Z-beta.<sha>` pre-releases don't count against append-only as long as base `X.Y.Z` is still free for the eventual stable tag.

### Step 2 — set it once at cycle start on `beta`

On `beta`, **before the first commit of the cycle** (skip entirely if Step 1 found a cycle already in progress):

```sh
printf 'X.Y.Z\n' > VERSION                      # semver, no v prefix
# keep main.go in sync:
# var Version = "X.Y.Z"
```

Update `main.go`'s `var Version = "X.Y.Z"`. Then **make your commits; do not touch `VERSION` again** during this cycle, however much scope is added.

### Step 3 — pre-releases on `beta`

Pushing `beta` (not `main`) produces a **pre-release** automatically:

```
vX.Y.Z-beta.<sha7>
```

- base `X.Y.Z` is what you'll ship stable later;
- `<sha7>` = first 7 of `GITHUB_SHA`, so every commit yields a unique tag;
- `prerelease=true`, `make_latest=false`;
- **no per-commit version bump is needed.**

### Step 4 — merge to `main`

Merge `beta` into `main` **with `VERSION=X.Y.Z`** (release-only branch: this merge, or a hotfix branch from a stable tag, is the only way `main` gets commits). Pushing `main` produces a **stable release** `vX.Y.Z` (`prerelease=false`, `make_latest=true`). The workflow **validates** semver and **fails if `vX.Y.Z` is already a tag**. `prev_tag` = latest **stable** `vX.Y.Z` for changelog. **Don't bump again** until the next release cycle starts on `beta`.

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

- `v2.5.0` already released stable on `main`. `VERSION=2.5.0` everywhere.
- Next cycle on `beta` (features expected): **set `VERSION=2.6.0` once** (+ `main.Version`), in its own chore commit. Every feature/fix/commit after that — however many — leaves it at `2.6.0`; pushes produce `v2.6.0-beta.<sha>` each time.
- Merge `beta`→`main` when releasable → stable **`v2.6.0`**. Only then does the following cycle bump once more (e.g. `2.6.1` if fix-only, `2.7.0` if features, `3.0.0` if breaking).
