---
name: split-ui-feature
description: Move one feature's fields and functions off the ui struct in cmd/opendocs onto a feature type with narrow dependencies, as a behaviour-preserving pull request. Use for each split listed in docs/ui-split.md (Phase 6).
---

# Split one feature off `ui`

`docs/ui-split.md` says which feature, in what order, and what it depends on. One feature per pull request. The pattern, the construction rules and the "MUST NOT change" list are in that document; read its "The pattern" and "Construction rules" first.

1. Scan the feature's files: `go run .claude/skills/split-ui-feature/scripts/scan.go cmd/opendocs file.go ...`. It lists the `ui` fields and methods each function uses, who calls into the files from outside, and which `ui` fields other files still use (those stay in `ui`).
2. Measure the "before" on an up to date `main`: `.claude/skills/split-ui-feature/scripts/measure.sh` (set `GRAPHIFY` if `graphify` is not on `PATH`). It restores `graphify-out/` itself; that directory is tracked and its output MUST NOT be committed.
3. Add `cmd/opendocs/<feature>_ui.go` (tagged `js && wasm`): the type holding the feature's fields, a `<feature>Deps` struct of closures, and a constructor. Name the field on `ui` like the type (`imagesUI *imagesUI`); a field named after the feature can clash with a promoted holder field.
4. Move by renaming: receiver `u` becomes `iu`-style (two letters, not a name a function already uses as a local: `a`, `i` and `im` clash), `u.field` becomes `x.field`, calls to shell methods become `x.deps.Name(...)`. Remove the fields from `ui`; add the one pointer field. Build the type right after `u := &ui{...}` in `main()` with closures that read `u` when called, never copied values.
5. Let the compiler find what was missed (`GOOS=js GOARCH=wasm go build -o /dev/null ./cmd/opendocs`); a leftover `u` is an undefined name.
6. A panel that also lists another feature's sections takes those as closures in the deps (the images split passes `ElementsSections` and `DiagramSection`); the type MUST NOT reference another feature type.
7. Build-tagged variants (`*_off.go`) MUST keep every name the shell calls and compile in every tag set; `check.sh` vets them all. A deps type MUST live in the tagged file that reads it, or the `unused` linter fails in the other tag sets.
8. Run `.claude/skills/split-ui-feature/scripts/check.sh` (format, vet in five tag sets, `make vet test`, string literals unchanged against main, clean `graphify-out/`). `make lint` MAY fail locally on the Go version; CI lint is the check.
9. Run the feature's browser tests by name (`CHROMIUM=$PWD/scripts/chromium.sh GOJIBERRY_REQUIRE_BROWSER=1 go test -tags e2e -count=1 -run 'Name|Name' ./e2e`). A test of an experimental feature needs the tag in the site build too: `GOFLAGS=-tags=experimental,e2e`. MUST NOT run `make e2e-test` (about 25 minutes).
10. Measure the "after" with `measure.sh` on the branch. Put both figures (degree and betweenness, before and after) in the pull request description; the target is a degree below 150.
11. Update `PLAN.md` (status row), `CHANGELOG.md` and any document that quotes the old degree, open a draft pull request, and follow `merge-pr`. The reviewer brief names the files and asks for: no behaviour change (receivers, field names and deps calls only), the removed fields, the construction rules, the tag variants.

Keep token use low: read only the files you move, and give subagents a brief that names them.
