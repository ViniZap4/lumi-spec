package main

// Registry 1.13.0 (SPEC-NAVEGACAO-PROJETOS §6.1, SPEC-PROJECTS-V2 §3.3):
// cycle.summary, cycle.report, `carried` on cycle.close, and cycle.plan
// refusing a closed cycle.

import (
	"fmt"

	"github.com/ViniZap4/lumi-spec/go/ops"
)

func cyc(title, start, end, status string, extra M) ops.NoteIn {
	m := M{"lumi": "cycle", "title": title, "status": status}
	if start != "" {
		m["start"] = start
	}
	if end != "" {
		m["end"] = end
	}
	return N(merge(m, extra))
}

func row(path, title, start, end, status string, planned, done, issues, doneIssues, carriedOut float64) M {
	r := M{"path": path, "title": title, "status": status, "planned": planned, "done": done,
		"issues": issues, "done_issues": doneIssues, "carried_out": carriedOut}
	if start != "" {
		r["start"] = start
	}
	if end != "" {
		r["end"] = end
	}
	return r
}

// pagedBook: five weekly cycles S1..S5 and one project.
func pagedBook() map[string]ops.NoteIn {
	n := map[string]ops.NoteIn{"Projetos/Web.md": N(M{"lumi": "project", "title": "Web"})}
	spans := [][2]string{{"2026-12-01", "2026-12-07"}, {"2026-12-08", "2026-12-14"}, {"2026-12-15", "2026-12-21"},
		{"2026-12-22", "2026-12-28"}, {"2026-12-29", "2027-01-04"}}
	for i, sp := range spans {
		n[fmt.Sprintf("C/S%d.md", i+1)] = cyc(fmt.Sprintf("S%d", i+1), sp[0], sp[1], "planned", nil)
	}
	return n
}

func opsCases4() []OC {
	f := fx()
	c2 := m2()
	var cs []OC
	add := func(c ...OC) {
		for _, x := range c {
			if x.Steps == 0 && x.Err == "" && x.Meta == nil && x.Result == nil && !x.Rerun {
				x.Steps = -1
			}
			cs = append(cs, x)
		}
	}
	s4 := "Ciclos/2026-11 sem 4.md"
	s2 := "Ciclos/2026-12 sem 2.md"
	s3 := "Ciclos/2026-12 sem 3.md"
	fxRows := []any{
		row(s4, "2026-11 sem 4", "2026-11-30", "2026-12-06", "closed", 3, 3, 1, 1, 0),
		row(s2, "2026-12 sem 2", "2026-12-07", "2026-12-13", "active", 5, 0, 1, 0, 0),
		row(s3, "2026-12 sem 3", "2026-12-14", "2026-12-20", "planned", 0, 0, 0, 0, 0),
	}
	// ---- cycle.summary -----------------------------------------------------------
	add(
		OC{Name: "cycle.summary/empty-book", Op: "cycle.summary", Ctx: c2, Notes: map[string]ops.NoteIn{"Projetos/Web.md": N(M{"lumi": "project", "title": "Web"})},
			Args: `{"project":"all"}`, Steps: 0, Result: M{"project": "all", "cycles": []any{}, "total": 0.0, "max_points": 0.0, "more": false}},
		OC{Name: "cycle.summary/all-issues-in-ruler-order", Op: "cycle.summary", Ctx: c2, Notes: f, Args: `{"project":"all"}`, Steps: 0,
			Result: M{"project": "all", "cycles": fxRows, "total": 3.0, "max_points": 5.0, "more": false}},
		OC{Name: "cycle.summary/a-project-lists-every-cycle-with-its-own-points", Op: "cycle.summary", Ctx: c2, Notes: f, Args: `{"project":"Projetos/Server.md"}`, Steps: 0,
			Result: M{"project": "Projetos/Server.md", "total": 3.0, "max_points": 5.0, "cycles": []any{
				row(s4, "2026-11 sem 4", "2026-11-30", "2026-12-06", "closed", 0, 0, 0, 0, 0),
				row(s2, "2026-12 sem 2", "2026-12-07", "2026-12-13", "active", 5, 0, 1, 0, 0),
				row(s3, "2026-12 sem 3", "2026-12-14", "2026-12-20", "planned", 0, 0, 0, 0, 0)}}},
		OC{Name: "cycle.summary/undated-last-and-natural-order", Op: "cycle.summary", Ctx: c2, Args: `{"project":"all"}`, Steps: 0,
			Notes: map[string]ops.NoteIn{
				"C/S10.md": cyc("S10", "2026-12-01", "2026-12-07", "planned", nil),
				"C/S9.md":  cyc("S9", "2026-12-01", "2026-12-07", "planned", nil),
				"C/S2.md":  cyc("S2", "", "", "planned", nil),
				"C/S1.md":  cyc("S1", "2026-11-01", "2026-11-07", "weird", nil)},
			Result: M{"total": 4.0, "cycles": []any{
				row("C/S1.md", "S1", "2026-11-01", "2026-11-07", "planned", 0, 0, 0, 0, 0),
				row("C/S9.md", "S9", "2026-12-01", "2026-12-07", "planned", 0, 0, 0, 0, 0),
				row("C/S10.md", "S10", "2026-12-01", "2026-12-07", "planned", 0, 0, 0, 0, 0),
				row("C/S2.md", "S2", "", "", "planned", 0, 0, 0, 0, 0)}}},
		OC{Name: "cycle.summary/missing-est-counts-one-and-late-closes-are-not-velocity", Op: "cycle.summary", Ctx: c2, Args: `{"project":"all"}`, Steps: 0,
			Notes: with(f, map[string]ops.NoteIn{
				"Issues/LUMI-47 Sem estimativa.md": iss("LUMI-47", "Sem estimativa", "task", "done", L(wb), M{"rank": "P", "cycle": s4, "closed_at": "2026-12-02"}),
				"Issues/LUMI-48 Fechou tarde.md":   iss("LUMI-48", "Fechou tarde", "task", "done", L(wb), M{"rank": "Q", "cycle": s4, "closed_at": "2026-12-09", "est": 2.0})}),
			Result: M{"max_points": 6.0, "cycles": []any{
				row(s4, "2026-11 sem 4", "2026-11-30", "2026-12-06", "closed", 6, 4, 3, 3, 0),
				fxRows[1], fxRows[2]}}},
		OC{Name: "cycle.summary/carried-counts-in-the-plan-of-the-closed-cycle", Op: "cycle.summary", Ctx: c2, Args: `{"project":"all"}`, Steps: 0,
			Notes: with(f, map[string]ops.NoteIn{
				"Issues/LUMI-47 Levada.md": iss("LUMI-47", "Levada", "task", "todo", L(wb), M{"rank": "P", "cycle": s3, "carried": L(s4), "est": 4.0}),
				"Issues/LUMI-48 Legado.md": iss("LUMI-48", "Legado", "task", "backlog", L(wb), M{"rank": "Q", "carried": L("[[2026-11 sem 4]]")}),
				"Issues/LUMI-49 Quebra.md": iss("LUMI-49", "Quebra", "task", "todo", L(wb), M{"rank": "R", "cycle": "[[Não existe]]", "carried": L("Ciclos/Sumiu.md"), "est": 9.0})}),
			Result: M{"max_points": 8.0, "cycles": []any{
				row(s4, "2026-11 sem 4", "2026-11-30", "2026-12-06", "closed", 8, 3, 1, 1, 2),
				fxRows[1],
				row(s3, "2026-12 sem 3", "2026-12-14", "2026-12-20", "planned", 4, 0, 1, 0, 0)}}},
		OC{Name: "cycle.summary/goal-capacity-aliases", Op: "cycle.summary", Ctx: c2, Args: `{"project":"all"}`, Steps: 0,
			Notes: map[string]ops.NoteIn{"C/S1.md": cyc("S1", "2026-12-01", "2026-12-07", "active", M{"goal": "Sync estável", "capacity": 20.0, "aliases": L("Sprint 1")})},
			Result: M{"cycles": []any{M{"path": "C/S1.md", "title": "S1", "aliases": L("Sprint 1"), "start": "2026-12-01", "end": "2026-12-07", "status": "active",
				"goal": "Sync estável", "capacity": 20.0, "planned": 0.0, "done": 0.0, "issues": 0.0, "done_issues": 0.0, "carried_out": 0.0}}}},
		OC{Name: "cycle.summary/page-1", Op: "cycle.summary", Ctx: c2, Notes: pagedBook(), Args: `{"project":"Projetos/Web.md","limit":2}`, Steps: 0,
			Result: M{"total": 5.0, "more": true, "next": ops.EncodeCycleCursor(ops.CycleKey{Start: "2026-12-08", Name: "S2", Path: "C/S2.md"}),
				"cycles": []any{row("C/S1.md", "S1", "2026-12-01", "2026-12-07", "planned", 0, 0, 0, 0, 0), row("C/S2.md", "S2", "2026-12-08", "2026-12-14", "planned", 0, 0, 0, 0, 0)}}},
		OC{Name: "cycle.summary/last-page", Op: "cycle.summary", Ctx: c2, Notes: pagedBook(), Steps: 0,
			Args:   `{"project":"Projetos/Web.md","limit":2,"after":"` + ops.EncodeCycleCursor(ops.CycleKey{Start: "2026-12-22", Name: "S4", Path: "C/S4.md"}) + `"}`,
			Result: M{"total": 5.0, "more": false, "cycles": []any{row("C/S5.md", "S5", "2026-12-29", "2027-01-04", "planned", 0, 0, 0, 0, 0)}}},
		OC{Name: "cycle.summary/stale-cursor", Op: "cycle.summary", Ctx: c2, Notes: pagedBook(), Args: `{"project":"all","after":"%%%"}`, Err: ops.ErrInvalidArgs},
		OC{Name: "cycle.summary/needs-model-2", Op: "cycle.summary", Ctx: ops.Ctx{Today: "2026-12-08"}, Notes: f, Args: `{"project":"all"}`, Err: ops.ErrUnsupportedModel},
		// restricted folders: the executor hands over the caller's visible notes; the same book seen twice
		OC{Name: "cycle.summary/restricted-insider-sees-the-hidden-issue", Op: "cycle.summary", Ctx: c2, Args: `{"project":"all"}`, Steps: 0, Tags: []string{"restricted"},
			Notes:  with(f, map[string]ops.NoteIn{"RH/LUMI-50 Folha.md": iss("LUMI-50", "Folha", "task", "todo", L(wb), M{"rank": "S", "cycle": s3, "est": 8.0})}),
			Result: M{"max_points": 8.0, "total": 3.0, "cycles": []any{fxRows[0], fxRows[1], row(s3, "2026-12 sem 3", "2026-12-14", "2026-12-20", "planned", 8, 0, 1, 0, 0)}}},
		OC{Name: "cycle.summary/restricted-outsider-never-counts-it", Op: "cycle.summary", Ctx: c2, Args: `{"project":"all"}`, Steps: 0, Tags: []string{"restricted"},
			Notes: f, Result: M{"max_points": 5.0, "total": 3.0, "cycles": fxRows}},
		OC{Name: "cycle.summary/restricted-hidden-cycle-is-absent-and-its-references-broken", Op: "cycle.summary", Ctx: c2, Args: `{"project":"all"}`, Steps: 0, Tags: []string{"restricted"},
			Notes:  without(f, s4),
			Result: M{"total": 2.0, "max_points": 5.0, "cycles": []any{fxRows[1], fxRows[2]}}},
	)
	// ---- cycle.report ------------------------------------------------------------
	add(
		OC{Name: "cycle.report/active-cycle-burndown-with-future-nulls", Op: "cycle.report", Ctx: c2, Args: `{"cycle":"2026-12 sem 2","project":"all"}`, Steps: 0,
			Notes: with(f, map[string]ops.NoteIn{
				s2:                        cyc("2026-12 sem 2", "2026-12-07", "2026-12-13", "active", M{"capacity": 10.0}),
				"Issues/LUMI-47 Feita.md": iss("LUMI-47", "Feita", "task", "done", L(wb), M{"rank": "P", "cycle": s2, "closed_at": "2026-12-07", "est": 2.0, "assignee": "ana"})}),
			Result: M{"points": M{"planned": 7.0, "done": 2.0, "open": 5.0, "carried_out": 0.0}, "load": 0.7,
				"issues": M{"total": 2.0, "done": 1.0, "open": 1.0, "by_category": M{"active": 1.0, "done": 1.0}},
				"burndown": []any{
					M{"date": "2026-12-07", "remaining": 5.0, "ideal": 7.0}, M{"date": "2026-12-08", "remaining": 5.0, "ideal": 5.83},
					M{"date": "2026-12-09", "remaining": nil, "ideal": 4.67}, M{"date": "2026-12-10", "remaining": nil, "ideal": 3.5},
					M{"date": "2026-12-11", "remaining": nil, "ideal": 2.33}, M{"date": "2026-12-12", "remaining": nil, "ideal": 1.17},
					M{"date": "2026-12-13", "remaining": nil, "ideal": 0.0}},
				"by_assignee": []any{M{"assignee": "vinizap", "planned": 5.0, "done": 0.0}, M{"assignee": "ana", "planned": 2.0, "done": 2.0}}}},
		OC{Name: "cycle.report/closed-cycle-with-carried-and-no-capacity", Op: "cycle.report", Ctx: c2, Args: `{"cycle":"Ciclos/2026-11 sem 4.md","project":"Projetos/Web.md"}`, Steps: 0,
			Notes: with(f, map[string]ops.NoteIn{
				"Issues/LUMI-47 Levada.md": iss("LUMI-47", "Levada", "task", "todo", L(wb), M{"rank": "P", "cycle": s2, "carried": L(s4), "est": 4.0})}),
			Result: M{"points": M{"planned": 7.0, "done": 3.0, "open": 0.0, "carried_out": 1.0}, "load": nil,
				"by_assignee": []any{M{"assignee": nil, "planned": 7.0, "done": 3.0}}}},
		OC{Name: "cycle.report/long-cycle-is-sampled-weekly", Op: "cycle.report", Ctx: c2, Args: `{"cycle":"Longo","project":"all"}`, Steps: 0,
			Notes:  map[string]ops.NoteIn{"C/Longo.md": cyc("Longo", "2026-09-01", "2026-12-29", "active", nil)},
			Result: M{"step": 7.0}},
		OC{Name: "cycle.report/undated-has-no-burndown", Op: "cycle.report", Ctx: c2, Args: `{"cycle":"Sem data","project":"all"}`, Steps: 0,
			Notes:  map[string]ops.NoteIn{"C/Sem data.md": cyc("Sem data", "", "", "planned", nil)},
			Result: M{"burndown": []any{}, "cycle": M{"path": "C/Sem data.md", "title": "Sem data", "status": "planned"}}},
		OC{Name: "cycle.report/by-assignee-unassigned-last", Op: "cycle.report", Ctx: c2, Args: `{"cycle":"2026-12 sem 3","project":"all"}`, Steps: 0,
			Notes: with(f, map[string]ops.NoteIn{
				"Issues/LUMI-47 A.md": iss("LUMI-47", "A", "task", "todo", L(wb), M{"rank": "P", "cycle": s3, "est": 1.0}),
				"Issues/LUMI-48 B.md": iss("LUMI-48", "B", "task", "todo", L(wb), M{"rank": "Q", "cycle": s3, "est": 3.0, "assignee": "bia"}),
				"Issues/LUMI-49 C.md": iss("LUMI-49", "C", "task", "todo", L(wb), M{"rank": "R", "cycle": s3, "est": 3.0, "assignee": "ana"})}),
			Result: M{"by_assignee": []any{M{"assignee": "ana", "planned": 3.0, "done": 0.0}, M{"assignee": "bia", "planned": 3.0, "done": 0.0}, M{"assignee": nil, "planned": 1.0, "done": 0.0}}}},
		OC{Name: "cycle.report/missing-cycle", Op: "cycle.report", Ctx: c2, Notes: f, Args: `{"cycle":"Não existe","project":"all"}`, Err: ops.ErrNotFound},
	)
	// ---- cycle.close v2 and cycle.plan v2 -------------------------------------------
	reopened := with(f, map[string]ops.NoteIn{
		"Issues/LUMI-41 S3 Escopo de conta.md": iss("LUMI-41", "S3 Escopo de conta", "feature", "doing", L(wb), M{"rank": "F", "cycle": s2, "carried": L(s2), "est": 5.0})})
	full := with(f, map[string]ops.NoteIn{
		"Issues/LUMI-41 S3 Escopo de conta.md": iss("LUMI-41", "S3 Escopo de conta", "feature", "doing", L(wb), M{"rank": "F", "cycle": s2,
			"carried": L("C/1.md", "C/2.md", "C/3.md", "C/4.md", "C/5.md", "C/6.md", "C/7.md", "C/8.md")})})
	add(
		OC{Name: "cycle.close/carried-has-no-duplicate-on-a-re-close", Op: "cycle.close", Ctx: c2, Notes: reopened, Steps: 2, Rerun: true, Args: `{"cycle":"2026-12 sem 2"}`,
			Meta: map[string]M{i41: {"cycle": s3, "carried": L(s2)}}},
		OC{Name: "cycle.close/carried-keeps-the-last-8", Op: "cycle.close", Ctx: c2, Notes: full, Steps: 2, Args: `{"cycle":"2026-12 sem 2","carry":"backlog"}`,
			Meta: map[string]M{i41: {"cycle": nil, "carried": L("C/2.md", "C/3.md", "C/4.md", "C/5.md", "C/6.md", "C/7.md", "C/8.md", s2)}}},
		OC{Name: "cycle.plan/add-into-a-closed-cycle-is-refused", Op: "cycle.plan", Ctx: c2, Notes: f, Err: ops.ErrInvalidArgs, Args: `{"cycle":"2026-11 sem 4","issues":["LUMI-42"]}`},
		OC{Name: "cycle.plan/remove-from-a-closed-cycle-is-allowed", Op: "cycle.plan", Ctx: c2, Notes: f, Steps: 1, Args: `{"cycle":"2026-11 sem 4","issues":["LUMI-44"],"mode":"remove"}`,
			Meta: map[string]M{"Issues/LUMI-44 Tela de login.md": {"cycle": nil}}},
	)
	return cs
}
