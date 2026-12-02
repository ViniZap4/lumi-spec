# CRDT protocol vectors

Normative source: `docs/CRDT-CLIENT-PROTOCOL.md` §9 (umbrella repo). One file per vector,
`vNN[x][-ext]-slug.json`, following [`vector.schema.json`](vector.schema.json).

## Provenance

§9 says the results were computed with yjs 13.6 by `wave1/vectors.mjs`. That script was never
committed (it is in neither the repo nor its history). These vectors were reconstructed from the
§9 table and from the per-client tests that re-implement it:

- server `internal/crdt/crdt_test.go` (V9a, V9b, V10, V13), `internal/crdt/utf16_test.go` (V12)
- Apple `Tests/LumiKitTests/CRDT/LumiCRDTTests.swift` (V1–V8, V11–V13), `TextEditTests.swift` (V12, V14)
- web `src/lib/offline-replica.test.ts` (V11), `editor-session.test.ts` (V1, V2, V16)

[`tools/crdt-ref/run.mjs`](../../tools/crdt-ref/run.mjs) replaces the lost script: it executes every
`level: "crdt"` vector on yjs (13.6.30 at the time of writing) and checks the expected texts and
edits. All of them pass.

## Levels

- `crdt`: a pure document scenario. Text lives in the `Y.Text` named `content`; indices are UTF-16
  units. The server doc `S` is seeded with one insert (`seed_client_id`, default 1000); `A`/`B`
  fork it with client IDs 1 and 2. Runtimes that cannot pin client IDs (yswift today) accept any
  text in `expect.text_unpinned_ids` and still assert convergence.
- `session`: client behaviour around the join state machine (V15, V16, V17, V17-ext). Each live
  client's harness drives its real editor session with the steps (`open`, `server_step2`, `type`,
  `switch`, `render`, `index`, ...) and asserts the counters in `expect` (updates emitted, server
  log rows, file bytes).

`hazard: true` marks vectors that reproduce a forbidden pattern (seeding, replace-all, fresh-doc
refetch, LWW text diff) so clients can assert the damage. Clients must never ship those patterns.

## Phase 3 additions

| Id | What | Why |
|---|---|---|
| V17-ext | Zero CRDT updates on open, render (Reading, Live, Source, split preview, hover, Board, Canvas) or index (search, backlinks, outline), including a canvas that needs the §13.1 missing-comma tolerance | Rendering and indexing are read paths. Any write there makes noise in the log and the changesets and can corrupt a canvas |
| V18 | Writing Tools rewrites one word of a 200-word paragraph: 1 delete + 1 insert of that word | OS range replacements must reach Yjs as minimal ranged ops |
| V18b | Two distant words: two trimmed hunks (bounded) | prefix/suffix alone would re-insert ~160 words |
| V18c | Same as V18 with a concurrent peer edit elsewhere in the paragraph | proves why minimal matters (V6/V7 damage otherwise) |

**Numbering:** PHASE3-PROPOSAL WP 0.3 and research 09 call the Writing Tools vector "V10", but
V10 is already the 3-way vector in §9. It is V18 here, with the alias recorded in the file.

## Whole-text diff

[`textdiff.cases.json`](textdiff.cases.json) pins the §3.2 prefix/suffix diff (UTF-16, never splitting
a surrogate pair). `go/vectors.PrefixSuffix` and `run.mjs` are reference implementations and must
agree with every client's version (web `text-diff.ts`, Apple `RangedEdits`, server `ApplyTextDiff`).

## Client IDs (§15)

[`clientid.cases.json`](clientid.cases.json) pins the 32-bit client-ID rule. yrs 0.18 (yswift 0.2.1,
the Apple client) reads client IDs as u32 varints with a wrapping shift, so an ID >= 2^32 (the
yrs >= 0.19 default) is aliased, and the client re-sends the whole text under the alias: the note
duplicates (incident 2026-12-02). `alias32` lists the alias function's values (from the incident);
`wire` holds a SyncStep2 recorded from ywasm 0.18.2 that a server must refuse. Server:
`internal/crdt/clientid_test.go`; Apple: `LumiCRDTClientIDTests`.
