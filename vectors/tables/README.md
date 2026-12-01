# tables

The table editor's shared contract ([`docs/SPEC-LFM.md`](../../../docs/SPEC-LFM.md) "Table formatting", keys in SPEC-KEYMAP §4.2) for the web (`src/lib/table-ops.ts`) and Apple (`LumiKit/Markdown/TableOps.swift`) clients. If two clients format differently they keep re-formatting each other's tables, so every client must produce these texts exactly.

- `cases`: `input` text + `op` (+ `args`, logical row 0 = header) → `expect`, the whole text after the operation. `table.nav` is Tab (`next`), Shift-Tab (`prev`) and Enter (`down`); its `cursor` is where the caret lands.
- `numbers`: what a sort reads a cell as (`null` = text, compared with pt-BR collation).
- `widths`: display width of a string (CJK and emoji 2, combining marks 0).

Consumers: web (vitest, `table-ops.vectors.test.ts`), Apple (`swift test`).
