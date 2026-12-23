package main

// SPEC-PROJECTS: milestones, epics, issues, project.status, roadmap.read.

import "github.com/ViniZap4/lumi-spec/go/ops"

var (
	pmMeta = map[string]any{"lumi": "project", "key": "APP", "status": "active", "cadence": "1w", "title": "App",
		"start": "2026-11-23", "target": "2026-12-31"}
	pmBacklog = L("## Ideias", "", "- [ ] [APP-5 Docs](<notas/APP-5 Docs.md>) ^d5", "- [ ] Avulso [est:: 2]", "", "## Pronto", "", "")
	pmS48     = L("## A fazer", "", "", "## Feito", "", "**Complete**",
		"- [x] [APP-1 Login](<../notas/APP-1 Login.md>) ^l1", "- [x] Ajuste [est:: 2]", "")
	pmS49 = L("## A fazer", "", "- [ ] [APP-2 Logout](<../notas/APP-2 Logout.md>) ^o2", "", "## Fazendo", "",
		"- [/] [[APP-3 Perfil]] ^p3", "- [ ] Extra [est:: 1] ➕ 2026-12-02", "", "## Feito", "", "**Complete**", "")
	pmBeta = L("# Beta", "", "- [x] Escopo", "- [ ] Lançar", "")
)

// pmNotes is the project fixture (external mode: texts are bodies).
func pmNotes() map[string]ops.NoteIn {
	return map[string]ops.NoteIn{
		"proj/app/project.md":          {Text: "# App\n", Meta: pmMeta},
		"proj/app/backlog.md":          {Text: pmBacklog, Kind: "board"},
		"proj/app/sprints/2026-S48.md": {Text: pmS48, Kind: "board", Meta: map[string]any{"lumi": "sprint", "start": "2026-11-23", "end": "2026-11-29", "status": "closed"}},
		"proj/app/sprints/2026-S49.md": {Text: pmS49, Kind: "board", Meta: map[string]any{"lumi": "sprint", "start": "2026-11-30", "end": "2026-12-06", "status": "active", "goal": "Perfil"}},
		"proj/app/milestones/Beta.md":  {Text: pmBeta, Meta: map[string]any{"lumi": "milestone", "title": "Beta", "status": "aberto", "due": "2026-12-01"}},
		"proj/app/milestones/GA.md":    {Text: "# GA\n", Meta: map[string]any{"lumi": "milestone", "title": "GA", "status": "aberto", "due": "2026-12-20"}},
		"proj/app/epicos/Auth.md": {Text: "# Auth\n", Meta: map[string]any{"lumi": "epic", "title": "Auth", "status": "aberto",
			"milestone": "[Beta](../milestones/Beta.md)", "start": "2026-11-23", "target": "2026-12-06", "color": "4"}},
		"proj/app/notas/APP-1 Login.md":  {Text: "# Login\n", Meta: map[string]any{"lumi": "issue", "title": "Login", "status": "Feito", "est": 3.0, "epic": "[Auth](../epicos/Auth.md)"}},
		"proj/app/notas/APP-2 Logout.md": {Text: "# Logout\n", Meta: map[string]any{"lumi": "issue", "title": "Logout", "status": "A fazer", "est": 2.0, "epic": "[[Auth]]", "assignee": "ana"}},
		"proj/app/notas/APP-3 Perfil.md": {Text: "# Perfil\n", Meta: map[string]any{"lumi": "issue", "title": "Perfil", "status": "Fazendo", "est": 5.0, "milestone": "GA", "due": "2026-12-04"}},
		"proj/app/notas/APP-5 Docs.md":   {Text: "# Docs\n", Meta: map[string]any{"lumi": "issue", "title": "Docs", "status": "Ideias"}},
		"Modelos/Projeto/Issue.md":       {Text: "# {{key}} {{title}}\n\n## Critérios\n\n- [ ] \n", Meta: map[string]any{"title": "Issue"}},
	}
}

func withKey(m map[string]any, k string, v any) map[string]any {
	out := map[string]any{k: v}
	for mk, mv := range m {
		if mk != k {
			out[mk] = mv
		}
	}
	return out
}

func pmWith(extra map[string]ops.NoteIn) map[string]ops.NoteIn {
	n := pmNotes()
	for k, v := range extra {
		n[k] = v
	}
	return n
}

func init() {
	ext := ops.Ctx{Today: "2026-12-03", Seed: "p1"}
	wiki := ops.Ctx{Today: "2026-12-03", Seed: "p1", LinkStyle: "wiki"}
	inl := ops.Ctx{Today: "2026-12-03", Seed: "p1", Frontmatter: "inline"}
	id1 := ops.BlockID("p1", 1)
	inlProject := "---\nlumi: project\nkey: WEB\ntitle: Web\n---\n# Web\n"
	inlBacklog := "---\nkanban-plugin: board\n---\n## Ideias\n\n- [ ] Algo\n\n## Pronto\n\n"
	register("projects", append([]C{
		// ---- milestone.create
		{Name: "milestone.create/external", Op: "milestone.create", Ctx: ext, Notes: pmNotes(),
			Args: `{"project":"proj/app","name":"RC","due":"2026-12-15","goal":"Release candidate","description":"Tudo pronto para o GA."}`,
			Outs: map[string]string{"proj/app/milestones/RC.md": "# RC\n\nTudo pronto para o GA.\n"}},
		{Name: "milestone.create/inline", Op: "milestone.create", Ctx: inl, Tags: []string{"inline"},
			Change: noteFileChange, ChangesFor: noteFileClients,
			Notes: map[string]ops.NoteIn{"web/project.md": {Text: inlProject}},
			Args:  `{"project":"web/project.md","name":"Lançamento: v1","due":"2027-01-10"}`,
			Outs:  map[string]string{"web/milestones/Lançamento v1.md": "---\ndue: 2027-01-10\nlumi: milestone\nstatus: aberto\ntitle: \"Lançamento: v1\"\n---\n\n# Lançamento: v1\n"}},
		{Name: "milestone.create/exists", Op: "milestone.create", Ctx: ext, Notes: pmNotes(),
			Args: `{"project":"proj/app","name":"Beta"}`, Err: ops.ErrConflict},
		{Name: "milestone.create/bad-date", Op: "milestone.create", Ctx: ext, Notes: pmNotes(),
			Args: `{"project":"proj/app","name":"X","due":"2026-02-30"}`, Err: ops.ErrInvalidArgs},
		{Name: "milestone.create/no-project", Op: "milestone.create", Ctx: ext, Notes: pmNotes(),
			Args: `{"project":"proj/outro","name":"X"}`, Err: ops.ErrNotFound},

		// ---- epic.create
		{Name: "epic.create/markdown-link", Op: "epic.create", Ctx: ext, Notes: pmNotes(),
			Args: `{"project":"proj/app","name":"Pagamentos","milestone":"GA","owner":"@bia","color":"warning","start":"2026-12-07","target":"2026-12-20"}`,
			Outs: map[string]string{"proj/app/epicos/Pagamentos.md": "# Pagamentos\n"}},
		{Name: "epic.create/wiki-link", Op: "epic.create", Ctx: wiki, Notes: pmNotes(),
			Args: `{"project":"proj/app","name":"Busca","milestone":"proj/app/milestones/GA.md"}`,
			Outs: map[string]string{"proj/app/epicos/Busca.md": "# Busca\n"}},
		{Name: "epic.create/missing-milestone", Op: "epic.create", Ctx: ext, Notes: pmNotes(),
			Args: `{"project":"proj/app","name":"X","milestone":"Nenhum"}`, Err: ops.ErrNotFound},
		{Name: "epic.create/target-before-start", Op: "epic.create", Ctx: ext, Notes: pmNotes(),
			Args: `{"project":"proj/app","name":"X","start":"2026-12-10","target":"2026-12-01"}`, Err: ops.ErrInvalidArgs},

		// ---- issue.create
		{Name: "issue.create/backlog-card", Op: "issue.create", Ctx: ext, Notes: pmNotes(),
			Args: `{"project":"proj/app","title":"Cadastro","est":3,"priority":"p2","labels":["web","#auth"],"epic":"Auth"}`,
			Outs: map[string]string{
				"proj/app/notas/APP-6 Cadastro.md": "# Cadastro\n",
				"proj/app/backlog.md":              rep(pmBacklog, "- [ ] Avulso [est:: 2]\n", "- [ ] Avulso [est:: 2]\n- [ ] [APP-6 Cadastro](<notas/APP-6 Cadastro.md>) ^"+id1+"\n"),
			}},
		{Name: "issue.create/sprint-lane-wiki", Op: "issue.create", Ctx: wiki, Notes: pmNotes(),
			Args: `{"project":"proj/app","title":"Busca","sprint":"2026-S49","lane":"Fazendo","assignee":"@bia","due":"2026-12-05","milestone":"[GA](../milestones/GA.md)"}`,
			Outs: map[string]string{
				"proj/app/notas/APP-6 Busca.md": "# Busca\n",
				"proj/app/sprints/2026-S49.md":  rep(pmS49, "➕ 2026-12-02\n", "➕ 2026-12-02\n- [ ] [[APP-6 Busca]] ^"+id1+"\n"),
			}},
		{Name: "issue.create/no-card-body", Op: "issue.create", Ctx: ext, Notes: pmNotes(),
			Args: `{"project":"proj/app","title":"Pesquisa / UX?","card":false,"body":"Entrevistar 5 pessoas."}`,
			Outs: map[string]string{"proj/app/notas/APP-6 Pesquisa UX.md": "# Pesquisa / UX?\n\nEntrevistar 5 pessoas.\n"}},
		{Name: "issue.create/template", Op: "issue.create", Ctx: ext, Notes: pmNotes(),
			Args: `{"project":"proj/app","title":"Relatório","card":false,"template":"Modelos/Projeto/Issue.md"}`,
			Outs: map[string]string{"proj/app/notas/APP-6 Relatório.md": "# APP-6 Relatório\n\n## Critérios\n\n- [ ] \n"}},
		{Name: "issue.create/folder-rule-template", Op: "issue.create",
			Ctx:   ops.Ctx{Today: "2026-12-03", Seed: "p1", Rules: []ops.FolderRule{{Folder: "proj/app/notas", Template: "Modelos/Projeto/Issue.md"}}},
			Notes: pmNotes(),
			Args:  `{"project":"proj/app","title":"Busca","card":false}`,
			Outs:  map[string]string{"proj/app/notas/APP-6 Busca.md": "# APP-6 Busca\n\n## Critérios\n\n- [ ] \n"}},
		// the body goes to the template's {{cursor}}, else under its
		// "Descrição" heading, else after it (SPEC-PROJECTS §3)
		{Name: "issue.create/template-body-cursor", Op: "issue.create", Ctx: ext,
			Notes: pmWith(map[string]ops.NoteIn{"Modelos/Projeto/Issue cursor.md": {
				Text: "# {{key}} {{title}}\n\nProjeto: {{project}}\n\n## Descrição\n\n{{cursor}}\n\n## Critérios\n\n- [ ] \n",
				Meta: map[string]any{"title": "Issue", "tags": []any{"{{key}}"}}}}),
			Args: `{"project":"proj/app","title":"Relatório","card":false,"template":"Modelos/Projeto/Issue cursor.md","body":"Entrevistar 5 pessoas."}`,
			Outs: map[string]string{"proj/app/notas/APP-6 Relatório.md": "# APP-6 Relatório\n\nProjeto: App\n\n## Descrição\n\nEntrevistar 5 pessoas.\n\n## Critérios\n\n- [ ] \n"}},
		{Name: "issue.create/template-body-descricao", Op: "issue.create", Ctx: ext,
			Notes: pmWith(map[string]ops.NoteIn{"Modelos/Projeto/Issue desc.md": {
				Text: "# {{key}} {{title}}\n\n### descricao\n\nContexto.\n\n## Critérios\n\n- [ ] \n"}}),
			Args: `{"project":"proj/app","title":"Relatório","card":false,"template":"Modelos/Projeto/Issue desc.md","body":"Entrevistar."}`,
			Outs: map[string]string{"proj/app/notas/APP-6 Relatório.md": "# APP-6 Relatório\n\n### descricao\n\nContexto.\n\nEntrevistar.\n\n## Critérios\n\n- [ ] \n"}},
		{Name: "issue.create/template-body-empty-descricao", Op: "issue.create", Ctx: ext,
			Notes: pmWith(map[string]ops.NoteIn{"Modelos/Projeto/Issue vazio.md": {
				Text: "# {{key}}\n\n## Descrição\n\n## Critérios\n"}}),
			Args: `{"project":"proj/app","title":"Relatório","card":false,"template":"Modelos/Projeto/Issue vazio.md","body":"Entrevistar."}`,
			Outs: map[string]string{"proj/app/notas/APP-6 Relatório.md": "# APP-6\n\n## Descrição\n\nEntrevistar.\n\n## Critérios\n"}},
		{Name: "issue.create/template-body-append", Op: "issue.create", Ctx: ext, Notes: pmNotes(),
			Args: `{"project":"proj/app","title":"Relatório","card":false,"template":"Modelos/Projeto/Issue.md","body":"Entrevistar."}`,
			Outs: map[string]string{"proj/app/notas/APP-6 Relatório.md": "# APP-6 Relatório\n\n## Critérios\n\n- [ ] \n\nEntrevistar.\n"}},
		// card.promote into a project is an issue: {{key}}, {{project}}, lumi: issue
		{Name: "card.promote/project-issue-template", Op: "card.promote",
			Ctx: ops.Ctx{Today: "2026-12-03", Seed: "p1", Rules: []ops.FolderRule{{Folder: "proj/app/notas", Template: "Modelos/Projeto/Issue tpl.md"}}},
			Notes: pmWith(map[string]ops.NoteIn{"Modelos/Projeto/Issue tpl.md": {
				Text: "# {{key}} {{title}}\n\nProjeto: {{project}}\n",
				Meta: map[string]any{"title": "Issue", "tags": []any{"{{key}}"}}}}),
			Args: `{"board":"proj/app/backlog.md","card":{"lane":"Ideias","h":"{{h:- [ ] Avulso [est:: 2]}}","i":1}}`,
			Outs: map[string]string{
				"proj/app/notas/APP-6 Avulso.md": "# APP-6 Avulso\n\nProjeto: App\n",
				"proj/app/backlog.md":            rep(pmBacklog, "- [ ] Avulso [est:: 2]", "- [ ] [Avulso](<notas/APP-6 Avulso.md>) [est:: 2] ^"+id1),
			}},
		{Name: "issue.create/inline", Op: "issue.create", Ctx: inl, Tags: []string{"inline"},
			Change: noteFileChange, ChangesFor: noteFileClients,
			Notes: map[string]ops.NoteIn{"web/project.md": {Text: inlProject}, "web/backlog.md": {Text: inlBacklog}},
			Args:  `{"project":"web","title":"Tema escuro","est":2}`,
			Outs: map[string]string{
				"web/notas/WEB-1 Tema escuro.md": "---\nest: 2\nlumi: issue\nstatus: Ideias\ntitle: Tema escuro\n---\n\n# Tema escuro\n",
				"web/backlog.md":                 rep(inlBacklog, "- [ ] Algo\n", "- [ ] Algo\n- [ ] [WEB-1 Tema escuro](<notas/WEB-1 Tema escuro.md>) ^"+id1+"\n"),
			}},
		{Name: "issue.create/unknown-epic", Op: "issue.create", Ctx: ext, Notes: pmNotes(),
			Args: `{"project":"proj/app","title":"X","epic":"Nada"}`, Err: ops.ErrNotFound},
		{Name: "issue.create/no-key", Op: "issue.create", Ctx: ext,
			Notes: map[string]ops.NoteIn{"p/project.md": {Text: "", Meta: map[string]any{"lumi": "project"}}},
			Args:  `{"project":"p","title":"X","card":false}`, Err: ops.ErrInvalidArgs},

		// ---- issue.set
		{Name: "issue.set/assignee", Op: "issue.set", Ctx: ext, Notes: pmNotes(),
			Args: `{"issue":"proj/app/notas/APP-2 Logout.md","field":"assignee","value":"@bia"}`,
			Outs: map[string]string{"proj/app/notas/APP-2 Logout.md": "# Logout\n"}},
		{Name: "issue.set/same-value-noop", Op: "issue.set", Ctx: ext, Notes: pmNotes(),
			Args: `{"issue":"proj/app/notas/APP-2 Logout.md","field":"assignee","value":"ana"}`, Outs: map[string]string{}},
		{Name: "issue.set/milestone-link", Op: "issue.set", Ctx: ext, Notes: pmNotes(),
			Args: `{"issue":"proj/app/notas/APP-2 Logout","field":"milestone","value":"Beta"}`,
			Outs: map[string]string{"proj/app/notas/APP-2 Logout.md": "# Logout\n"}},
		{Name: "issue.set/unset-due", Op: "issue.set", Ctx: ext, Notes: pmNotes(),
			Args: `{"issue":"proj/app/notas/APP-3 Perfil.md","field":"due","value":null}`,
			Outs: map[string]string{"proj/app/notas/APP-3 Perfil.md": "# Perfil\n"}},
		{Name: "issue.set/status-moves-card", Op: "issue.set", Ctx: ext, Notes: pmNotes(),
			Args: `{"issue":"proj/app/notas/APP-2 Logout.md","field":"status","value":"fazendo"}`,
			Outs: map[string]string{
				"proj/app/notas/APP-2 Logout.md": "# Logout\n",
				"proj/app/sprints/2026-S49.md": rep(rep(pmS49, "- [ ] [APP-2 Logout](<../notas/APP-2 Logout.md>) ^o2\n", ""),
					"➕ 2026-12-02\n", "➕ 2026-12-02\n- [ ] [APP-2 Logout](<../notas/APP-2 Logout.md>) ^o2\n"),
			}},
		{Name: "issue.set/sprint-from-backlog", Op: "issue.set", Ctx: ext, Notes: pmNotes(),
			Args: `{"issue":"proj/app/notas/APP-5 Docs.md","field":"sprint","value":"2026-S49"}`,
			Outs: map[string]string{
				"proj/app/sprints/2026-S49.md": rep(pmS49, "^o2\n", "^o2\n- [ ] [APP-5 Docs](<../notas/APP-5 Docs.md>) ^d5\n"),
				"proj/app/notas/APP-5 Docs.md": "# Docs\n",
				"proj/app/backlog.md":          rep(pmBacklog, "- [ ] [APP-5 Docs](<notas/APP-5 Docs.md>) ^d5\n", ""),
			}},
		{Name: "issue.set/sprint-null-to-backlog", Op: "issue.set", Ctx: ext, Notes: pmNotes(),
			Args: `{"issue":"proj/app/notas/APP-3 Perfil.md","field":"sprint","value":null}`,
			Outs: map[string]string{
				"proj/app/backlog.md":            rep(pmBacklog, "- [ ] Avulso [est:: 2]\n", "- [ ] Avulso [est:: 2]\n- [/] [[APP-3 Perfil]] ^p3\n"),
				"proj/app/notas/APP-3 Perfil.md": "# Perfil\n",
				"proj/app/sprints/2026-S49.md":   rep(pmS49, "- [/] [[APP-3 Perfil]] ^p3\n", ""),
			}},
		{Name: "issue.set/labels-inline", Op: "issue.set", Ctx: inl, Tags: []string{"inline"},
			Notes: map[string]ops.NoteIn{"web/project.md": {Text: inlProject},
				"web/notas/WEB-1 Tema.md": {Text: "---\nlumi: issue\ntitle: Tema\nstatus: Ideias\n---\n# Tema\n"}},
			Args: `{"issue":"web/notas/WEB-1 Tema.md","field":"labels","value":"ui, #a11y"}`,
			Outs: map[string]string{"web/notas/WEB-1 Tema.md": "---\nlumi: issue\ntitle: Tema\nstatus: Ideias\nlabels:\n  - ui\n  - a11y\n---\n# Tema\n"}},
		{Name: "issue.set/bad-est", Op: "issue.set", Ctx: ext, Notes: pmNotes(),
			Args: `{"issue":"proj/app/notas/APP-2 Logout.md","field":"est","value":"muito"}`, Err: ops.ErrInvalidArgs},
		{Name: "issue.set/outside-project", Op: "issue.set", Ctx: ext,
			Notes: map[string]ops.NoteIn{"solta.md": {Text: "x"}},
			Args:  `{"issue":"solta.md","field":"status","value":"Feito"}`, Err: ops.ErrInvalidArgs},

		// ---- reads
		{Name: "project.status/full", Op: "project.status", Ctx: ext, Notes: pmNotes(),
			Args: `{"project":"proj/app"}`, Outs: map[string]string{}},
		{Name: "project.status/velocity-one", Op: "project.status", Ctx: ext, Notes: pmNotes(),
			Args: `{"project":"proj/app/project.md","velocity":1}`, Outs: map[string]string{}},
		{Name: "project.status/closing-folded", Op: "project.status", Ctx: ext,
			Notes: pmWith(map[string]ops.NoteIn{
				"proj/app/project.md":           {Text: "# App\n", Meta: withKey(pmMeta, "workflow", []any{"Ideias", "Fazendo", "Entregue"})},
				"proj/app/notas/APP-7 Cache.md": {Text: "# Cache\n", Meta: map[string]any{"lumi": "issue", "title": "Cache", "status": "CONCLUÍDA", "est": 2.0}},
				"proj/app/notas/APP-8 Busca.md": {Text: "# Busca\n", Meta: map[string]any{"lumi": "issue", "title": "Busca", "status": "entregue", "est": 1.0}},
				"proj/app/milestones/GA.md":     {Text: "# GA\n", Meta: map[string]any{"lumi": "milestone", "title": "GA", "status": "Arquivado", "due": "2026-12-01"}},
			}),
			Args: `{"project":"proj/app"}`, Outs: map[string]string{}},
		{Name: "roadmap.read/full", Op: "roadmap.read", Ctx: ext, Notes: pmNotes(),
			Args: `{"project":"proj/app"}`, Outs: map[string]string{}},
		{Name: "issue.list/all", Op: "issue.list", Ctx: ext, Notes: pmNotes(),
			Args: `{"project":"proj/app"}`, Outs: map[string]string{}},
		{Name: "issue.list/open-in-sprint", Op: "issue.list", Ctx: ext, Notes: pmNotes(),
			Args: `{"project":"proj/app","open":true,"sprint":"2026-S49"}`, Outs: map[string]string{}},
		{Name: "issue.list/by-epic-and-assignee", Op: "issue.list", Ctx: ext, Notes: pmNotes(),
			Args: `{"project":"proj/app","epic":"Auth","assignee":"@ana"}`, Outs: map[string]string{}},
		{Name: "issue.list/unknown-sprint", Op: "issue.list", Ctx: ext, Notes: pmNotes(),
			Args: `{"project":"proj/app","sprint":"2030-S01"}`, Err: ops.ErrNotFound},
		{Name: "roadmap.read/not-found", Op: "roadmap.read", Ctx: ext, Notes: pmNotes(),
			Args: `{"project":"proj/nada"}`, Err: ops.ErrNotFound},
	}, issueMoveCases()...))
}
