package ops

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"
)

// The projects v2 vectors (vectors/projects2, SPEC-PROJECTS-V2 §10) are
// replayed here against the reference planners. The files are produced by
// cmd/genprojects2, which checks them against hand-written expectations.

const projects2Dir = "../../vectors/projects2"

func p2load(t *testing.T, name string, v any) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(projects2Dir, name))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

func p2norm(v any) any {
	b, _ := json.Marshal(v)
	var out any
	_ = json.Unmarshal(b, &out)
	return out
}

func p2eq(a, b any) bool { return reflect.DeepEqual(p2norm(a), p2norm(b)) }

type p2Between struct {
	Name   string  `json:"name"`
	A      string  `json:"a"`
	B      string  `json:"b"`
	Key    string  `json:"key"`
	Expect *string `json:"expect"`
}

func TestProjects2Rank(t *testing.T) {
	var d struct {
		Valid []struct {
			Rank   string `json:"rank"`
			Expect bool   `json:"expect"`
		} `json:"valid"`
		Between []p2Between `json:"between"`
		Growth  []struct {
			Name, Pattern, Lo, Hi, Final string
			Inserts                      int
			MaxLen                       int `json:"max_len"`
			Longest                      int
		} `json:"growth"`
		Respace []struct {
			Name   string    `json:"name"`
			Count  int       `json:"count"`
			Lo     string    `json:"lo"`
			Hi     string    `json:"hi"`
			Expect *[]string `json:"expect"`
		} `json:"respace"`
		Keys []struct {
			A, B   string
			Expect int
		} `json:"keys"`
		Order []struct {
			Name   string    `json:"name"`
			Rows   []RankRow `json:"rows"`
			Expect []string  `json:"expect"`
		} `json:"order"`
		Rerank []struct {
			Name   string         `json:"name"`
			Rows   []RankRow      `json:"rows"`
			Start  int            `json:"start"`
			Limit  int            `json:"limit"`
			Expect []RerankWindow `json:"expect"`
		} `json:"rerank"`
	}
	p2load(t, "rank.json", &d)
	for _, c := range d.Valid {
		if ValidRank(c.Rank) != c.Expect {
			t.Errorf("ValidRank(%q) = %v", c.Rank, !c.Expect)
		}
	}
	for _, c := range d.Between {
		got, err := RankBetween(c.A, c.B, c.Key)
		if c.Expect == nil {
			if err == nil {
				t.Errorf("between %s: want an error, got %q", c.Name, got)
			}
			continue
		}
		if err != nil || got != *c.Expect {
			t.Errorf("between %s: got %q %v, want %q", c.Name, got, err, *c.Expect)
		}
	}
	for _, g := range d.Growth {
		a, b, final, longest := g.Lo, g.Hi, "", 0
		for i := 0; i < g.Inserts; i++ {
			x, err := RankBetween(a, b, "k"+itoaP2(i))
			if err != nil {
				t.Fatalf("growth %s: %v", g.Name, err)
			}
			final = x
			if len(x) > longest {
				longest = len(x)
			}
			switch g.Pattern {
			case "after":
				a = x
			case "before":
				b = x
			default:
				if i%2 == 0 {
					a = x
				} else {
					b = x
				}
			}
		}
		if final != g.Final || longest != g.Longest || longest > g.MaxLen {
			t.Errorf("growth %s: %q (%d)", g.Name, final, longest)
		}
	}
	for _, c := range d.Respace {
		got, ok := RankRespace(c.Count, c.Lo, c.Hi)
		if c.Expect == nil {
			if ok {
				t.Errorf("respace %s: want no fit", c.Name)
			}
			continue
		}
		if !ok || (len(got)+len(*c.Expect) > 0 && !p2eq(got, *c.Expect)) {
			t.Errorf("respace %s: %v", c.Name, got)
		}
	}
	for _, c := range d.Keys {
		if got := CompareKeys(c.A, c.B); got != c.Expect {
			t.Errorf("CompareKeys(%s,%s) = %d", c.A, c.B, got)
		}
	}
	for _, c := range d.Order {
		rows := append([]RankRow(nil), c.Rows...)
		SortRankRows(rows)
		var got []string
		for _, r := range rows {
			got = append(got, r.Path)
		}
		if !reflect.DeepEqual(got, c.Expect) {
			t.Errorf("order %s: %v", c.Name, got)
		}
	}
	for _, c := range d.Rerank {
		got := RerankPlan(c.Rows, c.Start, c.Limit)
		if len(got) == 0 {
			got = []RerankWindow{}
		}
		if !p2eq(got, c.Expect) {
			t.Errorf("rerank %s: %v", c.Name, p2norm(got))
		}
	}
}

func itoaP2(i int) string { return strconv.Itoa(i) }

func p2Ctx(t *testing.T, raw any) Ctx {
	t.Helper()
	var c Ctx
	if raw != nil {
		b, _ := json.Marshal(raw)
		if err := json.Unmarshal(b, &c); err != nil {
			t.Fatal(err)
		}
	}
	return c
}

func p2Book(base map[string]NoteIn, notes map[string]NoteIn, remove []string, useBase bool) map[string]NoteIn {
	if !useBase {
		return notes
	}
	out := map[string]NoteIn{}
	for k, v := range base {
		out[k] = v
	}
	for _, k := range remove {
		delete(out, k)
	}
	for k, v := range notes {
		out[k] = v
	}
	return out
}

func TestProjects2Refs(t *testing.T) {
	var d struct {
		Notes map[string]NoteIn `json:"notes"`
		Cases []struct {
			Name, Kind, From, Ref string
			Expect                Ref
		} `json:"cases"`
	}
	p2load(t, "refs.json", &d)
	for _, c := range d.Cases {
		got, err := ResolveRefInBook(c.Kind, c.From, c.Ref, d.Notes, Ctx{Projects: &ProjectsConfig{Model: 2}})
		if err != nil || got != c.Expect {
			t.Errorf("%s: %+v %v want %+v", c.Name, got, err, c.Expect)
		}
	}
}

func TestProjects2Query(t *testing.T) {
	var d struct {
		Today string            `json:"today"`
		Me    string            `json:"me"`
		Notes map[string]NoteIn `json:"notes"`
		Parse []struct {
			Name, Query string
			Expect      Query
		} `json:"parse"`
		Match []struct {
			Name, Query string
			Expect      []string
		} `json:"match"`
	}
	p2load(t, "query.json", &d)
	for _, c := range d.Parse {
		if got := ParseQuery(c.Query); !p2eq(got, c.Expect) {
			t.Errorf("parse %s: %v", c.Name, p2norm(got))
		}
	}
	ctx := Ctx{Today: d.Today, Me: d.Me, Projects: &ProjectsConfig{Model: 2, Prefix: "LUMI"}}
	for _, c := range d.Match {
		raw, _ := json.Marshal(map[string]any{"query": c.Query, "limit": 1000})
		out, err := RunMulti("issue.list", MultiIn{Notes: d.Notes}, raw, ctx)
		if err != nil {
			t.Errorf("match %s: %v", c.Name, err)
			continue
		}
		got := []string{}
		for _, r := range out.Result.(map[string]any)["rows"].([]map[string]any) {
			got = append(got, r["key"].(string))
		}
		if !reflect.DeepEqual(got, c.Expect) {
			t.Errorf("match %s: %v want %v", c.Name, got, c.Expect)
		}
	}
}

func TestProjects2Capture(t *testing.T) {
	var d struct {
		Cases []struct {
			Name, Line string
			Types      []IssueType
			Labels     []IssueLabel `json:"labels_registry"`
			Expect     Capture
		} `json:"cases"`
	}
	p2load(t, "capture.json", &d)
	for _, c := range d.Cases {
		if got := ParseCaptureLabels(c.Line, c.Types, c.Labels); !p2eq(got, c.Expect) {
			t.Errorf("%s: %v", c.Name, p2norm(got))
		}
	}
}

func TestProjects2Tree(t *testing.T) {
	var d struct {
		Today string `json:"today"`
		Cases []struct {
			Name   string            `json:"name"`
			Notes  map[string]NoteIn `json:"notes"`
			Query  string            `json:"query"`
			Expect []map[string]any  `json:"expect"`
		} `json:"cases"`
	}
	p2load(t, "tree.json", &d)
	ctx := Ctx{Today: d.Today, Me: "vinizap", Projects: &ProjectsConfig{Model: 2, Prefix: "LUMI"}}
	for _, c := range d.Cases {
		raw, _ := json.Marshal(map[string]any{"query": c.Query, "tree": true, "limit": 1000})
		out, err := RunMulti("issue.list", MultiIn{Notes: c.Notes}, raw, ctx)
		if err != nil {
			t.Errorf("%s: %v", c.Name, err)
			continue
		}
		var got []map[string]any
		for _, r := range out.Result.(map[string]any)["rows"].([]map[string]any) {
			row := map[string]any{"key": r["key"], "depth": r["depth"]}
			for _, k := range []string{"ghost", "broken_parent", "broken", "rollup"} {
				if v, ok := r[k]; ok {
					if b, isBool := v.(bool); isBool && !b {
						continue
					}
					row[k] = v
				}
			}
			got = append(got, row)
		}
		if !p2eq(got, c.Expect) {
			t.Errorf("%s:\n got  %v\n want %v", c.Name, p2norm(got), p2norm(c.Expect))
		}
	}
}

func TestProjects2Registry(t *testing.T) {
	var d struct {
		Statuses []struct {
			Name   string        `json:"name"`
			List   []IssueStatus `json:"list"`
			Expect bool          `json:"expect"`
		} `json:"statuses"`
		Types []struct {
			Name   string      `json:"name"`
			List   []IssueType `json:"list"`
			Expect bool        `json:"expect"`
		} `json:"types"`
		Reads []struct {
			Name     string         `json:"name"`
			Statuses []IssueStatus  `json:"statuses"`
			Types    []IssueType    `json:"types"`
			Kind     string         `json:"kind"`
			Value    string         `json:"value"`
			Expect   map[string]any `json:"expect"`
		} `json:"reads"`
		InUse []struct {
			Name    string         `json:"name"`
			Values  []string       `json:"values"`
			Removed []string       `json:"removed"`
			Expect  map[string]int `json:"expect"`
		} `json:"in_use"`
		Labels []struct {
			Name   string       `json:"name"`
			List   []IssueLabel `json:"list"`
			Expect bool         `json:"expect"`
		} `json:"labels"`
	}
	p2load(t, "registry.json", &d)
	for _, c := range d.Labels {
		if (ValidateIssueLabels(c.List) == "") != c.Expect {
			t.Errorf("labels %s", c.Name)
		}
	}
	for _, c := range d.Statuses {
		if (ValidateIssueStatuses(c.List) == "") != c.Expect {
			t.Errorf("statuses %s", c.Name)
		}
	}
	for _, c := range d.Types {
		if (ValidateIssueTypes(c.List) == "") != c.Expect {
			t.Errorf("types %s", c.Name)
		}
	}
	for _, c := range d.Reads {
		reg, msg := NewIssueRegistry(c.Statuses, c.Types)
		if reg == nil {
			t.Errorf("reads %s: %s", c.Name, msg)
			continue
		}
		got := map[string]any{}
		if c.Kind == "status" {
			cat, known := reg.Category(c.Value)
			got["category"], got["known"] = cat, known
			if s, ok := reg.Status(c.Value); ok {
				got["id"] = s.ID
			}
		} else {
			lv, known := reg.Level(c.Value)
			got["level"], got["known"] = lv, known
			if ty, ok := reg.Type(c.Value); ok {
				got["id"] = ty.ID
			}
		}
		if !p2eq(got, c.Expect) {
			t.Errorf("reads %s: %v", c.Name, got)
		}
	}
	for _, c := range d.InUse {
		if got := RegistryInUse(c.Values, c.Removed); !p2eq(got, c.Expect) {
			t.Errorf("in_use %s: %v", c.Name, got)
		}
	}
}

type p2Case struct {
	Name   string            `json:"name"`
	Op     string            `json:"op"`
	Ctx    any               `json:"ctx"`
	Args   json.RawMessage   `json:"args"`
	Base   string            `json:"base"`
	Notes  map[string]NoteIn `json:"notes"`
	Remove []string          `json:"remove"`
	Paths  []string          `json:"paths"`
	Expect struct {
		Error  *struct{ Code string } `json:"error"`
		Steps  []Step                 `json:"steps"`
		Result any                    `json:"result"`
		Rerun  bool                   `json:"rerun"`
		Absent []string               `json:"absent"`
	} `json:"expect"`
}

func p2Replay(t *testing.T, c p2Case, base map[string]NoteIn) {
	t.Helper()
	notes := p2Book(base, c.Notes, c.Remove, c.Base == "fixture")
	ctx := p2Ctx(t, c.Ctx)
	out, err := RunMulti(c.Op, MultiIn{Notes: notes, Paths: c.Paths}, c.Args, ctx)
	if c.Expect.Error != nil {
		if err == nil || err.Code != c.Expect.Error.Code {
			t.Fatalf("want error %s, got %v", c.Expect.Error.Code, err)
		}
		return
	}
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if len(out.Steps) == 0 && len(c.Expect.Steps) == 0 {
		out.Steps, c.Expect.Steps = nil, nil
	}
	if !p2eq(out.Steps, c.Expect.Steps) {
		t.Fatalf("steps differ:\n got  %v\n want %v", p2norm(out.Steps), p2norm(c.Expect.Steps))
	}
	if !p2eq(out.Result, c.Expect.Result) {
		t.Fatalf("result differs:\n got  %v\n want %v", p2norm(out.Result), p2norm(c.Expect.Result))
	}
	after, aerr := ApplyMultiOutput(notes, out)
	if aerr != nil {
		t.Fatal(aerr)
	}
	for _, p := range c.Expect.Absent {
		if _, ok := after[p]; ok {
			t.Errorf("%s should not exist", p)
		}
	}
	back, rerr := RevertMultiOutput(after, out)
	if rerr != nil || !p2eq(back, notes) {
		t.Errorf("the inverse does not restore the input (%v)", rerr)
	}
	if c.Expect.Rerun {
		again, err := RunMulti(c.Op, MultiIn{Notes: after, Paths: c.Paths}, c.Args, ctx)
		if err != nil || len(again.Steps) != 0 {
			t.Errorf("a re-run is not a no-op (%v)", err)
		}
	}
}

func TestProjects2Ops(t *testing.T) {
	var d struct {
		Fixture map[string]NoteIn `json:"fixture"`
		Cases   []p2Case          `json:"cases"`
	}
	p2load(t, "ops.json", &d)
	for _, c := range d.Cases {
		c := c
		t.Run(c.Name, func(t *testing.T) { p2Replay(t, c, d.Fixture) })
	}
}

func TestProjects2Migrate(t *testing.T) {
	var d struct {
		Cases []p2Case `json:"cases"`
	}
	p2load(t, "migrate.json", &d)
	for _, c := range d.Cases {
		c := c
		t.Run(c.Name, func(t *testing.T) { p2Replay(t, c, nil) })
	}
}

func TestProjects2Concurrency(t *testing.T) {
	var d struct {
		Cases []struct {
			Name  string            `json:"name"`
			Mode  string            `json:"mode"`
			Notes map[string]NoteIn `json:"notes"`
			A, B  struct {
				Op   string          `json:"op"`
				Args json.RawMessage `json:"args"`
			}
			Expect map[string]map[string]any `json:"expect"`
		} `json:"cases"`
	}
	p2load(t, "concurrency.json", &d)
	ctx := Ctx{Today: "2026-12-08", Me: "vinizap", Projects: &ProjectsConfig{Model: 2, Prefix: "LUMI", Seq: 46}}
	for _, c := range d.Cases {
		plan := func(notes map[string]NoteIn, op string, args json.RawMessage) *MultiOutput {
			out, err := RunMulti(op, MultiIn{Notes: notes}, args, ctx)
			if err != nil {
				t.Fatalf("%s: %v", c.Name, err)
			}
			return out
		}
		var got map[string]NoteIn
		if c.Mode == "lww" {
			ra, rb := plan(c.Notes, c.A.Op, c.A.Args), plan(c.Notes, c.B.Op, c.B.Args)
			x, _ := ApplyMultiOutput(c.Notes, ra)
			got, _ = ApplyMultiOutput(x, rb)
		} else {
			x, _ := ApplyMultiOutput(c.Notes, plan(c.Notes, c.A.Op, c.A.Args))
			got, _ = ApplyMultiOutput(x, plan(x, c.B.Op, c.B.Args))
		}
		for p, want := range c.Expect {
			meta := NoteMetaOf(got[p], false)
			for k, wv := range want {
				gv, has := meta[k]
				if wv == nil && has {
					t.Errorf("%s: %s.%s should be absent", c.Name, p, k)
				} else if wv != nil && !p2eq(gv, wv) {
					t.Errorf("%s: %s.%s = %v want %v", c.Name, p, k, p2norm(gv), p2norm(wv))
				}
			}
		}
	}
	if len(d.Cases) == 0 {
		t.Fatal("no cases")
	}
}

// projects2Covered is the ops the projects2 vectors exercise.
func projects2Covered(t *testing.T) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	for _, f := range []string{"ops.json", "migrate.json", "rules.json", "adopt.json", "relocate.json"} {
		var d struct {
			Cases []struct{ Op string } `json:"cases"`
		}
		p2load(t, f, &d)
		for _, c := range d.Cases {
			out[c.Op] = true
		}
	}
	return out
}

func TestProjects2Shard(t *testing.T) {
	var d struct {
		Shard []struct {
			Name, Instant, TZ, Root, Expect string
			Invalid                         bool
		} `json:"shard"`
		Zones []struct {
			TZ     string `json:"tz"`
			Expect bool   `json:"expect"`
		} `json:"zones"`
		Patterns []struct {
			Name, Pattern, Project, Instant, TZ string
			Folder                              string `json:"templates_folder"`
			Expect                              string
			Valid                               bool
		} `json:"patterns"`
	}
	p2load(t, "shard.json", &d)
	for _, c := range d.Shard {
		root := c.Root
		if root == "" {
			root = "Issues"
		}
		got, ok := ShardFolder(root, c.Instant, c.TZ)
		if c.Invalid {
			if ok {
				t.Errorf("%s: want no instant, got %s", c.Name, got)
			}
			continue
		}
		if !ok || got != c.Expect {
			t.Errorf("%s: got %q (%v) want %q", c.Name, got, ok, c.Expect)
		}
	}
	for _, z := range d.Zones {
		if ValidTimezone(z.TZ) != z.Expect {
			t.Errorf("zone %q", z.TZ)
		}
	}
	for _, c := range d.Patterns {
		got, ok := RenderFolderPattern(c.Pattern, c.Project, c.Instant, c.TZ, c.Folder)
		if ok != c.Valid || got != c.Expect {
			t.Errorf("pattern %s: got %q (%v) want %q (%v)", c.Name, got, ok, c.Expect, c.Valid)
		}
	}
	if len(d.Shard) < 20 {
		t.Fatal("too few shard cases")
	}
}

func p2OpsFile(t *testing.T, name string) {
	t.Helper()
	var d struct {
		Fixture map[string]NoteIn `json:"fixture"`
		Cases   []p2Case          `json:"cases"`
	}
	p2load(t, name, &d)
	if len(d.Cases) == 0 {
		t.Fatal("no cases")
	}
	for _, c := range d.Cases {
		c := c
		t.Run(c.Name, func(t *testing.T) { p2Replay(t, c, d.Fixture) })
	}
}

func TestProjects2Rules(t *testing.T)    { p2OpsFile(t, "rules.json") }
func TestProjects2Adopt(t *testing.T)    { p2OpsFile(t, "adopt.json") }
func TestProjects2Relocate(t *testing.T) { p2OpsFile(t, "relocate.json") }

func TestProjects2Index(t *testing.T) {
	var d struct {
		Cases []struct {
			Name   string      `json:"name"`
			Notes  []IndexNote `json:"notes"`
			Since  int         `json:"since"`
			Head   int         `json:"head"`
			Floor  int         `json:"tombstone_floor"`
			Limit  int         `json:"limit"`
			Expect IndexDelta  `json:"expect"`
		} `json:"cases"`
	}
	p2load(t, "index.json", &d)
	for _, c := range d.Cases {
		if got := ComputeIndexDelta(c.Notes, c.Since, c.Head, c.Floor, c.Limit); !p2eq(got, c.Expect) {
			t.Errorf("%s: got %v want %v", c.Name, p2norm(got), p2norm(c.Expect))
		}
	}
	if len(d.Cases) == 0 {
		t.Fatal("no cases")
	}
}

// refpaths.json (owner decision 2026-12-08, SPEC-PROJECTS-V2 §3.4):
// references written as book-relative paths. Hand-written, replayed here.
type p2RefPathCase struct {
	p2Case
	DryRun       bool              `json:"dry_run"`
	NotesReplace map[string]NoteIn `json:"notes_replace"`
}

func TestProjects2RefPaths(t *testing.T) {
	var d struct {
		Status  string            `json:"status"`
		Fixture map[string]NoteIn `json:"fixture"`
		Parse   []struct {
			Name, Kind, From, Ref string
			Refs                  []string
			Expect                struct {
				State, Path string
				Same        bool
			}
		} `json:"parse"`
		Write, Rename, Migrate []json.RawMessage
	}
	p2load(t, "refpaths.json", &d)
	if d.Status != "active" {
		t.Fatalf("refpaths.json status %q", d.Status)
	}
	ctx := Ctx{Projects: &ProjectsConfig{Model: 2}}
	for _, c := range d.Parse {
		refs := c.Refs
		if c.Ref != "" {
			refs = append(refs, c.Ref)
		}
		for _, r := range refs {
			got, err := ResolveRefInBook(c.Kind, c.From, r, d.Fixture, ctx)
			if err != nil || got.State != c.Expect.State || got.Path != c.Expect.Path {
				t.Errorf("parse %s (%s): %+v %v", c.Name, r, got, err)
			}
		}
	}
	all := append(append(append([]json.RawMessage{}, d.Write...), d.Rename...), d.Migrate...)
	if len(d.Parse) == 0 || len(all) == 0 {
		t.Fatal("no cases")
	}
	for _, raw := range all {
		var c p2RefPathCase
		if err := json.Unmarshal(raw, &c); err != nil {
			t.Fatal(err)
		}
		var ex struct {
			Expect struct {
				Output  *string           `json:"output"`
				Outputs map[string]string `json:"outputs"`
			} `json:"expect"`
		}
		_ = json.Unmarshal(raw, &ex)
		t.Run(c.Name, func(t *testing.T) {
			if c.NotesReplace != nil {
				c.Base, c.Notes = "", c.NotesReplace
			}
			if c.DryRun {
				var a map[string]any
				_ = json.Unmarshal(c.Args, &a)
				a["dry_run"] = true
				c.Args, _ = json.Marshal(a)
			}
			p2Replay(t, c.p2Case, d.Fixture)
			if ex.Expect.Output == nil && ex.Expect.Outputs == nil {
				return
			}
			notes := p2Book(d.Fixture, c.Notes, c.Remove, c.Base == "fixture")
			out, err := RunMulti(c.Op, MultiIn{Notes: notes}, c.Args, p2Ctx(t, c.Ctx))
			if err != nil {
				t.Fatal(err)
			}
			after, aerr := ApplyMultiOutput(notes, out)
			if aerr != nil {
				t.Fatal(aerr)
			}
			if ex.Expect.Output != nil {
				if len(out.Steps) != 1 || after[out.Steps[0].Note].Text != *ex.Expect.Output {
					t.Errorf("output differs: %q", after[out.Steps[0].Note].Text)
				}
			}
			for p, want := range ex.Expect.Outputs {
				if after[p].Text != want {
					t.Errorf("output of %s differs: %q", p, after[p].Text)
				}
			}
		})
	}
}
