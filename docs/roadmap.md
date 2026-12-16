# Roadmap

OpenDocs is a work in progress. The phases live in `PLAN.md`; this file lists what is planned, not what is promised.

## Planned

- **Zine production:** layouts in this order: saddle-stitch, perfect-bound, single-sheet mini zine. Done: page-count padding, signature ordering and imposed PDF export for saddle-stitch, perfect-bound and the mini zine. Bleed, crop marks, an inner margin and the imposed preview are done; the zine work in Phase 4 is complete.
- **Code structure:** split `cmd/opendocs` into smaller packages without changing behavior.
- **Deployment:** done: an example of adding a host to `script-src`, and the page policy without `'unsafe-inline'` (`docs/csp.md`). Open: pin gojiberry to a release tag instead of the pseudo-version.
