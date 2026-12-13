---
name: extract-package
description: Move one cluster of helpers from cmd/opendocs into an internal/ package as a behavior-preserving pull request. Use for each extraction step listed in docs/cmd-split.md.
---

# Extract a package from cmd/opendocs

Follow `docs/cmd-split.md` for which cluster and in what order. One cluster per pull request.

1. Count real uses first with a targeted grep (`\bname\(`), not raw word matches; comments and strings inflate counts.
2. Create `internal/<pkg>/`. Code that needs `syscall/js` gets a `_js.go` file and a native stub; the rest builds natively. A test file whose package has `//go:build !(js && wasm)` tests MUST carry the same tag.
3. Move the code unchanged (exported names), delete the originals, put the new import in the module-import group, and keep one-line aliases in `cmd/opendocs/<pkg>_alias.go` (tagged `js && wasm`) so call sites do not change. Mutable globals MUST be read through a getter, never copied. An alias with no remaining use MUST be deleted (lint reports it as unused).
4. Add native unit tests for what can run natively.
5. Run `.claude/skills/extract-package/scripts/check.sh <pkg>`; it MUST pass.
6. Update `PLAN.md` status and `CHANGELOG.md`, open a draft pull request, have a fresh subagent review it, fix every finding, merge when CI is green.

Keep token use low: read only the lines you move, and give subagents a brief that names the files.
