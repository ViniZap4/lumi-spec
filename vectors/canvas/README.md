# Canvas vectors

JSON Canvas 1.0 held in a `Y.Text`: `docs/CRDT-CLIENT-PROTOCOL.md` §13 and §13.1.

- `fixtures/empty-server.canvas`: the exact bytes of the empty canvas the server and every client
  create (`{\n\t"nodes":[],\n\t"edges":[]\n}`, tabs, no trailing newline).
  `scripts/check-copies.sh` checks the literals in server `notes.go`, TUI `canvas.go` and Apple
  `FileOperations.swift` against it.
- `fixtures/empty-server-legacy.canvas`: the pre-2026-11-25 single-line form, still read.
- `fixtures/{empty,obsidian,pretty}.canvas`: were byte-identical in web and Apple.
- [`read.cases.json`](read.cases.json): tolerant reads, the one tolerated corruption (two array
  objects with no comma between them), comma healing and what stays invalid. Gathered from web
  `canvas*.test.ts`, Apple `CanvasTests.swift` and TUI `canvas_test.go`. The validator checks every
  `strict_json` claim against `encoding/json` and that healing only adds commas.
- [`json-parity.cases.json`](json-parity.cases.json): number and string formatting and key order
  identical to JavaScript `JSON.stringify`, so the three serialisers write the same bytes. Run in Go by
  `TestJSONParity` (`go/ops`).

**Keys that are whole numbers** (`"1"`, `"42"`). A program does not reorder what the person did not change, and
the op planners keep these keys in their place like any other (`canvas.node.update/number-like-key`). A plain
JavaScript object cannot: it puts them first, ascending. So for a canvas model that is a plain object, or copies
one (the web's and Apple's live canvas), their place carries no meaning and either order passes; `or` in
`json-parity.cases.json` has the person's. A new client keeps the person's order. No key or value is lost, and
an object that the change does not touch keeps its bytes. JSON Canvas itself has no such key.

Commit/edit vectors (multi-hunk line diffs) belong to `vectors/ops`.
