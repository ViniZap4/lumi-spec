# Settings registry

`registry.yaml` is the single list of lumi settings (normative: `docs/SPEC-SETTINGS.md` in the umbrella repo). It carries `registry: lumi-settings/1` and an integer `version`, bumped when rows are added. Clients accept unknown ids.

Each row: `id` (dotted, `[a-z0-9.-]`, never reused), `section` (fixed order in the file's `sections`), `type`, `default`, `values` (enum list or `{min,max,step}`), `scopes` (first is where a plain write goes), `platforms`, `label`/`help` (pt-BR and en), `restart: false`, `since`, `deprecated`, and `legacy` (client -> old key, `<store>#<field>` on the web). `legacy_map` translates old value spellings.

Clients generate their catalogs and stores from it. `vectors/settings/legacy-map.json` lists every legacy key and its id; regenerate it from the registry, do not edit it by hand. `go test ./vectors -run Settings` (in `go/`) validates the registry.
