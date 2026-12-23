# Reading the catalog

The catalog is published as static files on GitHub Pages, built from this repository by
`.github/workflows/snapshot.yml` on every merge and once a day. Nothing needs a key, and there
are no rate limits beyond GitHub's own.

- Primary: `https://cawlumm.github.io/open-exercise-db/v1/manifest.json`
- Fallback: `https://raw.githubusercontent.com/Cawlumm/open-exercise-db/catalog/v1/manifest.json`

Try the primary and use the fallback only if it fails. Both serve the `catalog` branch. Send a
`User-Agent` that names your app; it costs nothing and helps if something goes wrong.

## Format

`v1/manifest.json`:

```json
{
  "schema_version": 1,
  "generated_at": "2026-12-08T12:00:00Z",
  "published_at": "2026-12-09T03:17:00Z",
  "source": "https://github.com/Cawlumm/open-exercise-db",
  "locales": [
    { "code": "en", "file": "exercises.en.<sha16>.json", "total": 873, "sha256": "<64 hex>" },
    { "code": "es", "file": "exercises.es.<sha16>.json", "total": 873, "sha256": "<64 hex>" }
  ]
}
```

- `generated_at` is the content version: it changes only when some locale file changes.
- `published_at` is the publisher's heartbeat, refreshed daily. The data is built from git, so
  an old `published_at` does not make it wrong; it only says the daily job has not run.
- `source` names the catalog. A different `source` is a different catalog.
- `en` is first. Each `file` is relative to the manifest's directory, named
  `exercises.<locale>.<first 16 hex of sha256>.json`, and immutable. `sha256` is over its exact
  bytes; reject a file that does not match.

A locale file is `{"exercises":[...],"total":N}`, sorted by `id`, every exercise in every file:

```json
{
  "id": "3490fcdf-…", "slug": "3-4-sit-up", "source_id": "3_4_Sit-Up", "status": "published",
  "created_at": "…", "updated_at": "…", "revision_id": "…",
  "muscle_group": "abdominals", "secondary_muscles": [], "category": "strength",
  "equipment": "body-only", "mechanic": "compound", "force": "pull", "level": "beginner",
  "images": [{
    "id": "347372d9-…",
    "url": "https://cawlumm.github.io/open-exercise-db/v1/images/347372d9-….jpg",
    "width": 800, "height": 533, "content_type": "image/jpeg",
    "variants": [{ "name": "full", "url": "…same…", "width": 800, "height": 533, "content_type": "image/jpeg" }]
  }],
  "video_ids": [], "source_url": "https://github.com/yuhonas/free-exercise-db",
  "translation": {
    "requested_locale": "es",
    "name": "Abdominales 3/4", "name_locale": "es", "name_machine_origin": false,
    "aliases": [], "aliases_locale": "en", "aliases_machine_origin": false,
    "instructions": ["…"], "instructions_locale": "es", "instructions_machine_origin": false
  }
}
```

- `id` is stable: key on it, never on `slug` or name.
- `revision_id` changes exactly when the exercise's data does.
- Each text field reports the locale it is really in: a field not translated falls back to
  English and says `en`.
- Image `url`s are absolute and immutable: a changed image gets a new id, so they can be cached
  forever. Images removed from the catalog stay published, so a URL you stored keeps working.
- `mechanic`, `force`, `level`, `license`, `attribution_text` and `source_url` may be absent.
- No `license` means none is known. The imported photos and instruction texts have none: see
  [License](../README.md#license).
- Fields are only ever added within `schema_version` 1. Ignore fields you do not know.

`v1/taxonomy.json` lists the languages and the allowed value (`slug`, English `label`) of every
facet, the same file as `taxonomy.json` in this repository.

## Refreshing

Fetch the manifest (with `If-None-Match` if you keep its ETag). If `generated_at` is the one
you hold, stop. Otherwise fetch only the locale files you do not already have, check each
`sha256` and `total`, and import. An exercise missing from the new `en` file was removed: hide
it rather than delete it if your users' history points at it, and be suspicious of a file that
suddenly lists far fewer exercises than before.

Once a day is plenty: the catalog changes when a pull request merges.

## Mirroring

Copy the `catalog` branch anywhere static. To publish your own build, run
`go run ./cmd/build-snapshot -out <dir> -image-base <your images URL> -source <your URL>` from
`backend/`; `-image-base` may be a relative path such as `images`, which readers resolve
against the manifest's directory.
