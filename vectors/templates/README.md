# Template vectors (`templates/cases.json`)

The shared template renderer and folder rules (normative prose: `docs/SPEC-TEMPLATES.md` in the
umbrella). The Go reference is `go/ops/templates.go` (`FormatMoment`, `RenderTemplate`,
`RuleFileName`, `SanitizeFileName`, `MatchRule`, `TemplateCandidates`, `NormalizeTemplateSettings`);
`go/ops/templates_vectors_test.go` runs this file. TS and Swift ports run it too. The ops that use the
renderer (`note.create`, `template.insert`, `template.list`, `task.promote`, `card.promote`,
`daily.open`) are pinned by `ops/vectors/templates.json`.

| Section | Each case | A runner checks |
|---|---|---|
| `format` | a date, an optional clock (`HH:MM[:SS]`), a moment-style format | the output, or `null` (invalid date, or a time token without a clock) |
| `render` | a template and its `vars` | the text and the UTF-16 offset of the first `{{cursor}}` (`null` when none) |
| `names` | a rule `name` pattern and `vars` | the sanitised file name (`RuleFileName`) |
| `rules` | folder rules, a folder, the templates folder (default `Modelos`) | the index of the matching rule, or `null` |
| `candidates` | a `template` argument and the templates folder | the lookup order, or `null` (refused) |
| `settings` | `templates.folder` and `rules` | the normalised settings, or `null` (refused) |

Rules in one paragraph: placeholders are `{{name}}` or `{{name:FORMAT}}` with a lowercase name; one
pass, substituted values are never re-scanned; unknown names, a format on a name that takes none, a
missing clock (`{{time}}`, time tokens), a missing book name (`{{book}}`) and, outside a new issue,
`{{key}}` / `{{project}}` (the issue's `KEY-n` and its project's title) leave the placeholder as written; `{{source}}`, `{{task}}` and `{{folder}}` are empty when they do not apply; every `{{cursor}}`
is removed and the first one is the caret; with `json` the values are escaped as the inside of a JSON
string (`JSON.stringify` minus the quotes) for `.canvas` templates. Formats: `YYYY YY MMMM MMM MM M DD D
dddd ddd HH H mm ss [literal]`, longest token first, pt-BR month and weekday names (moment's `pt-br`).
