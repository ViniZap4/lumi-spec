# lumi-spec

Shared, machine-readable contracts for every lumi client and the server: conformance vectors
(CRDT protocol, book status, kanban, canvas, keymap, vim, LFM render tree), the `lumi-ops/1`
registry, and the cgo-free Go planners shared by server and TUI.

Consumed as a git submodule at `spec/` by `lumi-server`, `lumi-tui`, `lumi-web` and `lumi-apple`.
Normative prose lives in the umbrella `docs/`; this repo holds the data that proves parity.

## Layout

```
vectors/<family>/
  family.json          manifest: which files are vectors, which schema each follows, which are fixtures
  *.schema.json        JSON Schema (draft 2020-12 subset, see go/vectors/schema.go)
  *.json               vectors / case tables
  fixtures/            raw byte fixtures the cases point at (never normalised, see .gitattributes)
  README.md            what the family proves and how a client runs it
go/                    Go module github.com/ViniZap4/lumi-spec/go (stdlib only, no cgo)
  vectors/             validator: schemas + cross-file semantic checks
  cmd/lumi-vectors/    CLI wrapper for CI
tools/crdt-ref/run.mjs reference executor of vectors/crdt on yjs 13.6
scripts/check-copies.sh compares the in-repo copies in the client repos with this repo
```

| Family | Proves | Consumers |
|---|---|---|
| [`vectors/crdt`](vectors/crdt) | CRDT client protocol §9 (V1–V17, V17-ext, V18 Writing Tools) and the §3.2 whole-text diff | server (yrs), web (yjs), Apple (yswift), TUI (3-way) |
| [`vectors/bookstatus`](vectors/bookstatus) | the seven-state sync status reducer (SPEC-LIVROS §4) | web, Apple, TUI |
| [`vectors/kanban`](vectors/kanban) | Obsidian Kanban parse/serialize | web, Apple, TUI |
| [`vectors/canvas`](vectors/canvas) | JSON Canvas byte contracts, tolerant reads, comma healing, JSON.stringify parity | web, Apple, TUI, server (empty canvas) |

Other families (`keymap`, `vim`, `rest`, `syncglyph`, `lfm`) and `ops/` are owned by their own work
packages. A family is validated by `go/vectors` as soon as it ships a `family.json`.

## Validate

```bash
cd go && go test ./...                 # schemas, semantic checks, validator self-tests
cd go && go run ./cmd/lumi-vectors     # same checks as a CLI (exit 1 on any problem)
YJS=<path>/node_modules/yjs/dist/yjs.mjs node tools/crdt-ref/run.mjs   # execute the CRDT vectors on yjs
scripts/check-copies.sh [umbrella]     # drift between client copies and this repo
```

### `family.json`

```json
{
  "family": "canvas",
  "description": "...",
  "rules": [{ "glob": "read.cases.json", "schema": "read.schema.json" }],
  "assets": ["fixtures/*.canvas"]
}
```

Every file in a family directory must be the manifest, a `*.schema.json`, `README.md`, matched by
a rule, or matched by an asset glob; anything else fails validation. Globs use Go `path.Match`
syntax relative to the family directory. Schemas use a deliberately small JSON Schema subset; an
unsupported keyword is a compile error rather than silently ignored.

## Consuming from a client

Client test runners read `spec/vectors/**` directly (relative to the repo root once the submodule is
wired) and delete their local copies. Go code imports
`github.com/ViniZap4/lumi-spec/go/...` through a `replace` directive pointing at `./spec/go`.
