package main

// SPEC-QUADRO-VIVO (registry 1.9.0): task.progress, card.task.setStatus,
// board.flow.set, comment.*, the follow step of task gestures and the
// trail / flow_policy block of issue.move / issue.set.

import "github.com/ViniZap4/lumi-spec/go/ops"

var qvDoc = L(
	"# Issue",
	"",
	"- [x] Especificar",
	"- [ ] Implementar 📅 2026-12-05",
	"  - [ ] Testes",
	"- [-] Traduzir",
	"",
	"```",
	"- [ ] não conta",
	"```",
	"")

var qvComments = L(
	"# Nota",
	"",
	"Texto.",
	"",
	"## Comentários",
	"",
	"> [!comment]- @ana · 2026-12-07 21:02 ^c1",
	"> Primeiro.",
	"",
	"> [!comment]- @bia · 2026-12-07 21:20 · re ^c1 ^c2",
	"> Resposta.",
	"",
	"> [!comment] @ana · 2026-12-08 09:10 ^c3",
	"> Aberto.",
	"")

var qvBoard = L(
	"---",
	"kanban-plugin: board",
	"---",
	"",
	"## A fazer",
	"",
	"- [ ] Migrar TUI",
	"\t- [ ] parser",
	"\t- [ ] goldens",
	"",
	"",
	"## Fazendo",
	"",
	"",
	"## Revisão",
	"",
	"",
	"## Feito",
	"",
	"**Complete**",
	"- [x] Planejar",
	"",
	"",
	settings)

var qvFlowYAML = L(
	"lumi-flow:",
	"  steps: [ [A fazer], [Fazendo], [Revisão], [Feito] ]",
	"  to: {Revisão: [Feito, Fazendo]}",
	"  follow: {started: Fazendo, all_done: Revisão}",
	"")

func qvFlowRegistry() []ops.IssueStatus {
	st := func(n int) *int { return &n }
	to := func(ids ...string) *[]string { return &ids }
	return []ops.IssueStatus{
		{ID: "backlog", Name: "Backlog", Category: "backlog", Default: true, Step: st(0)},
		{ID: "todo", Name: "A fazer", Category: "todo", Step: st(1)},
		{ID: "doing", Name: "Fazendo", Category: "active", Step: st(2), To: to("review")},
		{ID: "review", Name: "Revisão", Category: "active", Step: st(3), To: to("done", "rejected")},
		{ID: "rejected", Name: "Reprovado", Category: "active", Step: st(3), To: to("doing")},
		{ID: "done", Name: "Feito", Category: "done", Step: st(4)},
		{ID: "canceled", Name: "Cancelado", Category: "canceled"},
	}
}

func init() {
	mdq := ops.Ctx{Kind: "markdown", Today: "2026-12-08"}
	author := ops.Ctx{Kind: "markdown", Author: "vinizap", Now: "2026-12-08T10:00:00-03:00", TZ: "America/Sao_Paulo"}
	agent := author
	agent.Agent = true
	bq := ops.Ctx{Kind: "board", Frontmatter: "inline", Today: "2026-12-08"}
	m2 := &ops.ProjectsConfig{Model: 2}
	issueCtx := func(status string, trail map[string]any) ops.Ctx {
		meta := map[string]any{"lumi": "issue", "key": "LUMI-7", "status": status}
		if trail != nil {
			meta["trail"] = trail
		}
		return ops.Ctx{Kind: "markdown", Projects: m2, Meta: meta, IssueStatuses: qvFlowRegistry(),
			Now: "2026-12-08T14:00:00-03:00", TZ: "America/Sao_Paulo", Today: "2026-12-08"}
	}
	issueText := L("# LUMI-7", "", "- [ ] a", "- [ ] b", "")
	register("quadro", []C{
		// ---- task.progress (read)
		{Name: "task.progress/counts", Op: "task.progress", Ctx: mdq, In: qvDoc, Out: qvDoc},
		// ---- comments
		{Name: "comment.list/threads", Op: "comment.list", Ctx: mdq, In: qvComments, Out: qvComments},
		{Name: "comment.add/appends", Op: "comment.add", Ctx: author, In: qvComments, Args: `{"body":"Novo **ponto**."}`,
			Out: qvComments + L("", "> [!comment] @vinizap · 2026-12-08 10:00 ^c4", "> Novo **ponto**.", "")},
		{Name: "comment.add/agent-new-section", Op: "comment.add", Ctx: agent, In: "# N\n\nCorpo.", Args: `{"body":"Resumo."}`,
			Out: L("# N", "", "Corpo.", "", "## Comentários", "", "> [!comment] @vinizap (agente) · 2026-12-08 10:00 ^c1", "> Resumo.", "")},
		{Name: "comment.add/no-author", Op: "comment.add", Ctx: mdq, In: qvComments, Args: `{"body":"x"}`, Err: "invalid_args"},
		{Name: "comment.add/author-arg-refused", Op: "comment.add", Ctx: author, In: qvComments, Args: `{"body":"x","author":"outro"}`, Err: "invalid_args"},
		{Name: "comment.reply/reopens-thread", Op: "comment.reply", Ctx: author, In: qvComments, Args: `{"re":"c2","body":"Ok."}`,
			Out: L("# Nota", "", "Texto.", "", "## Comentários", "",
				"> [!comment] @ana · 2026-12-07 21:02 ^c1", "> Primeiro.", "",
				"> [!comment] @bia · 2026-12-07 21:20 · re ^c1 ^c2", "> Resposta.", "",
				"> [!comment] @vinizap · 2026-12-08 10:00 · re ^c1 ^c4", "> Ok.", "",
				"> [!comment] @ana · 2026-12-08 09:10 ^c3", "> Aberto.", "")},
		{Name: "comment.resolve/thread", Op: "comment.resolve", Ctx: mdq, In: qvComments, Args: `{"id":"c3"}`,
			Out: rep(qvComments, "> [!comment] @ana · 2026-12-08 09:10 ^c3", "> [!comment]- @ana · 2026-12-08 09:10 ^c3")},
		{Name: "comment.resolve/idempotent", Op: "comment.resolve", Ctx: mdq, In: qvComments, Args: `{"id":"c1"}`, Out: qvComments},
		{Name: "comment.reopen/from-reply", Op: "comment.reopen", Ctx: mdq, In: qvComments, Args: `{"id":"c2"}`,
			Out: rep(rep(qvComments, "> [!comment]- @ana · 2026-12-07 21:02 ^c1", "> [!comment] @ana · 2026-12-07 21:02 ^c1"),
				"> [!comment]- @bia", "> [!comment] @bia")},
		{Name: "comment.resolve/unknown-id", Op: "comment.resolve", Ctx: mdq, In: qvComments, Args: `{"id":"c9"}`, Err: "stale_address"},
		{Name: "comment.edit/body-and-mark", Op: "comment.edit", Ctx: author, In: qvComments, Args: `{"id":"c3","body":"Aberto ainda.\n\nMais."}`,
			Out: rep(qvComments, "> [!comment] @ana · 2026-12-08 09:10 ^c3\n> Aberto.", "> [!comment] @ana · 2026-12-08 09:10 · editado ^c3\n> Aberto ainda.\n>\n> Mais.")},
		{Name: "comment.delete/root-keeps-replies", Op: "comment.delete", Ctx: author, In: qvComments, Args: `{"id":"c1"}`,
			Out: rep(qvComments, "> [!comment]- @ana · 2026-12-07 21:02 ^c1\n> Primeiro.\n\n", "")},
		// ---- card.task.setStatus and the board follow rule
		{Name: "card.task.setStatus/cycle", Op: "card.task.setStatus", Ctx: bq, In: qvBoard,
			Args: `{"card":{"lane":"A fazer","h":"{{h:- [ ] Migrar TUI\n\t- [ ] parser\n\t- [ ] goldens}}","i":0},"n":1,"cycle":true}`,
			Out:  rep(qvBoard, "\t- [ ] goldens", "\t- [/] goldens"), Tags: []string{"inline"}},
		{Name: "card.task.setStatus/follow-moves-card", Op: "card.task.setStatus", Ctx: bq,
			In:   rep(qvBoard, "kanban-plugin: board\n", "kanban-plugin: board\n"+qvFlowYAML),
			Args: `{"card":{"lane":"A fazer","h":"{{h:- [ ] Migrar TUI\n\t- [ ] parser\n\t- [ ] goldens}}","i":0},"n":0,"symbol":"/"}`,
			Out: rep(rep(rep(qvBoard, "kanban-plugin: board\n", "kanban-plugin: board\n"+qvFlowYAML),
				"- [ ] Migrar TUI\n\t- [ ] parser\n\t- [ ] goldens\n", ""),
				"## Fazendo\n\n", "## Fazendo\n\n- [ ] Migrar TUI\n\t- [/] parser\n\t- [ ] goldens\n"), Tags: []string{"inline"}},
		{Name: "card.task.setStatus/follow-false", Op: "card.task.setStatus", Ctx: bq,
			In:   rep(qvBoard, "kanban-plugin: board\n", "kanban-plugin: board\n"+qvFlowYAML),
			Args: `{"card":{"lane":"A fazer","h":"{{h:- [ ] Migrar TUI\n\t- [ ] parser\n\t- [ ] goldens}}","i":0},"n":0,"symbol":"/","follow":false}`,
			Out:  rep(rep(qvBoard, "kanban-plugin: board\n", "kanban-plugin: board\n"+qvFlowYAML), "\t- [ ] parser", "\t- [/] parser"), Tags: []string{"inline"}},
		{Name: "card.task.setStatus/no-such-task", Op: "card.task.setStatus", Ctx: bq, In: qvBoard,
			Args: `{"card":{"lane":"A fazer","h":"{{h:- [ ] Migrar TUI\n\t- [ ] parser\n\t- [ ] goldens}}","i":0},"n":5,"cycle":true}`, Err: "stale_address"},
		// ---- board.flow.set
		{Name: "board.flow.set/canonical", Op: "board.flow.set", Ctx: bq, In: qvBoard,
			Args: `{"flow":{"steps":[["A fazer"],["Fazendo"],["Revisão"],["Feito"]],"to":{"Revisão":["Feito","Fazendo"]},"follow":{"started":"Fazendo","all_done":"Revisão"}}}`,
			Out:  rep(qvBoard, "kanban-plugin: board\n", "kanban-plugin: board\n"+qvFlowYAML), Tags: []string{"inline"}},
		{Name: "board.flow.set/remove", Op: "board.flow.set", Ctx: bq, In: rep(qvBoard, "kanban-plugin: board\n", "kanban-plugin: board\n"+qvFlowYAML),
			Args: `{"flow":null}`, Out: qvBoard, Tags: []string{"inline"}},
		{Name: "lane.rename/keeps-flow", Op: "lane.rename", Ctx: bq, In: rep(qvBoard, "kanban-plugin: board\n", "kanban-plugin: board\n"+qvFlowYAML),
			Args: `{"lane":"Revisão","title":"Em revisão"}`,
			Out: rep(rep(rep(rep(qvBoard, "kanban-plugin: board\n", "kanban-plugin: board\n"+qvFlowYAML), "## Revisão", "## Em revisão"),
				"[Revisão], [Feito]", "[Em revisão], [Feito]"), "{Revisão: [Feito, Fazendo]}\n  follow: {started: Fazendo, all_done: Revisão}",
				"{Em revisão: [Feito, Fazendo]}\n  follow: {started: Fazendo, all_done: Em revisão}"), Tags: []string{"inline"}},
		{Name: "lane.delete/drops-from-flow", Op: "lane.delete", Ctx: bq, In: rep(qvBoard, "kanban-plugin: board\n", "kanban-plugin: board\n"+qvFlowYAML),
			Args: `{"lane":"Revisão"}`,
			Out: rep(rep(qvBoard, "kanban-plugin: board\n", "kanban-plugin: board\n"+L(
				"lumi-flow:",
				"  steps: [ [A fazer], [Fazendo], [Feito] ]",
				"  follow: {started: Fazendo, all_done: null}",
				"")), "## Revisão\n\n\n", ""), Tags: []string{"inline"}},
		{Name: "board.flow.set/unknown-lane", Op: "board.flow.set", Ctx: bq, In: qvBoard,
			Args: `{"flow":{"steps":[["A fazer"],["Bloqueado"]]}}`, Err: "invalid_args"},
		// LUMI-288: lane tones are SPEC-CORES-TIPOS §2 theme tone names (or palette 1-6), never hex
		{Name: "board.flow.set/theme-tones", Op: "board.flow.set", Ctx: bq, In: qvBoard,
			Args: `{"flow":{"steps":[["A fazer"],["Fazendo"],["Revisão"],["Feito"]],"tones":{"Feito":"success","Revisão":"danger-strong","Fazendo":"3"}}}`,
			Out:  rep(qvBoard, "kanban-plugin: board\n", "kanban-plugin: board\nlumi-flow:\n  steps: [ [A fazer], [Fazendo], [Revisão], [Feito] ]\n  tones: {Fazendo: 3, Revisão: danger-strong, Feito: success}\n"), Tags: []string{"inline"}},
		{Name: "board.flow.set/hex-tone-refused", Op: "board.flow.set", Ctx: bq, In: qvBoard,
			Args: `{"flow":{"steps":[["A fazer"],["Feito"]],"tones":{"Feito":"#22aa55"}}}`, Err: "invalid_args"},
		{Name: "board.flow.set/unknown-tone-refused", Op: "board.flow.set", Ctx: bq, In: qvBoard,
			Args: `{"flow":{"steps":[["A fazer"],["Feito"]],"tones":{"Feito":"verde"}}}`, Err: "invalid_args"},
		// ---- task gestures carry the follow step on an issue (projects.model 2)
		{Name: "task.toggle/issue-follow-started", Op: "task.toggle", Ctx: issueCtx("todo", nil), In: issueText,
			Args: `{"task":{"h":"{{h:- [ ] a}}","n":0}}`, Out: rep(issueText, "- [ ] a", "- [x] a")},
		{Name: "task.setStatus/issue-follow-all-done", Op: "task.setStatus", Ctx: issueCtx("doing", map[string]any{"path": "todo doing", "returns": 0, "visits": "doing:1 todo:1", "at": "2026-12-08T13:00:00-03:00"}),
			In:   rep(issueText, "- [ ] a", "- [x] a"),
			Args: `{"task":{"h":"{{h:- [ ] b}}","n":0},"symbol":"x"}`, Out: rep(rep(issueText, "- [ ] a", "- [x] a"), "- [ ] b", "- [x] b")},
		{Name: "task.toggle/issue-follow-off", Op: "task.toggle", Ctx: issueCtx("todo", nil), In: issueText,
			Args: `{"task":{"h":"{{h:- [ ] a}}","n":0},"follow":false}`, Out: rep(issueText, "- [ ] a", "- [x] a")},
		{Name: "task.toggle/issue-never-pulls-back", Op: "task.toggle", Ctx: issueCtx("review", nil), In: issueText,
			Args: `{"task":{"h":"{{h:- [ ] a}}","n":0}}`, Out: rep(issueText, "- [ ] a", "- [x] a")},
	})
	// ---- issue.move / issue.set: trail and flow_policy block (multi-note)
	book := func(status string, trail map[string]any) map[string]ops.NoteIn {
		meta := map[string]any{"lumi": "issue", "key": "LUMI-7", "title": "Fluxo", "type": "task", "status": status, "projects": []any{}}
		if trail != nil {
			meta["trail"] = trail
		}
		return map[string]ops.NoteIn{"Issues/LUMI-7 Fluxo.md": {Text: "# Fluxo\n", Meta: meta}}
	}
	ctx2 := func(policy string) ops.Ctx {
		return ops.Ctx{Projects: m2, IssueStatuses: qvFlowRegistry(), FlowPolicy: policy,
			Now: "2026-12-08T14:00:00-03:00", TZ: "America/Sao_Paulo", Today: "2026-12-08"}
	}
	register("quadro-issues", []C{
		{Name: "issue.move/writes-trail", Op: "issue.move", Ctx: ctx2(""), Notes: book("doing", nil),
			Args: `{"issue":"LUMI-7","status":"review"}`, Outs: map[string]string{"Issues/LUMI-7 Fluxo.md": "# Fluxo\n"}},
		{Name: "issue.move/correction-within-30s", Op: "issue.move", Ctx: ctx2(""),
			Notes: book("review", map[string]any{"at": "2026-12-08T13:59:50-03:00", "path": "doing review", "returns": 0, "visits": "doing:1 review:1"}),
			Args:  `{"issue":"LUMI-7","status":"doing"}`, Outs: map[string]string{"Issues/LUMI-7 Fluxo.md": "# Fluxo\n"}},
		{Name: "issue.move/block-out-of-flow", Op: "issue.move", Ctx: ctx2("block"), Notes: book("todo", nil),
			Args: `{"issue":"LUMI-7","status":"done"}`, Err: "invalid_args"},
		{Name: "issue.move/block-cancel-is-free", Op: "issue.move", Ctx: ctx2("block"), Notes: book("todo", nil),
			Args: `{"issue":"LUMI-7","status":"canceled"}`, Outs: map[string]string{"Issues/LUMI-7 Fluxo.md": "# Fluxo\n"}},
		{Name: "issue.set/status-block-in-flow", Op: "issue.set", Ctx: ctx2("block"), Notes: book("review", nil),
			Args: `{"issue":"LUMI-7","field":"status","value":"rejected"}`, Outs: map[string]string{"Issues/LUMI-7 Fluxo.md": "# Fluxo\n"}},
	})
}
