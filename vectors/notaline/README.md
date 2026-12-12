# The quiet lines of a note (`notaline`)

Proves the properties line and the conversation line of [`docs/SPEC-QUADRO-VIVO.md`](../../../docs/SPEC-QUADRO-VIVO.md) §10.5 and §11.1 (umbrella; placement in [`docs/SPEC-PROPRIEDADES.md`](../../../docs/SPEC-PROPRIEDADES.md) §7) on the web, Apple and TUI clients. The Go reference is `go/notaline`, run by `go/notaline/notaline_test.go`. Keys live in `vectors/keymap` (`change: "NOTA"`). Vectors win where they are more precise than the prose.

| File | Section | Each case | A runner checks |
|---|---|---|---|
| `propline.json` | `compose` | `today`, `closed`, the note's visible properties (`{key, type, value}` in file order, hidden keys already removed) and its task counts | the line's items in order, each with `kind`, its value, `tone` (urgent priority), `overdue` (dates), `drop` (the rank at which it leaves a too-narrow line, `null` = never) and `prop` (joins `+N` when it leaves); and `more`, the `+N` count (`Compose`) |
| | `fit` | measured widths with `drop` / `prop`, the separator width, the initial `more`, a budget | the indices kept, the final `more` and `clipped` (`Fit`; `+N` is measured as `1 + digits` cells here) |
| `convline.json` | `cases` | `me`, this device's `last_seen` marker for the note (`null` = never opened), `draft`, `pending`, `can_comment`, the threads | `show`, open and resolved counts, the latest comment of the open threads, `unread` (the dot), `draft`, `pending`, `hint` (`Summarise`) |

The vectors are locale-free: clients format date chips (SPEC-DATES), relative times and plurals from their catalogs and measure the text themselves (pixels on web and Apple, cells on the TUI), then run the same `Fit`. Tones are theme tone names, never colours. Times are floating `YYYY-MM-DD HH:MM` in the book timezone and compare as strings (minute resolution).
