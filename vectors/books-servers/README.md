# books-servers

Pins `POST /api/vaults/:vault/import` of [SPEC-LIVROS-SERVIDORES §2.4](../../../docs/SPEC-LIVROS-SERVIDORES.md): per-entry statuses, id and path conflicts and their `on_conflict` policies, byte preservation, `.canvas`, timestamp rules, idempotent replay and dry run equal to the real run. 25 cases in `import.{create,conflict,invalid,idempotency}.json`.

The id of an imported canvas (docs/CRDT-CLIENT-PROTOCOL.md §13): opaque in any folder, never the path; at the root it is the file name when that already has the form of an id and is free. The marker `"<opaque>"` pins the first part: the id is `n` and 26 lowercase Crockford base32 characters (128 random bits), then `.canvas` when the entry is a canvas: `^n[0-9a-hjkmnp-tv-z]{26}(\.canvas)?$`. It is never made of the name or the path. Servers before that rule gave the path as id and fail the case. The `note_id` that `manifest.scan.json` gives a canvas at the root (`board.canvas`) is the client's proposal: the id to keep is the one the import answers.

Runner: a fresh empty book per case, an Editor session, the clock fixed at `now`; `setup` entries are imported first; then each step posts `request` and compares the pinned fields (see the schema description). Consumer: the server (`internal/notes/import_vectors_test.go`, skips without `spec/`). Clients use the same statuses when they build the link job.
