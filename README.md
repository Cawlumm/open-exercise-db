<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/logo-dark.svg">
    <img src="docs/assets/logo-light.svg" alt="open-exercise-db" height="56">
  </picture>
</p>

<p align="center">
  A community-maintained, open exercise database — <em>OpenFoodFacts, but for fitness.</em>
</p>

<p align="center">
  <a href="https://github.com/Cawlumm/open-exercise-db/releases/latest"><img alt="latest release" src="https://img.shields.io/github/v/release/Cawlumm/open-exercise-db"></a>
  <img alt="code license" src="https://img.shields.io/badge/code%20license-MIT-blue">
  <img alt="data license: see the note under License" src="https://img.shields.io/badge/data%20license-see%20note-lightgrey">
</p>

---

## What is open-exercise-db?

Exercises with their muscles, equipment, step-by-step instructions, images and translations:
about 870 to start with, in English and Spanish. The code is [MIT](LICENSE).

> **The photos and the instruction texts are not known to be free to use.** Earlier versions of
> this page called them public domain. That was wrong: see [License](#license) before you use them.

**This repository is the database.** Every exercise is one JSON file in
[`exercises/`](exercises), its images are in [`images/`](images), and the allowed muscle
groups, equipment and other values are in [`taxonomy.json`](taxonomy.json). There is no
server: a change is a pull request, and once it merges GitHub Pages publishes it.

## Use the data

Read the published catalog from GitHub Pages. It is static, free to fetch and needs no key:

```
https://cawlumm.github.io/open-exercise-db/v1/manifest.json
```

The manifest lists one file per language, each holding every exercise, and every image has an
absolute URL under `https://cawlumm.github.io/open-exercise-db/v1/images/`. The format, how to
refresh and the fallback mirror are in [`docs/CATALOG.md`](docs/CATALOG.md). You can also just
clone this repository and read the files.

**The hosted API is retired.** Until December 2026 a live API answered at
`oedb-api-…run.app` (search, single lookups, app submissions). It has been replaced by the
static catalog above. Search the catalog in your own app: it is small enough to hold in memory.

## Contribute

Add an exercise, fix one or translate it with a pull request that edits the data files.
CI checks every file (schema, ids, taxonomy values, images), and a maintainer reviews it.
[`CONTRIBUTING.md`](CONTRIBUTING.md) shows the file format and how to check your change
locally. Something wrong but no time for a PR?
[Open an issue](https://github.com/Cawlumm/open-exercise-db/issues/new/choose).

This is a one-person side project, so reviews are best-effort.

## Sources and related projects

open-exercise-db stands on other people's open work. Go check these out:

- **[yuhonas/free-exercise-db](https://github.com/yuhonas/free-exercise-db)** :
  the day-one seed. Its ~870 exercises and their images were imported as-is, and every
  imported exercise keeps its `source_url`. That project is published under the Unlicense, but
  we could not confirm that this covers the photos and the instruction texts.
- **[wrkout/exercises.json](https://github.com/wrkout/exercises.json)** by Ollie Jennings:
  the original dataset free-exercise-db restructured.
- **[wger](https://github.com/wger-project/wger)**: a full self-hosted fitness tracker with a
  community exercise wiki. Its data is CC-BY-SA, which is not compatible with CC0, so nothing
  is imported from it; it is only a reference for spotting gaps.
- **[exercemus/exercises](https://github.com/exercemus/exercises)**: a static dataset that
  aggregates wger and free-exercise-db. Reference only, for the same reason.
- **[Open Food Facts](https://world.openfoodfacts.org)**: the model this project follows for
  open data and bulk dumps.
- **Spanish (`es`) translations** were drafted with an LLM. Corrections from fluent speakers
  are welcome; a contributed draft that nobody has checked yet is marked `*_machine_origin: true`.
- **Logo** wordmark is set in [Inter](https://rsms.me/inter/) (SIL Open Font License),
  outlined to paths.

Used by [Lyftr](https://github.com/Cawlumm/lyftr), a self-hosted workout tracker.

If you hold rights to something in the catalog and want it credited differently or removed,
open an issue.

## License

**Code:** [MIT](LICENSE).

**Photos and instruction texts of the imported exercises, and the translations of those texts:
no license is given.** They came with the dataset this project started from. We said they were
public domain (CC0, and "Unlicense" on every entry) without checking where they first came
from. We have since found signs that many of them were published elsewhere before that dataset
existed, and we cannot show that their owners allowed this use. Please do not rely on our earlier
statement, and get your own permission or use your own material. We plan to replace them.

**What contributors make for this project** is dedicated to the public domain under
[CC0 1.0](DATA_LICENSE), as is any right this project itself has in how the data is organized.
