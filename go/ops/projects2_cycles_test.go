package ops

import (
	"encoding/json"
	"fmt"
	"testing"
)

func cyclesBook(extra map[string]NoteIn) map[string]NoteIn {
	n := map[string]NoteIn{
		"Projetos/Web.md":   {Text: "# x\n", Meta: map[string]any{"lumi": "project", "title": "Web"}},
		"Projetos/Todos.md": {Text: "# x\n", Meta: map[string]any{"lumi": "project", "title": "Todos", "scope": "all"}},
	}
	for i := 1; i <= 6; i++ {
		st := "closed"
		switch i {
		case 5:
			st = "active"
		case 6:
			st = "planned"
		}
		n[fmt.Sprintf("C/S%d.md", i)] = NoteIn{Text: "# x\n", Meta: map[string]any{"lumi": "cycle", "title": fmt.Sprintf("S%d", i),
			"start": fmt.Sprintf("2026-%02d-01", i), "end": fmt.Sprintf("2026-%02d-14", i), "status": st}}
	}
	k := 0
	for c := 1; c <= 6; c++ {
		for j := 0; j < c; j++ {
			k++
			status, closed := "todo", ""
			if j%2 == 0 {
				status = "done"
				closed = fmt.Sprintf("2026-%02d-%02d", c, 5+j*3) // some after the end
			}
			m := map[string]any{"lumi": "issue", "key": fmt.Sprintf("W-%d", k), "title": "t", "type": "task", "status": status,
				"projects": []any{"[[Web]]"}, "cycle": fmt.Sprintf("C/S%d.md", c)}
			if closed != "" {
				m["closed_at"] = closed
			}
			if j%3 != 0 {
				m["est"] = float64(j)
			}
			n[fmt.Sprintf("I/W-%d.md", k)] = NoteIn{Text: "# x\n", Meta: m}
		}
	}
	for p, v := range extra {
		n[p] = v
	}
	return n
}

func runMultiT(t *testing.T, op, args string, notes map[string]NoteIn) map[string]any {
	t.Helper()
	ctx := Ctx{Today: "2026-05-08", Projects: &ProjectsConfig{Model: 2, Prefix: "W", Seq: 100}}
	out, err := RunMulti(op, MultiIn{Notes: notes}, json.RawMessage(args), ctx)
	if err != nil {
		t.Fatalf("%s: %v", op, err)
	}
	b, _ := json.Marshal(out.Result)
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	return m
}

// The summary agrees with project.status: the current cycle's planned and
// done equal cycle.est / done_est, and each closed cycle's done equals the
// velocity points (SPEC-NAVEGACAO-PROJETOS §6.1).
func TestCycleSummary_InvariantsAgainstProjectStatus(t *testing.T) {
	notes := cyclesBook(nil)
	sum := runMultiT(t, "cycle.summary", `{"project":"Projetos/Web.md"}`, notes)
	st := runMultiT(t, "project.status", `{"project":"Projetos/Web.md","velocity":26}`, notes)
	byPath := map[string]map[string]any{}
	for _, c := range sum["cycles"].([]any) {
		r := c.(map[string]any)
		byPath[r["path"].(string)] = r
	}
	cur := st["cycle"].(map[string]any)
	r := byPath[cur["path"].(string)]
	if r["planned"] != cur["est"] || r["done"] != cur["done_est"] {
		t.Errorf("current cycle: summary %v/%v, status %v/%v", r["planned"], r["done"], cur["est"], cur["done_est"])
	}
	vel := st["velocity"].(map[string]any)["cycles"].([]any)
	if len(vel) != 4 {
		t.Fatalf("want 4 closed cycles in velocity, got %d", len(vel))
	}
	for _, v := range vel {
		vm := v.(map[string]any)
		if got := byPath[vm["cycle"].(string)]["done"]; got != vm["points"] {
			t.Errorf("%s: summary done %v, velocity %v", vm["cycle"], got, vm["points"])
		}
	}
}

// Restricted folders: the planner's input is the caller's visible notes,
// so a hidden issue moves planned, done and max_points only for an insider.
func TestCycleSummary_HiddenIssuesNeverCount(t *testing.T) {
	hidden := map[string]NoteIn{"RH/W-99.md": {Text: "# x\n", Meta: map[string]any{"lumi": "issue", "key": "W-99", "title": "h",
		"type": "task", "status": "todo", "projects": []any{"[[Web]]"}, "cycle": "C/S6.md", "est": 40.0}}}
	out := runMultiT(t, "cycle.summary", `{"project":"all"}`, cyclesBook(nil))
	in := runMultiT(t, "cycle.summary", `{"project":"all"}`, cyclesBook(hidden))
	if out["max_points"] == in["max_points"] {
		t.Fatalf("max_points should differ: outsider %v insider %v", out["max_points"], in["max_points"])
	}
	last := func(m map[string]any) any {
		cs := m["cycles"].([]any)
		return cs[len(cs)-1].(map[string]any)["planned"]
	}
	if last(out) == last(in) {
		t.Errorf("S6 planned should differ between views")
	}
	if out["total"] != in["total"] {
		t.Errorf("total counts cycles, not issues")
	}
}

// Every page carries the whole-set total and max_points, and the pages
// partition the ordered set.
func TestCycleSummary_PagesPartition(t *testing.T) {
	notes := cyclesBook(nil)
	whole := runMultiT(t, "cycle.summary", `{"project":"all"}`, notes)
	var seen []any
	after := ""
	for i := 0; i < 10; i++ {
		args := `{"project":"all","limit":4}`
		if after != "" {
			args = `{"project":"all","limit":4,"after":"` + after + `"}`
		}
		p := runMultiT(t, "cycle.summary", args, notes)
		if p["total"] != whole["total"] || p["max_points"] != whole["max_points"] {
			t.Fatalf("page %d: total/max_points not whole-set", i)
		}
		seen = append(seen, p["cycles"].([]any)...)
		if p["more"] != true {
			break
		}
		after = p["next"].(string)
	}
	a, _ := json.Marshal(seen)
	b, _ := json.Marshal(whole["cycles"])
	if string(a) != string(b) {
		t.Errorf("pages do not partition the set")
	}
}

func TestNaturalLess(t *testing.T) {
	for _, c := range [][2]string{{"S9", "S10"}, {"S2", "S10"}, {"a", "b"}, {"S09", "S10"}, {"S1", "S1a"}} {
		if !NaturalLess(c[0], c[1]) || NaturalLess(c[1], c[0]) {
			t.Errorf("%s < %s", c[0], c[1])
		}
	}
}
