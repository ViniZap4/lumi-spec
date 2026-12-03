package main

// SPEC-PROJECTS (projects v2, registry 1.6.0): issue.move and
// issue.create's board/index.

import "github.com/ViniZap4/lumi-spec/go/ops"

const (
	pmS49Path = "proj/app/sprints/2026-S49.md"
	pmO2      = "- [ ] [APP-2 Logout](<../notas/APP-2 Logout.md>) ^o2"
	pmP3      = "- [/] [[APP-3 Perfil]] ^p3"
	pmExtra   = "- [ ] Extra [est:: 1] ➕ 2026-12-02"
	pmD5      = "- [ ] [APP-5 Docs](<notas/APP-5 Docs.md>) ^d5"
)

func issueMoveCases() []C {
	ext := ops.Ctx{Today: "2026-12-03", Seed: "p1"}
	inl := ops.Ctx{Today: "2026-12-03", Seed: "p1", Frontmatter: "inline"}
	id1 := ops.BlockID("p1", 1)
	inlProject := "---\nlumi: project\nkey: WEB\ntitle: Web\n---\n# Web\n"
	inlBacklog := "---\nkanban-plugin: board\n---\n## Ideias\n\n- [ ] [WEB-1 Tema](<notas/WEB-1 Tema.md>) ^t1\n\n## Pronto\n\n"
	return []C{
		// ---- issue.create: board + index (the card lands where the user typed)
		{Name: "issue.create/board-index", Op: "issue.create", Ctx: ext, Notes: pmNotes(),
			Args: `{"project":"proj/app","title":"Cadastro","board":"proj/app/sprints/2026-S49.md","lane":"Fazendo","index":1}`,
			Outs: map[string]string{
				"proj/app/notas/APP-6 Cadastro.md": "# Cadastro\n",
				pmS49Path:                          rep(pmS49, pmP3+"\n", pmP3+"\n- [ ] [APP-6 Cadastro](<../notas/APP-6 Cadastro.md>) ^"+id1+"\n"),
			}},
		{Name: "issue.create/backlog-index-0", Op: "issue.create", Ctx: ext, Notes: pmNotes(),
			Args: `{"project":"proj/app","title":"Cadastro","board":"backlog","index":0}`,
			Outs: map[string]string{
				"proj/app/notas/APP-6 Cadastro.md": "# Cadastro\n",
				"proj/app/backlog.md":              rep(pmBacklog, pmD5, "- [ ] [APP-6 Cadastro](<notas/APP-6 Cadastro.md>) ^"+id1+"\n"+pmD5),
			}},
		{Name: "issue.create/board-and-sprint", Op: "issue.create", Ctx: ext, Notes: pmNotes(),
			Args: `{"project":"proj/app","title":"X","board":"backlog","sprint":"2026-S49"}`, Err: ops.ErrInvalidArgs},
		{Name: "issue.create/unknown-board", Op: "issue.create", Ctx: ext, Notes: pmNotes(),
			Args: `{"project":"proj/app","title":"X","board":"2030-S01"}`, Err: ops.ErrNotFound},

		// ---- issue.move
		{Name: "issue.move/within-sprint", Op: "issue.move", Ctx: ext, Notes: pmNotes(),
			Args: `{"issue":"proj/app/notas/APP-2 Logout.md","to_lane":"Fazendo","to_index":0}`,
			Outs: map[string]string{
				"proj/app/notas/APP-2 Logout.md": "# Logout\n",
				pmS49Path:                        rep(rep(pmS49, pmO2+"\n", ""), pmP3, pmO2+"\n"+pmP3),
			}},
		{Name: "issue.move/card-into-complete", Op: "issue.move", Ctx: ext, Notes: pmNotes(),
			Args: `{"card":{"id":"p3"},"from":"proj/app/sprints/2026-S49.md","to_lane":"Feito"}`,
			Outs: map[string]string{
				"proj/app/notas/APP-3 Perfil.md": "# Perfil\n",
				pmS49Path:                        rep(rep(pmS49, pmP3+"\n", ""), "**Complete**\n", "**Complete**\n- [x] [[APP-3 Perfil]] ✅ 2026-12-03 ^p3\n"),
			}},
		{Name: "issue.move/backlog-to-sprint", Op: "issue.move", Ctx: ext, Notes: pmNotes(),
			Args: `{"issue":"proj/app/notas/APP-5 Docs","board":"2026-S49.md","to_lane":"A fazer","to_index":0}`,
			Outs: map[string]string{
				pmS49Path:                      rep(pmS49, pmO2, "- [ ] [APP-5 Docs](<../notas/APP-5 Docs.md>) ^d5\n"+pmO2),
				"proj/app/notas/APP-5 Docs.md": "# Docs\n",
				"proj/app/backlog.md":          rep(pmBacklog, pmD5+"\n", ""),
			}},
		{Name: "issue.move/sprint-to-backlog", Op: "issue.move", Ctx: ext, Notes: pmNotes(),
			Args: `{"card":{"id":"o2"},"from":"proj/app/sprints/2026-S49.md","board":"backlog","to_lane":"Pronto"}`,
			Outs: map[string]string{
				"proj/app/backlog.md":            pmBacklog + "- [ ] [APP-2 Logout](<notas/APP-2 Logout.md>) ^o2\n",
				"proj/app/notas/APP-2 Logout.md": "# Logout\n",
				pmS49Path:                        rep(pmS49, pmO2+"\n", ""),
			}},
		{Name: "issue.move/leaving-complete", Op: "issue.move", Ctx: ext, Notes: pmNotes(),
			Args: `{"issue":"proj/app/notas/APP-1 Login.md","board":"proj/app/sprints/2026-S49.md","to_lane":"Fazendo","to_index":0}`,
			Outs: map[string]string{
				pmS49Path:                       rep(pmS49, pmP3, "- [ ] [APP-1 Login](<../notas/APP-1 Login.md>) ^l1\n"+pmP3),
				"proj/app/notas/APP-1 Login.md": "# Login\n",
				"proj/app/sprints/2026-S48.md":  rep(pmS48, "- [x] [APP-1 Login](<../notas/APP-1 Login.md>) ^l1\n", ""),
			}},
		{Name: "issue.move/no-card-gets-one", Op: "issue.move", Ctx: ext,
			Notes: pmWith(map[string]ops.NoteIn{"proj/app/notas/APP-7 Busca.md": {Text: "# Busca\n", Meta: map[string]any{"lumi": "issue", "title": "Busca", "status": "A fazer"}}}),
			Args:  `{"issue":"proj/app/notas/APP-7 Busca.md","board":"backlog","to_lane":"Pronto"}`,
			Outs: map[string]string{
				"proj/app/backlog.md":           pmBacklog + "- [ ] [APP-7 Busca](<notas/APP-7 Busca.md>) ^" + id1 + "\n",
				"proj/app/notas/APP-7 Busca.md": "# Busca\n",
			}},
		{Name: "issue.move/legacy-card", Op: "issue.move", Ctx: ext, Notes: pmNotes(),
			Args: `{"card":{"lane":"Fazendo","h":"{{h:- [ ] Extra [est:: 1] ➕ 2026-12-02}}","i":1},"from":"proj/app/sprints/2026-S49.md","to_lane":"A fazer"}`,
			Outs: map[string]string{pmS49Path: rep(rep(pmS49, pmExtra+"\n", ""), pmO2+"\n", pmO2+"\n"+pmExtra+"\n")}},
		{Name: "issue.move/legacy-card-across", Op: "issue.move", Ctx: ext, Notes: pmNotes(),
			Args: `{"card":{"lane":"Ideias","h":"{{h:- [ ] Avulso [est:: 2]}}","i":1},"from":"proj/app/backlog.md","board":"2026-S49"}`,
			Outs: map[string]string{
				pmS49Path:             rep(pmS49, pmO2+"\n", pmO2+"\n- [ ] Avulso [est:: 2] ^"+id1+"\n"),
				"proj/app/backlog.md": rep(pmBacklog, "- [ ] Avulso [est:: 2]\n", ""),
			}},
		{Name: "issue.move/same-place-noop", Op: "issue.move", Ctx: ext, Notes: pmNotes(),
			Args: `{"issue":"proj/app/notas/APP-2 Logout.md","to_lane":"A fazer"}`, Outs: map[string]string{}},
		{Name: "issue.move/inline", Op: "issue.move", Ctx: inl, Tags: []string{"inline"},
			Notes: map[string]ops.NoteIn{"web/project.md": {Text: inlProject}, "web/backlog.md": {Text: inlBacklog},
				"web/notas/WEB-1 Tema.md": {Text: "---\nlumi: issue\ntitle: Tema\nstatus: Ideias\n---\n# Tema\n"}},
			Args: `{"issue":"web/notas/WEB-1 Tema.md","to_lane":"Pronto"}`,
			Outs: map[string]string{
				"web/backlog.md":          "---\nkanban-plugin: board\n---\n## Ideias\n\n\n## Pronto\n\n- [ ] [WEB-1 Tema](<notas/WEB-1 Tema.md>) ^t1\n",
				"web/notas/WEB-1 Tema.md": "---\nlumi: issue\ntitle: Tema\nstatus: Pronto\n---\n# Tema\n",
			}},
		{Name: "issue.move/issue-and-card", Op: "issue.move", Ctx: ext, Notes: pmNotes(),
			Args: `{"issue":"proj/app/notas/APP-2 Logout.md","card":{"id":"o2"},"from":"proj/app/sprints/2026-S49.md"}`, Err: ops.ErrInvalidArgs},
		{Name: "issue.move/card-without-from", Op: "issue.move", Ctx: ext, Notes: pmNotes(),
			Args: `{"card":{"id":"o2"},"to_lane":"Fazendo"}`, Err: ops.ErrInvalidArgs},
		{Name: "issue.move/outside-project", Op: "issue.move", Ctx: ext,
			Notes: map[string]ops.NoteIn{"solta.md": {Text: "x"}},
			Args:  `{"issue":"solta.md","to_lane":"Feito"}`, Err: ops.ErrInvalidArgs},
		{Name: "issue.move/unknown-board", Op: "issue.move", Ctx: ext, Notes: pmNotes(),
			Args: `{"issue":"proj/app/notas/APP-2 Logout.md","board":"2030-S01"}`, Err: ops.ErrNotFound},
		{Name: "issue.move/unknown-lane", Op: "issue.move", Ctx: ext, Notes: pmNotes(),
			Args: `{"issue":"proj/app/notas/APP-2 Logout.md","to_lane":"Nada"}`, Err: ops.ErrStaleAddress},
	}
}

func init() {
	bc := ops.Ctx{Kind: "board", Today: "2026-12-03", Seed: "p1"}
	registerConc("projects-concurrency", []CC{
		// issue.move's step on the sprint board against a peer's card.edit
		// of another card: both survive.
		{Name: "board/issue-move-and-card-edit", Ctx: bc, Base: pmS49, Note: pmS49Path, Notes: pmNotes(),
			A:      [2]string{"issue.move", `{"issue":"proj/app/notas/APP-2 Logout.md","to_lane":"Fazendo"}`},
			B:      [2]string{"card.edit", `{"card":{"lane":"Fazendo","h":"{{h:- [ ] Extra [est:: 1] ➕ 2026-12-02}}","i":1},"text":"Extra revisado [est:: 1] ➕ 2026-12-02"}`},
			Merged: rep(rep(pmS49, pmO2+"\n", ""), pmExtra+"\n", "- [ ] Extra revisado [est:: 1] ➕ 2026-12-02\n"+pmO2+"\n")},
		// Documented hazard (SPEC-OPS §8.3), as card.move: an edit inside
		// the card a peer moved survives as an orphan fragment.
		{Name: "board/hazard-issue-move-vs-edit-same-card", Ctx: bc, Base: pmS49, Note: pmS49Path, Notes: pmNotes(), Tags: []string{"hazard"},
			A:      [2]string{"issue.move", `{"issue":"proj/app/notas/APP-2 Logout.md","to_lane":"Fazendo"}`},
			B:      [2]string{"card.edit", `{"card":{"id":"o2"},"text":"[APP-2 Logout](<../notas/APP-2 Logout.md>) urgente ^o2"}`},
			Merged: rep(rep(pmS49, pmO2+"\n", "urgente "), pmExtra+"\n", pmExtra+"\n"+pmO2+"\n")},
	})
}
