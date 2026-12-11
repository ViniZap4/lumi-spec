package main

import "github.com/ViniZap4/lumi-spec/go/ops"

func v1Book() map[string]ops.NoteIn {
	return map[string]ops.NoteIn{
		"proj/app/project.md":           {Text: "# App\n", Meta: M{"cadence": "1w", "key": "APP", "lumi": "project", "start": "2026-11-23", "status": "active", "target": "2026-12-31", "title": "App"}},
		"proj/app/backlog.md":           {Text: "## Ideias\n\n- [ ] Avulso [est:: 2]\n\n## Pronto\n\n", Kind: "board"},
		"proj/app/epicos/Auth.md":       {Text: "# Auth\n", Meta: M{"color": "4", "lumi": "epic", "milestone": "[Beta](../milestones/Beta.md)", "status": "aberto", "title": "Auth"}},
		"proj/app/milestones/Beta.md":   {Text: "# Beta\n", Meta: M{"due": "2026-12-01", "lumi": "milestone", "status": "aberto", "title": "Beta"}},
		"proj/app/notas/APP-1 Login.md": {Text: "# Login\n", Meta: M{"epic": "[Auth](../epicos/Auth.md)", "est": 3, "lumi": "issue", "status": "Feito", "title": "Login"}},
		"proj/app/notas/APP-2 Bug.md":   {Text: "# Bug\n", Meta: M{"lumi": "issue", "status": "Fazendo", "title": "Bug", "labels": L("bug")}},
		"proj/app/notas/APP-3 Odd.md":   {Text: "# Odd\n", Meta: M{"lumi": "issue", "status": "Bloqueado", "title": "Odd"}},
		"proj/app/sprints/2026-S48.md": {Text: "## A fazer\n\n\n## Feito\n\n**Complete**\n- [x] [APP-1 Login](<../notas/APP-1 Login.md>) ^l1\n- [x] Ajuste [est:: 2]\n", Kind: "board",
			Meta: M{"end": "2026-11-29", "lumi": "sprint", "start": "2026-11-23", "status": "closed"}},
		"web/project.md":          {Text: "# Web\n", Meta: M{"key": "WEB", "lumi": "project", "title": "Web", "status": "active"}},
		"web/milestones/Beta.md":  {Text: "# Beta\n", Meta: M{"due": "2026-11-30", "lumi": "milestone", "status": "aberto", "title": "Beta"}},
		"web/notas/WEB-1 Tema.md": {Text: "# Tema\n", Meta: M{"lumi": "issue", "status": "Pronto", "title": "Tema", "milestone": "[Beta](../milestones/Beta.md)"}},
		"solta.md":                {Text: "x"},
	}
}

func migCtx() ops.Ctx {
	return ops.Ctx{Today: "2026-12-08", Projects: &ops.ProjectsConfig{Prefix: "APP"}}
}

func migrateFile() any {
	b := v1Book()
	ctx := migCtx()
	plain := func(name, args string, c OC) OC {
		c.Name, c.Op, c.Args, c.Notes = name, "project.migrate", args, b
		if c.Ctx.Today == "" {
			c.Ctx = ctx
		}
		if c.Err == "" && c.Steps == 0 && c.Meta == nil {
			c.Steps = -1
		}
		return c
	}
	cs := []OC{
		plain("dry-run-all-writes-nothing", `{}`, OC{Steps: 0, Meta: map[string]M{}, Result: M{"dry_run": true, "prefix": "APP"}}),
		plain("dry-run-one-project", `{"project":"proj/app","dry_run":true}`, OC{Steps: 0, Meta: map[string]M{}, Result: M{"dry_run": true}}),
		plain("needs-a-mapping-for-an-unknown-status", `{"project":"proj/app"}`, OC{Err: ops.ErrConflict}),
		plain("converts-one-project-in-place", `{"project":"proj/app","map":{"Bloqueado":"review"}}`, OC{Steps: -1, Rerun: true,
			Meta: map[string]M{
				"proj/app/notas/APP-1 Login.md": {"key": "APP-1", "status": "done", "type": "task", "projects": L("Projetos/App.md"), "parent": "proj/app/epicos/Auth.md", "release": "Releases/Beta.md", "cycle": "Ciclos/2026-S48.md"},
				"proj/app/notas/APP-2 Bug.md":   {"status": "doing", "type": "bug", "projects": L("Projetos/App.md")},
				"proj/app/notas/APP-3 Odd.md":   {"status": "review", "type": "task", "projects": L("Projetos/App.md")},
				"Releases/Beta.md":              {"lumi": "release", "title": "Beta", "due": "2026-12-01", "status": "open"},
				"Ciclos/2026-S48.md":            {"lumi": "cycle", "title": "2026-S48", "start": "2026-11-23", "end": "2026-11-29", "status": "closed"},
			}}),
		plain("cards-are-not-promoted-on-request", `{"project":"proj/app","map":{"Bloqueado":"review"},"promote_cards":false}`, OC{Steps: -1, Result: M{"promoted_cards": []any{}}}),
		plain("unknown-project", `{"project":"proj/nada"}`, OC{Err: ops.ErrNotFound}),
		plain("already-on-model-2", `{}`, OC{Err: ops.ErrUnsupportedModel, Ctx: m2()}),
		plain("second-project-merges-the-release-by-name", `{"project":"web"}`, OC{Steps: -1, Rerun: true,
			Meta: map[string]M{"web/notas/WEB-1 Tema.md": {"status": "todo", "projects": L("Projetos/Web.md"), "release": "Releases/Beta.md"}, "Releases/Beta.md": {"lumi": "release", "title": "Beta", "due": "2026-11-30"}}}),
	}
	// LUMI-287: a v1 project folder nested in the v2 projects folder is still v1
	nested := map[string]ops.NoteIn{
		"Projetos/Lumi App/project.md":           {Text: "# Lumi App\n", Meta: M{"key": "LUMI", "lumi": "project", "status": "active", "title": "Lumi App"}},
		"Projetos/Lumi App/notas/LUMI-1 Tema.md": {Text: "# Tema\n", Meta: M{"lumi": "issue", "status": "Feito", "title": "Tema"}},
		"Projetos/project.md":                    {Text: "# project\n", Meta: M{"lumi": "project", "title": "project"}},
	}
	nctx := ops.Ctx{Today: "2026-12-08"}
	cs = append(cs,
		OC{Name: "nested-in-the-projects-folder-is-still-v1", Op: "project.migrate", Ctx: nctx, Args: `{}`, Notes: nested, Steps: 0, Meta: map[string]M{}, Result: M{"dry_run": true, "prefix": "LUMI"}},
		OC{Name: "nested-in-the-projects-folder-dry-run-one", Op: "project.migrate", Ctx: nctx, Args: `{"project":"Projetos/Lumi App","dry_run":true}`, Notes: nested, Steps: 0, Meta: map[string]M{}, Result: M{"dry_run": true}},
		OC{Name: "nested-in-the-projects-folder-converts", Op: "project.migrate", Ctx: nctx, Args: `{"project":"Projetos/Lumi App/project.md"}`, Notes: nested, Steps: -1,
			Meta: map[string]M{"Projetos/Lumi App/notas/LUMI-1 Tema.md": {"status": "done", "projects": L("Projetos/Lumi App.md")}}},
		OC{Name: "direct-child-of-the-projects-folder-is-not-v1", Op: "project.migrate", Ctx: nctx, Args: `{"project":"Projetos"}`, Notes: nested, Err: ops.ErrNotFound},
	)
	// LUMI-288 (Exemplos): a nested v1 project whose milestones and sprints
	// become same-named releases and cycles. Phase 1 converges: the second
	// run over its own result writes nothing and reports no merge, and the
	// finish finds nothing unconverted.
	ex := map[string]ops.NoteIn{
		"Projetos/Lumi App/project.md": {Text: "# Lumi App\n", Meta: M{"key": "LUMI", "lumi": "project", "status": "active", "title": "Lumi App", "workflow": L("A fazer", "Fazendo", "Feito")}},
		"Projetos/Lumi App/milestones/Beta fechado.md": {Text: "# Beta fechado\n\nConvites e onboarding.\n",
			Meta: M{"due": "2026-12-18", "goal": "10 pessoas", "lumi": "milestone", "status": "aberto", "title": "Beta fechado"}},
		"Projetos/Lumi App/milestones/Protótipo.md": {Text: "# Protótipo\n\nSó para o time.\n",
			Meta: M{"due": "2026-11-26", "lumi": "milestone", "status": "concluído", "title": "Protótipo"}},
		"Projetos/Lumi App/sprints/Sprint 1 · Fundação.md": {Text: "## A fazer\n\n\n## Feito\n\n**Complete**\n- [x] [LUMI-1 Editor](<../notas/LUMI-1 Editor.md>) ^a1\n", Kind: "board",
			Meta: M{"end": "2026-11-27", "goal": "Editor básico", "lumi": "sprint", "start": "2026-11-16", "status": "closed", "title": "Sprint 1 · Fundação"}},
		"Projetos/Lumi App/notas/LUMI-1 Editor.md":   {Text: "# Editor\n", Meta: M{"lumi": "issue", "milestone": "[Protótipo](../milestones/Protótipo.md)", "status": "Feito", "title": "Editor"}},
		"Projetos/Lumi App/notas/LUMI-2 Convites.md": {Text: "# Convites\n", Meta: M{"lumi": "issue", "milestone": "[Beta fechado](<../milestones/Beta fechado.md>)", "status": "A fazer", "title": "Convites"}},
	}
	exMerged := convertedBook(ex, nctx, "", `{"project":"Projetos/Lumi App/project.md"}`)
	cs = append(cs,
		OC{Name: "nested-milestones-become-same-named-releases", Op: "project.migrate", Ctx: nctx, Args: `{"project":"Projetos/Lumi App/project.md"}`, Notes: ex, Steps: -1, Rerun: true,
			Meta: map[string]M{
				"Releases/Beta fechado.md":                     {"lumi": "release", "due": "2026-12-18", "goal": "10 pessoas", "status": "open"},
				"Releases/Protótipo.md":                        {"lumi": "release", "due": "2026-11-26", "status": "released"},
				"Ciclos/Sprint 1 · Fundação.md":                {"lumi": "cycle", "start": "2026-11-16", "end": "2026-11-27", "status": "closed"},
				"Projetos/Lumi App/milestones/Beta fechado.md": {"legacy": "release", "release": "Releases/Beta fechado.md"},
				"Projetos/Lumi App/notas/LUMI-1 Editor.md":     {"status": "done", "release": "Releases/Protótipo.md", "cycle": "Ciclos/Sprint 1 · Fundação.md"},
				"Projetos/Lumi App/notas/LUMI-2 Convites.md":   {"status": "todo", "release": "Releases/Beta fechado.md"},
			}},
		OC{Name: "nested-milestones-merged-into-same-named-releases-rerun-is-a-no-op", Op: "project.migrate", Ctx: nctx, Args: `{"project":"Projetos/Lumi App/project.md"}`, Notes: exMerged, Steps: 0,
			Meta: map[string]M{}, Result: M{"edits": []any{}, "creates": []any{}, "merges": []any{}}},
		OC{Name: "nested-milestones-merged-into-same-named-releases-finish", Op: "project.migrate", Ctx: nctx, Args: `{"finish":true}`, Notes: exMerged, Steps: -1,
			Meta: map[string]M{"Projetos/Lumi App.md": {"legacy_key": "LUMI", "key": nil}}, Absent: []string{"Projetos/Lumi App/project.md"}},
	)
	// the finishing phase, run on a book already converted by phase 1
	conv := convertedBook(convertedBook(b, ctx, "", `{"project":"proj/app","map":{"Bloqueado":"review"}}`), ctx, "", `{"project":"web"}`)
	cs = append(cs, OC{Name: "finish-moves-the-project-notes-and-flips-the-book", Op: "project.migrate", Ctx: ctx, Args: `{"finish":true}`, Notes: conv, Steps: -1, Result: M{}})
	return map[string]any{"version": 1, "today": "2026-12-08", "cases": runCases(cs)}
}

// convertedBook applies a phase-1 plan so phase 2 has something to start from.
func convertedBook(b map[string]ops.NoteIn, ctx ops.Ctx, _ string, args string) map[string]ops.NoteIn {
	res, err := ops.RunMulti("project.migrate", ops.MultiIn{Notes: b}, []byte(args), ctx)
	if err != nil {
		fail("convertedBook: %v", err)
		return b
	}
	out, aerr := ops.ApplyMultiOutput(b, res)
	if aerr != nil {
		fail("convertedBook apply: %v", aerr)
		return b
	}
	return out
}
