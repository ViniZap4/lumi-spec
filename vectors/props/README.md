# Typed-property vectors (`props/cases.json`)

Proves [`docs/SPEC-PROPRIEDADES.md`](../../../docs/SPEC-PROPRIEDADES.md) (umbrella) on the web, Apple and TUI
clients. The Go reference is `go/ops/props.go` (`PropResolve`, `PropInfer`, `NoteRef`, `ParseDateInput`, `PropRoute`, `PropCoerce`), run by
`go/ops/props_vectors_test.go`; the web port is `web-client/src/lib/props/types.ts`. Vectors win where they are
more precise than the prose.

Shared inputs: `today` (a Friday), `notes` (the book's note paths) and `schema` (a book settings `properties:`
object; a case uses it when `schema: true`).

| Section | Each case | A runner checks |
|---|---|---|
| `resolve` | `key`, `value` (any JSON), `issue` (the note is `lumi: issue`), `schema` | `PropResolve`: `type`, `source` (`builtin` \| `schema` \| `known` \| `inferred` \| `default`), `multi`, `options` (schema options as strings, or `registry:<name>`), `readonly` |
| `note_ref` | a property value | `NoteRef`: the note's book-relative path, or `null` |
| `date_input` | what a person typed, `time` (a datetime property) | `ParseDateInput`: `YYYY-MM-DD`, `YYYY-MM-DDTHH:MM`, or `null` (refused) |
| `route` | `key`, `issue` (the note is `lumi: issue`) | `PropRoute`: the op that writes the key, `issue.set` or `note.meta.set` |
| `coerce` | the inline text typed for a key with no type yet | `PropCoerce`: a bool, a number, or the trimmed text |

The `note.meta.set` side (user property keys, registry 1.11.0) is in `ops/vectors/note.json`
(`note.meta.set/user-property*`, `note.meta.set/not-allowed`).
