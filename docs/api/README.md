# Generated API docs

Plain-text `go doc -all` output for each `editor/` package, mirroring
gojiberry's own `docs/*.txt` convention (see that repo's own
`docs/README.md`). Regenerate with:

```sh
cd editor && make apidocs
```

`editor` itself, `voice`, `braille`, and `translate` are built
entirely from `js && wasm`-tagged files, so generating their real docs
(not just an empty package stub) needs `GOOS=js GOARCH=wasm` -- see
`editor/Makefile`'s own `apidocs` target for the exact per-package
commands. Every other package here builds and docs natively.
