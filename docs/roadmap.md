# Roadmap

OpenDocs is a work in progress. The phases live in `PLAN.md`; this file lists what is planned, not what is promised.

## Planned

- **Zine production:** layouts in this order: saddle-stitch, perfect-bound, single-sheet mini zine. Done: page-count padding, signature ordering and imposed PDF export for saddle-stitch, perfect-bound and the mini zine. Bleed, crop marks, an inner margin and the imposed preview are done; the zine work in Phase 4 is complete.
- **Code structure:** done: `cmd/opendocs` split into `internal/` packages (Phase 3), and the `ui` struct split by feature (Phase 6).
- **Deployment:** done: an example of adding a host to `script-src`, and the page policy without `'unsafe-inline'` (`docs/csp.md`).
- **First release:** a full browser run on `main`, a whole-repository review, test coverage, a transparency manifest and an `about/` page (all done), then the `v0.1.0` tag and release (Phase 7 step 7); the maintainer makes the repository public after it.
