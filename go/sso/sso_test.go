package sso

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func load(t *testing.T, name string, v any) {
	t.Helper()
	b, err := os.ReadFile("../../vectors/sso/" + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatal(err)
	}
}

// TestIDTokenVectors runs vectors/sso/idtoken.json.
func TestIDTokenVectors(t *testing.T) {
	var doc struct {
		Now       int64               `json:"now"`
		Nonce     string              `json:"nonce"`
		Providers map[string]Provider `json:"providers"`
		Cases     []struct {
			Name     string `json:"name"`
			Provider string `json:"provider"`
			Token    Token  `json:"token"`
			Expect   string `json:"expect"`
		} `json:"cases"`
	}
	load(t, "idtoken.json", &doc)
	for _, c := range doc.Cases {
		if got := ValidateIDToken(doc.Providers[c.Provider], c.Token, doc.Now, doc.Nonce); got != c.Expect {
			t.Errorf("%s: got %s, want %s", c.Name, got, c.Expect)
		}
	}
}

// TestLinkingVectors runs vectors/sso/linking.json.
func TestLinkingVectors(t *testing.T) {
	var doc struct {
		Providers map[string]Provider `json:"providers"`
		Accounts  []Account           `json:"accounts"`
		Linked    []Linked            `json:"linked"`
		Cases     []struct {
			Name     string   `json:"name"`
			Provider string   `json:"provider"`
			Identity Identity `json:"identity"`
			LinkUser string   `json:"link_user"`
			Expect   Outcome  `json:"expect"`
		} `json:"cases"`
	}
	load(t, "linking.json", &doc)
	for _, c := range doc.Cases {
		p, ok := doc.Providers[c.Provider]
		if !ok {
			t.Fatalf("%s: unknown provider", c.Name)
		}
		if got := Resolve(p, c.Identity, doc.Linked, doc.Accounts, c.LinkUser); got != c.Expect {
			t.Errorf("%s: got %+v, want %+v", c.Name, got, c.Expect)
		}
	}
}

// TestUsernameVectors runs vectors/sso/username.json.
func TestUsernameVectors(t *testing.T) {
	var doc struct {
		Reserved []string `json:"reserved"`
		Cases    []struct {
			Name   string   `json:"name"`
			Claims Claims   `json:"claims"`
			Taken  []string `json:"taken"`
			Expect struct {
				Username string `json:"username"`
				Error    string `json:"error"`
			} `json:"expect"`
		} `json:"cases"`
	}
	load(t, "username.json", &doc)
	if !reflect.DeepEqual(doc.Reserved, Reserved) {
		t.Errorf("reserved list differs: %v", doc.Reserved)
	}
	for _, c := range doc.Cases {
		u, e := DeriveUsername(c.Claims, c.Taken)
		if u != c.Expect.Username || e != c.Expect.Error {
			t.Errorf("%s: got %q %q, want %q %q", c.Name, u, e, c.Expect.Username, c.Expect.Error)
		}
	}
}

// TestMappingVectors runs vectors/sso/mapping.json.
func TestMappingVectors(t *testing.T) {
	var doc struct {
		Mappings []Mapping `json:"mappings"`
		Cases    []struct {
			Name     string `json:"name"`
			Provider string `json:"provider"`
			Claim    any    `json:"claim"`
			Overage  *struct {
				Graph      []string `json:"graph"`
				GraphError bool     `json:"graph_error"`
			} `json:"overage"`
			Rows   map[string]*Row `json:"rows"`
			Expect struct {
				Rows  map[string]*Row `json:"rows"`
				Error string          `json:"error"`
			} `json:"expect"`
		} `json:"cases"`
	}
	load(t, "mapping.json", &doc)
	for _, c := range doc.Cases {
		values := ClaimValues(c.Claim)
		if c.Overage != nil {
			if c.Overage.GraphError {
				if c.Expect.Error != "sso_groups_unavailable" {
					t.Errorf("%s: a Graph failure must fail closed", c.Name)
				}
				continue
			}
			values = c.Overage.Graph
		}
		SyncGroups(c.Provider, values, doc.Mappings, c.Rows)
		if !reflect.DeepEqual(c.Rows, c.Expect.Rows) {
			got, _ := json.Marshal(c.Rows)
			want, _ := json.Marshal(c.Expect.Rows)
			t.Errorf("%s: got %s, want %s", c.Name, got, want)
		}
	}
}

// TestConfigVectors runs vectors/sso/config.json.
func TestConfigVectors(t *testing.T) {
	var doc struct {
		Cases []struct {
			Name     string   `json:"name"`
			Provider Provider `json:"provider"`
			Expect   string   `json:"expect"`
		} `json:"cases"`
	}
	load(t, "config.json", &doc)
	if len(doc.Cases) == 0 {
		t.Fatal("no cases")
	}
	for _, c := range doc.Cases {
		got := ValidateConfig(c.Provider)
		if got == "" {
			got = "ok"
		}
		if got != c.Expect {
			t.Errorf("%s: got %s, want %s", c.Name, got, c.Expect)
		}
	}
}

// TestRulesVectors runs vectors/sso/rules.json: the domain rules, access
// requests and blocks of §10.7, and the save-time check of the rules.
func TestRulesVectors(t *testing.T) {
	var doc struct {
		Providers map[string]Provider `json:"providers"`
		RuleSets  map[string]Rules    `json:"rule_sets"`
		Cases     []struct {
			Name     string         `json:"name"`
			Provider string         `json:"provider"`
			Rules    string         `json:"rules"`
			Record   *bool          `json:"access_requests"`
			Blocked  bool           `json:"blocked"`
			Claims   map[string]any `json:"claims"`
			Expect   Admission      `json:"expect"`
		} `json:"cases"`
		Save []struct {
			Name   string `json:"name"`
			Rules  Rules  `json:"rules"`
			Expect string `json:"expect"`
		} `json:"save"`
	}
	load(t, "rules.json", &doc)
	if len(doc.Cases) == 0 || len(doc.Save) == 0 {
		t.Fatal("no cases")
	}
	for _, c := range doc.Cases {
		p, ok := doc.Providers[c.Provider]
		rs, ok2 := doc.RuleSets[c.Rules]
		if !ok || !ok2 {
			t.Fatalf("%s: unknown provider or rule set", c.Name)
		}
		if got := Admit(p, rs, c.Record == nil || *c.Record, c.Blocked, c.Claims); !reflect.DeepEqual(got, c.Expect) {
			t.Errorf("%s: got %+v, want %+v", c.Name, got, c.Expect)
		}
	}
	for _, c := range doc.Save {
		got := ValidateRules(c.Rules)
		if got == "" {
			got = "ok"
		}
		if got != c.Expect {
			t.Errorf("save, %s: got %s, want %s", c.Name, got, c.Expect)
		}
	}
	many := Rules{Items: make([]Rule, MaxRules+1)}
	if got := ValidateRules(many); got != "too_many_rules" {
		t.Errorf("%d rules: got %q", len(many.Items), got)
	}
}
