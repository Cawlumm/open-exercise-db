# Deployment

There is no server. The catalog is published as static files on **GitHub Pages**, from the
`catalog` branch, by `.github/workflows/snapshot.yml`. The data's source of truth is this
repository (`exercises/`, `images/`, `taxonomy.json`).

```
pull request → CI (build-snapshot -check, go test) → merge to main
                                                        ↓
                         snapshot.yml → build-snapshot -out catalog/ → push `catalog`
                                                                          ↓
                                              GitHub Pages: cawlumm.github.io/open-exercise-db/v1/
```

## The publish job

`snapshot.yml` runs on every push to `main` that touches the data, the builder or the
workflow; daily at 03:17 UTC; and by hand (Actions, Snapshot, Run workflow). It needs no
secrets: the built-in `GITHUB_TOKEN` pushes the `catalog` branch.

`cmd/build-snapshot` validates the data (see CONTRIBUTING.md), then writes into a checkout of
`catalog`:

- `v1/manifest.json`, rewritten when a locale file changed or `published_at` is over 6 hours
  old (the heartbeat; see below).
- `v1/exercises.<locale>.<sha16>.json`, content-addressed. Old ones are kept, so `git log
  catalog` is the archive of every published version.
- `v1/images/<id>.<ext>`, copied once. Images are never removed from `catalog`: installed
  apps may hold their URLs.
- `v1/taxonomy.json` and `.nojekyll`.

A run that changes nothing commits nothing. To try it locally:
`cd backend && go run ./cmd/build-snapshot -out /tmp/catalog`; a second run prints `unchanged`.

**It refuses to publish** (the job fails, the live catalog is untouched) on invalid data, an
unreadable existing manifest, a locale in the published manifest that the data no longer has,
an `en` count under half the published one, or an image whose bytes differ from its published
copy. The first two of those last three are deliberate removals sometimes: after checking, run
the workflow by hand with `confirm_removals` ticked. A changed image is never allowed; give the
new image a new id.

**Why a daily heartbeat.** Lyftr v1.0.0-beta.10 and beta.11 refuse a manifest whose
`published_at` is more than 48 hours old and fall back to the retired API, so a quiet catalog
must still look alive to them. Newer Lyftr does not check it. Drop the schedule once those
releases are no longer in use. The daily commit to `catalog` also counts as repository
activity; GitHub disables scheduled workflows in a public repository after 60 days without
any. To check, look at Actions, Snapshot: a disabled workflow shows a banner, and the newest
commit on `catalog` should be under a day old. Re-enable with "Enable workflow" (or
`gh workflow enable snapshot.yml`) and run it once by hand.

**Repository settings.** Pages: deploy from branch `catalog`, folder `/`. Add a ruleset on
`catalog` that blocks force-push and deletion: its history is the archive, and the job only
fast-forwards.

**Size.** GitHub Pages sites are limited to 1 GB and repositories should stay well under
several GB. The catalog is about 120 MB, nearly all images; at today's ~100 KB per image there
is room for several thousand more exercises. Images over 2 MB are rejected by `-check`.

## The retired hosted API

Until December 2026 production was Cloud Run (`oedb-api`, GCP project `open-exercise-db`,
`us-east4`) + Supabase Postgres + Cloudflare R2 (`oedb-media-dev`), deployed by a
`deploy.yml` workflow. That code and its docs were removed from `main`; they are preserved at
the [`v1.0.0`](https://github.com/Cawlumm/open-exercise-db/tree/v1.0.0) tag. The exported data
in this repository is what that database held on 2026-12-08.

The cloud resources are shut down separately, once clients have moved off the API. In order:

1. Cloud Scheduler job `oedb-supabase-keepalive` (`us-east4`), so nothing calls the API.
2. Cloud Run service `oedb-api` (`us-east4`).
3. Supabase project (Postgres). Take a final `pg_dump` first if you want the moderation and
   revision history, which the data files do not carry.
4. Cloudflare R2 bucket `oedb-media-dev` and its API token, and any Cloudflare rate-limit
   rules for the API hostname.
5. Secret Manager secrets `oedb-database-url`, `oedb-r2-access-key-id`,
   `oedb-r2-secret-access-key`.
6. Artifact Registry repository `oedb` (`us-east4`).
7. Workload Identity pool `github` and its provider; service accounts
   `gh-deploy@open-exercise-db.iam.gserviceaccount.com` and
   `oedb-run@open-exercise-db.iam.gserviceaccount.com`.
8. GitHub: the `production` environment and the Actions variables `GCP_WIF_PROVIDER`,
   `GCP_DEPLOY_SA`, `R2_ACCOUNT_ID`, `R2_BUCKET`; the GitHub OAuth app used for maintainer
   sign-in.
9. Finally the GCP project `open-exercise-db` itself, which also removes anything above that
   was missed, and its billing link.
