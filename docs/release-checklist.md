# Release checklist

What the maintainer MUST do after the `v0.1.0` pull request merges. The session that prepared the release does not change repository visibility or settings.

## Checked before the release

- No secret in tracked files: a scan for cloud, GitHub, Slack and private-key patterns found only a fake key in `encstore/transaction_owners_test.go`.
- Commit authors are a GitHub noreply address, Dependabot and, for session work, `noreply@anthropic.com`.
- Present: `LICENSE`, `NOTICE`, `THIRD_PARTY_NOTICES.md`, `README.md`, `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, `SECURITY.md`, issue templates, a pull request template and `dependabot.yml`.
- The page policy, the transparency manifest and the about page are covered by tests (`docs/csp.md`, `docs/transparency.md`, `docs/about-site.md`).

## Steps for the maintainer

The maintainer MUST do steps 1 to 7, in order.

1. Read `SECURITY.md` and confirm its reporting address or process is one you want public.
2. Enable private vulnerability reporting, secret scanning with push protection, and Dependabot alerts in Settings, Code security.
3. Protect `main`: require a pull request, and require the checks once Actions runs jobs again.
4. Set the repository description, website (`https://elaous.github.io/opendocs/` or your domain) and topics.
5. Make the repository public (Settings, General, Danger zone).
6. Set Pages: Settings, Pages, Source "GitHub Actions". Run the "About site" workflow once. For a custom domain, add it in the same page and publish the DNS record GitHub shows.
7. Check that the release `v0.1.0` and its notes are visible, and that `https://app.opendocs.io/.well-known/transparency.manifest` serves JSON once the app is deployed.

## Not done in the release pull request

- The semantic pass `/graphify --update` over the Markdown files needs a model backend with an API key, which the session lacks. The maintainer SHOULD run it once on their computer, then commit `graphify-out/` without `cache/` and dated folders.
- `?osm=` in experimental builds accepts any address without a policy check (`docs/transparency.md`).
