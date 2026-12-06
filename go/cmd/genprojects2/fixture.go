package main

import "github.com/ViniZap4/lumi-spec/go/ops"

type M = map[string]any

func N(meta M) ops.NoteIn { return ops.NoteIn{Meta: meta, Text: "# x\n"} }

func L(xs ...string) []any {
	out := make([]any, len(xs))
	for i, x := range xs {
		out[i] = x
	}
	return out
}

func merge(a, b M) M {
	out := M{}
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		out[k] = v
	}
	return out
}

func iss(key, title, typ, status string, projects []any, extra M) ops.NoteIn {
	return N(merge(M{"lumi": "issue", "key": key, "title": title, "type": typ, "status": status, "projects": projects}, extra))
}

// fx is the book most cases run on (model 2): four projects (one the
// overview), three cycles, a release and eight issues.
func fx() map[string]ops.NoteIn {
	return map[string]ops.NoteIn{
		"Projetos/Web.md":                 N(M{"lumi": "project", "title": "Web", "status": "active"}),
		"Projetos/Server.md":              N(M{"lumi": "project", "title": "Server", "status": "active"}),
		"Projetos/Apple.md":               N(M{"lumi": "project", "title": "Apple macOS", "status": "active"}),
		"Projetos/Visão geral.md":         N(M{"lumi": "project", "title": "Visão geral", "status": "active", "scope": "all"}),
		"Ciclos/2026-12 sem 2.md":         N(M{"lumi": "cycle", "title": "2026-12 sem 2", "start": "2026-12-07", "end": "2026-12-13", "status": "active"}),
		"Ciclos/2026-12 sem 3.md":         N(M{"lumi": "cycle", "title": "2026-12 sem 3", "start": "2026-12-14", "end": "2026-12-20", "status": "planned"}),
		"Ciclos/2026-11 sem 4.md":         N(M{"lumi": "cycle", "title": "2026-11 sem 4", "start": "2026-11-30", "end": "2026-12-06", "status": "closed"}),
		"Releases/v0.3.0.md":              N(M{"lumi": "release", "title": "v0.3.0", "due": "2026-12-20", "status": "open"}),
		"Issues/LUMI-30 Configurações.md": iss("LUMI-30", "Configurações", "epic", "doing", L("[[Web]]", "[[Server]]"), M{"rank": "C"}),
		"Issues/LUMI-41 S3 Escopo de conta.md": iss("LUMI-41", "S3 Escopo de conta", "feature", "doing", L("[[Web]]", "[[Server]]", "[[Apple]]"), M{
			"rank": "F", "parent": "[[LUMI-30 Configurações]]", "priority": "p1", "est": 5.0, "cycle": "[[2026-12 sem 2]]", "release": "[[v0.3.0]]",
			"assignee": "vinizap", "due": "2026-12-14", "labels": L("spec", "sync")}),
		"Issues/LUMI-42 Cache de ícones.md":       iss("LUMI-42", "Cache de ícones", "chore", "todo", L("[[Web]]"), M{"rank": "H", "due": "2026-12-09"}),
		"Issues/LUMI-43 Crash ao abrir canvas.md": iss("LUMI-43", "Crash ao abrir canvas", "bug", "backlog", L("[[Web]]"), M{"rank": "J", "labels": L("sync"), "assignee": "ana"}),
		"Issues/LUMI-100 Documentar API.md":       iss("LUMI-100", "Documentar API", "task", "backlog", L("[[Server]]"), M{"rank": "J"}),
		"Issues/LUMI-44 Tela de login.md": iss("LUMI-44", "Tela de login", "task", "done", L("[[Web]]"), M{
			"rank": "N", "parent": "[[LUMI-41 S3 Escopo de conta]]", "closed_at": "2026-12-01", "cycle": "[[2026-11 sem 4]]", "est": 3.0}),
		"Issues/LUMI-45 Sem projeto.md": iss("LUMI-45", "Sem projeto", "task", "backlog", L(), M{}),
		"Issues/LUMI-46 Sem rank.md":    iss("LUMI-46", "Sem rank", "task", "todo", L("[[Server]]"), M{}),
	}
}

func with(base map[string]ops.NoteIn, extra map[string]ops.NoteIn) map[string]ops.NoteIn {
	out := map[string]ops.NoteIn{}
	for k, v := range base {
		out[k] = v
	}
	for k, v := range extra {
		out[k] = v
	}
	return out
}

func without(base map[string]ops.NoteIn, paths ...string) map[string]ops.NoteIn {
	out := map[string]ops.NoteIn{}
	for k, v := range base {
		out[k] = v
	}
	for _, p := range paths {
		delete(out, p)
	}
	return out
}

func m2(extra ...func(*ops.Ctx)) ops.Ctx {
	c := ops.Ctx{Today: "2026-12-08", Me: "vinizap", Projects: &ops.ProjectsConfig{Model: 2, Prefix: "LUMI", Seq: 46}}
	for _, f := range extra {
		f(&c)
	}
	return c
}
