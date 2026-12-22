# themes

Theme files, `lumi-theme/1` (docs/SPEC-THEMES.md in the umbrella). The built-in themes are data of their own,
in [`../../themes`](../../themes). Reference: `go/themes`.

| File | A case is | Compare |
|---|---|---|
| `parse.cases.json` | `text` (padded with `#` up to `pad` bytes), read as the file `<stem>.yaml` (`case` when absent) | `file`, `errors`, `warnings` (§3) |
| `resolve.cases.json` | the same, read and resolved | `theme`: slots, logo, `ink-4`, tones; `errors`, `warnings` (§4 to §6) |
| `legacy.cases.json` | a terminal file from before the format | as `resolve` (§7) |
| `choose.cases.json` | the person's `files`, the setting (`slot`), its value (`id`, empty when never chosen) | `choice`, and per file whether it is broken, `shadowed` or `replaces` a built-in (§8); `free_id`: an id is busy when it is in `taken` (themes here) or in `named` (what the settings name, here or not) (§8.1) |
| `detect.cases.json` | the `text` of any theme file | the format it is read as (`base16` covers base24); `lumi-theme` goes to the reader of §3, empty is unknown, or a terminal file from before the format (§9.1) |
| `import.cases.json` | the `text` of another tool's file and its name | `format`, then `error` or the `themes` (`text` is the file to save, `from` where each slot came from) (§9) |
| `builtin.json` | every built-in of the catalogue | `ink-4` and `tones` |
| `messages.json` | the codes with their English and pt-BR text | the client's own catalogue |

How to compare: a colour may differ by 1 per channel (`import` texts too: read both files, then compare), a `ratio`
by 0.01; everything else is exact. The order of `errors` and `warnings` is part of the contract. An absent key
means empty. The terminal draws the written colours of a legacy file as written (§7): it checks the warnings of
`legacy.cases.json`, and the slots only on what it derives.

No case is copied from a real theme project: the import samples are lumi's own palette in the shape each tool writes.

```bash
cd go && go run ./cmd/genthemes   # after changing cmd/genthemes/cases.go, go/themes or the catalogue
cd go && go test ./themes
```

The cases state their expected outcome by hand (`want`); the generator refuses to write when the reference differs.
