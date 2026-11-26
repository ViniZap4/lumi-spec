# Book status vectors

Normative source: `docs/SPEC-LIVROS.md` §4.1/§4.2 (umbrella repo). The reducer maps a book's inputs
(book, account feed, catch-up, editor, REST health) to one of seven states with a fixed precedence.

- [`bookstatus.cases.json`](bookstatus.cases.json): the canonical table. Cases override `defaults`
  one level deep; `null` removes an input (`accountFeed: null` = no account or no token on this
  client).
- [`legacy/book-status.apple-v0.cases.json`](legacy/book-status.apple-v0.cases.json): the retired
  Apple v0 table (fully explicit cases, different vocabulary). Apple deleted it on 2026-11-22; only
  the TUI still reads it (`books/status_test.go`). Delete it with that test.

## Where the copies were (2026-11-26)

| Copy | Content |
|---|---|
| `web-client/src/test/fixtures/bookstatus.cases.json` | canonical v1 (31 cases), md5 `332014f5…` |
| `apple-client/Tests/Fixtures/books/bookstatus.cases.json` | identical to web |
| `tui-client/books/testdata/bookstatus.web.cases.json` | identical to web |
| `tui-client/books/testdata/book-status.cases.json` | Apple v0 table (26 cases) |
| server | none (the server has no status reducer) |

## Union

All 26 v0 cases were mapped onto the canonical vocabulary (`has_account/has_token=false` →
`accountFeed: null`, `rest: unauthorized` → `restHealth.last: auth`, `failing:N` → `server`/N,
`has_vault_id=false` → `vault_id: null`, `revoked: true` → `"removed"`, `needs_sign_in` →
`needs_login`, `local` → `not_bound`). 23 were already covered. Two were not and were added:

- "Não ligado vence erro de rede no REST" (v0: local book with a REST network error)
- "Erro: 3 falhas seguidas de `changes` mesmo com `cursor = head`" (v0: 3 failed catch-ups while not behind)

Both pass the current web (`bookstatus.ts`), TUI (`books/status.go`) and Apple (`BookStatus.swift`,
by inspection) reducers. The web and Apple tests pin the case count at 31; bump it to 33 when they
switch to this file.

## Discrepancy (resolved in favour of the canonical table)

| v0 case | v0 expected | canonical | Decision |
|---|---|---|---|
| "feed disabled (server without /api/events) degrades to REST, not offline" (`head: null`) | `up_to_date` | "Offline: feed indisponível no servidor (disabled)" → `offline` | canonical wins (web/TUI/Apple coordination, 2026-11-22). The TUI already skips this v0 case. |

The v0 `catch_up.reason` field and `head: null` ("unknown") have no canonical counterpart; no case
depends on them except the conflict above.
