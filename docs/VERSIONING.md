# Versioning

There are two version numbers, and neither is about the exercise data itself, which changes
whenever a pull request merges.

**The catalog format** has its own `schema_version` in `v1/manifest.json` (currently `1`). Within
a schema version fields are only added, so readers should ignore fields they do not know. A
breaking change would publish under `v2/` beside `v1/`, so readers of v1 are never broken in
place. See [CATALOG.md](CATALOG.md).

**Releases** (`vX.Y.Z` tags, [Semantic Versioning](https://semver.org/spec/v2.0.0.html)) name a
version of the repository: the data file format contributors write, the builder and the
published format. MAJOR for a breaking change to any of them, MINOR for an addition, PATCH for
a fix. `v1.x` was the hosted API, retired in `2.0.0`; its code and API docs stay at the
[`v1.0.0`](https://github.com/Cawlumm/open-exercise-db/tree/v1.0.0) tag.

## Looking back

- **What changed:** [`CHANGELOG.md`](../CHANGELOG.md), or the notes on each
  [GitHub release](https://github.com/Cawlumm/open-exercise-db/releases).
- **The data at any point:** `git log` on `exercises/`, or the content-addressed files kept on
  the `catalog` branch.

## Cutting a release (maintainers)

1. In a pull request, move the `## [Unreleased]` entries in `CHANGELOG.md` into a new
   `## [X.Y.Z] - YYYY-MM-DD` section, leave `[Unreleased]` empty, and update the link
   references at the bottom.
2. Merge it.
3. Tag the merge commit on `main` and push the tag:

   ```bash
   git switch main && git pull
   git tag vX.Y.Z && git push origin vX.Y.Z
   ```

The [release workflow](../.github/workflows/release.yml) checks that the tag is on `main` and
that the changelog has a section for it, and creates the GitHub release with that section as
its notes.
