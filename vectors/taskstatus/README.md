# Task status vectors (`taskstatus/cases.json`)

The task statuses ("marcações") of `docs/SPEC-PROJECTS.md` §2 and SPEC-LFM §3.4 (umbrella). The Go
reference is `go/ops/status.go` (`DefaultTaskStatuses`, `TaskModifiers`, `ParseCheckbox`, `StatusSet`,
`ValidateTaskStatuses`); `go/ops/taskstatus_vectors_test.go` runs this file through the markdown line
scanner and the board card parser. TS and Swift ports run it too.

| Section | Each case | A runner checks |
|---|---|---|
| `defaults` | the default registry | equal to its own default list, in order (symbol, pt-BR name, type, next, icon, tone) |
| `modifiers` | `!` `?` `*` | equal to its modifier table |
| `parse` | one list-item line | `task`; when a task: `symbol`, `modifier`, `type` and `done` under the default registry, and `text` (the content after the marker) |
| `cycle` | a symbol | the symbol a click advances to (`next`; space → `/` since SPEC-QUADRO-VIVO §9.1, unknown symbols → `x`, `X` → space) |
| `toggle` | a symbol | what the `x` toggle writes (`null`: NON_TASK, refused with `invalid_args`) |
| `validate` | a registry | `ok` of `ValidateTaskStatuses` |

The checkbox: `[` + one status character (any BMP character but a line break, `[` or `]`) + an optional
modifier `!` `?` `*` + `]`, then a space, a tab or the end of the line. `[  ]` (two spaces) is not a
checkbox. Unknown symbols are TODO (Obsidian Tasks). DONE and CANCELLED count as done.
