package main

import (
	"strings"

	"github.com/ViniZap4/lumi-spec/go/ops"
)

func opsFile() any {
	return map[string]any{"version": 1, "today": "2026-12-08", "fixture": fx(), "cases": runCases(append(opsCases(), p01OpsCases()...))}
}

func inlineCtx() ops.Ctx {
	return m2(func(c *ops.Ctx) { c.Frontmatter = ops.FrontmatterInline; c.Projects.Seq = 1 })
}

const (
	wb = "[[Web]]"
	sv = "[[Server]]"
	ap = "[[Apple]]"
	// the written form of a reference (SPEC-PROJECTS-V2 §3.4, decision 4)
	wbP  = "Projetos/Web.md"
	svP  = "Projetos/Server.md"
	apP  = "Projetos/Apple.md"
	i41  = "Issues/LUMI-41 S3 Escopo de conta.md"
	i42  = "Issues/LUMI-42 Cache de ícones.md"
	i43  = "Issues/LUMI-43 Crash ao abrir canvas.md"
	i44  = "Issues/LUMI-44 Tela de login.md"
	i30  = "Issues/LUMI-30 Configurações.md"
	i100 = "Issues/LUMI-100 Documentar API.md"
)

func opsCases() []OC {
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
	// ---- issue.create ----------------------------------------------------------
	add(
		OC{Name: "issue.create/basic", Op: "issue.create", Ctx: m2(), Notes: f, Steps: 1, Tags: []string{"create"},
			Args: `{"title":"Novo item","projects":["Web"]}`,
			Meta: map[string]M{"Issues/2026/12/LUMI-101 Novo item.md": {"lumi": "issue", "title": "Novo item", "key": "LUMI-101", "type": "task", "status": "backlog",
				"projects": L(wbP), "rank": "K", "closed_at": nil}},
			Result: M{"path": "Issues/2026/12/LUMI-101 Novo item.md", "key": "LUMI-101", "seq": 101.0, "rank": "K"}},
		OC{Name: "issue.create/key-is-max-of-seq-and-the-highest-suffix", Op: "issue.create", Ctx: m2(func(c *ops.Ctx) { c.Projects.Seq = 150 }), Notes: f, Steps: 1,
			Args: `{"title":"Novo item","projects":["Web"]}`, Result: M{"key": "LUMI-151", "seq": 151.0}},
		OC{Name: "issue.create/deleting-the-newest-never-recycles-its-key", Op: "issue.create", Ctx: m2(func(c *ops.Ctx) { c.Projects.Seq = 100 }),
			Notes: without(f, i100), Steps: 1, Args: `{"title":"Novo item","projects":["Web"]}`, Result: M{"key": "LUMI-101"}},
		OC{Name: "issue.create/multi-project-by-name-link-and-path", Op: "issue.create", Ctx: m2(), Notes: f, Steps: 1,
			Args: `{"title":"Escopo","projects":["Web","[[Server]]","Projetos/Apple.md"]}`,
			Meta: map[string]M{"Issues/2026/12/LUMI-101 Escopo.md": {"projects": L(wbP, svP, apP), "rank": "K"}}},
		OC{Name: "issue.create/context-project-is-the-default", Op: "issue.create", Ctx: m2(), Notes: f, Steps: 1,
			Args: `{"title":"Escopo","project":"Server"}`, Meta: map[string]M{"Issues/2026/12/LUMI-101 Escopo.md": {"projects": L(svP)}}},
		OC{Name: "issue.create/duplicate-projects-collapse", Op: "issue.create", Ctx: m2(), Notes: f, Steps: 1,
			Args: `{"title":"Escopo","projects":["Web","[[Web]]","Projetos/Web.md"]}`, Meta: map[string]M{"Issues/2026/12/LUMI-101 Escopo.md": {"projects": L(wbP)}}},
		OC{Name: "issue.create/the-overview-is-refused", Op: "issue.create", Ctx: m2(), Notes: f, Err: ops.ErrInvalidArgs,
			Args: `{"title":"X","projects":["Visão geral"]}`},
		OC{Name: "issue.create/the-overview-as-context-needs-projects", Op: "issue.create", Ctx: m2(), Notes: f, Err: ops.ErrInvalidArgs,
			Args: `{"title":"X","project":"Visão geral"}`},
		OC{Name: "issue.create/no-project", Op: "issue.create", Ctx: m2(), Notes: f, Err: ops.ErrInvalidArgs, Args: `{"title":"X"}`},
		OC{Name: "issue.create/unknown-project", Op: "issue.create", Ctx: m2(), Notes: f, Err: ops.ErrNotFound, Args: `{"title":"X","projects":["Nada"]}`},
		OC{Name: "issue.create/empty-title", Op: "issue.create", Ctx: m2(), Notes: f, Err: ops.ErrInvalidArgs, Args: `{"title":"  ","projects":["Web"]}`},
		OC{Name: "issue.create/unknown-type", Op: "issue.create", Ctx: m2(), Notes: f, Err: ops.ErrInvalidArgs, Args: `{"title":"X","projects":["Web"],"type":"story"}`},
		OC{Name: "issue.create/unknown-status", Op: "issue.create", Ctx: m2(), Notes: f, Err: ops.ErrInvalidArgs, Args: `{"title":"X","projects":["Web"],"status":"bloqueado"}`},
		OC{Name: "issue.create/child-with-a-parent", Op: "issue.create", Ctx: m2(), Notes: f, Steps: 1,
			Args: `{"title":"Filho","projects":["Web"],"parent":"LUMI-41"}`,
			Meta: map[string]M{"Issues/2026/12/LUMI-101 Filho.md": {"parent": i41, "rank": "K"}}},
		OC{Name: "issue.create/parent-of-the-same-level-is-refused", Op: "issue.create", Ctx: m2(), Notes: f, Err: ops.ErrInvalidArgs,
			Args: `{"title":"X","projects":["Web"],"type":"feature","parent":"LUMI-41"}`},
		OC{Name: "issue.create/an-epic-has-no-parent", Op: "issue.create", Ctx: m2(), Notes: f, Err: ops.ErrInvalidArgs,
			Args: `{"title":"X","projects":["Web"],"type":"epic","parent":"LUMI-30"}`},
		OC{Name: "issue.create/unknown-parent", Op: "issue.create", Ctx: m2(), Notes: f, Err: ops.ErrNotFound,
			Args: `{"title":"X","projects":["Web"],"parent":"LUMI-999"}`},
		OC{Name: "issue.create/parent-by-path", Op: "issue.create", Ctx: m2(), Notes: f, Steps: 1,
			Args: `{"title":"Filho","projects":["Web"],"parent":"` + i30 + `","type":"feature"}`,
			Meta: map[string]M{"Issues/2026/12/LUMI-101 Filho.md": {"parent": i30, "type": "feature"}}},
		OC{Name: "issue.create/created-closed-gets-closed_at", Op: "issue.create", Ctx: m2(), Notes: f, Steps: 1,
			Args: `{"title":"Feito","projects":["Web"],"status":"done"}`,
			Meta: map[string]M{"Issues/2026/12/LUMI-101 Feito.md": {"status": "done", "closed_at": "2026-12-08", "rank": "Y"}}},
		OC{Name: "issue.create/every-field", Op: "issue.create", Ctx: m2(), Notes: f, Steps: 1,
			Args: `{"title":"Tudo","projects":["Web"],"type":"Bug","status":"Fazendo","priority":"p2","est":3,"assignee":"@ana","start":"2026-12-09","due":"2026-12-12","cycle":"2026-12 sem 3","release":"v0.3.0","labels":["a","#b","A"],"body":"Detalhes."}`,
			Meta: map[string]M{"Issues/2026/12/LUMI-101 Tudo.md": {"type": "bug", "status": "doing", "priority": "p2", "est": 3.0, "assignee": "ana", "start": "2026-12-09",
				"due": "2026-12-12", "cycle": "Ciclos/2026-12 sem 3.md", "release": "Releases/v0.3.0.md", "labels": L("a", "b")}}},
		OC{Name: "issue.create/bad-priority", Op: "issue.create", Ctx: m2(), Notes: f, Err: ops.ErrInvalidArgs, Args: `{"title":"X","projects":["Web"],"priority":"p9"}`},
		OC{Name: "issue.create/before-an-issue", Op: "issue.create", Ctx: m2(), Notes: f, Steps: 1,
			Args: `{"title":"Antes","projects":["Web"],"before":"LUMI-42"}`, Meta: map[string]M{"Issues/2026/12/LUMI-101 Antes.md": {"rank": "G"}}},
		OC{Name: "issue.create/after-an-issue", Op: "issue.create", Ctx: m2(), Notes: f, Steps: 1,
			Args: `{"title":"Depois","projects":["Web"],"after":"LUMI-42"}`, Meta: map[string]M{"Issues/2026/12/LUMI-101 Depois.md": {"rank": "I"}}},
		OC{Name: "issue.create/after-a-rankless-anchor-ranks-it-first", Op: "issue.create", Ctx: m2(), Notes: f, Steps: 2,
			Args: `{"title":"Depois do 45","projects":["Web"],"after":"LUMI-45"}`,
			Meta: map[string]M{"Issues/LUMI-45 Sem projeto.md": {"rank": "i"}, "Issues/2026/12/LUMI-101 Depois do 45.md": {"rank": "n"}}},
		OC{Name: "issue.create/executor-neighbors", Op: "issue.create", Ctx: m2(func(c *ops.Ctx) { c.Neighbors = &ops.Neighbors{AfterRank: "A", BeforeRank: "B"} }), Notes: f, Steps: 1,
			Args: `{"title":"Vizinhos","projects":["Web"]}`, Meta: map[string]M{"Issues/2026/12/LUMI-101 Vizinhos.md": {"rank": "AW"}}},
		OC{Name: "issue.create/neighbors-in-the-wrong-order", Op: "issue.create", Ctx: m2(func(c *ops.Ctx) { c.Neighbors = &ops.Neighbors{AfterRank: "B", BeforeRank: "A"} }), Notes: f, Err: ops.ErrStaleAddress,
			Args: `{"title":"X","projects":["Web"]}`},
		OC{Name: "issue.create/title-is-made-file-safe-and-cut-at-80-units", Op: "issue.create", Ctx: m2(), Notes: f, Steps: 1,
			Args: `{"title":"Revisar: o plano / do \"tema\" escuro e claro para o app inteiro em todas as telas do sistema e ainda mais","projects":["Web"]}`,
			Meta: map[string]M{"Issues/2026/12/LUMI-101 Revisar o plano do tema escuro e claro para o app inteiro em todas as telas do.md": {"key": "LUMI-101"}}},
		OC{Name: "issue.create/path-exists", Op: "issue.create", Ctx: m2(), Notes: with(f, map[string]ops.NoteIn{"Issues/2026/12/LUMI-101 X.md": N(M{})}), Err: ops.ErrConflict,
			Args: `{"title":"X","projects":["Web"]}`},
		OC{Name: "issue.create/invalid-prefix", Op: "issue.create", Ctx: m2(func(c *ops.Ctx) { c.Projects.Prefix = "lumi" }), Notes: f, Err: ops.ErrInvalidArgs,
			Args: `{"title":"X","projects":["Web"]}`},
		OC{Name: "issue.create/custom-folder-and-default-prefix", Op: "issue.create",
			Ctx: m2(func(c *ops.Ctx) {
				c.Projects.Prefix = ""
				c.Projects.Folders = &ops.ProjectFolders{Issues: "Trabalho/Tickets"}
			}), Notes: without(f, i100), Steps: 1,
			Args: `{"title":"X","projects":["Web"]}`, Result: M{"path": "Trabalho/Tickets/2026/12/ISS-47 X.md", "key": "ISS-47"}},
		OC{Name: "issue.create/v1-board-argument", Op: "issue.create", Ctx: m2(), Notes: f, Err: ops.ErrUnsupportedModel,
			Args: `{"title":"X","projects":["Web"],"board":"backlog"}`},
		OC{Name: "issue.create/inline-mode-writes-the-yaml", Op: "issue.create", Ctx: inlineCtx(), Tags: []string{"inline"}, Steps: 1,
			Change: "NOTEFILE", ChangesFor: []string{"apple", "server", "tui", "web"},
			Notes: map[string]ops.NoteIn{
				"Projetos/Web.md":    inl([]string{"lumi: project", "title: Web"}, "# Web\n"),
				"Issues/LUMI-1 A.md": inl([]string{"lumi: issue", "key: LUMI-1", "title: A", "type: task", "status: backlog", "projects:", `  - "[[Web]]"`, "rank: M"}, "# A\n"),
			},
			Args: `{"title":"Novo","projects":["Web"]}`,
			Meta: map[string]M{"Issues/2026/12/LUMI-2 Novo.md": {"lumi": "issue", "key": "LUMI-2", "projects": L(wbP), "rank": "W", "status": "backlog"}}},
	)
	// ---- issue.set -------------------------------------------------------------
	set := func(name, notes, issue, field, value string, c OC) OC {
		c.Name, c.Op = "issue.set/"+name, "issue.set"
		if c.Ctx.Projects == nil {
			c.Ctx = m2()
		}
		if c.Notes == nil {
			c.Notes = f
		}
		c.Args = `{"issue":"` + issue + `","field":"` + field + `","value":` + value + `}`
		if c.Err == "" && c.Steps == 0 && c.Meta == nil {
			c.Steps = -1
		}
		return c
	}
	_ = set
	setc := func(name, issue, field, value string, c OC) OC { return set(name, "", issue, field, value, c) }
	add(
		setc("title", "LUMI-42", "title", `"Cache de ícones v2"`, OC{Meta: map[string]M{i42: {"title": "Cache de ícones v2"}}, Steps: 1, Rerun: true}),
		setc("title-never-renames-the-file", "LUMI-42", "title", `"Outro nome"`, OC{Steps: 1, Absent: []string{}, Meta: map[string]M{i42: {"title": "Outro nome"}}}),
		setc("title-empty", "LUMI-42", "title", `" "`, OC{Err: ops.ErrInvalidArgs}),
		setc("title-null", "LUMI-42", "title", `null`, OC{Err: ops.ErrInvalidArgs}),
		setc("status-done-writes-closed_at", "LUMI-42", "status", `"done"`, OC{Meta: map[string]M{i42: {"status": "done", "closed_at": "2026-12-08"}}, Steps: 1, Rerun: true}),
		setc("status-by-display-name", "LUMI-42", "status", `"Fazendo"`, OC{Meta: map[string]M{i42: {"status": "doing", "closed_at": nil}}, Steps: 1}),
		setc("status-reopen-removes-closed_at", "LUMI-44", "status", `"todo"`, OC{Meta: map[string]M{i44: {"status": "todo", "closed_at": nil}}, Steps: 1, Rerun: true}),
		setc("status-canceled-keeps-an-existing-closed_at", "LUMI-44", "status", `"canceled"`, OC{Meta: map[string]M{i44: {"status": "canceled", "closed_at": "2026-12-01"}}, Steps: 1}),
		setc("status-same-value-is-a-no-op", "LUMI-42", "status", `"todo"`, OC{Steps: 0, Meta: map[string]M{}, Result: M{"changed": false}}),
		setc("status-done-again-repairs-a-missing-closed_at", "LUMI-44", "status", `"done"`, OC{
			Notes: with(f, map[string]ops.NoteIn{i44: iss("LUMI-44", "Tela de login", "task", "done", L(wb), M{"rank": "N"})}),
			Meta:  map[string]M{i44: {"closed_at": "2026-12-08"}}, Steps: 1}),
		setc("status-unknown", "LUMI-42", "status", `"bloqueado"`, OC{Err: ops.ErrInvalidArgs}),
		setc("status-null", "LUMI-42", "status", `null`, OC{Err: ops.ErrInvalidArgs}),
		setc("type-ok", "LUMI-42", "type", `"bug"`, OC{Meta: map[string]M{i42: {"type": "bug"}}, Steps: 1}),
		setc("type-conflicts-with-a-child", "LUMI-41", "type", `"task"`, OC{Err: ops.ErrConflict}),
		setc("type-conflicts-with-the-parent", "LUMI-41", "type", `"epic"`, OC{Err: ops.ErrConflict}),
		setc("epic-to-task-conflicts-with-its-children", "LUMI-30", "type", `"task"`, OC{Err: ops.ErrConflict}),
		setc("type-unknown", "LUMI-42", "type", `"story"`, OC{Err: ops.ErrInvalidArgs}),
		setc("parent-set", "LUMI-42", "parent", `"LUMI-30"`, OC{Meta: map[string]M{i42: {"parent": i30}}, Steps: 1, Rerun: true}),
		setc("parent-clear", "LUMI-41", "parent", `null`, OC{Meta: map[string]M{i41: {"parent": nil}}, Steps: 1}),
		setc("parent-itself", "LUMI-42", "parent", `"LUMI-42"`, OC{Err: ops.ErrInvalidArgs}),
		setc("parent-same-level", "LUMI-42", "parent", `"LUMI-43"`, OC{Err: ops.ErrInvalidArgs}),
		setc("parent-lower-level-than-the-child-is-refused", "LUMI-30", "parent", `"LUMI-41"`, OC{Err: ops.ErrInvalidArgs}),
		setc("parent-missing", "LUMI-42", "parent", `"LUMI-999"`, OC{Err: ops.ErrNotFound}),
		setc("projects-add", "LUMI-42", "projects", `{"add":["Server"]}`, OC{Meta: map[string]M{i42: {"projects": L(wbP, svP)}}, Steps: 1, Rerun: true}),
		setc("projects-add-by-title", "LUMI-42", "projects", `{"add":["Apple macOS"]}`, OC{Meta: map[string]M{i42: {"projects": L(wbP, apP)}}, Steps: 1}),
		setc("projects-add-a-member-is-a-no-op", "LUMI-42", "projects", `{"add":["Web"]}`, OC{Steps: 0, Meta: map[string]M{}}),
		setc("projects-remove", "LUMI-41", "projects", `{"remove":["Web"]}`, OC{Meta: map[string]M{i41: {"projects": L(svP, apP)}}, Steps: 1, Rerun: true}),
		setc("projects-remove-and-add", "LUMI-41", "projects", `{"remove":["Web","Server"],"add":["Apple macOS","Web"]}`, OC{Meta: map[string]M{i41: {"projects": L(apP, wbP)}}, Steps: 1}),
		setc("projects-remove-unknown-is-ignored", "LUMI-41", "projects", `{"remove":["Nada"]}`, OC{Steps: 0, Meta: map[string]M{}}),
		setc("projects-never-empty", "LUMI-42", "projects", `{"remove":["Web"]}`, OC{Err: ops.ErrInvalidArgs}),
		setc("projects-empty-list", "LUMI-42", "projects", `[]`, OC{Err: ops.ErrInvalidArgs}),
		setc("projects-null", "LUMI-42", "projects", `null`, OC{Err: ops.ErrInvalidArgs}),
		setc("projects-full-list-replaces", "LUMI-41", "projects", `["Apple macOS"]`, OC{Meta: map[string]M{i41: {"projects": L(apP)}}, Steps: 1}),
		setc("projects-overview-refused", "LUMI-42", "projects", `{"add":["Visão geral"]}`, OC{Err: ops.ErrInvalidArgs}),
		setc("labels-add-remove", "LUMI-41", "labels", `{"add":["novo","SYNC"],"remove":["spec"]}`, OC{Meta: map[string]M{i41: {"labels": L("sync", "novo")}}, Steps: 1, Rerun: true}),
		setc("labels-full-list-dedupes", "LUMI-42", "labels", `["a","#b","A"]`, OC{Meta: map[string]M{i42: {"labels": L("a", "b")}}, Steps: 1}),
		setc("labels-empty-unsets", "LUMI-41", "labels", `[]`, OC{Meta: map[string]M{i41: {"labels": nil}}, Steps: 1}),
		setc("cycle-set", "LUMI-42", "cycle", `"2026-12 sem 3"`, OC{Meta: map[string]M{i42: {"cycle": "Ciclos/2026-12 sem 3.md"}}, Steps: 1, Rerun: true}),
		setc("cycle-clear", "LUMI-41", "cycle", `null`, OC{Meta: map[string]M{i41: {"cycle": nil}}, Steps: 1}),
		setc("cycle-unknown", "LUMI-42", "cycle", `"nada"`, OC{Err: ops.ErrNotFound}),
		setc("release-set", "LUMI-42", "release", `"v0.3.0"`, OC{Meta: map[string]M{i42: {"release": "Releases/v0.3.0.md"}}, Steps: 1}),
		setc("est-and-priority", "LUMI-42", "est", `2.5`, OC{Meta: map[string]M{i42: {"est": 2.5}}, Steps: 1}),
		setc("est-clear", "LUMI-41", "est", `null`, OC{Meta: map[string]M{i41: {"est": nil}}, Steps: 1}),
		setc("est-negative", "LUMI-42", "est", `-1`, OC{Err: ops.ErrInvalidArgs}),
		setc("priority-set", "LUMI-42", "priority", `"p0"`, OC{Meta: map[string]M{i42: {"priority": "p0"}}, Steps: 1}),
		setc("priority-bad", "LUMI-42", "priority", `"alta"`, OC{Err: ops.ErrInvalidArgs}),
		setc("assignee-strips-the-at", "LUMI-42", "assignee", `"@ana"`, OC{Meta: map[string]M{i42: {"assignee": "ana"}}, Steps: 1}),
		setc("due-bad-date", "LUMI-42", "due", `"amanhã"`, OC{Err: ops.ErrInvalidArgs}),
		setc("due-clear", "LUMI-42", "due", `null`, OC{Meta: map[string]M{i42: {"due": nil}}, Steps: 1}),
		setc("key-null-renumbers", "LUMI-42", "key", `null`, OC{Meta: map[string]M{i42: {"key": "LUMI-101"}}, Steps: 1, Result: M{"key": "LUMI-101", "seq": 101.0}}),
		setc("key-cannot-be-set", "LUMI-42", "key", `"LUMI-1"`, OC{Err: ops.ErrInvalidArgs}),
		setc("v1-field", "LUMI-42", "epic", `"x"`, OC{Err: ops.ErrUnsupportedModel}),
		setc("unknown-field", "LUMI-42", "color", `"x"`, OC{Err: ops.ErrInvalidArgs}),
		setc("by-path", i42, "title", `"Por caminho"`, OC{Meta: map[string]M{i42: {"title": "Por caminho"}}, Steps: 1}),
		setc("by-wikilink", "[[LUMI-42 Cache de ícones]]", "title", `"Por link"`, OC{Meta: map[string]M{i42: {"title": "Por link"}}, Steps: 1}),
		setc("not-found", "LUMI-999", "title", `"x"`, OC{Err: ops.ErrNotFound}),
		setc("not-an-issue", "Projetos/Web.md", "title", `"x"`, OC{Err: ops.ErrWrongKind}),
		setc("duplicate-keys-are-ambiguous", "LUMI-77", "title", `"x"`, OC{Err: ops.ErrAmbiguous, Notes: with(f, map[string]ops.NoteIn{
			"Issues/LUMI-77 A.md": iss("LUMI-77", "A", "task", "todo", L(wb), M{}), "Issues/LUMI-77 B.md": iss("LUMI-77", "B", "task", "todo", L(wb), M{})})}),
		setc("inline-mode-lowers-to-yaml-lines", "LUMI-1", "status", `"done"`, OC{Ctx: inlineCtx(), Tags: []string{"inline"}, Steps: 1,
			Notes: map[string]ops.NoteIn{
				"Projetos/Web.md":    inl([]string{"lumi: project", "title: Web"}, "# Web\n"),
				"Issues/LUMI-1 A.md": inl([]string{"lumi: issue", "key: LUMI-1", "title: A", "type: task", "status: todo", "projects:", `  - "[[Web]]"`, "rank: M"}, "# A\n"),
			},
			Meta: map[string]M{"Issues/LUMI-1 A.md": {"status": "done", "closed_at": "2026-12-08", "rank": "M"}}}),
		setc("inline-projects-add", "LUMI-1", "projects", `{"add":["Server"]}`, OC{Ctx: inlineCtx(), Tags: []string{"inline"}, Steps: 1,
			Notes: map[string]ops.NoteIn{
				"Projetos/Web.md":    inl([]string{"lumi: project", "title: Web"}, "# Web\n"),
				"Projetos/Server.md": inl([]string{"lumi: project", "title: Server"}, "# Server\n"),
				"Issues/LUMI-1 A.md": inl([]string{"lumi: issue", "key: LUMI-1", "title: A", "type: task", "status: todo", "projects:", `  - "[[Web]]"`, "rank: M"}, "# A\n"),
			},
			Meta: map[string]M{"Issues/LUMI-1 A.md": {"projects": L(wbP, svP)}}}),
	)
	// ---- issue.move ------------------------------------------------------------
	mv := func(name, args string, c OC) OC {
		c.Name, c.Op, c.Args = "issue.move/"+name, "issue.move", args
		if c.Ctx.Projects == nil {
			c.Ctx = m2()
		}
		if c.Notes == nil {
			c.Notes = f
		}
		if c.Err == "" && c.Steps == 0 && c.Meta == nil {
			c.Steps = -1
		}
		return c
	}
	add(
		mv("status-only", `{"issue":"LUMI-42","status":"review"}`, OC{Meta: map[string]M{i42: {"status": "review", "rank": "H"}}, Steps: 1, Rerun: true}),
		mv("into-done-writes-closed_at", `{"issue":"LUMI-42","status":"done"}`, OC{Meta: map[string]M{i42: {"status": "done", "closed_at": "2026-12-08"}}, Steps: 1}),
		mv("out-of-done-removes-closed_at", `{"issue":"LUMI-44","status":"doing"}`, OC{Meta: map[string]M{i44: {"status": "doing", "closed_at": nil}}, Steps: 1}),
		mv("before-an-issue-with-a-tied-rank", `{"issue":"LUMI-100","before":"LUMI-43"}`, OC{Meta: map[string]M{i100: {"rank": "I"}}, Steps: 1, Rerun: true}),
		mv("after-an-issue", `{"issue":"LUMI-30","after":"LUMI-43"}`, OC{Meta: map[string]M{i30: {"rank": "L"}}, Steps: 1}),
		mv("to-the-top", `{"issue":"LUMI-42","before":"LUMI-30"}`, OC{Meta: map[string]M{i42: {"rank": "9"}}, Steps: 1}),
		mv("status-and-rank-in-one-patch", `{"issue":"LUMI-43","status":"doing","after":"LUMI-30"}`, OC{Steps: 1, Meta: map[string]M{i43: {"status": "doing"}}}),
		mv("between-two-anchors", `{"issue":"LUMI-30","after":"LUMI-42","before":"LUMI-43"}`, OC{Steps: 1, Meta: map[string]M{}}),
		mv("anchors-in-the-wrong-order", `{"issue":"LUMI-42","before":"LUMI-30","after":"LUMI-43"}`, OC{Err: ops.ErrStaleAddress}),
		mv("anchors-with-equal-ranks", `{"issue":"LUMI-42","before":"LUMI-100","after":"LUMI-43"}`, OC{Err: ops.ErrStaleAddress}),
		mv("itself-as-anchor", `{"issue":"LUMI-42","before":"LUMI-42"}`, OC{Err: ops.ErrInvalidArgs}),
		mv("needs-something-to-do", `{"issue":"LUMI-42"}`, OC{Err: ops.ErrInvalidArgs}),
		mv("executor-neighbors", `{"issue":"LUMI-42","before":"LUMI-43","after":"LUMI-41"}`, OC{
			Ctx: m2(func(c *ops.Ctx) { c.Neighbors = &ops.Neighbors{AfterRank: "A", BeforeRank: "B"} }), Meta: map[string]M{i42: {"rank": "Aa"}}, Steps: 1}),
		mv("rankless-anchors-are-ranked-first", `{"issue":"LUMI-42","before":"LUMI-46"}`, OC{
			Steps: 3, Meta: map[string]M{"Issues/LUMI-45 Sem projeto.md": {"rank": "i"}, "Issues/LUMI-46 Sem rank.md": {"rank": "n"}, i42: {"rank": "k"}}}),
		mv("v1-lane-argument", `{"issue":"LUMI-42","to_lane":"Feito"}`, OC{Err: ops.ErrUnsupportedModel}),
		mv("unknown-status", `{"issue":"LUMI-42","status":"bloqueado"}`, OC{Err: ops.ErrInvalidArgs}),
	)
	return append(append(append(cs, opsCases2()...), opsCases3()...), opsCases4()...)
}

var _ = strings.TrimSpace
