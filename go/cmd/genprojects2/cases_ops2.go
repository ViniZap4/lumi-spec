package main

import "github.com/ViniZap4/lumi-spec/go/ops"

func longBook() map[string]ops.NoteIn {
	pj := L(wb)
	return map[string]ops.NoteIn{
		"Projetos/Web.md": N(M{"lumi": "project", "title": "Web"}),
		"I/A-1 a.md":      iss("A-1", "a", "task", "todo", pj, M{"rank": "C"}),
		"I/A-2 b.md":      iss("A-2", "b", "task", "todo", pj, M{"rank": "Ca1b2c3d4e5f6"}),
		"I/A-3 c.md":      iss("A-3", "c", "task", "todo", pj, M{"rank": "Ca1b2c3d4e5f7"}),
		"I/A-4 d.md":      iss("A-4", "d", "task", "todo", pj, M{"rank": "F"}),
		"I/A-5 e.md":      iss("A-5", "e", "task", "todo", pj, M{"rank": "Fa1b2c3d4e5f6"}),
	}
}

func opsCases2() []OC {
	f := fx()
	var cs []OC
	add := func(c ...OC) {
		for _, x := range c {
			if x.Steps == 0 && x.Err == "" && x.Meta == nil && x.Result == nil && !x.Rerun {
				x.Steps = -1
			}
			cs = append(cs, x)
		}
	}
	c2 := m2()
	// ---- issue.rerank / relink / remap ------------------------------------------
	add(
		OC{Name: "issue.rerank/respaces-the-long-runs-only", Op: "issue.rerank", Ctx: c2, Notes: longBook(), Steps: 3, Rerun: true,
			Meta:   map[string]M{"I/A-1 a.md": {"rank": "C"}, "I/A-2 b.md": {"rank": "D"}, "I/A-3 c.md": {"rank": "E"}, "I/A-4 d.md": {"rank": "F"}, "I/A-5 e.md": {"rank": "d"}},
			Result: M{"rewritten": 3.0}},
		OC{Name: "issue.rerank/nothing-long-writes-nothing", Op: "issue.rerank", Ctx: c2, Notes: f, Meta: map[string]M{}, Result: M{"rewritten": 0.0}},
		OC{Name: "issue.rerank/after-a-cursor", Op: "issue.rerank", Ctx: c2, Notes: longBook(), Args: `{"after":"I/A-3 c.md"}`, Steps: 1,
			Meta: map[string]M{"I/A-2 b.md": {"rank": "Ca1b2c3d4e5f6"}, "I/A-5 e.md": {"rank": "d"}}},
		OC{Name: "issue.rerank/needs-model-2", Op: "issue.rerank", Ctx: ops.Ctx{}, Notes: f, Err: ops.ErrUnsupportedModel},
	)
	stale := map[string]ops.NoteIn{
		"Projetos/Web.md":               N(M{"lumi": "project", "title": "Web"}),
		"Projetos/Apple.md":             N(M{"lumi": "project", "title": "Apple macOS"}),
		"Ciclos/Sem 3.md":               N(M{"lumi": "cycle", "title": "Sem 3"}),
		"Issues/LUMI-30 Novo título.md": iss("LUMI-30", "Novo título", "epic", "todo", L(wb), M{"rank": "C"}),
		"Issues/LUMI-41 X.md": iss("LUMI-41", "X", "feature", "todo", L("Apple macOS", wb), M{
			"rank": "F", "parent": "[[LUMI-30 Velho]]", "cycle": "sem 3"}),
		"Issues/LUMI-42 Y.md": iss("LUMI-42", "Y", "task", "todo", L(wb), M{"rank": "H", "parent": "[[LUMI-30 Novo título]]"}),
	}
	add(
		OC{Name: "issue.relink/rewrites-stale-references-to-paths", Op: "issue.relink", Ctx: c2, Notes: stale, Steps: 1, Rerun: true,
			Meta: map[string]M{"Issues/LUMI-41 X.md": {"parent": "Issues/LUMI-30 Novo título.md", "projects": L(apP, wb), "cycle": "Ciclos/Sem 3.md"},
				"Issues/LUMI-42 Y.md": {"parent": "[[LUMI-30 Novo título]]"}}, Result: M{"rewritten": 1.0}},
		OC{Name: "issue.relink/fresh-references-are-untouched", Op: "issue.relink", Ctx: c2, Notes: f, Meta: map[string]M{}, Result: M{"rewritten": 0.0}},
		OC{Name: "issue.relink/after-a-cursor-skips-earlier-notes", Op: "issue.relink", Ctx: c2, Notes: stale, Args: `{"after":"Issues/LUMI-41 X.md"}`, Meta: map[string]M{}, Result: M{"rewritten": 0.0}},
	)
	bl := with(f, map[string]ops.NoteIn{
		"Issues/LUMI-60 A.md": iss("LUMI-60", "A", "task", "bloqueado", L(wb), M{"rank": "P"}),
		"Issues/LUMI-61 B.md": iss("LUMI-61", "B", "story", "bloqueado", L(wb), M{"rank": "Q"}),
	})
	add(
		OC{Name: "issue.remap/status", Op: "issue.remap", Ctx: c2, Notes: bl, Args: `{"field":"status","from":"bloqueado","to":"doing"}`, Steps: 2, Rerun: true,
			Meta: map[string]M{"Issues/LUMI-60 A.md": {"status": "doing"}, "Issues/LUMI-61 B.md": {"status": "doing"}}, Result: M{"rewritten": 2.0}},
		OC{Name: "issue.remap/into-done-writes-closed_at", Op: "issue.remap", Ctx: c2, Notes: bl, Args: `{"field":"status","from":"bloqueado","to":"done"}`, Steps: 2,
			Meta: map[string]M{"Issues/LUMI-60 A.md": {"status": "done", "closed_at": "2026-12-08"}}},
		OC{Name: "issue.remap/type", Op: "issue.remap", Ctx: c2, Notes: bl, Args: `{"field":"type","from":"story","to":"feature"}`, Steps: 1, Rerun: true,
			Meta: map[string]M{"Issues/LUMI-61 B.md": {"type": "feature"}}},
		OC{Name: "issue.remap/unknown-target", Op: "issue.remap", Ctx: c2, Notes: bl, Args: `{"field":"status","from":"bloqueado","to":"nada"}`, Err: ops.ErrInvalidArgs},
		OC{Name: "issue.remap/nothing-uses-it", Op: "issue.remap", Ctx: c2, Notes: f, Args: `{"field":"status","from":"nada","to":"todo"}`, Meta: map[string]M{}},
	)
	// ---- lists and projects -----------------------------------------------------
	add(
		OC{Name: "issue.list/default-is-open-in-rank-order", Op: "issue.list", Ctx: c2, Notes: f, Result: M{"total": 7.0}},
		OC{Name: "issue.list/query-and-project", Op: "issue.list", Ctx: c2, Notes: f, Args: `{"project":"Web","query":"type:!epic"}`, Result: M{"total": 3.0}},
		OC{Name: "issue.list/pages", Op: "issue.list", Ctx: c2, Notes: f, Args: `{"limit":3}`, Result: M{"total": 7.0, "next": "3"}},
		OC{Name: "issue.list/last-page-has-no-next", Op: "issue.list", Ctx: c2, Notes: f, Args: `{"limit":3,"cursor":"6"}`, Result: M{"total": 7.0}},
		OC{Name: "issue.list/overview-is-every-issue", Op: "issue.list", Ctx: c2, Notes: f, Args: `{"project":"Visão geral","query":"status:all"}`, Result: M{"total": 8.0}},
		OC{Name: "issue.list/tree-adds-ghosts", Op: "issue.list", Ctx: c2, Notes: f, Args: `{"tree":true,"query":"status:done"}`, Result: M{"total": 3.0}},
		OC{Name: "issue.list/v1-argument", Op: "issue.list", Ctx: c2, Notes: f, Args: `{"project":"Web","open":true}`, Err: ops.ErrUnsupportedModel},
		OC{Name: "issue.list/bad-limit", Op: "issue.list", Ctx: c2, Notes: f, Args: `{"limit":5000}`, Err: ops.ErrInvalidArgs},
		OC{Name: "project.list/counts-and-order", Op: "project.list", Ctx: c2, Notes: f, Result: M{}},
		OC{Name: "project.status/web", Op: "project.status", Ctx: c2, Notes: f, Args: `{"project":"Web"}`, Result: M{
			"project": "Projetos/Web.md",
			"issues":  M{"total": 5.0, "open": 4.0, "backlog": 1.0, "active": 2.0, "done": 1.0},
			"by_type": M{"epic": 1.0, "feature": 1.0, "chore": 1.0, "bug": 1.0, "task": 1.0},
			"cycle":   M{"path": "Ciclos/2026-12 sem 2.md", "issues": 1.0, "done": 0.0, "est": 5.0, "percent": 0.0},
			"health":  "behind", "release": M{"path": "Releases/v0.3.0.md", "due": "2026-12-20", "issues": 1.0},
			"velocity":         M{"average": 3.0},
			"rerank_suggested": false}},
		OC{Name: "project.status/overview-adds-one-per-project", Op: "project.status", Ctx: c2, Notes: f, Args: `{"project":"all"}`, Result: M{
			"all": true, "issues": M{"total": 8.0, "open": 7.0, "backlog": 3.0, "active": 2.0, "done": 1.0}}},
		OC{Name: "project.status/rerank-is-suggested-for-a-rank-over-24", Op: "project.status", Ctx: c2, Args: `{"project":"Web"}`,
			Notes: with(longBook(), map[string]ops.NoteIn{"I/A-9 z.md": iss("A-9", "z", "task", "todo", L(wb), M{"rank": "Fa1b2c3d4e5f6a1b2c3d4e5f6"})}), Result: M{"rerank_suggested": true}},
		OC{Name: "roadmap.read/web", Op: "roadmap.read", Ctx: c2, Notes: f, Args: `{"project":"Web"}`, Result: M{
			"today": "2026-12-08", "project": "Projetos/Web.md", "span": M{"start": "2026-11-30", "end": "2026-12-20"}}},
		OC{Name: "roadmap.read/query-narrows-the-bars", Op: "roadmap.read", Ctx: c2, Notes: f, Args: `{"project":"Web","query":"type:chore"}`, Result: M{"span": M{"start": "2026-11-30"}}},
	)
	// ---- project.create / set ----------------------------------------------------
	add(
		OC{Name: "project.create/basic", Op: "project.create", Ctx: c2, Notes: f, Steps: 1, Args: `{"title":"Novo Projeto","owner":"@ana","color":"3","start":"2026-12-10","target":"2027-01-15","filter":"type:!epic"}`,
			Meta: map[string]M{"Projetos/Novo Projeto.md": {"lumi": "project", "title": "Novo Projeto", "status": "active", "owner": "ana", "color": "3", "start": "2026-12-10", "target": "2027-01-15", "filter": "type:!epic"}}},
		OC{Name: "project.create/exists", Op: "project.create", Ctx: c2, Notes: f, Err: ops.ErrConflict, Args: `{"title":"Web"}`},
		OC{Name: "project.create/v1-arguments", Op: "project.create", Ctx: c2, Notes: f, Err: ops.ErrUnsupportedModel, Args: `{"path":"proj/x","key":"XX","title":"X"}`},
		OC{Name: "project.create/bad-color", Op: "project.create", Ctx: c2, Notes: f, Err: ops.ErrInvalidArgs, Args: `{"title":"X","color":"Not A Tone"}`},
		OC{Name: "project.set/archive", Op: "project.set", Ctx: c2, Notes: f, Steps: 1, Rerun: true, Args: `{"project":"Web","field":"status","value":"archived"}`,
			Meta: map[string]M{"Projetos/Web.md": {"status": "archived"}}},
		OC{Name: "project.set/title-never-renames", Op: "project.set", Ctx: c2, Notes: f, Steps: 1, Args: `{"project":"Web","field":"title","value":"Web app"}`,
			Meta: map[string]M{"Projetos/Web.md": {"title": "Web app"}}, Absent: []string{}},
		OC{Name: "project.set/filter-and-unset", Op: "project.set", Ctx: c2, Notes: f, Steps: 1, Args: `{"project":"Web","field":"filter","value":"assignee:me"}`,
			Meta: map[string]M{"Projetos/Web.md": {"filter": "assignee:me"}}},
		OC{Name: "project.set/bad-status", Op: "project.set", Ctx: c2, Notes: f, Err: ops.ErrInvalidArgs, Args: `{"project":"Web","field":"status","value":"done"}`},
		OC{Name: "project.set/status-cannot-be-unset", Op: "project.set", Ctx: c2, Notes: f, Err: ops.ErrInvalidArgs, Args: `{"project":"Web","field":"status","value":null}`},
		OC{Name: "project.set/unknown-field", Op: "project.set", Ctx: c2, Notes: f, Err: ops.ErrInvalidArgs, Args: `{"project":"Web","field":"key","value":"X"}`},
	)
	// ---- cycles and releases -------------------------------------------------------
	add(
		OC{Name: "cycle.create/basic", Op: "cycle.create", Ctx: c2, Notes: f, Steps: 1, Args: `{"title":"2026-12 sem 4","start":"2026-12-21","end":"2026-12-27","goal":"Fechar S3","capacity":20}`,
			Meta: map[string]M{"Ciclos/2026-12 sem 4.md": {"lumi": "cycle", "title": "2026-12 sem 4", "start": "2026-12-21", "end": "2026-12-27", "status": "planned", "goal": "Fechar S3", "capacity": 20.0}}},
		OC{Name: "cycle.create/end-before-start", Op: "cycle.create", Ctx: c2, Notes: f, Err: ops.ErrInvalidArgs, Args: `{"title":"X","start":"2026-12-21","end":"2026-12-20"}`},
		OC{Name: "cycle.create/exists", Op: "cycle.create", Ctx: c2, Notes: f, Err: ops.ErrConflict, Args: `{"title":"2026-12 sem 2","start":"2026-12-07","end":"2026-12-13"}`},
		OC{Name: "cycle.set/status", Op: "cycle.set", Ctx: c2, Notes: f, Steps: 1, Rerun: true, Args: `{"cycle":"2026-12 sem 3","field":"status","value":"active"}`,
			Meta: map[string]M{"Ciclos/2026-12 sem 3.md": {"status": "active"}}},
		OC{Name: "cycle.set/end-before-start", Op: "cycle.set", Ctx: c2, Notes: f, Err: ops.ErrInvalidArgs, Args: `{"cycle":"2026-12 sem 3","field":"end","value":"2026-12-01"}`},
		OC{Name: "cycle.set/goal-unset", Op: "cycle.set", Ctx: c2, Notes: with(f, map[string]ops.NoteIn{"Ciclos/2026-12 sem 3.md": N(M{"lumi": "cycle", "title": "2026-12 sem 3", "start": "2026-12-14", "end": "2026-12-20", "goal": "x"})}),
			Steps: 1, Args: `{"cycle":"2026-12 sem 3","field":"goal","value":null}`, Meta: map[string]M{"Ciclos/2026-12 sem 3.md": {"goal": nil}}},
		OC{Name: "cycle.plan/adds-the-link", Op: "cycle.plan", Ctx: c2, Notes: f, Steps: 2, Rerun: true, Args: `{"cycle":"2026-12 sem 3","issues":["LUMI-42","LUMI-43","LUMI-42"]}`,
			Meta: map[string]M{i42: {"cycle": "Ciclos/2026-12 sem 3.md"}, i43: {"cycle": "Ciclos/2026-12 sem 3.md"}}, Result: M{"planned": 2.0}},
		OC{Name: "cycle.plan/remove-only-what-points-at-it", Op: "cycle.plan", Ctx: c2, Notes: f, Steps: 1, Rerun: true, Args: `{"cycle":"2026-12 sem 2","issues":["LUMI-41","LUMI-42"],"mode":"remove"}`,
			Meta: map[string]M{i41: {"cycle": nil}, i42: {"cycle": nil}}},
		OC{Name: "cycle.plan/unknown-issue", Op: "cycle.plan", Ctx: c2, Notes: f, Err: ops.ErrNotFound, Args: `{"cycle":"2026-12 sem 3","issues":["LUMI-999"]}`},
		OC{Name: "cycle.close/carries-open-issues-to-the-next-cycle", Op: "cycle.close", Ctx: c2, Notes: f, Steps: 2, Rerun: true, Args: `{"cycle":"2026-12 sem 2"}`,
			Meta: map[string]M{"Ciclos/2026-12 sem 2.md": {"status": "closed"}, i41: {"cycle": "Ciclos/2026-12 sem 3.md", "status": "doing", "carried": L("Ciclos/2026-12 sem 2.md")}}, Result: M{"carried": 1.0, "to": "Ciclos/2026-12 sem 3.md"}},
		OC{Name: "cycle.close/carry-to-the-backlog", Op: "cycle.close", Ctx: c2, Notes: f, Steps: 2, Rerun: true, Args: `{"cycle":"2026-12 sem 2","carry":"backlog"}`,
			Meta: map[string]M{i41: {"cycle": nil, "status": "backlog", "carried": L("Ciclos/2026-12 sem 2.md")}}},
		OC{Name: "cycle.close/already-closed-is-a-no-op", Op: "cycle.close", Ctx: c2, Notes: f, Steps: 0, Args: `{"cycle":"2026-11 sem 4","carry":"backlog"}`, Meta: map[string]M{}},
		OC{Name: "cycle.close/closed-issues-stay", Op: "cycle.close", Ctx: c2, Steps: 2, Args: `{"cycle":"2026-12 sem 2"}`,
			Notes: with(f, map[string]ops.NoteIn{"Issues/LUMI-47 Pronta.md": iss("LUMI-47", "Pronta", "task", "done", L(wb), M{"rank": "P", "cycle": "[[2026-12 sem 2]]", "closed_at": "2026-12-08"})}),
			Meta:  map[string]M{"Issues/LUMI-47 Pronta.md": {"cycle": "[[2026-12 sem 2]]", "status": "done", "carried": nil}, i41: {"cycle": "Ciclos/2026-12 sem 3.md"}}},
		OC{Name: "cycle.close/no-next-cycle", Op: "cycle.close", Ctx: c2, Notes: without(f, "Ciclos/2026-12 sem 3.md"), Err: ops.ErrInvalidArgs, Args: `{"cycle":"2026-12 sem 2"}`},
		OC{Name: "release.create/basic", Op: "release.create", Ctx: c2, Notes: f, Steps: 1, Args: `{"title":"v0.4.0","due":"2027-01-31","goal":"Sync v2"}`,
			Meta: map[string]M{"Releases/v0.4.0.md": {"lumi": "release", "title": "v0.4.0", "due": "2027-01-31", "status": "open", "goal": "Sync v2", "released_at": nil}}},
		OC{Name: "release.create/already-released", Op: "release.create", Ctx: c2, Notes: f, Steps: 1, Args: `{"title":"v0.1.0","status":"released"}`,
			Meta: map[string]M{"Releases/v0.1.0.md": {"status": "released", "released_at": "2026-12-08"}}},
		OC{Name: "release.set/released-writes-released_at", Op: "release.set", Ctx: c2, Notes: f, Steps: 1, Rerun: true, Args: `{"release":"v0.3.0","field":"status","value":"released"}`,
			Meta: map[string]M{"Releases/v0.3.0.md": {"status": "released", "released_at": "2026-12-08"}}},
		OC{Name: "release.set/reopen-removes-released_at", Op: "release.set", Ctx: c2, Steps: 1, Args: `{"release":"v0.3.0","field":"status","value":"open"}`,
			Notes: with(f, map[string]ops.NoteIn{"Releases/v0.3.0.md": N(M{"lumi": "release", "title": "v0.3.0", "status": "released", "released_at": "2026-12-01"})}),
			Meta:  map[string]M{"Releases/v0.3.0.md": {"status": "open", "released_at": nil}}},
		OC{Name: "release.set/due", Op: "release.set", Ctx: c2, Notes: f, Steps: 1, Args: `{"release":"v0.3.0","field":"due","value":"2027-01-10"}`,
			Meta: map[string]M{"Releases/v0.3.0.md": {"due": "2027-01-10"}}},
		OC{Name: "release.set/bad-status", Op: "release.set", Ctx: c2, Notes: f, Err: ops.ErrInvalidArgs, Args: `{"release":"v0.3.0","field":"status","value":"done"}`},
	)
	return cs
}

func opsCases3() []OC {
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
	// ---- model gating ----------------------------------------------------------------
	for _, v1 := range []struct{ op, args string }{
		{"milestone.create", `{"project":"proj","name":"v1"}`}, {"epic.create", `{"project":"proj","name":"E"}`},
		{"sprint.create", `{"project":"proj"}`}, {"sprint.plan", `{"sprint":"x","cards":[]}`}, {"sprint.close", `{"sprint":"x"}`},
	} {
		add(OC{Name: "unsupported_model/" + v1.op, Op: v1.op, Ctx: c2, Notes: f, Err: ops.ErrUnsupportedModel, Args: v1.args})
	}
	for _, v2 := range []struct{ op, args string }{
		{"cycle.create", `{"title":"x","start":"2026-12-01","end":"2026-12-02"}`}, {"issue.relink", `{}`}, {"project.set", `{"project":"x","field":"status","value":"active"}`},
		{"release.create", `{"title":"x"}`},
	} {
		add(OC{Name: "unsupported_model/" + v2.op + "-on-a-model-1-book", Op: v2.op, Ctx: ops.Ctx{Today: "2026-12-08"}, Notes: f, Err: ops.ErrUnsupportedModel, Args: v2.args})
	}
	// ---- note.move rewrites the references as paths and aliases the old name ------------
	add(
		OC{Name: "note.move/a-project-keeps-its-old-name-as-an-alias", Op: "note.move", Ctx: c2, Notes: f, Steps: 6, Args: `{"path":"Projetos/Web.md","to":"Projetos/Web App.md"}`,
			Meta: map[string]M{"Projetos/Web App.md": {"aliases": L("Web"), "lumi": "project"}, i42: {"projects": L("Projetos/Web App.md")}}, Absent: []string{"Projetos/Web.md"}},
		OC{Name: "note.move/a-cycle-and-a-release-too", Op: "note.move", Ctx: c2, Notes: f, Steps: 2, Args: `{"path":"Releases/v0.3.0.md","to":"Releases/Lançamento 0.3.md"}`,
			Meta: map[string]M{"Releases/Lançamento 0.3.md": {"aliases": L("v0.3.0")}}},
		OC{Name: "note.move/aliases-accumulate-without-duplicates", Op: "note.move", Ctx: c2, Steps: 6, Args: `{"path":"Projetos/Web.md","to":"Projetos/Novo.md"}`,
			Notes: with(f, map[string]ops.NoteIn{"Projetos/Web.md": N(M{"lumi": "project", "title": "Web", "aliases": L("Antigo", "Web")})}),
			Meta:  map[string]M{"Projetos/Novo.md": {"aliases": L("Antigo", "Web")}}},
		OC{Name: "note.move/an-issue-needs-nothing", Op: "note.move", Ctx: c2, Notes: f, Steps: 1, Args: `{"path":"` + i42 + `","to":"Issues/Renomeada.md"}`,
			Meta: map[string]M{"Issues/Renomeada.md": {"aliases": nil, "key": "LUMI-42"}}},
		OC{Name: "note.move/model-1-books-get-no-alias", Op: "note.move", Ctx: ops.Ctx{Today: "2026-12-08"}, Notes: f, Steps: 6, Args: `{"path":"Projetos/Web.md","to":"Projetos/Web App.md"}`,
			Meta: map[string]M{"Projetos/Web App.md": {"aliases": nil}}},
	)
	return cs
}
