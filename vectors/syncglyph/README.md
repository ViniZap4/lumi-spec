# syncglyph

Pins the sync glyph of [DESIGN-LANGUAGE §8.5](../../../docs/DESIGN-LANGUAGE.md): 34 cases from book status (+ pending, conflict, in-flight time, event, motion level, rest state, zen) to `glyph`, `tone`, `text`, `motion`, `tui` and `visible_in_zen`. Absent inputs take `defaults`.

Precedence: needs_login and error beat everything; conflict beats pending; pending beats breathing; a pulse within 4 s of the last one is coalesced; idle and reduzido never move (reduzido turns rings and exhales into dissolves).

Consumers: web, Apple and TUI, next to their bookstatus runner (the input `status` is that reducer's output).
