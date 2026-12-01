# LFM 1.1 render-tree vectors

Normative prose: umbrella `docs/SPEC-LFM.md`. This folder holds the data.

- `<suite>.json`: one file per area (breaks, callouts, tasks, mark, footnotes, tables, wikilinks, tags, headings,
  code, reserved, inline, blocks, embeds, embeds-size, unicode, normalise, frontmatter, edge). 357 cases in 19 suites.
- `"lfm"` in a file is the dialect version its cases need: `1.0`, or `1.1` for `embeds` and `embeds-size` (embed
  size/alignment `![[x.png|400|center]]` and the `video`/`audio`/`pdf` kinds, SPEC-LFM §3.14). `family.json` is the
  manifest, not a vector file: runners skip it and the `*.schema.json` files.
- `vectors.schema.json`: the file format. `render-tree.schema.json`: the tree (JSON Schema 2020-12).
- Each case: `md` (the whole file text, frontmatter included) → `tree` (the pinned render tree). `div` is
  informative only: how a client renders the case today when it differs from the pin.

Every client maps its **own renderer output** onto the tree and deep-compares (SPEC-LFM §7.2). Vectors a client
knowingly fails because they encode an intended change live in that client's XFAIL table, never here.

The trees were bootstrapped from the web renderer (`renderBlocks` → DOM → tree), reviewed one by one against
SPEC-LFM, and hand-pinned where the spec decides differently. Invisible code points (BOM, NBSP, ZWJ, combining
marks) are written as `\uXXXX` escapes; keep them escaped when editing.
