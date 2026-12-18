# Knowledge graph findings and follow-up plan

Source: `graphify-out/GRAPH_REPORT.md` (2,480 nodes, 7,914 edges, 130 communities, rebuilt after the move to `cmd/opendocs` and `e2e`).

## Findings

### `ui` bridges 34 communities

`ui` (`cmd/opendocs/main.go:51`) is the single state struct of package `main`. It has 252 edges (measured 2026-12-18 after `graphify update .`; the report this document was written from showed 287, from a graph that still held files since moved out of the package) and a betweenness of about 0.124. 187 functions touch it. That reflects the design, not an accidental dependency.

Consequences:

- Every feature file (encryption, speech, forms, images, addons, preferences) depends on the whole struct, so unrelated features share one change surface.
- The community that holds `ui` has a cohesion of only 0.05.

### Inferred edges on `T()` are correct

`T` is defined once (`cmd/opendocs/extras.go:214`) and is the only symbol of that name in the module. Every one of the 1,234 `T(` call lines resolves to it. The edges are INFERRED only because the extractor resolves same-package calls by name. No fix to the code is needed.

### Weakly connected nodes are documentation

They are concept nodes from `README.md`, `CONTRIBUTING.md`, `SECURITY.md`, `CODE_OF_CONDUCT.md`, `COMMERCIAL.md`, the graphify notes, and the `github.com/elaous/opendocs` module node. They have no edges to code because docs rarely name symbols. This is expected, not a defect.

## Plan

1. `ui` SHOULD be split by feature. Each feature that owns a `*State` field (encryption, speech, forms, images, addons, preferences) SHOULD move its panel builders and methods onto a feature type that takes only the narrow dependencies it uses. `ui` MUST keep only shell state (menu, tab, title, current document).
2. The split MUST be done one feature per PR, with `make vet test` and `make lint` passing on each. A PR MUST NOT change behaviour.
3. After each split, `graphify update .` MUST be run and the `ui` degree and betweenness recorded in the PR description. The target is a degree below 150.
4. `T()` MAY stay as is. The `T()` edges MAY be ignored when reading the report.
5. Doc nodes MAY be linked to code by naming the relevant make targets and packages in `CONTRIBUTING.md`. No other action is required for the weakly connected nodes.
6. The `testing.T` community, the end-to-end tests (cohesion 0.020), SHOULD NOT be split. Its test files are unrelated by design and share only helpers.

## Graph maintenance

7. Community names after an incremental update are the hub symbol (for example `ui`, `T`, `testing.T`). `graphify label` SHOULD be run to restore plain-language names before the graph is shared.
8. The graph SHOULD be refreshed with `graphify update .` after structural moves such as the `cmd/opendocs` split. Paths in this plan MUST be rechecked at that time.
9. `graphify-out/<date>/` backups MUST NOT be committed.
10. Doc extraction is code-only on `graphify update .`. Docs added since the last semantic run (`PLAN.md`, `docs/`) are not yet linked to code. `/graphify --update` SHOULD be run to extract them.
