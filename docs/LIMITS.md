# Limits

What actually bounds a document's size, page count, character count,
table dimensions, and image size today -- an honest accounting of
what's an enforced application-level cap versus what's only bounded
indirectly by the browser, the chosen storage backend, or available
memory. Written by reading the actual code (cited below), not by
design intent -- see [ROADMAP.md](ROADMAP.md) for gaps this surfaces.

## Document length / character count

**No application-level cap.** `model.Document`'s text lives in a
plain gap buffer (`editor/model/buffer.go`) with no maximum-length
check anywhere in `Insert`/`insert`. In principle a document can grow
until something else gives out first:

- **The browser tab's own WASM memory.** Go's `js/wasm` target is
  32-bit (`wasm32`), so a single tab's linear memory address space
  tops out well under what a 64-bit desktop app could address,
  regardless of the machine's own RAM -- the practical ceiling for
  "how much can be open in one editing session at once," not
  something this codebase configures or can raise.
- **Whichever storage backend the document is saved to**
  (`editor/storage`, `StorageAdapter`):
  - `LocalStorageAdapter` -- browser-enforced, typically ~5-10 MiB
    per origin (varies by browser). A save past that quota fails with
    a real error, which is exactly what task #161's own save-error
    fallback (falling back to local cache) exists to catch.
  - `IndexedDBAdapter` -- no code-level cap; the browser's own quota
    is far larger (commonly a meaningful fraction of free disk) and
    is not something this codebase reads or enforces against.
  - `RemoteAdapter` (talking to `gojiberry/docstore`, itself backed by
    Postgres/MongoDB/S3/LocalFS) -- **no application-level request-
    body size limit exists on either side.** Neither `RemoteAdapter`'s
    own `Save` (`editor/storage/browser.go`) nor `docstore`'s HTTP
    handlers set an `http.MaxBytesReader` or equivalent, so the real
    ceiling is whatever the deployment's own reverse proxy, database
    column type, or disk space allows -- worth deliberately capping if
    a deployment is exposed to untrusted uploads, since nothing here
    does it today.

## Pages

**No application-level cap.** `layoutDocument` (`editor/layout.go`,
`editor/model/layout.go`) computes pagination dynamically from
whatever content exists; there's no `MaxPages` constant or page-count
check anywhere. Bounded by the same memory ceiling as document length
above, and by layout recompute cost growing with document size --
not measured here (see ROADMAP.md's own "perf test / memory leak"
entry for the open work on measuring exactly that).

## Tables

**Creation is capped; growing an existing table isn't.**
`editor/model/blocks.go`:

```go
maxTableRows = 100
maxTableCols = 20
```

`InsertTable(rows, cols)` clamps both dimensions to this range (2,000
cells at the absolute max) before creating a table -- so a table can
never be *created* larger than 100x20. But `InsertTableRow`/
`InsertTableColumn` (the canvas context menu's row/column
insert actions) and Tab-from-the-last-cell's own auto-append-a-row
behavior apply **no such clamp** -- a table created at 100 rows and
then grown one row at a time via either path has no ceiling at all.
The 100x20 figure is a *creation-time default guard*, not a real
structural maximum.

## Images

**No size or dimension cap at all.** `InsertImage`
(`editor/model/blocks.go`) and `readImageSrc`
(`editor/images.go`) accept whatever a picked file decodes to; there's
no check on file size, pixel dimensions, or decoded byte count
anywhere on the insert path. Two things make an image-heavy document
disproportionately expensive even though nothing enforces a limit:

- **Images are embedded, not referenced.** `BlockMeta.ImageSrc`
  holds the image as a `data:` URL -- the full image, base64-encoded
  (~33% larger than the original file), inline in the document's own
  serialized JSON. There's no separate asset store or CDN reference
  (flagged as a deliberate v1 simplification in ROADMAP.md's own
  Images entry) -- every save round-trips every embedded image's full
  bytes.
- **Every embedded image is duplicated on every undo push and every
  saved version.** Undo/redo (`undo.go`) and document versioning
  (task #157, `versions.go`) both snapshot the whole document,
  images included, with no dedup against an unchanged image and no
  eviction cap on how many snapshots accumulate -- already flagged in
  ROADMAP.md's own "perf test / memory leak" entry as the single
  biggest concrete leak-shaped risk in this codebase, and image-heavy
  documents are exactly what makes it bite fastest.

## Summary

| Dimension | Enforced cap | Real ceiling |
|---|---|---|
| Document length / characters | none | browser tab memory; storage backend quota |
| Pages | none | same as document length |
| Table cells | 2,000 at *creation* only | none once grown via Insert Row/Column |
| Image size | none | none (compounds via undo/version snapshots) |

None of this is a hidden landmine specific to a real user's normal
document -- it takes a genuinely pathological document (deliberately
huge, image-heavy, or grown far past any sane table size) to hit any
of these in practice. It's written down here so that stays a
documented, verified fact rather than an assumption, and so a
deployment that *is* exposed to untrusted/adversarial input (a public
document server, say) knows exactly which of the ceilings above it
needs to add itself.
