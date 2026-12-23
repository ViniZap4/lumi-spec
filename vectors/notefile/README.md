# Note files (`vectors/notefile`)

How a `.md` file is read and written, by the server, the spec planners and every client. Normative text:
SPEC.md (umbrella), "Note files", NF1 to NF13; where they differ, SPEC.md wins.

These vectors are for the functions that read and write **files**. The LFM vectors pin the same split for the
renderer (`vectors/lfm/frontmatter.json`); passing those does not show that the file code is right.

| file | input → expectation | rules |
|---|---|---|
| `split.json` | `file` → `bom`, `header` (the lines between the fences, with their endings, or null), `body` | NF1 to NF5 |
| `meta.json` | `path`, `file` → `id` (null: it names no note), `title`, `tags`, `import` (the error an import answers) | NF6, NF7, NF9 |
| `id.json` | `path` → the id of a file without one | NF8 |
| `match.json` | `record` (the id a client has), `files` (path → id as written) → the file it means, or null | NF7 |
| `write.json` | `file` (null: a new one), `change` → `expect`, the exact bytes, or `refused` | NF10 to NF13 |

- Strings are whole files, byte for byte: compare without trimming. `\ufeff` is the BOM.
- `body` is always the end of `file`: what comes before it is BOM, header and separator.
- In `write.json` `change.body` is the new body as it is, `change.text` the new body from an editor that knows
  only `\n`, `change.set` one key of the header, with a text or a list. A case may have `set` and `body` when the file is new. The
  save happens at `now`. A body read back is `change.body`, unless `reads` says otherwise.
- A save adds no `id`, no `updated_at` and no header; a tag or a property adds only itself (NF13).
- `change.import` is an import that has no other reason to change the text; `keep_both` only gives it another path.
- The `restricted-*` cases are a note that gets an opaque id (SPEC-ENTERPRISE §8.7): `set` with the new `id`.
- The ops vectors with `change: "NOTEFILE"` pin the same rules for the planners. A planner that creates a file
  writes no `id`: it does not know the ids of the book. Whoever runs it on a local book adds the `id`, as the
  server's executor does (NF13).
- A program that never writes in one of these ways (the server has no `text`, for example) skips those cases
  and says which.

Who fails the NF13 cases of `write.json` (2026-12-22, by reading; no client runs this family yet):

| cases | server | terminal | Mac |
|---|---|---|---|
| `plain-stays-plain` | adds `id` and `updated_at`, and so a header | its copy of a server note gets them | passes |
| `stamp-absent`, `empty-header-kept` | adds `id` and `updated_at` | its copy of a server note gets an `id` | adds `updated_at`; its copy of a server note gets an `id` |
| `stamp-present` | adds an `id` too | its copy of a server note gets an `id` | same |
| `key-on-*`, `title-on-*`, `tags-on-*` | adds `id` and `updated_at` | `tags-on-a-plain-file*`: no separator | same |
| `new-*`, `import-*` | not run yet | not run yet | not run yet |
| `restricted-*` | writes the header again: comments, quotes and blank lines go | not its job | not its job |

The web plans with the ops planners: of these it fails only `tags-on-a-plain-file*` (no separator).

Go reference: `go/notefile`, run by `go test ./notefile`. Its YAML reader knows only what the vectors need.
