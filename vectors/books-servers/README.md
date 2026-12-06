# books-servers

Pins `POST /api/vaults/:vault/import` of [SPEC-LIVROS-SERVIDORES §2.4](../../../docs/SPEC-LIVROS-SERVIDORES.md): per-entry statuses, id and path conflicts and their `on_conflict` policies, byte preservation, `.canvas`, timestamp rules, idempotent replay and dry run equal to the real run. 25 cases in `import.{create,conflict,invalid,idempotency}.json`.

Runner: a fresh empty book per case, an Editor session, the clock fixed at `now`; `setup` entries are imported first; then each step posts `request` and compares the pinned fields (see the schema description). Consumer: the server (`internal/notes/import_vectors_test.go`, skips without `spec/`). Clients use the same statuses when they build the link job.
