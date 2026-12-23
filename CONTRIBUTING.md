# Contributing to open-exercise-db

Thanks for the interest. This is a background, single-maintainer project: reviews are
best-effort, so a pull request that sits for a while is not a rejection.

The data lives in this repository and every change is a pull request. When it merges,
`.github/workflows/snapshot.yml` publishes it to GitHub Pages; there is nothing else to deploy.

## The files

```
exercises/<slug>.json   one exercise per file; the file name is its slug
images/<id>.jpg         its images (.jpg, .png or .webp), named by image id
taxonomy.json           the languages and the allowed value of every facet
```

An exercise file:

```json
{
  "id": "3490fcdf-080a-4731-8f29-a59e0adbb85a",
  "slug": "3-4-sit-up",
  "source_id": "3_4_Sit-Up",
  "created_at": "2026-08-15T19:16:06.960184Z",
  "updated_at": "2026-08-15T19:16:06.960184Z",
  "muscle_group": "abdominals",
  "secondary_muscles": [],
  "category": "strength",
  "equipment": "body-only",
  "mechanic": "compound",
  "force": "pull",
  "level": "beginner",
  "source_url": "https://github.com/yuhonas/free-exercise-db",
  "images": [{ "id": "347372d9-e7eb-49b0-a6ba-5fc5da7a3610" }],
  "translations": {
    "en": { "name": "3/4 Sit-Up", "aliases": [], "instructions": ["Lie down on the floor…", "…"] },
    "es": { "name": "Abdominales 3/4", "instructions": ["Acuéstate en el suelo…", "…"] }
  }
}
```

- `id` is a lowercase UUID and never changes: apps store it. Generate one for a new exercise
  (`uuidgen | tr A-Z a-z`). Never reuse or change an existing one.
- `muscle_group`, `secondary_muscles`, `category`, `equipment`, `mechanic`, `force` and `level`
  take the `slug` values in `taxonomy.json`. `mechanic`, `force` and `level` may be left out.
- `translations.en` needs `name`, `aliases` and `instructions` (`[]` for none of either). Any other
  language in `taxonomy.json` holds only the fields really translated; a missing field falls
  back to English. Mark a machine translation nobody has checked with
  `"name_machine_origin": true` (or `aliases_…`, `instructions_…`).
- Optional: `attribution_text`, `video_ids`, `license`, and `attribution_text` and `license` on an
  image. Set `license` only when you know it is true for that text or photo.
- Bump `updated_at` (RFC 3339, UTC) when you change an exercise.

**Images are immutable.** A published image URL must always return the same bytes, because
apps cache it. To replace an image, add the new file under a new id and point the exercise at
it; never overwrite a file in `images/`. The publisher refuses to change a published image.
Keep images under 2 MB (they are around 100 KB today: about 800 px wide, JPEG).

**Removing an exercise** is deleting its file and its images. Apps keep it for history and hide
it. A pull request that removes more than half the catalog, or a whole language, will not
publish without a maintainer confirming it.

## Check your change

CI runs the same checks on every pull request. Locally, with Go 1.26:

```bash
cd backend
go run ./cmd/build-snapshot -check   # validates every file and image
go test ./...                         # the builder's own tests
```

`-check` rejects unknown or misspelled fields, a file name that does not match its `slug`,
duplicate or malformed ids, taxonomy values not in `taxonomy.json`, missing English text, an
image that is missing, unreadable or not used by any exercise, and an image shared by two
exercises. It lists every problem at once.

To see what would be published: `go run ./cmd/build-snapshot -out /tmp/catalog`.

## Style

- **Instructions** are complete steps, one per array item: not fragments, not marketing.
- **Translations** carry meaning, not word-for-word text, and read naturally in the target
  language. If you are not fluent, say so in the pull request.
- **Duplicates:** search the existing names and aliases first. If you are unsure whether
  something is a variant or a duplicate, say so in the pull request.
- **Provenance:** set `source_url` when you adapt from another dataset, even when the text is
  your own.

## Licensing of contributions

**Data:** by contributing data (exercises, edits, translations, images, descriptions) you
dedicate it to the public domain under [CC0 1.0](DATA_LICENSE). Only contribute what you wrote
or made yourself, or what is already CC0/public domain. Do not copy from sources with
share-alike or attribution terms (for example wger, which is CC-BY-SA).

**Code:** contributions to the code are licensed under the project's [MIT license](LICENSE).
