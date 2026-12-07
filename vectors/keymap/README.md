# keymap

Proves the key allocation of [`docs/SPEC-KEYMAP.md`](../../../docs/SPEC-KEYMAP.md) (umbrella) on web, Apple and TUI.

- `bindings.json`: the allocation table as data, with pt-BR labels. Clients generate `?` help, the legend, the which-key popup and the palette "teclas" column from it.
- `keymap.cases.json`: 1079 cases, `context + keys → expect.command`. `expect.command` is a command id, `"pending"` (unfinished prefix; `expect.pending` is the legend text) or `null` (unbound: the key passes through).

## Running

Each client feeds `keys` to its keymap for `context` (with `state` applied and a fake clock for `<wait:N>`), maps its own action to a command id through one table in the runner, and compares with `expect`.

- Cases with `clients` run only on those clients.
- Cases with `change` run in **report-only** mode on the clients in `changes_for` (all listed clients when absent) until the work package that implements them lands; that WP switches them to gating in the same PR. Some of them already pass (a no-op stays a no-op), so a pass is not a signal to remove the marker; the marker is removed once every client gates on the case.
- `transitional: true` cases are deleted one release after Phase 3 wave 1 ships.

Consumers: web (vitest), Apple (`swift test`), TUI (`go test`).

Contexts `project` (the project note view, `state.tab` = home | backlog | sprint | roadmap | issues | reports) and `calendar` (the calendar/agenda pane) were added on 2026-12-03 (projects v2, calendar redesign; web and Apple). The TUI joined them the same day (keymap parity): every row but hint mode (`f`/`F`), `Space z` / `Space e` and the ⌘ chords in those two views; its pane views open in the focused pane, or on their own with no note open (the calendar). `state.project: true` marks a project board (backlog or sprint) for `g p`.

Contexts `admin.list`, `admin.detail` and `admin.audit` (the admin panel, docs/SPEC-ADMIN.md §6; `group: admin`, `clients: ["admin"]`) were added on 2026-12-06 (wave A1). They run only on the admin panel (`web-client/admin`, vitest `src/lib/keys/keymap.vectors.test.ts`); web, Apple and the TUI skip them (the schema's `clients` enum gained `admin`). `admin.*` commands name actions on the focused row or page; none of them runs without an inline confirm.

Context `books.overview` (the full-screen "Livros e servidores" list, SPEC-LIVROS-SERVIDORES §7; `clients: ["web"]`) was added on 2026-12-06 with one key, `p` = `books.people` (People and access for the highlighted book). Apple joined on 2026-12-06 (wave L2: `p`, and `m` / `.` = `menu.open` for the per-book action menu; `j/k`, `Enter`, `Esc` keep their `books` meaning, the menu entries have their own letters inside the open menu, and destructive entries confirm inline); the TUI skips it until its overview lands (L3).

Context `settings` (the settings screen, docs/SPEC-SETTINGS.md §7 and SPEC-KEYMAP §4.7; all three clients) was added on 2026-12-06 (wave S2) with `change: "parity"` on every case, so each client runs them report-only until its S2 lands and then gates. The web gates since its S2 (2026-12-06: `changes_for` no longer lists `web`); Apple and the TUI stay report-only until theirs. `state.stepper` is true while the inline number stepper is open (`h`/`l`, `-`/`+` step, `H`/`L` step by 10); otherwise `h` returns to the section list and `l`/`Enter`/`Right` change the focused value (or enter the focused section). `settings.change`, `settings.reset` and `settings.back` act on the focused row, the focused section header or the open search, as SPEC-SETTINGS §7 says.

The TUI's S2 landed on 2026-12-06: the `settings` cases gate on it. Apple's S2 landed the same day (`SettingsKeymapVectorTests` runs them against `SettingsScreenModel`): the `change: parity` markers are gone and all three clients gate.

Context `reading` (assisted reading, docs/SPEC-LEITURA.md §6 and SPEC-KEYMAP §4.8; all three clients; group `readmode`) was added on 2026-12-06 (wave R0) with `change: "parity"` on every case (report-only on every client until its R1 lands). The entry `Space v r` (`reading.enter`) lives in `reader`, `preview` and `editor.normal`. Inside `reading` the leader is suspended (exception E13): `Space` pauses, digits are mode keys and `-` is wpm down.

The web enforces the `reading` cases since its R0 (2026-12-06): every `reading` case and the three `Space v r` entry cases carry `changes_for: ["apple", "tui"]`, so only those two clients run them report-only (`web-client/src/lib/reading/keys.vectors.test.ts`; the entry cases are held through the palette's leader tree: `Space` then `v r` runs `reading.enter`). The web ships Paced mode only: `1`, `2` and `3` answer "coming soon" and `s`, `b` and `a s` are placeholders until R1 and R2.

Context `projects2` (the v2 project view, docs/SPEC-PROJECTS-V2.md §6 and SPEC-KEYMAP §4.9; all three clients; group `project`) was added on 2026-12-06 (projects v2, wave P0) with `change: "parity"` on every case and `changes_for: ["web", "apple", "tui"]`, so every client runs them report-only until its project view (P1 TUI, P2 web, P3 Apple) lands. `state.tab` (list | board | tree | roadmap) picks the view: `J K` reorder and `H L` change status in Lista and Quadro, `z o/c/a` fold in Árvore, and Roadmap keeps v1's `t h l H L J K + -` meanings. `Space P p/l/b/k/t/r/v` and `Space P o …` exist only here: in the other contexts `Space P …` follows the book's `projects.model` (v1 rows stay for model-1 books until P4). Eight command ids were added: `issue.type`, `issue.projects`, `issue.parent`, `issue.cycle`, `issue.release`, `project.fold`, `project.lens`, `project.reports`.

Apple enforces the `projects2` cases since its P3 core (2026-12-06): `P2KeymapVectorTests` feeds them through `P2ViewModel`, so every `projects2` case now lists only `tui` in `changes_for` (the TUI stays report-only until its screen gates). The Apple table also binds `<C-D-z>` to `zen.toggle` in this context.

Navigation wave (docs/SPEC-NAVEGACAO.md, SPEC-KEYMAP §4.10; 2026-12-06): every row and case has `change: "parity"` and `changes_for` listing the clients that have not landed it (the client agent removes itself when its case gates). New context `panel` (the floating issue panel with focus); new commands `nav.back`, `nav.forward`, `project.display`, `panel.toggle`, `panel.focus`, `panel.close`, `panel.dock`, `window.new`, `window.open.note`, `file.open`; new state keys `display` (`list|board|tree`), `panel` (the panel is open) and `jumps` (the vim jumplist has an older/newer entry: with `jumps: false` `Ctrl-o`/`Ctrl-i` in `editor.normal` fall through to `nav.back`/`nav.forward`; with `jumps: true` they stay vim's and no case here covers them). `hints.start` gained `args.split` for `F`, `Space h` / `Space H` in the editor (vim `f`/`F` stay), and `f`/`F` in `books`, `books.overview`, `settings`, `panel` and the TUI's project/calendar views. The case-id pattern now allows digits in the context (`projects2`).

The TUI enforces the navigation cases (`nav.back`, `nav.forward`, `project.display`) and the `projects2` cases since its navigation and projects v2 waves (2026-12-07): `ui/keymap_p2_test.go` feeds them through the real screen over the go/ops planners. Still report-only for the TUI: the `panel` context and every `panel.*` command (SPEC-NAVEGACAO §4 is not built there), `Space h` editor hints, and the `books.overview` and `editor.visual` nav cases (no TUI fixture yet).
