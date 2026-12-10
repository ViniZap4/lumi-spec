# LFM 1.4 render-tree vectors

Normative prose: umbrella `docs/SPEC-LFM.md`. This folder holds the data.

- `<suite>.json`: one file per area (breaks, callouts, tasks, mark, footnotes, tables, wikilinks, tags, headings,
  code, reserved, inline, blocks, embeds, embeds-size, refs, task-status, unicode, normalise, frontmatter, edge, comments). 413 cases in 22 suites.
- `"lfm"` in a file is the dialect version its cases need: `1.0`, `1.1` for `embeds` and `embeds-size` (embed
  size/alignment `![[x.png|400|center]]` and the `video`/`audio`/`pdf` kinds, SPEC-LFM §3.14), or `1.2` for `refs`
  (block ids `^id` hidden and carried as `"id"` on the block, nested `#A#B`, same-note `[[#h]]`, SPEC-LFM §3.16). The three
  `res-anchor-*` cases left `reserved.json` when 1.2 gave `^id` its meaning. `1.3` is `task-status` (task
  statuses and compound markers: an item carries `status` and `modifier`, NON_TASK markers have no `checked`,
  SPEC-LFM §3.4); `task-dash-status` and `task-slash-status` moved there from `tasks.json` with their 1.3 trees. `1.4` is `comments` (the `comment` callout kind, title-line block ids, folded = resolved, SPEC-LFM §3.6). `family.json` is the
  manifest, not a vector file: runners skip it and the `*.schema.json` files.
- `vectors.schema.json`: the file format. `render-tree.schema.json`: the tree (JSON Schema 2020-12).
- Each case: `md` (the whole file text, frontmatter included) → `tree` (the pinned render tree). `div` is
  informative only: how a client renders the case today when it differs from the pin.

Every client maps its **own renderer output** onto the tree and deep-compares (SPEC-LFM §7.2). Vectors a client
knowingly fails because they encode an intended change live in that client's XFAIL table, never here.

The trees were bootstrapped from the web renderer (`renderBlocks` → DOM → tree), reviewed one by one against
SPEC-LFM, and hand-pinned where the spec decides differently. Invisible code points (BOM, NBSP, ZWJ, combining
marks) are written as `\uXXXX` escapes; keep them escaped when editing.
