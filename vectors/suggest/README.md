# suggest

Editor suggestions v2 ([`docs/SPEC-PARTE2.md`](../../../docs/SPEC-PARTE2.md) §13): the `/` snippets, the inline
closers and the words already used. The web (`src/lib/suggest/`) and Apple (`LumiKit`) editors must open the same
popup, over the same span, with the same items, and accept to the same text and caret.

## File

`cases.json`:

- `snippets`: the built-in snippet table (keyword, pt-BR label, aliases, body, `line_start`). Clients ship this table
  verbatim. In `body`, `$0` marks the caret (removed from the text), `{{date}}` is the local date `YYYY-MM-DD` and
  `{{time}}` the local time `HH:MM`.
- `words`: the word fixture. `note` is the open note's text without the caret line; `book` holds the other notes'
  texts. A case may override it with its own `words`.
- `cases`: one caret position each.
  - `line_before` / `line_after`: the caret line's text, split at the caret.
  - `in_code` (default false): the editor says the caret is in fenced code or a code span.
  - `now`: the local clock for date/time snippets.
  - `at_line_start`: asserted for snippet triggers, i.e. whether the client classifies the `/` as at line start.
  - `expect`:
    - `null`: none of the three v2 providers opens.
    - Otherwise:
      - `from`/`to`: UTF-16 offsets in the line of the span the item replaces.
      - `kind`.
      - `soft`: only `Tab`/`Ctrl-y` accept.
      - `items` (exact ids, in order), `items_include`, `items_exclude`.
      - `details`: the detail column of the first items.
      - `accept`: the item (`item`, default the first) applied: `insert` replaces `from…to` and `caret` is the caret
        after it, as an offset into `insert`.

Item ids: a snippet's `keyword`, a closer's inserted marker (`**`, `]()`, `)`), a word as indexed (its most-used
casing).

## Order

The v2 providers run after the §13 v1 providers (and the `[[` / `[label](` note pickers) and only when none of them
claims the caret. They run in this order, and the first that returns items wins: **snippets, closers, words**. With
`in_code` set, none of them opens.

## Snippets

1. **Trigger:** `line_before` matches `(^|\s)/([\p{L}][\p{L}\p{M}\p{N}]*)?$` (a bare `/` opens the whole menu;
   a query is a letter, then letters or digits), and `line_after` does not start with a letter, mark or digit.
   `from` is the `/`, `to` the caret. This is never inside a word or a path (`a/b`, `e/`, `//`, `http://`). With an
   empty query every item matches at tier 0, so the menu is the table order (line-start items only at line start).
2. **Line start:** the text before the `/` matches this pattern (indentation, quote markers, a list marker and a
   task box are all optional):

   ```
   ^([ \t]*)((?:>[ \t]?)*)([ \t]*)((?:[-*+]|\d{1,9}[.)])[ \t]+(?:\[[ xX]\][ \t]+)?)?$
   ```

   Items with `line_start: true` are offered only at line start.
3. **Match:** fold = NFD, drop combining marks, lowercase. The keys are the keyword, the folded label and the
   aliases. Tier 0: a key starts with the folded query. Tier 1: a key contains it. Tier 2: the query is a
   subsequence of a key. Each item takes its best tier; items with no tier are dropped. Sort by tier, then table
   order.
4. **Task:** when the line-start prefix ends in a list marker without a task box, `task` inserts only `[ ] $0`
   (`- /task` gives `- [ ] `). When it already has a task box, `task` is not offered.
5. **Continuation lines:** lines 2… of a multi-line body are prefixed with the line-start prefix: group 1 + group 2
   + group 3, plus as many spaces as group 4 is long. A continuation line that is empty and does not hold `$0` gets
   the prefix with trailing spaces and tabs trimmed (`>`, or nothing in a list). Off line start there is no prefix.
6. **Accept:** one edit that replaces `/query` with the body: `$0` is removed, the caret lands where it stood (or
   at the end if there is none), and `{{date}}`/`{{time}}` are replaced. `wikilink` and `image` then reopen the
   popup so the `[[` / `![[` provider takes over.

## Closers

Scan `line_before` left to right with a stack of openers. Each opener remembers where its marker ends.

- If `line_before` opens a fence (`^\s{0,3}(`{3,}|~{3,})`), there is no closer.
- `\` skips itself and the next character.
- While the top is a link destination, only `)` matters: it pops the destination.
- `` ` ``: take the backtick run, length r. If a run of exactly r backticks follows in `line_before`, skip past it
  (a closed code span). Otherwise push code (marker = the run) and stop scanning.
- `$`: a `$$` run (or longer) is skipped as text. A single `$` opens when the next character exists and is neither
  whitespace nor an ASCII digit (`custa $5` and `R$ 50` stay text). It closes at the next unescaped `$` that is not
  preceded by whitespace and not followed by a digit (skip past it). With no closing `$`, push math and stop
  scanning.
- `<`: if a `>` follows, skip to after it (autolinks, HTML).
- A URL start (`[A-Za-z][A-Za-z0-9+.-]*://`, not preceded by a letter or digit): skip to the next whitespace.
- `[[`: push wiki. `]]` pops back to a wiki entry, if there is one.
- `[`:
  - `[^` pushes footnote. `![` is an image label, handled like `[`.
  - A `[` at the task-box spot (the text before it is a list marker, `^\s*(>\s?)*\s*([-*+]|\d{1,9}[.)])\s+$`) with at
    most one character after it in `line_before` is text.
  - Otherwise push label.
- `]`: pops back to the nearest label or footnote, dropping what is above it. If that was a label and the next
  character is `(`, push destination after the `(`.
- `*` `_` `=` `~`: take the run of the same character, length r. For `=` and `~` only r = 2 counts. For `*` and `_`,
  r = 1 or 2 is one token and r = 3 is the two tokens `**` + `*`. Anything else is text.
  - It can close when the previous character exists and is not whitespace. For `_`, the next character must also not
    be a letter or digit (the end of `line_before` counts as not).
  - It can open when the next character exists and is not whitespace. For `_`, the previous character must also not
    be a letter or digit, so `snake_case` never triggers.
  - If it can close and the stack holds the same token, pop back to that token, dropping what is above it. With
    r = 3, try `*` first, then `**`.
  - Else, if it can open, push the token (r = 3 pushes `**`, then `*`).
- Anything else is text.

Then take the top of the stack. There is no closer when:

- the stack is empty, or its top is wiki;
- the text after the opener's marker has no non-space character;
- `line_after` starts with the closer's first character;
- `line_before` ends with a proper prefix of the closer (the user is typing it by hand, e.g. `**bold*`).

| top | closer | caret after accept | detail |
|---|---|---|---|
| `**`, `__` | same | after it | negrito |
| `*`, `_` | same | after it | itálico |
| `==` | `==` | after it | marcado |
| `~~` | `~~` | after it | riscado |
| code | the same backtick run | after it | código |
| math | `$` | after it | matemática |
| label (`[`, `![`) | `]()` | between `(` and `)` | link |
| destination | `)` | after it | link |
| footnote | `]` | after it | nota de rodapé |

The item is a single row whose label is "Fechar " plus the closer. `from` = `to` = the caret. It is a soft item.

## Words

- **Index:** for each text, skip a leading frontmatter (`---` … `---`/`...`) and fenced code. In every other line,
  blank out code spans, URLs (`scheme://\S+`), link destinations (`](…)`) and `<…>`. Then take every match of
  `[\p{L}\p{N}][\p{L}\p{M}\p{N}_-]*`, trim trailing `-`/`_`, and keep those with a letter and 5 to 40 characters
  (code points, NFC).
  - Words are grouped by lowercase.
  - For each group, keep the count in the open note, the count in the whole book (the open note included), and the
    count of each spelling.
  - The cap is 20 000 groups per book; once it is reached, new words are ignored.
- **Trigger:**
  - Caret position: `line_before` ends with `[\p{L}\p{M}\p{N}_-]+` and `line_after` does not start with
    `[\p{L}\p{M}\p{N}_-]`.
  - The prefix is that run with leading `-`/`_` removed. It must have ≥ 3 characters and must not be preceded by
    `#`, `/`, `\`, `@`, `:` or `.`.
  - It must not be inside a URL: the whitespace-delimited token holding it must not contain `://`.
- **Items:** groups whose folded word starts with the folded prefix (fold = NFD, drop marks, lowercase) and whose
  length is ≥ prefix + 2.
  - Rank: open-note count desc, then book count desc, then shorter, then folded code-point order. Max 8.
  - Label and id: the spelling used most often. On a tie, the first spelling seen (open note first, then the book in
    order).
  - Detail: the book count plus `×`.
- **Accept:** replace the prefix with the word. If the prefix's first character is uppercase, uppercase the word's
  first character too. Soft item.

## Consumers

- Web (vitest): `src/lib/suggest/vectors.test.ts`.
- Apple (`swift test`).
