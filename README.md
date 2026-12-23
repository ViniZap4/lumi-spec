# lumi-spec

Shared, machine-readable contracts for every lumi client and the server: conformance vectors
(CRDT protocol, book status, kanban, canvas, keymap, vim, LFM render tree, editor suggestions, transclusion, attachments in federation, themes), the `lumi-ops/1`
registry, the built-in theme catalogue, and the cgo-free Go planners shared by server and TUI.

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
themes/                the built-in themes: catalog.json (the only source), its schema, credits and licence notices
ops/
  registry.json        the lumi-ops/1 registry: args (JSON Schema), caps, flags, kinds, MCP/CLI/ex aliases (SPEC-OPS §3)
  registry.schema.json meta-schema of the registry
  vectors/*.json       op conformance vectors (vectors/vector.schema.json)
go/                    Go module github.com/ViniZap4/lumi-spec/go (stdlib only, no cgo)
  vectors/             validator: schemas + cross-file semantic checks
  cmd/lumi-vectors/    CLI wrapper for CI
  ops/                 reference op planners shared by the server and the TUI
  themes/              reference of SPEC-THEMES: reader, resolver, catalogue, loading, import
  cmd/genthemes/       writes vectors/themes from hand-written cases; refuses when the reference disagrees
  cmd/lumi-theme/      prints what lumi makes of a theme file or of another tool's
  cmd/genvectors/      writes ops/vectors from hand-written cases; refuses when a planner disagrees
tools/crdt-ref/run.mjs reference executor of vectors/crdt on yjs 13.6
scripts/check-copies.sh compares the in-repo copies in the client repos with this repo
```

| Family | Proves | Consumers |
|---|---|---|
| [`vectors/crdt`](vectors/crdt) | CRDT client protocol §9 (V1–V17, V17-ext, V18 Writing Tools) and the §3.2 whole-text diff | server (yrs), web (yjs), Apple (yswift), TUI (3-way) |
| [`vectors/bookstatus`](vectors/bookstatus) | the seven-state sync status reducer (SPEC-LIVROS §4) | web, Apple, TUI |
| [`vectors/kanban`](vectors/kanban) | Obsidian Kanban parse/serialize | web, Apple, TUI |
| [`vectors/canvas`](vectors/canvas) | JSON Canvas byte contracts, tolerant reads, comma healing, JSON.stringify parity | web, Apple, TUI, server (empty canvas) |
| [`vectors/keymap`](vectors/keymap) | the key allocation table (`bindings.json`) and keymap conformance cases (SPEC-KEYMAP) | web, Apple, TUI |
| [`vectors/vim`](vectors/vim) | the three vim engines agree (Vim 9.1 behaviour plus the lumi markdown objects and motions) | web, Apple, TUI |
| [`vectors/rest`](vectors/rest) | the rest-state machine and zen reveal timing (DESIGN-LANGUAGE §8.3, §9.2) | web, Apple, TUI |
| [`vectors/syncglyph`](vectors/syncglyph) | the sync glyph per book status, pending edits, conflicts and events (DESIGN-LANGUAGE §8.5) | web, Apple, TUI |
| [`vectors/nav`](vectors/nav) | pane-local back/forward history: push, dedupe, truncate, limit 100, stale skip, split copy (SPEC-NAVEGACAO §1) | web, Apple, TUI |
| [`vectors/home`](vectors/home) | Início book order: manual (books.yaml) order grouped by account, `J`/`K` within the account group, filter disables reordering, last opened never reorders (SPEC-PARTE2 §2.1) | web, Apple, TUI |
| [`vectors/props`](vectors/props) | typed properties: `PropResolve` (built-ins, the book's `properties:` schema, well-known keys, inference, hidden and read-only keys), `NoteRef` and `ParseDateInput` (SPEC-PROPRIEDADES §2, §6, §8) | web, Apple, TUI |
| [`vectors/hints`](vectors/hints) | the hint-mode alphabet and the prefix-free label algorithm (SPEC-NAVEGACAO §3.4) | web, Apple, TUI |
| [`vectors/icons`](vectors/icons) | the type id to icon table (SF Symbol, Nerd Font codepoint, ASCII) and the attachment extension map (SPEC-NAVEGACAO §6) | web, Apple, TUI |
| [`vectors/motion`](vectors/motion) | the canonical spring table (DESIGN-LANGUAGE §6.1) | web, Apple, TUI |
| [`vectors/tables`](vectors/tables) | canonical GFM table formatting, table operations, sort numbers and display widths (SPEC-LFM Table formatting) | web, Apple |
| [`vectors/suggest`](vectors/suggest) | editor suggestions v2: `/` snippets, inline closers, words already used (SPEC-PARTE2 §13) | web, Apple |
| [`vectors/lfm`](vectors/lfm) | LFM 1.3 render tree: markdown text to the pinned render tree, embed size/alignment, block ids and task statuses included (SPEC-LFM) | web, Apple, TUI |
| [`vectors/taskstatus`](vectors/taskstatus) | task statuses: the default registry, the checkbox parser with compound markers, the click cycle, the `x` toggle, registry validation (SPEC-PROJECTS §2) | server, TUI (`go/ops`), web, Apple |
| [`vectors/transclusion`](vectors/transclusion) | note transclusion: `fragment(body, subpath)` (sections, nested `#A#B`, `^id` blocks), the heading slug, and the depth 3 / cycle / 20-per-note walk (SPEC-LFM §3.16) | web, Apple, TUI |
| [`vectors/links`](vectors/links) | link resolution (Obsidian shortest path for wikilinks, exact markdown links) and the generation rules (SPEC-LFM §3.7) | web, Apple, TUI, server (`go/ops/links.go`) |
| [`vectors/notefile`](vectors/notefile) | note files: the split into header and body, id, title and tags, the id from a path, and the exact bytes a write leaves (SPEC.md, "Note files") | server, web, Apple, TUI, desktop (`go/notefile`) |
| [`vectors/search`](vectors/search) | text search over notes: accents, capitals, words, phrases, what is searched (SPEC.md NF15) | server, web, Apple, TUI, desktop (`go/notefile`) |
| [`vectors/dates`](vectors/dates) | date tokens (Tasks emoji, Dataview, Kanban, obsidian-reminder), frontmatter dates, recurrence rules and next occurrences, daily-note paths (SPEC-DATES) | server, TUI (`go/ops`), web, Apple |
| [`vectors/projects2`](vectors/projects2) | projects v2: fractional rank, reference resolution, filter grammar, quick capture, issue tree, registries, the v2 ops (with `cycle.summary` / `cycle.report`, registry 1.13.0), `project.migrate` and concurrency (SPEC-PROJECTS-V2, SPEC-NAVEGACAO-PROJETOS §6.1.1), generated by `go/cmd/genprojects2` | server, TUI (`go/ops`), web, Apple |
| [`vectors/templates`](vectors/templates) | the shared template renderer (`{{title}}`, `{{date:FORMAT}}` with pt-BR names, `{{time}}`, `{{book}}`, `{{folder}}`, `{{source}}`, `{{task}}`, `{{cursor}}`), rule file names, folder-rule matching, template lookup and book-settings validation (SPEC-TEMPLATES) | server, TUI (`go/ops`), web, Apple |
| [`vectors/reading`](vectors/reading) | the pure reading model: tokens, ORP, per-token delays and holds, units, chunks, time left, resume anchors (SPEC-LEITURA §3) | web, Apple, TUI |
| [`vectors/access`](vectors/access) | enterprise access: effective capabilities from direct membership, group grants, the org grant and group owners; ceilings (archived, read-only book, mirror, agent); restricted-folder path levels; group tree depth and cycles; grant authorisation; isolation between organizations (SPEC-ENTERPRISE §4, §6, §8, §22) | server (`go/access`), web, Apple, TUI |
| [`vectors/sso`](vectors/sso) | SSO claim rules: ID token validation order, identity-to-account resolution and the password-confirmed email link, JIT usernames, group-claim mapping, domain rules and access requests (SPEC-ENTERPRISE §9, §10) | server (`go/sso`) |
| [`vectors/device-flow`](vectors/device-flow) | the device code state machine, the wrong-user-code limiter and user-code normalisation (SPEC-ENTERPRISE §11) | server, TUI (`go/deviceflow`) |
| [`vectors/events`](vectors/events) | outbound webhook signatures: Standard Webhooks HMAC-SHA256 over `id.timestamp.body`, `whsec_` secrets, rotation with two signatures, the ±300 s replay window and `webhook-id` dedupe (SPEC-EVENTS §4) | server, TUI (`go/events`) |
| [`vectors/fedfiles`](vectors/fedfiles) | attachments in federation: a note's attachment references, the eligible set of a link with one reason per excluded file (proto, switch, mode, seal, folder levels, references, held folders), the relay protocol 4 file frames 13–19 with their caps, chunking, resume and the receiver's integrity checks (SPEC-ENTERPRISE §14.8) | server (`go/fedfiles`) |
| [`vectors/themes`](vectors/themes) | theme files `lumi-theme/1`: reader and messages, derived slots, contrast, tones, older terminal files, which theme is used, import from iTerm, Alacritty, base16/24 and VS Code (SPEC-THEMES); the built-ins are in [`themes`](themes) | web, Apple, TUI |
| [`ops`](ops) | the `lumi-ops/1` registry and op conformance vectors: UTF-16 edits and inverse, multi-note steps (incl. `move_to` for `note.move`), concurrency pairs, incl. multi-note pairs (`note` + `notes`: a multi op contributes its step on `note`) (SPEC-OPS) | server, TUI (`go/ops` planners), web, Apple |

A family under `vectors/` is validated by `go/vectors` through its `family.json`. `ops/` has its own
schemas and is checked by `go/ops` (see [ops](#ops) below).

The CRDT Writing Tools vector is **V18** (`v18-*.json`); earlier drafts called it V10, an alias kept
only in the vector metadata. It is unrelated to `v10-three-way-insert-inside-deletion.json`.

## Validate

```bash
cd go && go test ./...                 # schemas, semantic checks, validator self-tests
cd go && go run ./cmd/lumi-vectors     # same checks as a CLI (exit 1 on any problem)
YJS=<path>/node_modules/yjs/dist/yjs.mjs node tools/crdt-ref/run.mjs   # execute the CRDT vectors on yjs
scripts/check-copies.sh [umbrella]     # drift between client copies and this repo
```

### ops

```bash
cd go
go test ./...                                   # registry <-> planners, every vector, schemas
go run ./cmd/genvectors ../ops/vectors          # regenerate vectors after changing cases
go test -run '^$' -fuzz FuzzBoardOps -fuzztime 60s ./ops
go test -run '^$' -bench . ./ops                # planner budgets
```

An ops vector with `change` and `changes_for` holds behaviour the listed clients have not shipped:
their runners skip it or run it report-only until they follow (SPEC-OPS §8.1).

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
