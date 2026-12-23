package access

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func load(t *testing.T, name string, v any) {
	t.Helper()
	b, err := os.ReadFile("../../vectors/access/" + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatal(err)
	}
}

// TestResolveVectors runs vectors/access/resolve.json.
func TestResolveVectors(t *testing.T) {
	var doc struct {
		Worlds map[string]World `json:"worlds"`
		Cases  []struct {
			Name  string `json:"name"`
			World string `json:"world"`
			Input struct {
				User  string   `json:"user"`
				Agent *Agent   `json:"agent"`
				Paths []string `json:"paths"`
			} `json:"input"`
			Expect Result `json:"expect"`
		} `json:"cases"`
	}
	load(t, "resolve.json", &doc)
	if len(doc.Cases) < 30 {
		t.Fatalf("only %d cases", len(doc.Cases))
	}
	for _, c := range doc.Cases {
		w, ok := doc.Worlds[c.World]
		if !ok {
			t.Errorf("%s: unknown world %q", c.Name, c.World)
			continue
		}
		got := Resolve(w, c.Input.User, c.Input.Agent, c.Input.Paths)
		if !reflect.DeepEqual(got, c.Expect) {
			t.Errorf("%s:\n got  %+v\n want %+v", c.Name, got, c.Expect)
		}
	}
}

// TestTreeVectors runs vectors/access/tree.json.
func TestTreeVectors(t *testing.T) {
	var doc struct {
		Nodes []Node `json:"nodes"`
		Cases []struct {
			Name   string `json:"name"`
			Op     TreeOp `json:"op"`
			Expect struct {
				Depths map[string]int `json:"depths"`
				Error  string         `json:"error"`
			} `json:"expect"`
		} `json:"cases"`
	}
	load(t, "tree.json", &doc)
	for _, c := range doc.Cases {
		depths, errCode := ApplyTree(doc.Nodes, c.Op)
		if errCode != c.Expect.Error || !reflect.DeepEqual(depths, c.Expect.Depths) {
			t.Errorf("%s: got %v %q, want %v %q", c.Name, depths, errCode, c.Expect.Depths, c.Expect.Error)
		}
	}
}

// TestGrantVectors runs vectors/access/grants.json.
func TestGrantVectors(t *testing.T) {
	var doc struct {
		Worlds map[string]World `json:"worlds"`
		Cases  []struct {
			Name   string      `json:"name"`
			World  string      `json:"world"`
			Actor  string      `json:"actor"`
			Grant  GrantAction `json:"grant"`
			Expect string      `json:"expect"`
		} `json:"cases"`
	}
	load(t, "grants.json", &doc)
	for _, c := range doc.Cases {
		if got := AuthorizeGrant(doc.Worlds[c.World], c.Actor, c.Grant); got != c.Expect {
			t.Errorf("%s: got %q, want %q", c.Name, got, c.Expect)
		}
	}
}

// A corrupt tree (a parent loop) must not hang the resolver.
func TestCorruptTreeTerminates(t *testing.T) {
	a, b := "a", "b"
	w := World{
		Org:    map[string]string{"u": "member"},
		Groups: []Group{{ID: "a", Parent: &b, Members: map[string]string{"u": "member"}}, {ID: "b", Parent: &a}},
		Roles:  map[string][]string{"Viewer": {"note.read"}},
		Book:   Book{Kind: "standard", Owner: "o"},
		Grants: []Grant{{Subject: "group:c", Role: "Viewer"}},
	}
	if r := Resolve(w, "u", nil, nil); r.Level != "none" {
		t.Fatalf("got %+v", r)
	}
}

func TestHasCovers(t *testing.T) {
	if !Has([]string{"note.*"}, "note.read") || Has([]string{"note.*"}, "note") || Has([]string{"note.*"}, "members.manage") {
		t.Error("Has wildcard")
	}
	if !Covers([]string{"*"}, []string{"note.read", "members.manage"}) || Covers([]string{"note.read"}, []string{"note.edit"}) {
		t.Error("Covers")
	}
}

// TestTenancyVectors runs vectors/access/tenancy.json (§22).
func TestTenancyVectors(t *testing.T) {
	var doc struct {
		Worlds map[string]Server `json:"worlds"`
		Cases  []struct {
			Name  string `json:"name"`
			World string `json:"world"`
			Query struct {
				Op, Book, Subject, Org, User, Home, Slug string
			} `json:"query"`
			Expect any `json:"expect"`
		} `json:"cases"`
	}
	load(t, "tenancy.json", &doc)
	for _, c := range doc.Cases {
		s, q := doc.Worlds[c.World], c.Query
		var got any
		switch q.Op {
		case "subject":
			got = s.Subject(q.Book, q.Subject)
		case "org_grant":
			got = s.OrgGrantApplies(q.Org, q.User)
		case "grant_access":
			got = s.GrantAccess(q.Book, q.User)
		case "caller_org":
			got = s.CallerOrg(q.User)
		case "create_org":
			got = s.CreateOrg()
		case "admin_sees":
			got = s.AdminSees(q.Org, q.User, q.Book)
		case "remote_group":
			got = s.RemoteGroup(q.Home, q.Slug, q.User)
		}
		if got != c.Expect {
			t.Errorf("%s: got %v, want %v", c.Name, got, c.Expect)
		}
	}
}
