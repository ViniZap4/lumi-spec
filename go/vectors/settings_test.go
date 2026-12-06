package vectors

import (
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/ViniZap4/lumi-spec/go/settings"
	"gopkg.in/yaml.v3"
)

type settingsRow struct {
	ID        string            `yaml:"id"`
	Section   string            `yaml:"section"`
	Type      string            `yaml:"type"`
	Default   any               `yaml:"default"`
	Values    any               `yaml:"values"`
	Scopes    []string          `yaml:"scopes"`
	Platforms []string          `yaml:"platforms"`
	Restart   bool              `yaml:"restart"`
	Label     map[string]string `yaml:"label"`
	Help      map[string]string `yaml:"help"`
	Legacy    map[string]string `yaml:"legacy"`
}

func TestSettingsRegistry(t *testing.T) {
	raw, err := os.ReadFile("../../settings/registry.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var reg struct {
		Registry string        `yaml:"registry"`
		Sections []string      `yaml:"sections"`
		Settings []settingsRow `yaml:"settings"`
	}
	if err := yaml.Unmarshal(raw, &reg); err != nil {
		t.Fatal(err)
	}
	want := []string{"general", "appearance", "editor", "keyboard", "books", "accounts", "ai", "sync", "privacy", "about"}
	if !slices.Equal(reg.Sections, want) {
		t.Fatalf("sections %v", reg.Sections)
	}
	idRe := regexp.MustCompile(`^[a-z0-9]+(\.[a-z0-9]+(-[a-z0-9]+)*)+$|^[a-z0-9]+(-[a-z0-9]+)*(\.[a-z0-9-]+)+$`)
	types := []string{"bool", "int", "float", "enum", "string", "list", "action"}
	seen := map[string]bool{}
	legacy := map[string]bool{}
	for _, r := range reg.Settings {
		if seen[r.ID] {
			t.Errorf("duplicate id %s", r.ID)
		}
		seen[r.ID] = true
		if !idRe.MatchString(r.ID) {
			t.Errorf("%s: bad id", r.ID)
		}
		if !slices.Contains(want, r.Section) || r.ID[:len(r.Section)+1] != r.Section+"." {
			t.Errorf("%s: section %q", r.ID, r.Section)
		}
		if !slices.Contains(types, r.Type) {
			t.Errorf("%s: type %q", r.ID, r.Type)
		}
		if r.Restart {
			t.Errorf("%s: restart must be false", r.ID)
		}
		if len(r.Scopes) == 0 {
			t.Errorf("%s: no scopes", r.ID)
		}
		for _, s := range r.Scopes {
			if !slices.Contains([]string{"device", "account", "book"}, s) {
				t.Errorf("%s: scope %q", r.ID, s)
			}
		}
		for _, p := range r.Platforms {
			if !slices.Contains([]string{"web", "apple", "tui"}, p) {
				t.Errorf("%s: platform %q", r.ID, p)
			}
		}
		for _, l := range []string{"pt-BR", "en"} {
			if r.Label[l] == "" || len(r.Label[l]) > 40+8 || r.Help[l] == "" || len(r.Help[l]) > 100+10 {
				t.Errorf("%s: label/help %s", r.ID, l)
			}
		}
		if r.Type == "enum" {
			vals, _ := r.Values.([]any)
			ok := false
			for _, v := range vals {
				if v == r.Default {
					ok = true
				}
			}
			if !ok {
				t.Errorf("%s: default %v not in values", r.ID, r.Default)
			}
		}
		for c, k := range r.Legacy {
			legacy[c+"|"+k+"|"+r.ID] = true
		}
	}
	// vectors must match the registry exactly
	vb, err := os.ReadFile("../../vectors/settings/legacy-map.json")
	if err != nil {
		t.Fatal(err)
	}
	var vec struct {
		Cases []struct{ Client, Key, ID string } `json:"cases"`
	}
	json.Unmarshal(vb, &vec)
	if len(vec.Cases) != len(legacy) {
		t.Errorf("legacy-map has %d cases, registry %d", len(vec.Cases), len(legacy))
	}
	for _, c := range vec.Cases {
		if !legacy[c.Client+"|"+c.Key+"|"+c.ID] {
			t.Errorf("legacy-map case not in registry: %v", c)
		}
	}
}

// ---- S1: migration, settings.yaml and precedence (go/settings reference) ----

func loadSettingsRegistry(t *testing.T) *settings.Registry {
	t.Helper()
	reg, err := settings.LoadRegistry("../../settings/registry.yaml")
	if err != nil {
		t.Fatal(err)
	}
	return reg
}

func readCases(t *testing.T, name string, into any) {
	t.Helper()
	b, err := os.ReadFile("../../vectors/settings/" + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, into); err != nil {
		t.Fatal(err)
	}
}

func jsonEq(a, b any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}

func TestSettingsMigrate(t *testing.T) {
	reg := loadSettingsRegistry(t)
	var doc struct {
		Cases []struct {
			Name     string         `json:"name"`
			Store    string         `json:"store"`
			Legacy   map[string]any `json:"legacy"`
			Existing *struct {
				Registry int            `json:"registry"`
				Settings map[string]any `json:"settings"`
				Unknown  map[string]any `json:"unknown"`
				Legacy   map[string]any `json:"legacy"`
			} `json:"existing"`
			LegacyNewer bool `json:"legacy_newer"`
			Expect      struct {
				Settings    map[string]any  `json:"settings"`
				Unknown     map[string]any  `json:"unknown"`
				Legacy      map[string]any  `json:"legacy"`
				Diagnostics []settings.Diag `json:"diagnostics"`
			} `json:"expect"`
		} `json:"cases"`
	}
	readCases(t, "migrate.cases.json", &doc)
	covered := map[string]bool{}
	for _, c := range doc.Cases {
		var ex *settings.File
		if c.Existing != nil {
			ex = &settings.File{Registry: c.Existing.Registry, Settings: c.Existing.Settings, Unknown: c.Existing.Unknown, Legacy: c.Existing.Legacy}
		}
		got, diags := settings.Migrate(reg, c.Store, c.Legacy, ex, c.LegacyNewer)
		if !jsonEq(got.Settings, c.Expect.Settings) || !jsonEq(got.Unknown, c.Expect.Unknown) || !jsonEq(got.Legacy, c.Expect.Legacy) || !jsonEq(diags, c.Expect.Diagnostics) {
			t.Errorf("%s: got %v %v %v %v", c.Name, got.Settings, got.Unknown, got.Legacy, diags)
		}
		// idempotent: migrating again on top of the result changes nothing
		again, _ := settings.Migrate(reg, c.Store, c.Legacy, &got, c.LegacyNewer)
		if !jsonEq(again.Settings, got.Settings) || !jsonEq(again.Legacy, got.Legacy) || !jsonEq(again.Unknown, got.Unknown) {
			t.Errorf("%s: not idempotent", c.Name)
		}
		for id := range got.Settings {
			covered[c.Store+"|"+id] = true
		}
	}
	// every legacy row with a device scope is exercised for its store
	stores := map[string]string{"tui": "tui-config", "apple": "apple-yaml", "web": "web-localstorage"}
	for _, row := range reg.Rows {
		for client := range row.Legacy {
			if row.HasScope("device") && !covered[stores[client]+"|"+row.ID] {
				t.Errorf("legacy row %s/%s not covered by migrate.cases.json", client, row.ID)
			}
		}
	}
}

func TestSettingsFile(t *testing.T) {
	reg := loadSettingsRegistry(t)
	var doc struct {
		Cases []struct {
			Name       string         `json:"name"`
			Kind       string         `json:"kind"`
			Input      map[string]any `json:"input"`
			InputFile  string         `json:"input_file"`
			ExpectFile string         `json:"expect_file"`
		} `json:"cases"`
	}
	readCases(t, "settingsfile.cases.json", &doc)
	read := func(p string) string {
		b, err := os.ReadFile("../../vectors/settings/" + p)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	for _, c := range doc.Cases {
		switch c.Kind {
		case "serialize":
			f := settings.File{Registry: 1, Settings: map[string]any{}, Unknown: map[string]any{}, Legacy: map[string]any{}}
			if x, ok := c.Input["registry"].(float64); ok {
				f.Registry = int(x)
			}
			for k, dst := range map[string]*map[string]any{"settings": &f.Settings, "unknown": &f.Unknown, "legacy": &f.Legacy} {
				if x, ok := c.Input[k].(map[string]any); ok {
					*dst = x
				}
			}
			got, err := settings.Serialize(reg, f)
			if err != nil || got != read(c.ExpectFile) {
				t.Errorf("%s: serialize mismatch (err %v)\n%s", c.Name, err, got)
			}
			// the output is a fixed point of read + write
			back, err := settings.Parse(reg, got)
			if err != nil {
				t.Errorf("%s: reparse: %v", c.Name, err)
				continue
			}
			if again, _ := settings.Serialize(reg, back); again != got {
				t.Errorf("%s: not a fixed point:\n%s", c.Name, again)
			}
		case "normalize":
			f, err := settings.Parse(reg, read(c.InputFile))
			if err != nil {
				t.Errorf("%s: %v", c.Name, err)
				continue
			}
			if got, _ := settings.Serialize(reg, f); got != read(c.ExpectFile) {
				t.Errorf("%s: normalize mismatch\n%s", c.Name, got)
			}
		case "parse-error":
			if _, err := settings.Parse(reg, read(c.InputFile)); err == nil {
				t.Errorf("%s: expected a parse error", c.Name)
			}
		default:
			t.Errorf("%s: kind %q", c.Name, c.Kind)
		}
		// canonical bytes: LF only, no BOM, exactly one trailing newline
		if c.Kind != "parse-error" {
			s := read(c.ExpectFile)
			if strings.Contains(s, "\r") || strings.HasPrefix(s, "\xef\xbb\xbf") || !strings.HasSuffix(s, "\n") || strings.HasSuffix(s, "\n\n") {
				t.Errorf("%s: expected file is not canonical bytes", c.ExpectFile)
			}
		}
	}
}

func TestSettingsPrecedence(t *testing.T) {
	reg := loadSettingsRegistry(t)
	var doc struct {
		Cases []map[string]json.RawMessage `json:"cases"`
	}
	readCases(t, "precedence.cases.json", &doc)
	for _, c := range doc.Cases {
		var name, id string
		json.Unmarshal(c["name"], &name)
		json.Unmarshal(c["id"], &id)
		row := reg.ByID[id]
		if row == nil {
			t.Errorf("%s: unknown id %s", name, id)
			continue
		}
		layer := func(key string) map[string]any {
			raw, has := c[key]
			if !has {
				return nil
			}
			var v any
			json.Unmarshal(raw, &v)
			return map[string]any{id: v}
		}
		var want settings.Resolved
		json.Unmarshal(c["expect"], &want)
		got := settings.Resolve(row, layer("device"), layer("account"), layer("book"))
		if !jsonEq(got, want) {
			t.Errorf("%s: got %+v want %+v", name, got, want)
		}
	}
}

func TestSettingsDeepLinks(t *testing.T) {
	reg := loadSettingsRegistry(t)
	var doc struct {
		Cases []struct {
			Name     string        `json:"name"`
			Input    string        `json:"input"`
			Platform string        `json:"platform"`
			Expect   settings.Link `json:"expect"`
		} `json:"cases"`
	}
	readCases(t, "deeplink.cases.json", &doc)
	if len(doc.Cases) == 0 {
		t.Fatal("no cases")
	}
	for _, c := range doc.Cases {
		if got := settings.ResolveLink(reg, c.Input, c.Platform); got != c.Expect {
			t.Errorf("%s: got %+v want %+v", c.Name, got, c.Expect)
		}
		if c.Expect.Target == "row" {
			row := reg.ByID[c.Expect.ID]
			if row == nil || row.Section != c.Expect.Section {
				t.Errorf("%s: row %s not in section %s", c.Name, c.Expect.ID, c.Expect.Section)
			}
		}
	}
}

func TestSettingsSearch(t *testing.T) {
	reg := loadSettingsRegistry(t)
	var doc struct {
		Cases []struct {
			Name     string   `json:"name"`
			Query    string   `json:"query"`
			Lang     string   `json:"lang"`
			Platform string   `json:"platform"`
			Expect   []string `json:"expect"`
		} `json:"cases"`
	}
	readCases(t, "search.cases.json", &doc)
	if len(doc.Cases) == 0 {
		t.Fatal("no cases")
	}
	for _, c := range doc.Cases {
		if got := settings.Search(reg, c.Query, c.Lang, c.Platform); !slices.Equal(got, c.Expect) {
			t.Errorf("%s: got %v want %v", c.Name, got, c.Expect)
		}
	}
	// an empty query lists every row of the platform, in registry order
	all := settings.Search(reg, "  ", "en", "")
	visible := 0
	for _, r := range reg.Rows {
		if !r.Hidden {
			visible++
		}
	}
	if len(all) != visible || all[0] != reg.Rows[0].ID {
		t.Errorf("empty query: %d ids of %d visible rows", len(all), visible)
	}
}
