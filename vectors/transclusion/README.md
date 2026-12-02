# transclusion

Proves note transclusion and heading / block links: umbrella [`docs/SPEC-LFM.md`](../../../docs/SPEC-LFM.md) §3.16
(LFM 1.2) and `docs/SPEC-PARTE2.md` §14. This folder holds the data; the prose there is normative.

Every client implements three pure functions and runs these files:

| File | Function | Cases |
|---|---|---|
| `fragment.cases.json` | `fragment(body, subpath) → markdown \| null` | 43: sections (levels, end of note, nested `A#B`, exact / case-accent folded / slug match, fenced `#` lines, ATX only), the whole note, blocks (`^id` on a paragraph, list item with children, ordered item, quote / callout run, marker alone after a table, fenced code or list) |
| `slug.cases.json` | `slug(text)` (GitHub style) | 14 |
| `expand.cases.json` | the walk over a book: depth 3, cycles, 20 per rendered note | 6 over `fixtures/book/` |

## Running

- **fragment:** read `fixture` (relative to this folder) or take `md`, split the frontmatter with the client's own
  split (SPEC-LFM §2.2), call `fragment(body, subpath)` and compare with `expect` byte for byte. `subpath` is the
  text after the first `#` of the link target as written (`Riscos`, `Riscos#Mitigação`, `^risco-1`); absent means the
  whole note. `expect: null` means not found (the client shows the "não encontrado" chip).
- **slug:** `slug(text) == slug`.
- **expand:** build the book from `book` (paths under `fixtures/book/`, `title` = the frontmatter title), then walk
  `host` and compare the list of steps `{depth, embed, status, note?}` in pre-order. The walk is a reference model:
  clients render, they do not need an `expand` function, but their renderer must make the same decisions (which
  embed renders, which becomes a ⟲ chip, which a "não encontrado" chip, which stops at the limit).

## The rules in one place

`fragment` is line based so that marked (web), swift-markdown (Apple) and goldmark (TUI) agree:

1. Normalise (BOM, CRLF → LF). Track fenced code (```` ``` ```` / `~~~`, up to 3 spaces of indent, closed by the same
   character at least as long): nothing inside a fence is a heading or a marker.
2. **Headings** are ATX lines only (`^ {0,3}#{1,6}( |\t|$)`); text = the rest with a closing `#` run removed, trimmed.
   Setext headings are not section boundaries.
3. **Section** of heading `h`: from `h`'s line to the line before the next heading of level ≤ `h.level`, or the end
   (of the enclosing section for a nested path). `A#B` finds `A`, then `B` inside `A`'s section.
4. **Heading match**, first hit in document order per tier: the exact text; then `fold` (NFD, drop marks, lowercase,
   collapse whitespace); then `fold(slug(q)) == fold(slug(h))`.
5. **Block id**: the first line outside code and headings matching `(^|[ \t])\^([A-Za-z0-9-]+)[ \t]*$` with that
   exact id. If the line is only the marker, the block is the one above it (blank lines skipped): a fenced code block
   whole, else the run of non-blank lines above (stopping at a heading). If the line starts with `>`, the whole run
   of `>` lines around it. Otherwise scan up from the marker's line over non-blank lines (stopping at a heading,
   fence or quote line): reaching a list item line makes the block that item plus every following line indented
   more than it (blank lines inside allowed), with the item's indent removed; else the paragraph from the first
   line to the marker.
6. Output: the selected lines joined with `\n`, trailing spaces / tabs / newlines removed. The whole note also drops
   leading blank lines. Markers stay in the text (the renderer hides them, §3.16).

`slug`: lowercase; drop every character that is not a letter, mark, number, `_`, `-` or U+0020; each space → `-`.
No trimming, collapsing or `-1` suffixes.

Consumers: web (`src/lib/transclusion/fragment.vectors.test.ts`), Apple (`swift test`), TUI (`go test`).
