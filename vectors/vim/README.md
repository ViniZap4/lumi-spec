# vim

Proves that the three vim engines agree: replit-vim plus lumi glue (web), `LumiKit/Vim` (Apple) and `tui-client/vim` (TUI). 323 cases:

| group | cases | source |
|---|---|---|
| `motion` | 56 | Vim 9.1 |
| `operator` | 69 | Vim 9.1 |
| `textobject` | 37 | Vim 9.1 |
| `insert` | 20 | Vim 9.1 |
| `visual` | 22 | Vim 9.1 |
| `repeat` | 25 | Vim 9.1 |
| `ex` | 10 | Vim 9.1 |
| `space` | 1 | Vim 9.1 |
| `md-object` | 45 | lumi (Q7) |
| `md-motion` | 19 | lumi (Q7) |
| `md-indent` | 10 | lumi (Q7) |
| `md-task` | 9 | lumi (Q7) |

## How the cases were made

- **Standard cases** (`source: "vim-9.1"`): the expectation is what real Vim 9.1 does with `options` (one headless Vim run over all cases, state captured through a `<Cmd>` mapping so insert and visual modes are observable).
- They were then run on the TUI engine (Go, `tui-client/vim`) and on replit-vim 6.3 in jsdom. Real divergences are listed per case in `xfail` (17 cases). jsdom cannot lay out text, so replit-vim's vertical motions, search prompt, overwrite mode and lumi's yank operator could not be checked there: the web runner must run in vitest with lumi's glue (or Playwright).
- The Apple engine was not run while authoring (disk budget); its first CI run decides its `xfail` entries.
- **lumi cases** (`source: "lumi"`, `change: "Q7"`): markdown text objects `ih il ic ik iq i| if` (and `a` forms), motions `]] [[ ]1-]6 ]t [t ]x ]l [l ]c [c`, `g>`/`g<`, `gt` and `ga` with AI unconfigured. They fail everywhere until WP 1.5 lands.

## Running

For each case: new engine with `options`, empty registers, buffer `buffer`, cursor `cursor`; feed `keys`; compare buffer, cursor, mode and (when present) the unnamed register (`text` as Vim's `getreg('"')`, linewise text ends with `\n`). Skip clients in `xfail` and fail on an unexpected pass (the divergence was fixed: delete the entry). `change` cases run report-only until WP 1.5 lands (several already pass, because a no-op case stays a no-op), then gate.
