# Settings registry

`registry.yaml` is the single list of lumi settings (normative: `docs/SPEC-SETTINGS.md` in the umbrella repo). It carries `registry: lumi-settings/1` and an integer `version`, bumped when rows are added. Clients accept unknown ids.

Each row: `id` (dotted, `[a-z0-9.-]`, never reused), `section` (fixed order in the file's `sections`), `type`, `default`, `values` (enum list or `{min,max,step}`), `scopes` (first is where a plain write goes), `platforms`, `label`/`help` (pt-BR and en), `restart: false`, `since`, `deprecated`, and `legacy` (client -> old key, `<store>#<field>` on the web). `legacy_map` translates old value spellings.

Clients generate their catalogs and stores from it. `vectors/settings/legacy-map.json` lists every legacy key and its id; regenerate it from the registry, do not edit it by hand. `go test ./vectors -run Settings` (in `go/`) validates the registry.

## Vector files (`vectors/settings/`, S0 and S1)

- `legacy-map.json`: every legacy key to its registry id (generated from the registry).
- `migrate.cases.json`: `{store, legacy, existing, legacy_newer} -> {settings, unknown, legacy, diagnostics}` (SPEC-SETTINGS §5.2). Stores: `tui-config` and `apple-yaml` take the decoded flat file (scalars, lists); `web-localstorage` takes raw localStorage strings by storage key (`lumi.v2.editor` is a JSON object, `field` is the part after `#`). `existing` is the current `settings.yaml` content (or `lumi.v2.settings` on the web) or null. `legacy` keys are `<tui|apple|web>/<legacy key>`. Rows without `device` scope (book settings) are not migrated; legacy keys without a registry row are never copied (they may hold credentials). Validation is type, enum membership and `min`/`max` (not `step`).
- `settingsfile.cases.json` + `fixtures/*.yaml`: the byte-exact `settings.yaml` writer (`serialize`: map to file), the reader plus writer (`normalize`: any readable file to canonical bytes) and unreadable files (`parse-error`: leave untouched, use defaults).
- `precedence.cases.json`: `{id, device, account, book} -> {value, source, overridden}`; an absent layer key means unset; `overridden` is the nearest lower scope with a different valid value, else null.
- `go/settings` is the reference implementation, `go/cmd/gensettings` regenerates the case files and fixtures (`go -C go run ./cmd/gensettings`), and `go -C go test ./vectors` checks them.

A row may carry `hidden: true` (a feature gate such as `appearance.reading.enabled`, `since: 2`): no screen, search (`go/settings` `Search`) or palette lists it; a client still reads and writes its value like any other row. Registry `version: 2` added the `appearance.reading.*` rows (SPEC-LEITURA §11).
