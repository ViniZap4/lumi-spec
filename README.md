# lumi-spec

Shared, machine-readable contracts for every lumi client and the server: conformance vectors
(CRDT protocol, book status, kanban, canvas, keymap, vim, LFM render tree), the `lumi-ops/1`
registry, and the cgo-free Go planners shared by server and TUI.

Consumed as a git submodule at `spec/` by `lumi-server`, `lumi-tui`, `lumi-web` and `lumi-apple`.
Normative prose lives in the umbrella `docs/`; this repo holds the data that proves parity.
