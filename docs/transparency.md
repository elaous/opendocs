# Transparency manifest

OpenDocs declares the network endpoints and local resources of the page in a manifest, in the format of
[elaous/transparency](https://github.com/elaous/transparency) (proposal 0002). The file is
`cmd/opendocs/static/.well-known/transparency.manifest`; `make dist` and the Dockerfile copy it to
`/.well-known/transparency.manifest`, and `nginx.conf` serves it as JSON. It is a website manifest
(`kind: "website"`, `id` the origin host `app.opendocs.io`), so it is unsigned.

## What it lists

The endpoints below were found from the code of OpenDocs and of gojiberry v0.1.3, not from earlier lists.

| Pattern | Why | When |
|---|---|---|
| `https://app.opendocs.io/*`, `wss://app.opendocs.io/*` | The page's own files, dictionaries, public links, collaboration | Always; the WebSocket only with `?transport=ws` on a shared document |
| `https://api.openverse.org/v1/*` | Picture search and thumbnails | After the person turns the repository on and searches |
| `https://commons.wikimedia.org/w/api.php`, `https://upload.wikimedia.org/*` | Picture search; picture files named in the reply | Same |
| `https://huggingface.co/rhasspy/piper-voices/resolve/*` | Reader voice catalogue and voices | When the person asks for a voice |
| `https://www.googleapis.com/*`, `https://docs.google.com/*`, `https://graph.microsoft.com/v1.0/*` | Migrate tab (Drive and its export links, OneDrive), with a token the person types in | On use |
| `https://nominatim.openstreetmap.org/search`, `https://tile.openstreetmap.org/*` | Place search and map tiles | `experimental` and `exp_map` builds only |

It also lists the storage, service worker, push, microphone, clipboard and loopback uses of the page.

## What a manifest cannot say

A pattern names a host, so the endpoints an operator or the person configures are not in the file. They are:
`?hub=`, `?translate=`, `?grammar=`, `?driveapi=`, `?graphapi=`, `?publicapi=`, `?dictapi=`,
`?imagerepo=`, `?imagerepos=`, `image-repos.json`, `push.json`, `reader-voices.json`, `map.json` and `?osm=` (experimental),
and the addresses the person types for a key directory or encrypted document store (which also receives telemetry
and settings sync when the person opts in), a speech recogniser, speech research and a voice catalogue.
The query-string addresses, except `?osm=`, are limited by `internal/policy` to the page's own origin or loopback; the typed
addresses and the hosts that `image-repos.json`, `map.json`, `push.json` and `reader-voices.json` name can be any `https` host, and the key directory address is
confirmed by the person in a dialog. Media and caption links in a document and the submit address of an exported form are
written into the document or export, not fetched by the page. Operator-added `script-src` hosts and add-on scripts are outside the file.

## Known gaps

- Hugging Face redirects voice downloads to other hosts, and a Commons reply names the picture host; neither is
  visible in the code beyond what the file lists.
- gojiberry's Migrate code also trusts other `googleapis.com` hosts for Drive export links; a manifest cannot declare that wildcard, so only `www.googleapis.com` and `docs.google.com` are listed.
- The Cache API holds reader voices and app files and has no type in the taxonomy; the manifest calls it `filesystem`.
- Browser push services and any remote voices behind `speechSynthesis` are chosen by the browser.
- `?osm=` in `experimental` and `exp_map` builds is taken without a policy check, unlike the other address settings.
- The `nginx.conf` content security policy has no `connect-src` or `img-src`, so the manifest is a declaration, not an enforced limit.

## Keeping it current

A change that adds an outbound host or a local resource MUST update the manifest in the same pull request.
A release MUST check the file with `manifestlint -strict` from elaous/transparency
(`cd go && go run ./cmd/manifestlint -strict path/to/transparency.manifest`). `version` MUST increase with
each change to the file.
