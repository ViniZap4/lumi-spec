# Kind style vectors (`kindstyle/`)

Colours and styles by kind, from `docs/SPEC-CORES-TIPOS.md` (umbrella): which **kind** an item is, which
**icon** and **tone** it gets, how issue types and folders override that, and which icon an internal
link shows. Tones are names resolved by the active theme (SPEC-THEMES); no file here holds a colour.
Each client (web TS, Apple Swift, TUI Go) runs every case through its own port; the vectors win where
they are more precise than the prose.

| File | Content | A runner checks |
|---|---|---|
| `tones.json` | the tone vocabulary (§2): names, theme slot, web var, ANSI-16 column, `NO_COLOR` attribute, `-strong` and palette `1`–`6` | its tone table equals `tones`; `validTone(v) == ok` for every `validate` entry |
| `kinds.json` | the kind table (§4), issue type defaults / presets / alias (§5.1), the new issue icons and the folder icons (§7.2) | its registry has the same rows; icon ids exist in its icon registry |
| `resolve.cases.json` | `kindOf(item, book)` (§3) | `expect` equals `{kind, type?, icon, tone, unregistered?}` |
| `tone.cases.json` | `issue`: `issueStyle(type, registry)` (`registry: null` = the default registry); `folder`: `folderStyle(path, folders)`; `validate_folders`: `ValidateFolderStyles` (`ok`, and the first `error` for information only: runners compare `ok`); `rewrite`: the folder move/delete rewrite (`to: null` = delete) | `expect` / `ok` |
| `linkicon.cases.json` | the internal link icon decision (§8) over the shared `book` | `expect` (null = no kind icon) |

## Inputs

- `item`: `{path, is_dir?, meta?}`; `meta` is the frontmatter subset of the kind index (§3.1):
  `lumi`, `type`, `scope`, `lumi-view`, `kanban-plugin`, `overview`. Paths are book-relative; some
  cases are written in NFD on purpose and MUST be compared after NFC.
- `book`: `templates_folder` (default `Modelos`), `daily_folder` (absent = no daily rule),
  `issue_types` (absent = the default registry of SPEC-PROJECTS-V2 §4.2), `folders`
  (`explorer.folders`, §7).
- `linkicon` cases give the **resolution** as input (`{path, ambiguous?, kind_known?}` or `null` for
  unresolved): link resolution itself is `vectors/links`. `kind_known: false` means the kind index has
  no `meta` for the target yet. `settings` defaults to both toggles on
  (`link_kind_icons` = `appearance.link-kind-icons`, `kind_tones` = `appearance.kind-tones`).

## Outputs

- `tone` is a stored tone token; in `linkicon` the extra value `link` means "the link colour" (an
  untoned kind such as `note`, a kind not known yet, or `appearance.kind-tones` off). An unresolved
  link stays `muted` even with kind tones off: that is the unresolved state, not a kind tone.
- `unregistered: true` (resolve / issue) and `dash: true` (linkicon) mark an issue type absent from
  the book's registry: the dashed `issue.unknown` glyph.
- `style` in `linkicon`: `normal`, `ambiguous` (SPEC-LFM §3.7 warning) or `unresolved` (§8.2).

## Rules pinned here that the prose states briefly

- Templates win over frontmatter (`issue-template-is-template`); attachments and canvases win over the
  templates folder (`attachment-in-templates-folder`, `canvas-wins-over-templates`).
- Folder prefixes match whole segments and are case-sensitive (`templates-folder-prefix-only`,
  `templates-folder-case-sensitive`, `prefix-is-by-segment`).
- `hotfix` is a preset, not a default type: without a registry entry it is unregistered.
- An invalid stored tone or icon reads as the default, never as an error; on write it is refused
  (`validate_folders`).
- Folder tones inherit through entries that carry only an icon; `inherit: false` stops propagation
  below that folder but not for the folder itself.

Generated from a reference implementation; when the Go reference (`go/kindstyle`, wave CT0) lands, it
becomes the generator and these files must not change by hand.

Reviewed 2026-12-08: `tones.json` `grammar` now excludes `ink-strong`/`muted-strong` (matching `validate`);
`kinds.json` folder icons: `folder.star` Nerd `f006`, `folder.archive` SF `archivebox.fill` (no glyph shared with
another kind).
