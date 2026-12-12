# Project navigation vectors (`projnav`)

Proves [`docs/SPEC-NAVEGACAO-PROJETOS.md`](../../../docs/SPEC-NAVEGACAO-PROJETOS.md) (umbrella) on the web, Apple and TUI
clients. The Go reference is `go/projnav` (one pure function per rule), run by `go/projnav/projnav_test.go`. Keys
live in `vectors/keymap` (`change: "PNAV"`); these files hold what the keys compute. Vectors win where they are more
precise than the prose. Indices are 0-based; positions are % of the ruler track, compared with a tolerance of 0.01.

| File | Section | Each case | A runner checks |
|---|---|---|---|
| `views.json` | `registry` | digit, id, pt-BR label | the six views in bar order (`ByDigit`, `Digit`) |
| | `default` | `overview` | the view with nothing remembered (`Default`) |
| | `step` | `from`, `by` | `]v` / `[v` with wrap (`StepView`) |
| | `parse` | `view`, `display` | stored preference or web hash, legacy `issues` + `display` (`Parse`); `null` = not a view |
| | `cursor` | view, shared cursor issue, visible items, ancestors | the item the view shows the cursor on (`CursorIn`) |
| `history.json` | `cases` | `ops` over an empty pane | entries (`cycle` is the cycle's path), `at`, `panel`, `edge` (`History.Apply`; D2) |
| `ruler.json` | `labels` | `px` or `cols` | labels shown (5, 3, or 1 = the stepper) |
| | `window` | `n`, `viewed`, `labels` | `first`, `last`, `centre` of the labelled window; `null` with no cycles |
| | `positions` | `n`, `labels`, fractional `centre`, indices | x centres (`Positions`) |
| | `ticks` | cycles (the file's `cycles` when absent) | ruler order, each tick's height / tone / style / under (`Ticks`: only the last active is `primary`), the default and active cycle (`DefaultIndex`, `ActiveIndex`) |
| | `group` | `n`, `labels`, `track`, `min_pitch` | how many ticks merge (`GroupSize`) |
| | `buckets` | the file's cycles, `viewed`, `labels`, `m` | merged marks outside the window (`Buckets`) |
| | `step` | `n`, `viewed`, `by` | `[c` `]c` `[C` `]C` result and refused edge (`StepCycle`) |
| | `glyph` | tick height | the TUI block character (`Glyph`) |
| | `truncate` | `label`, `width` | the label fitted with `…` (`Truncate`) |
| `jump.json` | `cmdline` | a command line | `:ciclo …`, `:regras`, `:adotar`, `:nota` (and English) as a command (`ParseCommand`); `null` = not a project command |
| | `keys` | keys after `g` | the `g`-digits machine (`GotoKeys`) |
| | `numbers` | a display name | the number it carries, or `null` (`Number`: dates and codes carry none) |
| | `number` | cycles **already in ruler order** (the file's `cycles` when absent), `n` | the cycle reached, or `error` with the first and last names and the pt-BR / en `notice` (`ResolveNumber`, `Notice`) |
| | `name` | a name | the cycle reached by display name, stem or alias, or `null` (the picker opens with the text as its query) (`ResolveName`) |
| `picker.json` | `match` | a cycle and a query | the search (`Matches`) |
| | `rows` | `query`, `viewed` (a path) | the picker rows: active, planned, closed by quarter (`PickerRows`), and the `cursor` path (`PickerCursor`) |

Cycles are objects `{path, title?, aliases?, start?, end?, status?, goal?, done?, planned?}`: the path is the identity, the display name is `title`, else the file stem. Outputs name cycles by display name, except `cursor` and history entries, which hold paths.

Copy is mostly not in the vectors (the jump `notice` pins its shape): clients format notices ("ciclo 42 não existe (S1–S120)", "primeiro ciclo") and quarter labels
("2026 T4" / "2026 Q4") from their catalogs. Tones are theme tone names, never colours.
