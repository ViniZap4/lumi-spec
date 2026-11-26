# motion

The canonical spring table of [DESIGN-LANGUAGE §6.1](../../../docs/DESIGN-LANGUAGE.md) (Q6: one table, overshoot ≤ 8 %). Each client asserts its constants against `springs.json` within `tolerance`: web `motion.ts` `SPRING` (and the sampled CSS `linear()` strings), Mac `LumiSpring.swift`, TUI `ui/motion.go` `springParams` (ω0, ζ). This closes the Mac mismatch of 2026-11-25.
