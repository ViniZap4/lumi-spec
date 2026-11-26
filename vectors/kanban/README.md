# Kanban vectors

Obsidian Kanban files (`kanban-plugin: board|basic`), `docs/SPEC-PARTE2.md`. The fixtures are byte
contracts: every parser must round-trip them byte for byte with segments that tile the text.

- `fixtures/{basic,archive,crlf,body-only}.md`: were byte-identical in web
  (`src/test/fixtures/kanban`) and Apple (`Tests/Fixtures/kanban`). `crlf.md` uses CRLF and has no
  trailing newline; `.gitattributes` keeps git from normalising it.
- `fixtures/tui-sample.md`: the TUI's inline test board (`kanban/kanban_test.go`), promoted to a
  shared fixture.
- [`parse.cases.json`](parse.cases.json): what the parsers already agree on, gathered from the web,
  Apple and TUI tests. Every expectation is optional, so a case pins only what is shared.

Edit planning (move, toggle, add, delete) is specified by `lumi-ops/1` and its vectors live in
`vectors/ops`, not here.
