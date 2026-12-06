// Command gensettings writes vectors/settings/{migrate,settingsfile,
// precedence}.cases.json and vectors/settings/fixtures/*.yaml. Hand-written
// cases state their expected output; the generator runs the reference
// implementation (go/settings) and refuses to write when they differ.
// Run from the repo root: go -C go run ./cmd/gensettings
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"

	"github.com/ViniZap4/lumi-spec/go/settings"
)

const dir = "../vectors/settings"

var reg *settings.Registry

func die(f string, a ...any) {
	fmt.Fprintf(os.Stderr, f+"\n", a...)
	os.Exit(1)
}

func jsonAny(s string) any {
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		die("bad json %q: %v", s, err)
	}
	return v
}

func write(name string, v any) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	if err := enc.Encode(v); err != nil {
		die("%v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), buf.Bytes(), 0o644); err != nil {
		die("%v", err)
	}
}

type obj = map[string]any

// ---------------- migrate ----------------

type expectT struct {
	Settings    obj   `json:"settings"`
	Unknown     obj   `json:"unknown"`
	Legacy      obj   `json:"legacy"`
	Diagnostics []any `json:"diagnostics"`
}

type mcase struct {
	Name        string  `json:"name"`
	Store       string  `json:"store"`
	Legacy      obj     `json:"legacy"`
	Existing    any     `json:"existing"`
	LegacyNewer bool    `json:"legacy_newer,omitempty"`
	Expect      expectT `json:"expect"`
}

func existingFile(v any) *settings.File {
	if v == nil {
		return nil
	}
	m := v.(obj)
	f := &settings.File{Registry: 1, Settings: obj{}, Unknown: obj{}, Legacy: obj{}}
	if x, ok := m["settings"].(obj); ok {
		f.Settings = x
	}
	if x, ok := m["unknown"].(obj); ok {
		f.Unknown = x
	}
	if x, ok := m["legacy"].(obj); ok {
		f.Legacy = x
	}
	if x, ok := m["registry"].(float64); ok {
		f.Registry = int(x)
	}
	return f
}

func run(c *mcase) expectT {
	f, d := settings.Migrate(reg, c.Store, c.Legacy, existingFile(c.Existing), c.LegacyNewer)
	out := expectT{Settings: f.Settings, Unknown: f.Unknown, Legacy: f.Legacy, Diagnostics: []any{}}
	for _, x := range d {
		out.Diagnostics = append(out.Diagnostics, obj{"id": x.ID, "winner": x.Winner})
	}
	return out
}

func canonJSON(v any) string { b, _ := json.Marshal(v); return string(b) }

func fill(e *expectT) {
	for _, m := range []*obj{&e.Settings, &e.Unknown, &e.Legacy} {
		if *m == nil {
			*m = obj{}
		}
	}
	if e.Diagnostics == nil {
		e.Diagnostics = []any{}
	}
}

// hand adds a hand-written case; the reference must agree.
func hand(cs *[]mcase, name, store, legacy, existing string, newer bool, expect string) {
	c := mcase{Name: name, Store: store, Legacy: jsonAny(legacy).(obj), LegacyNewer: newer}
	if existing != "" {
		c.Existing = jsonAny(existing)
	}
	json.Unmarshal([]byte(expect), &c.Expect)
	fill(&c.Expect)
	if c.Existing != nil {
		// the new store always carries its own unknown/legacy through
		ex := c.Existing.(obj)
		if _, ok := ex["unknown"]; !ok && len(c.Expect.Unknown) == 0 {
			// nothing to add
		}
	}
	got := run(&c)
	if canonJSON(got) != canonJSON(c.Expect) {
		die("case %s: reference differs\n got  %s\n want %s", name, canonJSON(got), canonJSON(c.Expect))
	}
	*cs = append(*cs, c)
}

// sample returns a valid, non-default raw legacy value for the row and the
// registry value it must migrate to. When the row has a legacy_map for the
// client, mapKey selects the spelling ("" = first in byte order).
func sample(row *settings.Row, client, mapKey string) (raw, want any) {
	if m := row.LegacyMap[client]; len(m) > 0 {
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		k := keys[0]
		if mapKey != "" {
			k = mapKey
		}
		return k, m[k]
	}
	var v any
	switch row.Type {
	case "bool":
		v = !row.Default.(bool)
	case "string":
		v = "custom"
	case "list":
		v = []any{"jk", "jj"}
	case "enum":
		for _, e := range row.Values.([]any) {
			if e != row.Default {
				v = e
				break
			}
		}
	case "int", "float":
		rg := row.Values.(map[string]any)
		v = settings.Norm(rg["min"])
		if v == row.Default {
			v = v.(float64) + settings.Norm(rg["step"]).(float64)
		}
	}
	return v, v
}

func migrateCases() []mcase {
	var cs []mcase
	stores := []string{"tui-config", "apple-yaml", "web-localstorage"}
	clients := map[string]string{"tui-config": "tui", "apple-yaml": "apple", "web-localstorage": "web"}

	// every legacy row of each store, one case per store
	for _, st := range stores {
		client := clients[st]
		legacy, want := obj{}, obj{}
		boxes := map[string]obj{}
		for _, row := range reg.Rows {
			key, ok := row.Legacy[client]
			if !ok || !row.HasScope("device") {
				continue
			}
			raw, w := sample(row, client, "")
			want[row.ID] = w
			if client != "web" {
				legacy[key] = raw
				continue
			}
			box, field, has := strings.Cut(key, "#")
			if !has {
				legacy[box] = canonJSON(raw)
				continue
			}
			if boxes[box] == nil {
				boxes[box] = obj{}
			}
			boxes[box][field] = raw
		}
		for box, o := range boxes {
			legacy[box] = canonJSON(o)
		}
		c := mcase{Name: "every-row/" + st, Store: st, Legacy: legacy, Expect: expectT{Settings: want}}
		fill(&c.Expect)
		got := run(&c)
		if canonJSON(got) != canonJSON(c.Expect) {
			die("every-row %s differs\n got  %s\n want %s", st, canonJSON(got), canonJSON(c.Expect))
		}
		cs = append(cs, c)
	}

	// the other spellings of every legacy_map row
	for _, st := range stores {
		client := clients[st]
		for _, row := range reg.Rows {
			m := row.LegacyMap[client]
			if len(m) < 2 && !(len(m) == 1 && false) {
				if len(m) == 0 {
					continue
				}
			}
			keys := make([]string, 0, len(m))
			for k := range m {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys[1:] {
				raw, w := sample(row, client, k)
				key := row.Legacy[client]
				legacy := obj{key: raw}
				if client == "web" {
					if box, field, ok := strings.Cut(key, "#"); ok {
						legacy = obj{box: canonJSON(obj{field: raw})}
					} else {
						legacy = obj{key: fmt.Sprint(raw)} // plain key: raw localStorage text
					}
				}
				c := mcase{Name: fmt.Sprintf("map/%s/%s/%s", client, row.ID, k), Store: st, Legacy: legacy, Expect: expectT{Settings: obj{row.ID: w}}}
				fill(&c.Expect)
				if canonJSON(run(&c)) != canonJSON(c.Expect) {
					die("map case %s differs", c.Name)
				}
				cs = append(cs, c)
			}
		}
	}

	T, A, W := "tui-config", "apple-yaml", "web-localstorage"

	// ---- TUI ----
	hand(&cs, "tui/empty", T, `{}`, "", false, `{}`)
	hand(&cs, "tui/vim-internal-external", T, `{"default_editor":"external"}`, "", false,
		`{"settings":{"editor.vim":false}}`)
	hand(&cs, "tui/invalid-enum-kept-in-legacy", T, `{"theme_mode":"sepia","mouse":false}`, "", false,
		`{"settings":{"general.mouse":false},"legacy":{"tui/theme_mode":"sepia"}}`)
	hand(&cs, "tui/wrong-type-bool", T, `{"mouse":"yes","show_legend":true}`, "", false,
		`{"settings":{"keyboard.legend":true},"legacy":{"tui/mouse":"yes"}}`)
	hand(&cs, "tui/range-edges", T, `{"escape_timeout_ms":100,"autosave_ms":10001}`, "", false,
		`{"settings":{"editor.escape-timeout":100},"legacy":{"tui/autosave_ms":10001}}`)
	hand(&cs, "tui/int-not-integral", T, `{"autosave_ms":1500.5,"preview_lines":15}`, "", false,
		`{"settings":{"books.explorer.preview-lines":15},"legacy":{"tui/autosave_ms":1500.5}}`)
	hand(&cs, "tui/unmapped-spelling", T, `{"default_editor":"nano"}`, "", false,
		`{"legacy":{"tui/default_editor":"nano"}}`)
	hand(&cs, "tui/keys-without-a-row-are-not-copied", T, `{"server_url":"https://x.example","token":"lps_secret","mouse":false}`, "", false,
		`{"settings":{"general.mouse":false}}`)
	hand(&cs, "tui/list-values", T, `{"escape_sequences":["jk"]}`, "", false,
		`{"settings":{"editor.escape-sequences":["jk"]}}`)
	hand(&cs, "tui/list-invalid", T, `{"escape_sequences":[["jk"]],"vimrc":false}`, "", false,
		`{"settings":{"editor.vimrc-enabled":false},"legacy":{"tui/escape_sequences":[["jk"]]}}`)
	hand(&cs, "tui/on-book-open-spelling", T, `{"on_book_open":"last_folder"}`, "", false,
		`{"settings":{"general.on-book-open":"last-folder"}}`)
	hand(&cs, "tui/list-not-a-list", T, `{"escape_sequences":"jk"}`, "", false,
		`{"legacy":{"tui/escape_sequences":"jk"}}`)
	hand(&cs, "tui/value-equal-to-default-is-kept", T, `{"mouse":true,"theme_mode":"auto"}`, "", false,
		`{"settings":{"general.mouse":true,"appearance.theme-mode":"auto"}}`)
	hand(&cs, "tui/partial-file-existing-wins-without-legacy", T, `{"mouse":false}`,
		`{"settings":{"appearance.theme-mode":"dark"},"unknown":{"future.thing":3}}`, false,
		`{"settings":{"appearance.theme-mode":"dark","general.mouse":false},"unknown":{"future.thing":3}}`)
	hand(&cs, "tui/conflict-settings-newer", T, `{"theme_mode":"light"}`,
		`{"settings":{"appearance.theme-mode":"dark"}}`, false,
		`{"settings":{"appearance.theme-mode":"dark"},"diagnostics":[{"id":"appearance.theme-mode","winner":"settings"}]}`)
	hand(&cs, "tui/conflict-legacy-newer", T, `{"theme_mode":"light"}`,
		`{"settings":{"appearance.theme-mode":"dark"}}`, true,
		`{"settings":{"appearance.theme-mode":"light"},"diagnostics":[{"id":"appearance.theme-mode","winner":"legacy"}]}`)
	hand(&cs, "tui/both-present-agree", T, `{"theme_mode":"dark"}`,
		`{"settings":{"appearance.theme-mode":"dark"}}`, true,
		`{"settings":{"appearance.theme-mode":"dark"}}`)
	hand(&cs, "tui/invalid-legacy-does-not-override-existing", T, `{"theme_mode":"sepia"}`,
		`{"settings":{"appearance.theme-mode":"dark"}}`, true,
		`{"settings":{"appearance.theme-mode":"dark"},"legacy":{"tui/theme_mode":"sepia"}}`)
	hand(&cs, "tui/stale-legacy-entry-dropped-when-now-valid", T, `{"theme_mode":"dark"}`,
		`{"legacy":{"tui/theme_mode":"sepia","apple/theme_mode":"mauve"}}`, false,
		`{"settings":{"appearance.theme-mode":"dark"},"legacy":{"apple/theme_mode":"mauve"}}`)
	hand(&cs, "tui/idempotent-second-run", T, `{"theme_mode":"sepia","mouse":false}`,
		`{"settings":{"general.mouse":false},"legacy":{"tui/theme_mode":"sepia"}}`, false,
		`{"settings":{"general.mouse":false},"legacy":{"tui/theme_mode":"sepia"}}`)
	hand(&cs, "tui/newer-registry-marker-kept", T, `{"mouse":false}`,
		`{"registry":3,"settings":{},"unknown":{"future.thing":"x"}}`, false,
		`{"settings":{"general.mouse":false},"unknown":{"future.thing":"x"}}`)

	// ---- Apple ----
	hand(&cs, "apple/open-mode-canonical-spelling-accepted", A, `{"default_open_mode":"source","theme_mode":"light"}`, "", false,
		`{"settings":{"general.open-in":"source","appearance.theme-mode":"light"}}`)
	hand(&cs, "apple/open-mode-invalid", A, `{"default_open_mode":"split"}`, "", false,
		`{"legacy":{"apple/default_open_mode":"split"}}`)
	hand(&cs, "apple/motion-spellings", A, `{"motion_level":"gentle","reading_font_family":"serif"}`, "", false,
		`{"settings":{"appearance.motion":"soft","appearance.prose-font":"serif"}}`)
	hand(&cs, "apple/float-range", A, `{"reading_scale":1.5,"split_preview_ratio":0.5,"editor_font_size":13}`, "", false,
		`{"settings":{"editor.split-preview-ratio":0.5,"editor.font-size":13},"legacy":{"apple/reading_scale":1.5}}`)
	hand(&cs, "apple/shares-keys-with-tui-but-separate-legacy-entries", A, `{"theme_mode":"mauve"}`,
		`{"legacy":{"tui/theme_mode":"sepia"}}`, false,
		`{"legacy":{"apple/theme_mode":"mauve","tui/theme_mode":"sepia"}}`)
	hand(&cs, "apple/conflict-legacy-newer-keeps-unknown", A, `{"vim_enabled":false,"escape_timeout_ms":250}`,
		`{"settings":{"editor.vim":true,"editor.escape-timeout":250},"unknown":{"future.flag":true}}`, true,
		`{"settings":{"editor.vim":false,"editor.escape-timeout":250},"unknown":{"future.flag":true},"diagnostics":[{"id":"editor.vim","winner":"legacy"}]}`)
	hand(&cs, "apple/reading-measure-and-favicons", A, `{"reading_measure":"wide","link_favicons":false}`, "", false,
		`{"settings":{"appearance.reading-width":"wide","privacy.link-favicons":false}}`)
	hand(&cs, "apple/vimrc-and-suggest", A, `{"vimrc":"set number","suggest_in_live":false,"vim_enabled":true}`, "", false,
		`{"settings":{"editor.vimrc":"set number","editor.suggest.live":false,"editor.vim":true}}`)
	hand(&cs, "apple/no-device-row-ignored", A, `{"link_format":"wiki","preview_lines":7}`, "", false,
		`{"settings":{"books.link-format":"wiki"},"legacy":{"apple/preview_lines":7}}`)

	// ---- Web ----
	hand(&cs, "web/empty", W, `{}`, "", false, `{}`)
	hand(&cs, "web/editor-fields", W, `{"lumi.v2.editor":"{\"vim\":false,\"fontSize\":18,\"tabSize\":2,\"openIn\":\"editing\"}"}`, "", false,
		`{"settings":{"editor.vim":false,"editor.font-size":18,"editor.tab-size":2,"general.open-in":"source"}}`)
	hand(&cs, "web/container-not-json", W, `{"lumi.v2.editor":"{oops","lumi.v2.zen":"true"}`, "", false,
		`{"settings":{"appearance.zen":true},"legacy":{"web/lumi.v2.editor":"{oops"}}`)
	hand(&cs, "web/container-not-an-object", W, `{"lumi.v2.editor":"[1,2]"}`, "", false,
		`{"legacy":{"web/lumi.v2.editor":"[1,2]"}}`)
	hand(&cs, "web/field-wrong-type", W, `{"lumi.v2.editor":"{\"vim\":\"yes\",\"lineNumbers\":true}"}`, "", false,
		`{"settings":{"editor.line-numbers":true},"legacy":{"web/lumi.v2.editor#vim":"yes"}}`)
	hand(&cs, "web/field-out-of-range", W, `{"lumi.v2.editor":"{\"tabSize\":16,\"escapeTimeout\":100}"}`, "", false,
		`{"settings":{"editor.escape-timeout":100},"legacy":{"web/lumi.v2.editor#tabSize":16}}`)
	hand(&cs, "web/zen-plain-key", W, `{"lumi.v2.zen":"1"}`, "", false,
		`{"settings":{"appearance.zen":true}}`)
	hand(&cs, "web/theme-object", W, `{"lumi.v2.theme":"{\"mode\":\"dark\",\"darkName\":\"dracula\",\"lightName\":7}"}`, "", false,
		`{"settings":{"appearance.theme-mode":"dark","appearance.theme-dark":"dracula"},"legacy":{"web/lumi.v2.theme#lightName":7}}`)
	hand(&cs, "web/theme-invalid-mode", W, `{"lumi.v2.theme":"{\"mode\":\"sepia\"}"}`, "", false,
		`{"legacy":{"web/lumi.v2.theme#mode":"sepia"}}`)
	hand(&cs, "web/ai-keys", W, `{"lumi.ai.accounts.v1":"[\"openai\",\"local\"]","lumi.ai.banner.v1":"true"}`, "", false,
		`{"settings":{"ai.accounts":["openai","local"],"ai.banner-dismissed":true}}`)
	hand(&cs, "web/book-settings-and-other-keys-ignored", W, `{"book_settings":"{\"timezone\":\"UTC\"}","lumi.v2.token":"x","lumi.v2.editor":"{\"vim\":true}"}`, "", false,
		`{"settings":{"editor.vim":true}}`)
	hand(&cs, "web/conflict-legacy-newer", W, `{"lumi.v2.editor":"{\"density\":\"compact\",\"vim\":true}"}`,
		`{"settings":{"appearance.density":"comfortable","editor.vim":true}}`, true,
		`{"settings":{"appearance.density":"compact","editor.vim":true},"diagnostics":[{"id":"appearance.density","winner":"legacy"}]}`)
	hand(&cs, "web/conflict-settings-newer", W, `{"lumi.v2.editor":"{\"density\":\"compact\"}"}`,
		`{"settings":{"appearance.density":"comfortable"}}`, false,
		`{"settings":{"appearance.density":"comfortable"},"diagnostics":[{"id":"appearance.density","winner":"settings"}]}`)
	hand(&cs, "web/mappings-list-with-nested-invalid", W, `{"lumi.v2.editor":"{\"mappings\":[\"nnoremap a b\"],\"escapeSequences\":[{\"a\":1}]}"}`, "", false,
		`{"settings":{"editor.mappings":["nnoremap a b"]},"legacy":{"web/lumi.v2.editor#escapeSequences":[{"a":1}]}}`)
	return cs
}

// ---------------- settings.yaml ----------------

type fcase struct {
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	Input      any    `json:"input,omitempty"`
	InputFile  string `json:"input_file,omitempty"`
	ExpectFile string `json:"expect_file,omitempty"`
}

func fileCases() []fcase {
	var cs []fcase
	ser := func(name, input string) {
		in := jsonAny(input).(obj)
		f := settings.File{Registry: 1, Settings: obj{}, Unknown: obj{}, Legacy: obj{}}
		if x, ok := in["registry"].(float64); ok {
			f.Registry = int(x)
		}
		for k, dst := range map[string]*map[string]any{"settings": &f.Settings, "unknown": &f.Unknown, "legacy": &f.Legacy} {
			if x, ok := in[k].(obj); ok {
				*dst = x
			}
		}
		text, err := settings.Serialize(reg, f)
		if err != nil {
			die("%s: %v", name, err)
		}
		os.WriteFile(filepath.Join(dir, "fixtures", name+".yaml"), []byte(text), 0o644)
		cs = append(cs, fcase{Name: "serialize/" + name, Kind: "serialize", Input: in, ExpectFile: "fixtures/" + name + ".yaml"})
	}
	ser("empty", `{}`)
	ser("defaults-elided", `{"settings":{"general.mouse":true,"editor.line-numbers":false,"editor.escape-sequences":[],"editor.vimrc":"","appearance.zen":true}}`)
	ser("overridable-default-kept", `{"settings":{"appearance.theme-mode":"auto","editor.vim":true,"appearance.reading-width":"medium","books.link-format":"markdown","general.mouse":true}}`)
	ser("sorted-and-typed", `{"settings":{"editor.wrap":false,"appearance.theme-dark":"dracula","editor.font-size":14.5,"appearance.reading-scale":1.05,"editor.split-preview-ratio":0.25,"editor.autosave-ms":10000,"books.explorer.preview-lines":20,"editor.escape-sequences":["jk","jj"],"general.language":"pt-BR","editor.tab-size":2}}`)
	ser("integral-float", `{"settings":{"editor.font-size":16,"appearance.reading-scale":1.4}}`)
	ser("string-quoting", `{"settings":{"appearance.theme-light":"yes","editor.vimrc":"~/.vimrc","general.books-dir":"/Users/josé/Livros","general.web-origins":"123","editor.external-command":"nvim -c \"set ft=md\" C:\\x"}}`)
	ser("string-escapes", `{"settings":{"editor.external-command":"a\tb\nc"}}`)
	ser("list-items-quoted", `{"settings":{"editor.mappings":["nnoremap a b","true","jk"]}}`)
	ser("unknown-preserved", `{"settings":{"editor.vim":false},"unknown":{"future.thing":3,"future.flag":true,"future.list":["a","b c"],"future.map":{"b":1,"a":"x"},"future.nested":[[1],[2]],"future.empty":[],"future.ratio":0.75,"a.first":"é"}}`)
	ser("legacy-section", `{"settings":{"general.mouse":false},"legacy":{"tui/theme_mode":"sepia","web/lumi.v2.editor#vim":"yes","web/lumi.v2.editor":"{oops","apple/escape_sequences":[["jk"]],"apple/reading_scale":1.5,"tui/autosave_ms":10001}}`)
	ser("registry-newer", `{"registry":3,"settings":{"editor.vim":false}}`)
	ser("settings.v1", `{"settings":{"appearance.theme-mode":"dark","appearance.theme-dark":"dracula","editor.vim":true,"editor.escape-sequences":["jk"],"editor.font-size":14.5,"general.language":"pt-BR","general.mouse":false,"editor.vimrc":"~/.vimrc"},"unknown":{"future.thing":3},"legacy":{"tui/theme_mode":"sepia"}}`)

	// non-canonical files are normalised by read + write
	norm := func(name, in string) {
		os.WriteFile(filepath.Join(dir, "fixtures", name+".in.yaml"), []byte(in), 0o644)
		f, err := settings.Parse(reg, in)
		if err != nil {
			die("%s: %v", name, err)
		}
		text, err := settings.Serialize(reg, f)
		if err != nil {
			die("%s: %v", name, err)
		}
		os.WriteFile(filepath.Join(dir, "fixtures", name+".out.yaml"), []byte(text), 0o644)
		cs = append(cs, fcase{Name: "normalize/" + name, Kind: "normalize", InputFile: "fixtures/" + name + ".in.yaml", ExpectFile: "fixtures/" + name + ".out.yaml"})
	}
	norm("messy", "# my notes\r\nregistry: 1\r\nversion: 1\r\nsettings:\r\n  general.mouse: true      # default, dropped\r\n  editor.vim: false\r\n  appearance.theme-dark: 'dracula'\r\n  editor.escape-sequences: [jk, jj]\r\n  editor.font-size: 15.0\r\n  appearance.theme-mode: sepia\r\n  future.thing: 3\r\n  editor.tab-size: 2\r\n")
	norm("empty-settings", "version: 1\nsettings:\n")
	norm("registry-newer-and-unknown", "version: 1\nregistry: 4\nsettings:\n  editor.vim: false\nunknown:\n  z.later: [1, 2]\n  a.first: \"x\"\n")
	norm("invalid-values-ignored", "version: 1\nregistry: 1\nsettings:\n  editor.vim: \"banana\"\n  editor.tab-size: 99\n  general.language: en\n  books.timezone: UTC\n")
	norm("unknown-promoted", "version: 1\nregistry: 2\nsettings:\n  editor.vim: true\nunknown:\n  general.language: en\n  future.thing: 1\n")
	cs = append(cs, fcase{Name: "roundtrip/settings.v1", Kind: "normalize", InputFile: "fixtures/settings.v1.yaml", ExpectFile: "fixtures/settings.v1.yaml"})
	// check the roundtrip really is the identity
	b, _ := os.ReadFile(filepath.Join(dir, "fixtures", "settings.v1.yaml"))
	f, _ := settings.Parse(reg, string(b))
	if t, _ := settings.Serialize(reg, f); t != string(b) {
		die("settings.v1 roundtrip differs:\n%s", t)
	}

	bad := func(name, in string) {
		if _, err := settings.Parse(reg, in); err == nil {
			die("%s should not parse", name)
		}
		os.WriteFile(filepath.Join(dir, "fixtures", name+".yaml"), []byte(in), 0o644)
		cs = append(cs, fcase{Name: "unreadable/" + name, Kind: "parse-error", InputFile: "fixtures/" + name + ".yaml"})
	}
	bad("broken-yaml", "version: 1\nsettings:\n  editor.vim: [unclosed\n")
	bad("future-version", "version: 2\nregistry: 1\nsettings:\n  editor.vim: false\n")
	bad("not-a-map", "- just\n- a list\n")
	return cs
}

// ---------------- deep links and search (S2) ----------------

func linkCases() []obj {
	type lc struct{ name, in, platform, want string }
	cs := []lc{
		{"ex/root", ":settings", "", `{"target":"root"}`},
		{"ex/row-id", ":settings editor.vim", "", `{"target":"row","section":"editor","id":"editor.vim"}`},
		{"ex/row-id-case", ":settings Editor.Vim", "", `{"target":"row","section":"editor","id":"editor.vim"}`},
		{"ex/row-suffix", ":settings vim", "", `{"target":"row","section":"editor","id":"editor.vim"}`},
		{"ex/row-suffix-deep", ":settings token.create", "", `{"target":"row","section":"ai","id":"ai.token.create"}`},
		{"ex/section-id", ":settings ia", "", `{"target":"section","section":"ai"}`},
		{"ex/section-ptbr", ":settings aparência", "", `{"target":"section","section":"appearance"}`},
		{"ex/section-ptbr-no-accent", ":settings aparencia", "", `{"target":"section","section":"appearance"}`},
		{"ex/section-long-ptbr", ":settings contas e servidores", "", `{"target":"section","section":"accounts"}`},
		{"ex/section-en-label", ":settings keyboard", "", `{"target":"section","section":"keyboard"}`},
		{"ex/section-wins-over-suffix", ":settings editor", "", `{"target":"section","section":"editor"}`},
		{"ex/unknown", ":settings nope", "", `{"target":"root","notice":"unknown-setting"}`},
		{"ex/unknown-in-section", ":settings editor.nope", "", `{"target":"section","section":"editor","notice":"unknown-setting"}`},
		{"ex/ambiguous-suffix", ":settings suggest", "", `{"target":"root","notice":"unknown-setting"}`},
		{"ex/not-on-platform", ":settings editor.vim.block-cursor", "tui", `{"target":"section","section":"editor","notice":"unknown-setting"}`},
		{"ex/on-platform", ":settings editor.vim.block-cursor", "apple", `{"target":"row","section":"editor","id":"editor.vim.block-cursor"}`},
		{"ex/bad-chars", ":settings ../etc", "", `{"target":"invalid"}`},
		{"ex/not-settings", ":settingsx", "", `{"target":"invalid"}`},
		{"url/root", "lumi://settings", "", `{"target":"root"}`},
		{"url/root-slash", "lumi://settings/", "", `{"target":"root"}`},
		{"url/row", "lumi://settings/editor.vim", "", `{"target":"row","section":"editor","id":"editor.vim"}`},
		{"url/row-suffix", "lumi://settings/vim", "", `{"target":"row","section":"editor","id":"editor.vim"}`},
		{"url/section", "lumi://settings/ai", "", `{"target":"section","section":"ai"}`},
		{"url/section-percent", "lumi://settings/apar%C3%AAncia", "", `{"target":"section","section":"appearance"}`},
		{"url/unknown", "lumi://settings/nope", "", `{"target":"root","notice":"unknown-setting"}`},
		{"url/two-segments", "lumi://settings/editor/vim", "", `{"target":"invalid"}`},
		{"url/query", "lumi://settings/editor.vim?x=1", "", `{"target":"invalid"}`},
		{"url/fragment", "lumi://settings/editor.vim#a", "", `{"target":"invalid"}`},
		{"url/other-host", "lumi://setting/editor.vim", "", `{"target":"invalid"}`},
		{"url/script", "lumi://settings/%3Cscript%3E", "", `{"target":"invalid"}`},
		{"hash/root", "#/settings", "", `{"target":"root"}`},
		{"hash/root-slash", "#/settings/", "", `{"target":"root"}`},
		{"hash/row", "#/settings/editor.vim", "", `{"target":"row","section":"editor","id":"editor.vim"}`},
		{"hash/section", "#/settings/ia", "", `{"target":"section","section":"ai"}`},
		{"hash/unknown", "#/settings/nope", "", `{"target":"root","notice":"unknown-setting"}`},
		{"hash/two-segments", "#/settings/editor/vim", "", `{"target":"invalid"}`},
		{"hash/other-route", "#/b/x/n/y", "", `{"target":"invalid"}`},
	}
	var out []obj
	for _, c := range cs {
		got := settings.ResolveLink(reg, c.in, c.platform)
		if c.want == "" { // reference-derived, reviewed by hand below
			fmt.Printf("link %s -> %s\n", c.name, canonJSON(got))
			continue
		}
		var want settings.Link
		json.Unmarshal([]byte(c.want), &want)
		if got != want {
			die("link %s\n got  %s\n want %s", c.name, canonJSON(got), c.want)
		}
		o := obj{"name": c.name, "input": c.in, "expect": jsonAny(c.want)}
		if c.platform != "" {
			o["platform"] = c.platform
		}
		out = append(out, o)
	}
	return out
}

func searchCases() []obj {
	type sc struct {
		name, q, lang, platform string
		want                    []string
	}
	cs := []sc{
		{"empty-returns-platform-rows-in-order", "", "en", "tui", nil},
		{"label-en", "vim", "en", "tui", []string{"editor.vim", "editor.vimrc", "editor.vimrc-enabled", "keyboard.profile"}},
		{"label-ptbr-accent-folded", "legenda de comandos", "pt-BR", "", []string{"keyboard.legend"}},
		{"id-substring", "autosave", "en", "tui", []string{"editor.autosave", "editor.autosave-ms"}},
		{"help-only-en", "turn animations", "en", "", []string{"appearance.reduce-motion"}},
		{"help-only-ptbr", "DESLIGA animacoes", "pt-BR", "", []string{"appearance.reduce-motion"}},
		{"other-language-not-searched", "turn animations", "pt-BR", "", []string{}},
		{"words-any-order", "mode theme", "en", "web", []string{"appearance.theme-mode", "appearance.theme-dark", "appearance.theme-light"}},
		{"section-grouping-before-tier", "preview", "en", "web", []string{"general.edit-mode", "editor.split-preview", "editor.split-preview-ratio", "editor.preview-cursor-sync", "editor.hover-preview", "editor.line-numbers-live"}},
		{"platform-filter", "block", "en", "tui", []string{}},
		{"platform-filter-apple", "block", "en", "apple", []string{"editor.vim.block-cursor"}},
		{"no-match", "zzzz", "en", "", []string{}},
	}
	var out []obj
	for _, c := range cs {
		got := settings.Search(reg, c.q, c.lang, c.platform)
		if c.want == nil {
			fmt.Printf("search %s -> %v\n", c.name, got)
			continue
		}
		if !reflect.DeepEqual(got, c.want) {
			die("search %s\n got  %v\n want %v", c.name, got, c.want)
		}
		o := obj{"name": c.name, "query": c.q, "lang": c.lang, "expect": c.want}
		if c.platform != "" {
			o["platform"] = c.platform
		}
		out = append(out, o)
	}
	return out
}

// ---------------- precedence ----------------

type pcase struct {
	Name    string `json:"name"`
	ID      string `json:"id"`
	Device  any    `json:"device,omitempty"`
	Account any    `json:"account,omitempty"`
	Book    any    `json:"book,omitempty"`
	Expect  any    `json:"expect"`
}

func precCases() []pcase {
	var cs []pcase
	add := func(name, id, d, a, b, source, value string, over string) {
		c := pcase{Name: name, ID: id}
		layer := func(js string) map[string]any {
			if js == "" {
				return nil
			}
			return obj{id: jsonAny(js)}
		}
		if d != "" {
			c.Device = jsonAny(d)
		}
		if a != "" {
			c.Account = jsonAny(a)
		}
		if b != "" {
			c.Book = jsonAny(b)
		}
		row := reg.ByID[id]
		got := settings.Resolve(row, layer(d), layer(a), layer(b))
		want := obj{"value": jsonAny(value), "source": source, "overridden": jsonAny(over)}
		if canonJSON(obj{"value": got.Value, "source": got.Source, "overridden": got.Overridden}) != canonJSON(want) {
			die("precedence %s\n got  %s\n want %s", name, canonJSON(obj{"value": got.Value, "source": got.Source, "overridden": got.Overridden}), canonJSON(want))
		}
		c.Expect = want
		cs = append(cs, c)
	}
	add("nothing-set-is-default", "editor.vim", "", "", "", "default", `true`, `null`)
	add("device-only", "appearance.theme-mode", `"dark"`, "", "", "device", `"dark"`, `null`)
	add("account-only", "editor.vim", "", `false`, "", "account", `false`, `null`)
	add("book-only", "appearance.reading-width", "", "", `"wide"`, "book", `"wide"`, `null`)
	add("account-overrides-device", "appearance.theme-mode", `"light"`, `"dark"`, "", "account", `"dark"`, `{"source":"device","value":"light"}`)
	add("equal-values-are-not-an-override", "appearance.theme-mode", `"dark"`, `"dark"`, "", "account", `"dark"`, `null`)
	add("book-over-account-over-device", "appearance.reading-width", `"narrow"`, `"medium"`, `"full"`, "book", `"full"`, `{"source":"account","value":"medium"}`)
	add("book-equals-account-shadows-device", "appearance.reading-width", `"narrow"`, `"wide"`, `"wide"`, "book", `"wide"`, `{"source":"device","value":"narrow"}`)
	add("book-over-device-no-account", "books.link-format", `"markdown"`, "", `"wiki"`, "book", `"wiki"`, `{"source":"device","value":"markdown"}`)
	add("book-and-account-agree-device-agrees", "books.link-format", `"wiki"`, `"wiki"`, `"wiki"`, "book", `"wiki"`, `null`)
	add("explicit-default-still-counts-as-source", "editor.vim", "", `true`, "", "account", `true`, `null`)
	add("explicit-default-shadows-device", "editor.vim", `false`, `true`, "", "account", `true`, `{"source":"device","value":false}`)
	add("invalid-account-value-falls-to-device", "appearance.theme-mode", `"light"`, `"sepia"`, "", "device", `"light"`, `null`)
	add("invalid-book-value-falls-to-account", "appearance.reading-width", `"narrow"`, `"wide"`, `"huge"`, "account", `"wide"`, `{"source":"device","value":"narrow"}`)
	add("book-value-for-id-without-book-scope-is-ignored", "appearance.theme-mode", "", `"dark"`, `"light"`, "account", `"dark"`, `null`)
	add("account-value-for-device-only-id-is-ignored", "editor.font-size", `18`, `22`, "", "device", `18`, `null`)
	add("account-only-value-for-device-only-id-is-default", "general.mouse", "", `false`, "", "default", `true`, `null`)
	add("device-value-for-book-only-id-is-ignored", "books.timezone", `"UTC"`, "", "", "default", `""`, `null`)
	add("book-only-id", "books.timezone", "", "", `"America/Sao_Paulo"`, "book", `"America/Sao_Paulo"`, `null`)
	add("int-enum", "books.explorer.preview-lines", `20`, `5`, "", "device", `20`, `null`)
	add("list-value", "editor.escape-sequences", `["jk"]`, "", "", "device", `["jk"]`, `null`)
	add("list-account-shadow-not-applicable", "editor.escape-sequences", `["jk","jj"]`, `["x"]`, "", "device", `["jk","jj"]`, `null`)
	add("out-of-range-number-ignored", "editor.font-size", `40`, "", "", "default", `15`, `null`)
	add("integral-float-equals-default", "appearance.reading-scale", `1.0`, "", "", "device", `1`, `null`)
	add("profile-account-over-device", "keyboard.profile", `"vim"`, `"standard"`, "", "account", `"standard"`, `{"source":"device","value":"vim"}`)
	add("reduce-motion-account-over-device", "appearance.reduce-motion", `false`, `true`, "", "account", `true`, `{"source":"device","value":false}`)
	add("wrong-type-ignored", "editor.vim", `"yes"`, "", "", "default", `true`, `null`)
	return cs
}

func main() {
	var err error
	reg, err = settings.LoadRegistry("../settings/registry.yaml")
	if err != nil {
		die("%v", err)
	}
	os.MkdirAll(filepath.Join(dir, "fixtures"), 0o755)
	mc := migrateCases()
	write("migrate.cases.json", obj{"registry": 1, "cases": mc})
	write("settingsfile.cases.json", obj{"registry": 1, "cases": fileCases()})
	write("precedence.cases.json", obj{"registry": 1, "cases": precCases()})
	write("deeplink.cases.json", obj{"registry": 1, "cases": linkCases()})
	write("search.cases.json", obj{"registry": 1, "cases": searchCases()})
	_ = reflect.DeepEqual
	fmt.Println("migrate cases:", len(mc))
}
