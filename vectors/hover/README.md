# hover

Proves the hover card lifecycle of [`docs/SPEC-PARTE2.md`](../../../docs/SPEC-PARTE2.md) §4.1 (LUMI-179) on web, Apple and the TUI.

- `lifecycle.cases.json`: event sequences (`enter`/`leave` a link, `enter_card`/`leave_card`, `wait` ms on a fake clock, `key`, `click`, `scroll`, `navigate`, `blur`, `detach`, `layer`) → the one visible card (`expect.card`, a link id or `null`) and the controller state (`idle | pending | shown | closing`).
- `timing` pins the delay (350 ms), the grace (300 ms), the handoff window (150 ms) and the scroll threshold (4 px).
- Cases with `clients` run only there; the TUI has no pointer and runs the `K` cases only.

Consumers: web (vitest, fake timers), Apple (`swift test`), TUI (`go test`). Added 2026-12-10 report-only: each client gates once its LUMI-179 work lands.
