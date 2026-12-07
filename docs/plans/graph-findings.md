# Knowledge graph findings and follow-up plan

Source: `graphify-out/GRAPH_REPORT.md` (2,381 nodes, 7,575 edges, 121 communities).

## Findings

### `ui` bridges about 30 communities

`ui` (`main.go:46`) is the single state struct of package `main`. It has 285 edges: 165 methods spread across 38 files, plus every panel builder that takes it as a parameter. Its betweenness of 0.134 reflects that design, not an accidental dependency.

Consequences:

- Every feature file (encryption, speech, forms, images, addons, preferences) depends on the whole struct, so unrelated features share one change surface.
- The two weakest communities by cohesion (E2E Browser Tests at 0.020, Language & Menus UI at 0.041) are the ones the struct pulls together.

### 238 inferred edges on `T()` are correct

`T` is defined once (`extras.go:210`) and is the only symbol of that name in the module. Every one of the 1,234 `T(` call lines resolves to it. The edges are INFERRED only because the extractor resolves same-package calls by name. No fix to the code is needed.

### 33 weakly connected nodes are documentation

They are concept nodes from `README.md`, `CONTRIBUTING.md`, `SECURITY.md`, `CODE_OF_CONDUCT.md`, `COMMERCIAL.md`, the graphify notes, and the `github.com/elaous/opendocs` module node. They have no edges to code because docs rarely name symbols. This is expected, not a defect.

## Plan

1. `ui` SHOULD be split by feature. Each feature that owns a `*State` field (encryption, speech, forms, images, addons, preferences) SHOULD move its panel builders and methods onto a feature type that takes only the narrow dependencies it uses. `ui` MUST keep only shell state (menu, tab, title, current document).
2. The split MUST be done one feature per PR, with `make vet test` and `make lint` passing on each. A PR MUST NOT change behaviour.
3. After each split, `graphify update .` MUST be run and the `ui` degree and betweenness recorded in the PR description. The target is a degree below 150.
4. `T()` MAY stay as is. The `T()` edges MAY be ignored when reading the report.
5. Doc nodes MAY be linked to code by naming the relevant make targets and packages in `CONTRIBUTING.md`. No other action is required for the weakly connected nodes.
6. The E2E Browser Tests community (cohesion 0.020) SHOULD NOT be split. Its test files are unrelated by design and share only helpers.
