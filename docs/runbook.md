# Runbook

How to keep this repository running: CI, releases, the documentation site and the old site's redirect. CraftRail has no servers to operate.

## What runs where

| Workflow | Runs on | What it does |
|---|---|---|
| `.github/workflows/ci.yml` | Pull requests and `main` | Tests on Linux, Windows and macOS, a release dry run, the documentation check, and the `craftrail gate` |
| `.github/workflows/docs.yml` | Changes to the documentation or its tools | Builds the site strictly; from `main`, publishes it to GitHub Pages |
| `.github/workflows/release.yml` | A pushed `v*` tag | Tests, builds six archives and `checksums.txt`, and publishes a GitHub release |

## Branch protection

As checked on 26 December 2026, `main` requires a pull request and the `craftrail gate` check. It needs no approving review, and admins can override. Force pushes and deletion are blocked. No other check is required, so look at the others before you merge.

[NEEDS HUMAN INPUT: who besides the owner has admin access, and who covers when the owner is away?]

## Release a version

1. In a pull request, move the changelog's Unreleased entries under a new version and date, and update the version and status in `README.md`, `docs/index.md` and `docs/roadmap.md`. Also update what the adoption guide marks as "after" the previous version.
2. Test the build:

    ```bash
    scripts/build-release.sh v0.0.0-dev
    ```

3. Optionally, tag a release candidate, such as `v0.4.0-rc.1`. A tag with a hyphen becomes a pre-release.
4. After merging, tag the merge commit on `main` and push the tag. This publishes the release. Replace the version:

    ```bash
    git tag vX.Y.Z && git push origin vX.Y.Z
    ```

5. Check that the release has seven files: six archives and `checksums.txt`.
6. In a new pull request, change the action version pinned in the `gate` job of `.github/workflows/ci.yml`. The version in the examples in `README.md` and `docs/adoption.md` changes with it.

Before 1.0, a breaking change needs a minor version. A change to the JSON output or exit codes also needs a new contract version (ADR-013).

### If a release is bad

This repository can go back by pinning the previous version in the `gate` job. Other projects pin their own version, so they stay on whichever they chose. Publish a fix as a new version: changing a published archive breaks the checksum people rely on.

[NEEDS HUMAN INPUT: should a bad release be deleted, marked as a pre-release, or left with a warning, and how are users told?]

## Common problems

| Symptom | Cause | What to do |
|---|---|---|
| `craftrail gate` fails with exit `3` | The pull request changes a link, a waiver or a criterion's level or artifacts, or removes a criterion | The maintainer reviews the list and, if it is right, overrides the check as an admin |
| `craftrail gate` fails with exit `1` | A criterion isn't proven. A linked test failed, was renamed or was removed | Read the job summary. Fix the test or code; don't edit the link to turn it green |
| `test (macos-latest)` is cancelled after about 15 minutes with no steps | GitHub had no arm64 runner | Look at `test (macos-26-intel, fallback)`, which then runs the same steps on Intel. The arm64 check stays red, so re-run it when runners are free |
| `docs` build says "page does not exist" | A page links to a file outside `docs/` | Use the file's full GitHub URL |
| `docs` page is missing from the menu | It isn't in `nav` | Add it to `zensical.toml` |
| `documentation check` fails | A broken path, link or diagram | Run `scripts/verify-docs.sh` and fix what it lists |

## Documentation

Check the documents:

```bash
scripts/verify-docs.sh
```

It fails on missing files, broken links and malformed diagrams. It lists open questions, and warns when source files changed but the document that covers them didn't. The rules for keeping documents current are in [AGENTS.md](https://github.com/KshitijV97/craft-rail/blob/main/AGENTS.md).

Preview the site with the command in the README's Develop section. The site is built by Zensical, pinned in `requirements-docs.txt`. A small extension, `tools/docs/craftrail_docs.py`, shows decisions by title instead of number.

## Pre-commit hook

Turn it on once per clone:

```bash
git config core.hooksPath .githooks
```

It runs `gofmt`, `go vet` and the documentation check. It doesn't run the tests, so run `go test ./...` before you open a pull request.

## The old site's redirect

`craft-rail-docs.vercel.app` redirects here. Its source and deployment steps are in [ops/legacy-docs-redirect](https://github.com/KshitijV97/craft-rail/tree/main/ops/legacy-docs-redirect).

[NEEDS HUMAN INPUT: who can sign in to the Vercel account that serves the redirect, and how long should it stay up?]

## Upgrading dependencies

| Dependency | Where it is pinned | Take care |
|---|---|---|
| Go | `go.mod`; CI reads the version from there | Update the version in the README and adoption guide |
| YAML library | `go.mod` | v4 exists; moving to it is a deliberate change, noted in the [M1 plan](plans/m1.md) |
| Zensical | `requirements-docs.txt` | Preview the site; the ADR extension depends on its Markdown pipeline |
| GitHub Actions | The workflows and `action.yml` | `action.yml` affects every project that uses the gate |

Nothing updates these automatically: there is no Dependabot or Renovate configuration.

## Security reports

There is no security policy in the repository.

[NEEDS HUMAN INPUT: how should someone report a vulnerability privately?]

## Keep this page current

It describes `.github/workflows/`, `scripts/`, `ops/`, `tools/docs/`, `zensical.toml` and `requirements-docs.txt`. Update it when a workflow, a release step, a hook or a branch rule changes.
