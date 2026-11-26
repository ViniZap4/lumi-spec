# rest

Pins the rest-state machine of [DESIGN-LANGUAGE §8.3](../../../docs/DESIGN-LANGUAGE.md) and the zen reveal timing of §9.2. 32 cases.

Outputs: `state` (awake · writing · idle), `chrome` (full · quiet · hidden · revealed), `ambient` (may the one ambient element animate), `paused` (hidden window: no frames). A checkpoint lists only the outputs it pins.

Runner: a fresh machine per case (focused, visible, awake at t = 0) with an injected clock; apply every event with `t <= at`, advance the clock to `at`, compare. Consumers: web `rest.ts` (vitest), Apple `RestState.swift` (`swift test`), TUI `rest.go` (`go test`). The TUI maps `chrome`: quiet → legend hidden, hidden/revealed → zen status line hidden/shown.
