# Link resolution vectors (`links/cases.json`)

How a link target written in a file resolves to a file of the same book, for every client and every
surface: `[[wikilinks]]` (reader, Live, previews, hover card, Kanban cards, canvas text nodes),
`![[transclusions]]`, markdown links `[x](dest)`, and attachments (`![[x.png]]`, `![alt](x.png)`).
Obsidian's "shortest path" links: a link names a file by the shortest path that is unique in the book.

Each case: `files` names one of the `books` lists (book-relative paths), `from` is the path of the
linking file, `target` the text as written, `exts` the extensions tried when the target's last
segment has none (default `default_exts`; attachments use `[]`), `expect` the resolved path or null.

## Algorithm

1. **Clean:** trim, drop `<…>`, cut at the first `|` (alias), then at the first `#` (heading/block
   fragment). Cut before decoding, so an encoded `%23` stays part of the name.
2. **Decode:** when the target holds a valid `%XX` escape, try the percent-decoded target first, then
   the target as written (a file really named `50%25 off.md`). Refuse targets with a scheme
   (`[a-z][a-z0-9+.-]*:`), a leading `//`, or control characters.
3. **Names:** with an extension on the last segment (`[A-Za-z0-9]{1,8}`), try the name as written,
   then name + each ext; without one, name + each ext in order (`nota` → `nota.md`, `nota.canvas`).
4. **Compare** on NFC (macOS file systems hand out NFD names) after joining segments (`.` dropped,
   `..` pops, `\` is `/`). A path that at some point has more `..` than folders to leave climbs out of
   the book and names nothing (below).
5. **Stages**, each first case-sensitive then case-insensitive (both passes of stages 1–2 before 3):
   1. relative to the linking file's folder;
   2. from the book root (`/x` is rooted: only this stage);
   3. path suffix anywhere: a file whose path equals the name or ends with `/` + name. One match wins.
      Several: prefer the name tried first (ext order), then the most leading folders shared with the
      linking file, then the fewest segments, then the first path in code-point order.
   Targets that start with `./` or `../`, or contain a `..` segment, are explicitly relative: stage 1
   only.
6. **Fallback (notes only, not in these vectors):** a note whose title equals the target
   (case-insensitive) — kept for older links.

7. **Ambiguity:** a target is *ambiguous* when stage 3 found more than one file in the winning pass
   (the pick above still applies). Readers show a quiet warning; `links.convert` skips it.

### Markdown links are exact (links contract 2026-12-02)

A markdown destination `[t](rel/x.md#frag)` / `[t](<a b.md#H>)` resolves relative to the linking
note's folder only (a leading `/` = the book root): steps 1–4 above, stage 1 only (stage 2 for `/x`),
never the suffix search. The fragment is cut first (`#`, `?`); backslash escapes are removed and the
destination is percent-decoded like step 2.

### Links that climb out of the book (`out.cases.json`)

A wikilink, an embed or a markdown link that climbs above the root names **nothing**: `null`, never cut at
the root, never searched by name, even when the path would come back into the book (SPEC.md, "Note files",
NF14). The check runs on the decoded path only: when that one climbs, the target as written is not tried. A
markdown link loses its backslash escapes first; a `\` that is left counts as `/`. No move and no
conversion rewrites such a link (`note.move/climbing-links-stay`, `links.convert/climbing-links-stay` in
`ops/vectors/links.json`). Each case gives the `kind` of link and one book, `files`; `embed` is an
attachment, tried without extensions. The file is apart from `cases.json` because the shipped resolvers
still cut at the root: a client reads it when it follows the rule. Go reference: `climbsOut` and
`JoinLinkPath` in `go/ops/links.go`, run by `TestLinksOutOfTheBook`.

### Generation (what lumi writes)

- **markdown** (default `link_format`): `[Label](<relative/path.md#Fragment>)`: path relative to the
  linking note's folder (`../` allowed), `.md` kept, `<…>` only when the destination holds a space or a
  parenthesis (then `<`, `>` and `\` are backslash-escaped), nothing percent-encoded, with one
  exception: a path holding `#`, `?`, `|`, a backtick or `%XX` gets every `%`, `#`, `?`, `|` and backtick
  as `%25`, `%23`, `%3F`, `%7C`, `%60`, inside `<…>` too, or it would not resolve back (`a#b.png` → `a%23b.png`; SPEC-OPS
  §7.8). A relative path whose first segment reads as a URL scheme starts with `./` (`./foto:1.png`);
  the `written.*` cases hold the readers to both. In a label, `\`, `[`, `]` and the backtick are
  backslash-escaped. Label: the alias,
  else the heading text for heading links, else the note title (frontmatter `title`, else the stem).
- **wiki**: the shortest path suffix (without `.md`) that resolves back to the file without ambiguity
  from the linking note, `/full/path` when none does.
- **transclusions** are always `![[<full book path without .md>#Fragment]]`.

### Many moves at once (`moves.cases.json`)

The link rewrites of a folder rename (SPEC-OPS §7.8). Each case is a book before the moves (`notes`,
`paths`) and either `moves` (`[{from, to}]`) or `folder` (`{from, to}`: every note and file under `from`
moves). `expect.notes` lists the notes that change, by their path after the moves, with the final `text`,
the `count` of rewritten links, the links `left` because nothing can write them and, in external mode, the frontmatter patch `meta`; every other note stays
byte for byte. `expect.error` is the refusal's code. `one_by_one` says whether the same moves made one at
a time, in the order listed, give the same texts. A client with a one-pass folder move runs the `folder`
cases in its own frontmatter mode; the others are for a planner that takes a list of moves. Every case has
`change: "LUMI-337"` and `changes_for: ["apple"]` until the Mac runs them; the web and the TUI have no
planner of their own for this. Go reference: `NewMovePlan` and `Note` in `go/ops/moveplan.go`, run by
`go/ops/moveplan_test.go`.

Implementations: web `web-client/src/lib/link-resolve.ts`; Go `go/ops/links.go` (`LinkIndex.Resolve`,
`ResolveMarkdown`, `ShortestWikiTarget`, `MarkdownLink`; NFC comparison through the generated NFD key
`go/ops/nfd_table.go`, `scripts/gen-nfd.py`), run by `go/ops/links_test.go`.
