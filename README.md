# lumi-spec

Shared, machine-readable contracts for every lumi client and the server: conformance vectors
(CRDT protocol, book status, kanban, canvas, keymap, vim, LFM render tree), the `lumi-ops/1`
registry, and the cgo-free Go planners shared by server and TUI.

Consumed as a git submodule at `spec/` by `lumi-server`, `lumi-tui`, `lumi-web` and `lumi-apple`.
Normative prose lives in the umbrella `docs/`; this repo holds the data that proves parity.

## Layout

| Path | What |
|---|---|
| `ops/registry.json` | the `lumi-ops/1` registry: every op's args (JSON Schema), caps, destructive/idempotent flags, kinds and MCP/CLI/ex aliases (`docs/SPEC-OPS.md` §3) |
| `ops/registry.schema.json` | meta-schema of the registry |
| `ops/vectors/*.json` | op conformance vectors: expected UTF-16 edits **and** inverse, multi-note steps, concurrency pairs (`ops/vectors/vector.schema.json`) |
| `go/ops` | cgo-free, zero-dependency Go reference planners, shared by the server and the TUI (module `github.com/ViniZap4/lumi-spec/go`) |
| `go/cmd/genvectors` | writes `ops/vectors` from hand-written cases; refuses to write when a planner disagrees with the hand-written expected text |
| `vectors/` | CRDT, book status, kanban and canvas fixtures (wave 0) |

```bash
cd go
go test ./...                                   # registry ↔ planners, every vector, schemas
go run ./cmd/genvectors ../ops/vectors          # regenerate vectors after changing cases
go test -run '^$' -fuzz FuzzBoardOps -fuzztime 60s ./ops
go test -run '^$' -bench . ./ops                # planner budgets
```
