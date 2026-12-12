# Quadro vivo vectors

Proves [`docs/SPEC-QUADRO-VIVO.md`](../../../docs/SPEC-QUADRO-VIVO.md) (umbrella; epic LUMI-267) on the
server, the TUI and the web and Apple clients. The Go reference (QV0) is `go/ops/flow.go`, `trail.go`,
`boardflow.go`, `progress.go` and `comments.go`, run by `go/ops/quadro_vectors_test.go`; the op-level vectors of
the new and changed ops are `ops/vectors/quadro.json` and `quadro-issues.json`. TS and Swift ports run the same files. Vectors win where
they are more precise than the prose.

Registries used by the cases are inlined (`registries`): `flow` (the default `issue_statuses` plus
`step`/`to` and a stacked `rejected` stage), `legacy` (the default registry, no `step`/`to`: the implicit
linear flow) and `fork` (`flow` with `todo → [doing, review]`).

| File | Section | Each case | A runner checks |
|---|---|---|---|
| `flow.json` | `validate` | a registry | `ValidateIssueFlow` returns `error` (`null` = valid; codes `step_partial`, `step_range`, `step_full`, `step_canceled`, `to_unknown`, `to_self`) |
| | `columns` | a registry | `FlowColumns`: the stages of each step, left to right, top to bottom (canceled never a column) |
| | `transitions` | a registry | per stage, the targets split into `forward`, `branch`, `return`; `explicit` is false when no entry has `to` |
| | `arrows` | a registry | what the board draws: `branch` and `return` only, never forward |
| | `resolve` | registry, `policy`, `status`, `key` (`H`/`L`), `trail` | `FlowResolve`: `action` `move` \| `confirm` \| `refuse` \| `pick` \| `none`, with `to`, `in_flow`, `return`, `warn`, `fallback` (the reopen fallback), `targets` (picker) or `reason` (`start`, `no_forward`, `unknown_status`) |
| | `vertical` | `status`, `key` (`J`/`K`) at the stage's edge | the stacked-stage move, checked like any move; `stack_edge` when there is none |
| | `check` | `from`, `to`, `policy` | `FlowCheck` for a drag or picker move; moves into or out of `canceled` are in flow under every policy |
| | `picker` | `status` | the `m` picker order: in-flow first, then by step, then registry order, `canceled` last; `off` = "fora do fluxo" (never set for `canceled`: cancel and reopen are never policed) |
| | `note_board` | a `lumi-flow` frontmatter and the lanes in file order | the columns (lanes missing from `steps` are their own steps after the listed ones) |
| `trail.json` | `record` | `trail` (as stored, or `null`), the file's `status`, the target `to`, `now` | `TrailRecord`: the new `trail` object, key for key (`null` = nothing written) |
| | `display` | a `trail` | `TrailDisplay`: `shown` (last 6 stops), `before` ("… N antes"), `return_hops` (one entry per hop **between** shown stops: `return_hops[i]` is true when the hop into `shown[i+1]` was a return; the first shown stop never carries `↺`), `visits` in registry order (only when `before > 0`), `returns` |
| `progress.json` | `cases` | `text`, `today` | `TaskProgress` with the **default** task registry and the §9.1 cycle (`[ ]` → `[/]`): counts, `total`, `late`, `late_lines` (1-based), `due_open`, `next` `{line, from, to}`, `label_pt` |
| `follow.json` | `cases` | registry, `rule`, `policy`, `status`, progress `before` and `after` | `FollowTasks`: `{to, trigger}` or `null` (with the informative `reason`: `not_forward`, `no_trigger`, `not_on_flow`, `blocked`, `off`) |
| `comments.json` | `parse` | a note text | `ParseComments`: each comment `{line, end_line, id, author, agent, at, edited, fold, body, re?}` or `{line, end_line, malformed: true}`; `threads` `{root, replies, resolved}` |
| | `serialize` | a comment | `SerializeComment`: exact text (no trailing newline) |
| | `roundtrip` | a note text | parse → serialize of every well-formed comment reproduces its lines byte for byte |
| | `next_id` | a note text | the next comment id |
| | `section` | a note `text`, the book's `heading` (`""` = default) | `CommentSectionLines`: the comments section as 0-based lines `{start, end}` (heading line, first line after), or `null`. The first heading folding to `comentarios`, `comments` or the book's heading, outside fences and frontmatter, up to the next heading of its level or higher; the section `comment.add` writes into, and the one readers hide from the prose (SPEC-QUADRO-VIVO §10.5) |
| | `plan` | `op`, `text`, `args`, `ctx` (`author`, `agent?`, `now`) | the text after applying the planner's edits, and its result. Runners also check the planner contract (SPEC-OPS §4.1): minimal, disjoint edits; `resolve`/`reopen` change one character per comment header |
| (keymap) | | | the §12 rows were merged into `vectors/keymap/keymap.cases.json` and `bindings.json` at QV0 (`change: "QV"`, every client in `changes_for`); this package's own file is gone. New state keys there: `card`, `row` (`field` \| `task` \| `comment`), `composer` |

Notes:
- `trail` is stored as one frontmatter map of strings and a number: `path` and `visits` are
  space-separated, `visits` sorted by id, `at` omitted when absent. Trails exist only on issues (status ids); note-board cards keep none (SPEC-QUADRO-VIVO §4.2).
- The correction window is 30 000 ms, strict: `now − at < 30 s`.
- Progress cases use only the due tokens `📅` and `[due:: …]`; the full date reader is `vectors/dates`.
- At QV0 `vectors/taskstatus/cases.json` changes its `cycle` expectation for `" "` to `"/"` (SPEC-QUADRO-VIVO
  §9.1), and `vectors/lfm` gains the LFM 1.4 cases (`comment` callout kind, a title-line block id).
- `follow.json`: triggers read the counts **after** the gesture; order `all_done`, `reopened`, `started`; the first
  trigger that fires decides, with no fall-through (SPEC-QUADRO-VIVO §8.2).
- The keymap cases carry `change: "QV"` (this package's own marker, like `HOME3`) in `vectors/keymap`; both keymap
  schemas' `change` enums have `"QV"`.
- Reviewed 2026-12-08: canceled moves never policed (`flow.json` `check`/`picker`), follow counts fixed, `QV` marker,
  canonical `lumi-flow` spacing case, three keymap cases (BR `Tab`, BR `u`, composer).
