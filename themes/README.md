# Built-in themes (`themes/`)

`catalog.json` is the only source of lumi's built-in themes (docs/SPEC-THEMES.md §8 in the umbrella): web,
Apple, TUI, the admin panel and the site generate their tables from it and never edit colours by hand.

| File | Content |
|---|---|
| `catalog.json` | families in picker order, the default pair, and the themes in picker order |
| `catalog.schema.json` | its shape |
| `CREDITS.md` | who made each palette and flag, licence and source (checked against the catalogue) |
| `LICENSES.md` | the licence notices that travel with the palettes |

## A theme

- `id`: what settings store. It never changes; a rename of an id adds the old one to `aliases`.
- `name`, `description` (absent in classics): pt-BR and English. The id is never shown.
- `search`: extra words the picker matches, besides both names and the id.
- `family` and `group`: the picker's section, and the themes that are versions of one idea.
- `appearance`, `pair`: `dark` or `light`, and the id of the counterpart or null.
- `colors`: the 15 slots of SPEC-THEMES §4 plus `logo`, six different colours (tones `1` to `6`).
- `tones`: `<tone>-strong` colours set by hand; the others are derived (§6.2).
- `flag` (pride only): the flag's own colours, for the picker's swatch. Never used as slots.
- `source`, `license`, `credit`, `adjustments`: where the palette comes from and what lumi changed.

`defaults` is the pair for people who never chose a theme. A stored choice always stays.

## Rules (checked by `go/themes`)

No theme needs a contrast correction; `logo` colours hold 3:1 on the page; lumi's own hold 10:1 for text and
4.5:1 for tones, accessibility ones 7:1 for text; `danger-strong` is at least 0.08 (OKLab) from `danger`;
pairs exist and have the other appearance; the 12 ids that people already have never disappear.

```bash
cd go && go generate ./themes && go test ./themes   # copies the catalogue into the module, then checks it
```
