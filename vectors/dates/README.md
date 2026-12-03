# Date vectors (`dates/cases.json`)

The shared reader of dates, reminders and recurrence (normative prose: `docs/SPEC-DATES.md` in the
umbrella). The Go reference is `go/ops/dates.go` (`ParseDateTokens`, `DatesOf`, `FrontmatterDates`,
`ParseRecurrence`, `Rule.Next`, `Rule.RRule`) and `go/ops/datesops.go` (`DailyPath`, `DailyDate`,
`RenderDailyTemplate`); `go/ops/dates_vectors_test.go` runs this file. TS and Swift ports run it too.

Sections:

| Section | Each case | A runner checks |
|---|---|---|
| `tokens` | one line | every token in order: `field`, `form`, normalised `value`, `start`/`end` in **UTF-16** code units of the whole token; and the typed `dates` (first token of a field wins; `#p1..#p3` count as priority) |
| `frontmatter` | a parsed frontmatter map | `dates` from `due`, `scheduled`, `start`, `end`, `date`, `remind`, `recurrence` (ISO date or datetime; a zone suffix is dropped, times are floating) |
| `recurrence` | a rule text | `ok`; when ok, `rrule` (RFC 5545 value, `""` for `when done`) and `next` = `[from, next]` pairs |
| `occurrence` | a recurring line and `today` | the next occurrence's line, or `null` |
| `daily` | a daily-note setting | `path` ⇄ `date` both ways, or `parse` → `date` (`null` = not a daily note) |
| `template` | a template text | `{{date}}`, `{{date:FORMAT}}`, `{{title}}` substituted (`{{time}}` is left as written); the renderer is the shared one of `vectors/templates` (SPEC-TEMPLATES) |

Reading rules in one paragraph: tokens start at the line start or after a space or tab; text inside
`` `code` `` is ignored (fenced blocks and frontmatter are skipped by the line scanners, not by this
reader); a date that is not a real calendar day, a time outside 00:00–23:59 and a recurrence rule that
does not parse are not tokens; overlapping matches resolve in the order reminder `(@…)`, Kanban `@@{}`,
Kanban `@{}`, Dataview `[k:: v]`/`(k:: v)`, Tasks emoji dates, `🔁`, priority emoji, Dataview `k:: v` at
the end of the line.
