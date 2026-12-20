# The about page

`about/` is one static page (`index.html`, `style.css`; no build step). It says what OpenDocs does, its status, links to
the app (`https://app.opendocs.io/`) and the repository, and the credits that `NOTICE` requires.

- `make a11y-test` runs an axe check of `about/index.html` (`TestAboutPageHasNoAccessibilityViolationsAxe`).
- `.github/workflows/pages.yml` deploys `about/` to GitHub Pages when `about/` changes on `main`.
- The credits MUST stay as `NOTICE` requires, and the app link MUST be the address the maintainer gives.

## Turning the site on

GitHub Pages is available for a private repository only on a paid plan, so the workflow is expected to fail until
the repository is public. Only the maintainer can change these settings:

1. Make the repository public (Settings, General, Danger Zone, Change visibility).
2. In Settings, Pages, set Source to "GitHub Actions".
3. Run the "About site" workflow once (Actions, About site, Run workflow), or push a change under `about/`.
4. To use a custom domain, set it under Settings, Pages, Custom domain, and add the DNS record GitHub shows.
