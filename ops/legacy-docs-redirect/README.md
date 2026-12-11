# Archived docs site redirect

The archived framework's documentation site, <https://craft-rail-docs.vercel.app>, now redirects to this repository's documentation at <https://kshitijv97.github.io/craft-rail/>. This folder is the source of that redirect. The archived repository is read-only, so it lives here.

- `output/config.json`: [Vercel Build Output API](https://vercel.com/docs/build-output-api/v3) routes, all permanent (308).
  - `/adr/<name>/` goes to the same ADR page on the new site. ADR file names are unchanged, so these links keep working.
  - Every other path goes to the new home page.
- `output/static/index.html`: a fallback "has moved" page. Routing redirects every request before it is served.
- `deploy.sh`: links a temporary folder to the `craft-rail-docs` Vercel project and deploys the output prebuilt.

## Redeploy

```bash
ops/legacy-docs-redirect/deploy.sh --preview
```

```bash
ops/legacy-docs-redirect/deploy.sh
```

The first command makes a preview deployment, which Vercel deployment protection may put behind a sign-in. The second publishes to production. Set `VERCEL_SCOPE` or `VERCEL_PROJECT` if the project moves to another Vercel team.

Check the result:

```bash
curl -sI https://craft-rail-docs.vercel.app/adr/ADR-013-the-cli-output-is-the-integration-contract/ | grep -iE '^(http|location)'
```

## Why prebuilt

The project's dashboard settings still hold the archived site's Python build command, and redirects set in a `vercel.json` were recorded on the deployment but not applied. Deploying the Build Output API directly, with `--prebuilt`, skips Vercel's build and applies `config.json` as written. The redirect was set up and checked this way on 11 December 2026.
