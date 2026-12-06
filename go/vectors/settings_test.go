package vectors

import (
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"testing"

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
