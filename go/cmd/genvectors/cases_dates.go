package main

// SPEC-DATES ops: date.set, recurrence in task.toggle / card.toggle,
// canvas.layout timeline, daily.open, agenda.read.

import "github.com/ViniZap4/lumi-spec/go/ops"

var dtDoc = L(
	"# Semana",
	"",
	"- [ ] Pagar aluguel",
	"- [ ] Relatório [due:: 2026-12-10]",
	"- [ ] Ligar para Ana 📅 2026-12-04 ^ana01",
	"- [ ] Reunião 📅 2026-12-08 (@2026-12-08)",
	"- [ ] Consulta 📅 2026-12-09 (@2026-12-09 15:00)",
	"",
	"```",
	"- [ ] Exemplo 📅 2026-12-01",
	"```",
	"")

const (
	dtPagar    = `{{h:- [ ] Pagar aluguel}}`
	dtRelat    = `{{h:- [ ] Relatório [due:: 2026-12-10]}}`
	dtReuniao  = `{{h:- [ ] Reunião 📅 2026-12-08 (@2026-12-08)}}`
	dtConsulta = `{{h:- [ ] Consulta 📅 2026-12-09 (@2026-12-09 15:00)}}`
)

var dtBoard = L(
	"## A fazer",
	"",
	"- [ ] Revisar PR @{2026-12-05} #p1",
	"- [ ] Planejar sprint 📅 2026-12-07",
	"- [ ] Backup semanal @{2026-12-04} @@{22:00} 🔁 every week",
	"\tconferir o disco",
	"",
	"",
	"## Feito",
	"",
	"**Complete**",
	"- [x] Deploy @{2026-12-01}",
	"",
	"")

const (
	dtRevisar = `{{h:- [ ] Revisar PR @{2026-12-05} #p1}}`
	dtPlanej  = `{{h:- [ ] Planejar sprint 📅 2026-12-07}}`
	dtBackup  = `{{h:- [ ] Backup semanal @{2026-12-04} @@{22:00} 🔁 every week\n\tconferir o disco}}`
)

const (
	tn1 = `{"id":"t1","type":"text","text":"Lançamento 📅 2026-12-10","x":0,"y":0,"width":250,"height":60}`
	tn2 = `{"id":"t2","type":"text","text":"Kickoff 📅 2026-12-03","x":300,"y":0,"width":250,"height":60}`
	tn3 = `{"id":"t3","type":"text","text":"Beta 📅 2026-12-10 (@2026-12-10 09:00)","x":600,"y":0,"width":250,"height":60,"color":"4"}`
	tn4 = `{"id":"t4","type":"text","text":"Ideias soltas","x":0,"y":200,"width":250,"height":60}`
	tn5 = `{"id":"t5","type":"file","file":"Diário/2026-12-02.md","x":300,"y":200,"width":400,"height":400}`
	tn6 = `{"id":"t6","type":"text","text":"Retro 📅 2026-12-03","x":600,"y":200,"width":250,"height":60,"color":"4"}`
)

var dtCanvas = canvasText([]string{tn1, tn2, tn3, tn4, tn5, tn6}, nil)

var mdStamp = ops.Ctx{Kind: "markdown", Today: "2026-12-02"}

func init() {
	board := ops.Ctx{Kind: "board", Today: "2026-12-02"}
	inl := ops.Ctx{Kind: "markdown", Frontmatter: ops.FrontmatterInline, Today: "2026-12-02"}
	ext := ops.Ctx{Kind: "markdown", Meta: map[string]any{"title": "Viagem", "due": "2026-12-20"}}
	register("dates", []C{
		// ---- date.set on tasks (canonical Tasks emoji, existing forms kept)
		{Name: "date.set/task/add-due", Op: "date.set", Ctx: md, In: dtDoc,
			Args: `{"target":{"h":"` + dtPagar + `","n":0},"field":"due","value":"2026-12-05"}`,
			Out:  rep(dtDoc, "- [ ] Pagar aluguel", "- [ ] Pagar aluguel 📅 2026-12-05")},
		{Name: "date.set/task/dataview-keeps-form", Op: "date.set", Ctx: md, In: dtDoc,
			Args: `{"target":{"h":"` + dtRelat + `","n":0},"field":"due","value":"2026-12-11"}`,
			Out:  rep(dtDoc, "[due:: 2026-12-10]", "[due:: 2026-12-11]")},
		{Name: "date.set/task/clear-due", Op: "date.set", Ctx: md, In: dtDoc,
			Args: `{"target":{"id":"ana01"},"field":"due","value":null}`,
			Out:  rep(dtDoc, "Ligar para Ana 📅 2026-12-04 ^ana01", "Ligar para Ana ^ana01")},
		{Name: "date.set/task/add-before-block-id", Op: "date.set", Ctx: md, In: dtDoc,
			Args: `{"target":{"id":"ana01"},"field":"scheduled","value":"2026-12-03"}`,
			Out:  rep(dtDoc, "📅 2026-12-04 ^ana01", "📅 2026-12-04 ⏳ 2026-12-03 ^ana01")},
		{Name: "date.set/task/start", Op: "date.set", Ctx: md, In: dtDoc,
			Args: `{"target":{"h":"` + dtPagar + `","n":0},"field":"start","value":"2026-12-01"}`,
			Out:  rep(dtDoc, "- [ ] Pagar aluguel", "- [ ] Pagar aluguel 🛫 2026-12-01")},
		{Name: "date.set/task/time-creates-reminder", Op: "date.set", Ctx: md, In: dtDoc,
			Args: `{"target":{"id":"ana01"},"field":"time","value":"9:30"}`,
			Out:  rep(dtDoc, "📅 2026-12-04 ^ana01", "📅 2026-12-04 (@2026-12-04 09:30) ^ana01")},
		{Name: "date.set/task/time-on-dateonly-reminder", Op: "date.set", Ctx: md, In: dtDoc,
			Args: `{"target":{"h":"` + dtReuniao + `","n":0},"field":"time","value":"10:00"}`,
			Out:  rep(dtDoc, "(@2026-12-08)", "(@2026-12-08 10:00)")},
		{Name: "date.set/task/change-reminder-time", Op: "date.set", Ctx: md, In: dtDoc,
			Args: `{"target":{"h":"` + dtConsulta + `","n":0},"field":"time","value":"16:30"}`,
			Out:  rep(dtDoc, "(@2026-12-09 15:00)", "(@2026-12-09 16:30)")},
		{Name: "date.set/task/clear-time", Op: "date.set", Ctx: md, In: dtDoc,
			Args: `{"target":{"h":"` + dtConsulta + `","n":0},"field":"time","value":null}`,
			Out:  rep(dtDoc, "(@2026-12-09 15:00)", "(@2026-12-09)")},
		{Name: "date.set/task/time-needs-due", Op: "date.set", Ctx: md, In: dtDoc,
			Args: `{"target":{"h":"` + dtPagar + `","n":0},"field":"time","value":"10:00"}`, Err: ops.ErrInvalidArgs},
		{Name: "date.set/task/remind", Op: "date.set", Ctx: md, In: dtDoc,
			Args: `{"target":{"h":"` + dtPagar + `","n":0},"field":"remind","value":"2026-12-05 08:00"}`,
			Out:  rep(dtDoc, "- [ ] Pagar aluguel", "- [ ] Pagar aluguel (@2026-12-05 08:00)")},
		{Name: "date.set/task/replace-reminder", Op: "date.set", Ctx: md, In: dtDoc,
			Args: `{"target":{"h":"` + dtConsulta + `","n":0},"field":"remind","value":"2026-12-08"}`,
			Out:  rep(dtDoc, "(@2026-12-09 15:00)", "(@2026-12-08)")},
		{Name: "date.set/task/recurrence", Op: "date.set", Ctx: md, In: dtDoc,
			Args: `{"target":{"id":"ana01"},"field":"recurrence","value":"every  week"}`,
			Out:  rep(dtDoc, "📅 2026-12-04 ^ana01", "📅 2026-12-04 🔁 every week ^ana01")},
		{Name: "date.set/task/bad-recurrence", Op: "date.set", Ctx: md, In: dtDoc,
			Args: `{"target":{"id":"ana01"},"field":"recurrence","value":"every blue moon"}`, Err: ops.ErrInvalidArgs},
		{Name: "date.set/task/bad-date", Op: "date.set", Ctx: md, In: dtDoc,
			Args: `{"target":{"id":"ana01"},"field":"due","value":"2026-02-30"}`, Err: ops.ErrInvalidArgs},
		{Name: "date.set/task/end-is-for-notes", Op: "date.set", Ctx: md, In: dtDoc,
			Args: `{"target":{"id":"ana01"},"field":"end","value":"2026-12-30"}`, Err: ops.ErrInvalidArgs},
		{Name: "date.set/task/fenced-is-not-a-task", Op: "date.set", Ctx: md, In: dtDoc,
			Args: `{"target":{"h":"{{h:- [ ] Exemplo 📅 2026-12-01}}","n":0},"field":"due","value":"2026-12-02"}`, Err: ops.ErrStaleAddress},
		{Name: "date.set/task/non-bmp", Op: "date.set", Ctx: md, In: "- [ ] 🚀 Lançar 👩‍💻\n", Tags: []string{"non-bmp"},
			Args: `{"target":{"h":"{{h:- [ ] 🚀 Lançar 👩‍💻}}","n":0},"field":"due","value":"2026-12-10"}`,
			Out:  "- [ ] 🚀 Lançar 👩‍💻 📅 2026-12-10\n"},
		{Name: "date.set/task/idempotent", Op: "date.set", Ctx: md, In: dtDoc,
			Args: `{"target":{"id":"ana01"},"field":"due","value":"2026-12-04"}`, Out: dtDoc},
		// ---- date.set on cards (Kanban @{} / @@{})
		{Name: "date.set/card/emoji-keeps-form", Op: "date.set", Ctx: board, In: dtBoard,
			Args: `{"target":{"lane":"A fazer","h":"` + dtPlanej + `","i":1},"field":"due","value":"2026-12-08"}`,
			Out:  rep(dtBoard, "Planejar sprint 📅 2026-12-07", "Planejar sprint 📅 2026-12-08")},
		{Name: "date.set/card/kanban-due", Op: "date.set", Ctx: board, In: dtBoard,
			Args: `{"target":{"lane":"A fazer","h":"` + dtRevisar + `","i":0},"field":"due","value":"2026-12-06"}`,
			Out:  rep(dtBoard, "@{2026-12-05} #p1", "@{2026-12-06} #p1")},
		{Name: "date.set/card/add-time", Op: "date.set", Ctx: board, In: dtBoard,
			Args: `{"target":{"lane":"A fazer","h":"` + dtRevisar + `","i":0},"field":"time","value":"14:00"}`,
			Out:  rep(dtBoard, "@{2026-12-05} #p1", "@{2026-12-05} #p1 @@{14:00}")},
		{Name: "date.set/card/new-due-is-kanban", Op: "date.set", Ctx: board, In: rep(dtBoard, " @{2026-12-05}", ""),
			Args: `{"target":{"lane":"A fazer","h":"{{h:- [ ] Revisar PR #p1}}","i":0},"field":"due","value":"2026-12-06"}`,
			Out:  rep(dtBoard, "Revisar PR @{2026-12-05} #p1", "Revisar PR #p1 @{2026-12-06}")},
		{Name: "date.set/card/clear-kanban-due", Op: "date.set", Ctx: board, In: dtBoard,
			Args: `{"target":{"lane":"Feito","h":"{{h:- [x] Deploy @{2026-12-01\u007d}}","i":0},"field":"due","value":null}`,
			Out:  rep(dtBoard, "- [x] Deploy @{2026-12-01}", "- [x] Deploy")},
		{Name: "date.set/card/remind", Op: "date.set", Ctx: board, In: dtBoard,
			Args: `{"target":{"lane":"A fazer","h":"` + dtBackup + `","i":2},"field":"remind","value":"2026-12-04 21:30"}`,
			Out:  rep(dtBoard, "🔁 every week\n", "🔁 every week (@2026-12-04 21:30)\n")},
		{Name: "date.set/card/clear-recurrence", Op: "date.set", Ctx: board, In: dtBoard,
			Args: `{"target":{"lane":"A fazer","h":"` + dtBackup + `","i":2},"field":"recurrence","value":null}`,
			Out:  rep(dtBoard, " 🔁 every week", "")},
		{Name: "date.set/card/stale", Op: "date.set", Ctx: board, In: dtBoard,
			Args: `{"target":{"lane":"A fazer","h":"00000000","i":0},"field":"due","value":"2026-12-06"}`, Err: ops.ErrStaleAddress},
		// ---- date.set on canvas text nodes
		{Name: "date.set/canvas/node-due", Op: "date.set", Ctx: canvas, In: dtCanvas,
			Args: `{"target":{"node":"t4"},"field":"due","value":"2026-12-12"}`,
			Out:  rep(dtCanvas, `"Ideias soltas"`, `"Ideias soltas 📅 2026-12-12"`)},
		{Name: "date.set/canvas/node-change", Op: "date.set", Ctx: canvas, In: dtCanvas,
			Args: `{"target":{"node":"t2"},"field":"due","value":"2026-12-04"}`,
			Out:  rep(dtCanvas, "Kickoff 📅 2026-12-03", "Kickoff 📅 2026-12-04")},
		{Name: "date.set/canvas/file-node", Op: "date.set", Ctx: canvas, In: dtCanvas,
			Args: `{"target":{"node":"t5"},"field":"due","value":"2026-12-04"}`, Err: ops.ErrInvalidArgs},
		{Name: "date.set/canvas/missing-node", Op: "date.set", Ctx: canvas, In: dtCanvas,
			Args: `{"target":{"node":"zz"},"field":"due","value":"2026-12-04"}`, Err: ops.ErrStaleAddress},
		// ---- date.set on the note (frontmatter)
		{Name: "date.set/note/external", Op: "date.set", Ctx: ext, In: "# Viagem\n",
			Args: `{"target":{"note":true},"field":"start","value":"2026-12-18"}`, Out: "# Viagem\n"},
		{Name: "date.set/note/external-datetime", Op: "date.set", Ctx: ext, In: "# Viagem\n",
			Args: `{"target":{"note":true},"field":"due","value":"2026-12-20 9:00"}`, Out: "# Viagem\n"},
		{Name: "date.set/note/external-clear", Op: "date.set", Ctx: ext, In: "# Viagem\n",
			Args: `{"target":{"note":true},"field":"due","value":null}`, Out: "# Viagem\n"},
		{Name: "date.set/note/inline", Op: "date.set", Ctx: inl, In: "---\ntitle: Viagem\n---\n# Viagem\n",
			Args: `{"target":{"note":true},"field":"date","value":"2026-12-18"}`,
			Out:  "---\ntitle: Viagem\ndate: 2026-12-18\n---\n# Viagem\n", Tags: []string{"inline"}},
		{Name: "date.set/note/time-refused", Op: "date.set", Ctx: ext, In: "# Viagem\n",
			Args: `{"target":{"note":true},"field":"time","value":"10:00"}`, Err: ops.ErrInvalidArgs},
		// ---- recurrence (the completed occurrence is always stamped ✅)
		{Name: "task.toggle/recurring-inserts-next-above", Op: "task.toggle", Ctx: mdStamp,
			In:   "- [ ] Regar plantas 🔁 every week 📅 2026-12-07\n- [ ] Outra\n",
			Args: `{"task":{"h":"{{h:- [ ] Regar plantas 🔁 every week 📅 2026-12-07}}","n":0}}`,
			Out:  "- [ ] Regar plantas 🔁 every week 📅 2026-12-14\n- [x] Regar plantas 🔁 every week 📅 2026-12-07 ✅ 2026-12-02\n- [ ] Outra\n"},
		{Name: "task.toggle/recurring-stamp-and-id", Op: "task.toggle", Ctx: ops.Ctx{Kind: "markdown", Today: "2026-12-02", Stamp: t(true)},
			In:   "  - [ ] Pagar 🔁 every month 📅 2026-11-30 (@2026-11-30 09:00) ^pg123\n",
			Args: `{"task":{"id":"pg123"}}`,
			Out:  "  - [ ] Pagar 🔁 every month 📅 2026-12-30 (@2026-12-30 09:00)\n  - [x] Pagar 🔁 every month 📅 2026-11-30 (@2026-11-30 09:00) ✅ 2026-12-02 ^pg123\n"},
		{Name: "task.toggle/recurring-when-done", Op: "task.toggle", Ctx: mdStamp,
			In:   "- [ ] Cortar cabelo 🔁 every 4 weeks when done 📅 2026-11-01\n",
			Args: `{"task":{"h":"{{h:- [ ] Cortar cabelo 🔁 every 4 weeks when done 📅 2026-11-01}}","n":0}}`,
			Out:  "- [ ] Cortar cabelo 🔁 every 4 weeks when done 📅 2026-12-30\n- [x] Cortar cabelo 🔁 every 4 weeks when done 📅 2026-11-01 ✅ 2026-12-02\n"},
		{Name: "task.toggle/recurring-uncheck-does-not-recur", Op: "task.toggle", Ctx: mdStamp,
			In:   "- [x] Regar 🔁 every day 📅 2026-12-02\n",
			Args: `{"task":{"h":"{{h:- [x] Regar 🔁 every day 📅 2026-12-02}}","n":0}}`,
			Out:  "- [ ] Regar 🔁 every day 📅 2026-12-02\n"},
		{Name: "task.toggle/recurring-without-date", Op: "task.toggle", Ctx: mdStamp,
			In:   "- [ ] Sem data 🔁 every week\n",
			Args: `{"task":{"h":"{{h:- [ ] Sem data 🔁 every week}}","n":0}}`,
			Out:  "- [x] Sem data 🔁 every week\n"},
		{Name: "task.toggle/recurring-crlf", Op: "task.toggle", Ctx: mdStamp,
			In:   "- [ ] Diário 🔁 every weekday ⏳ 2026-12-04\r\n",
			Args: `{"task":{"h":"{{h:- [ ] Diário 🔁 every weekday ⏳ 2026-12-04}}","n":0}}`,
			Out:  "- [ ] Diário 🔁 every weekday ⏳ 2026-12-07\r\n- [x] Diário 🔁 every weekday ⏳ 2026-12-04 ✅ 2026-12-02\r\n"},
		{Name: "card.toggle/recurring-inserts-next-above", Op: "card.toggle", Ctx: board, In: dtBoard,
			Args: `{"card":{"lane":"A fazer","h":"` + dtBackup + `","i":2}}`,
			Out: rep(dtBoard, "- [ ] Backup semanal @{2026-12-04} @@{22:00} 🔁 every week\n\tconferir o disco\n",
				"- [ ] Backup semanal @{2026-12-11} @@{22:00} 🔁 every week\n\tconferir o disco\n- [x] Backup semanal @{2026-12-04} @@{22:00} 🔁 every week ✅ 2026-12-02\n\tconferir o disco\n")},
		// inline mode reads `lumi: sprint` from the note's own frontmatter
		{Name: "task.toggle/inline-sprint-stamps", Op: "task.toggle", Ctx: ops.Ctx{Kind: "markdown", Today: "2026-12-02", Frontmatter: ops.FrontmatterInline},
			In:   "---\nlumi: sprint\n---\n- [ ] Revisar\n",
			Args: `{"task":{"h":"{{h:- [ ] Revisar}}","n":0}}`,
			Out:  "---\nlumi: sprint\n---\n- [x] Revisar ✅ 2026-12-02\n", Tags: []string{"inline"}},
		{Name: "task.toggle/inline-plain-no-stamp", Op: "task.toggle", Ctx: ops.Ctx{Kind: "markdown", Today: "2026-12-02", Frontmatter: ops.FrontmatterInline},
			In:   "---\ntitle: Nota\n---\n- [ ] Revisar\n",
			Args: `{"task":{"h":"{{h:- [ ] Revisar}}","n":0}}`,
			Out:  "---\ntitle: Nota\n---\n- [x] Revisar\n", Tags: []string{"inline"}},
		{Name: "card.toggle/not-recurring", Op: "card.toggle", Ctx: board, In: dtBoard,
			Args: `{"card":{"lane":"A fazer","h":"` + dtRevisar + `","i":0}}`,
			Out:  rep(dtBoard, "- [ ] Revisar PR", "- [x] Revisar PR")},
		// ---- canvas timeline
		{Name: "canvas.layout/timeline", Op: "canvas.layout", Ctx: canvas, In: dtCanvas,
			Args: `{"algo":"timeline"}`,
			Out: canvasText([]string{
				`{"id":"t1","type":"text","text":"Lançamento 📅 2026-12-10","x":440,"y":0,"width":250,"height":60}`,
				`{"id":"t2","type":"text","text":"Kickoff 📅 2026-12-03","x":0,"y":0,"width":250,"height":60}`,
				`{"id":"t3","type":"text","text":"Beta 📅 2026-12-10 (@2026-12-10 09:00)","x":440,"y":880,"width":250,"height":60,"color":"4"}`,
				`{"id":"t4","type":"text","text":"Ideias soltas","x":880,"y":0,"width":250,"height":60}`,
				`{"id":"t5","type":"file","file":"Diário/2026-12-02.md","x":880,"y":440,"width":400,"height":400}`,
				`{"id":"t6","type":"text","text":"Retro 📅 2026-12-03","x":0,"y":880,"width":250,"height":60,"color":"4"}`,
			}, nil)},
		{Name: "canvas.layout/timeline-ids", Op: "canvas.layout", Ctx: canvas, In: dtCanvas,
			Args: `{"algo":"timeline","ids":["t1","t2"],"gap":20}`,
			Out: canvasText([]string{
				`{"id":"t1","type":"text","text":"Lançamento 📅 2026-12-10","x":270,"y":0,"width":250,"height":60}`,
				`{"id":"t2","type":"text","text":"Kickoff 📅 2026-12-03","x":0,"y":0,"width":250,"height":60}`,
				tn3, tn4, tn5, tn6,
			}, nil)},
	})
	// ---- daily.open (multi) and agenda.read (vault read over notes)
	daily := ops.Ctx{Today: "2026-12-02", Frontmatter: ops.FrontmatterExternal}
	dailyCfg := ops.Ctx{Today: "2026-12-02", Daily: &ops.DailyConfig{Folder: "Diário", Format: "YYYY-MM-DD", Template: "Modelos/Diário.md"}}
	dailyInl := ops.Ctx{Today: "2026-12-02", Frontmatter: ops.FrontmatterInline, Daily: &ops.DailyConfig{Folder: "Dias", Format: "YYYY/MM-DD", Template: "Modelos/Dia.md"}}
	tplExt := map[string]ops.NoteIn{"Modelos/Diário.md": {Text: "# {{title}}\n\n## Tarefas\n\n- [ ] \n", Meta: map[string]any{"tags": []any{"diário"}, "date": "{{date}}"}}}
	tplInl := map[string]ops.NoteIn{"Modelos/Dia.md": {Text: "---\ndate: {{date:YYYY-MM-DD}}\n---\n# {{date:DD/MM}}\n"}}
	agendaNotes := map[string]ops.NoteIn{
		"Semana.md":            {Text: dtDoc},
		"Quadro.md":            {Text: dtBoard, Kind: "board", Meta: map[string]any{"kanban-plugin": "board"}},
		"Mapa.canvas":          {Text: dtCanvas},
		"Diário/2026-12-03.md": {Text: "# 3 de dezembro\n- [ ] Sem data\n"},
		"Viagem.md":            {Text: "# Viagem\n", Meta: map[string]any{"title": "Viagem a Lisboa", "start": "2026-12-18", "end": "2026-12-22"}},
		"Antigo.md":            {Text: "- [ ] Esquecida 📅 2026-11-20 #casa @ana\n- [x] Feita 📅 2026-11-21\n"},
	}
	closingNotes := map[string]ops.NoteIn{
		"A.md":                  {Text: "# A\n", Meta: map[string]any{"due": "2026-11-28", "status": "Feito"}},
		"B.md":                  {Text: "# B\n", Meta: map[string]any{"due": "2026-11-29", "status": "Concluída"}},
		"C.md":                  {Text: "# C\n", Meta: map[string]any{"due": "2026-11-30", "status": "CANCELADO"}},
		"D.md":                  {Text: "# D\n", Meta: map[string]any{"due": "2026-12-01", "status": "arquivada"}},
		"E.md":                  {Text: "# E\n", Meta: map[string]any{"due": "2026-11-30", "status": "Em andamento"}},
		"Fora.md":               {Text: "# Fora\n", Meta: map[string]any{"due": "2026-12-04", "status": "Entregue"}},
		"proj/project.md":       {Text: "# Proj\n", Meta: map[string]any{"lumi": "project", "key": "PR", "workflow": []any{"A fazer", "Fazendo", "Entregue"}}},
		"proj/milestones/M1.md": {Text: "# M1\n", Meta: map[string]any{"lumi": "milestone", "due": "2026-11-30", "status": "entregue"}},
		"proj/notas/PR-1 X.md":  {Text: "# X\n", Meta: map[string]any{"lumi": "issue", "due": "2026-12-03", "status": "Fazendo"}},
	}
	register("dates-multi", []C{
		{Name: "daily.open/create-empty", Op: "daily.open", Ctx: daily, Args: `{}`,
			Outs: map[string]string{"Diário/2026-12-02.md": ""}},
		{Name: "daily.open/exists", Op: "daily.open", Ctx: daily, Args: `{"date":"2026-12-03"}`,
			Paths: []string{"Diário/2026-12-03.md"}},
		{Name: "daily.open/template-external", Op: "daily.open", Ctx: dailyCfg, Notes: tplExt, Args: `{"date":"2026-12-05"}`,
			Outs: map[string]string{"Diário/2026-12-05.md": "# 2026-12-05\n\n## Tarefas\n\n- [ ] \n"}},
		{Name: "daily.open/template-inline-nested-format", Op: "daily.open", Ctx: dailyInl, Notes: tplInl, Args: `{"date":"2026-03-09"}`,
			Change: noteFileChange, ChangesFor: noteFileClients,
			Outs: map[string]string{"Dias/2026/03-09.md": "---\ndate: 2026-03-09\n---\n\n# 09/03\n"}, Tags: []string{"inline"}},
		{Name: "daily.open/missing-template", Op: "daily.open", Ctx: dailyCfg, Args: `{"date":"2026-12-05"}`, Err: ops.ErrNotFound},
		{Name: "agenda.read/week", Op: "agenda.read", Ctx: daily, Notes: agendaNotes,
			Args: `{"from":"2026-12-02","to":"2026-12-08"}`},
		{Name: "agenda.read/undated-done-filtered", Op: "agenda.read", Ctx: daily, Notes: agendaNotes,
			Args: `{"from":"2026-11-15","to":"2026-11-30","include":["tasks","cards"],"done":true,"overdue":false,"undated":true}`},
		{Name: "agenda.read/window-span", Op: "agenda.read", Ctx: daily, Notes: agendaNotes,
			Args: `{"from":"2026-12-20","to":"2026-12-31","include":["notes"]}`},
		{Name: "agenda.read/bad-window", Op: "agenda.read", Ctx: daily, Notes: agendaNotes,
			Args: `{"from":"2026-12-08","to":"2026-12-02"}`, Err: ops.ErrInvalidArgs},
		// a task or card linking a note with the same due or remind stands for it
		{Name: "agenda.read/dedupe-promoted-task", Op: "agenda.read", Ctx: daily,
			Notes: map[string]ops.NoteIn{
				"Projetos/Comprar presente.md": {Text: "# Comprar presente\n\nOrigem: [Tarefas](../Tarefas.md#^t1)\n", Meta: map[string]any{"due": "2026-12-05", "title": "Comprar presente"}},
				"Tarefas.md":                   {Text: "# Tarefas\n\n- [ ] [Comprar presente](Projetos/Comprar%20presente.md) 📅 2026-12-05 ^t1\n- [ ] Pagar conta 📅 2026-12-06\n"},
			},
			Args: `{"from":"2026-12-02","to":"2026-12-08"}`},
		{Name: "agenda.read/dedupe-promoted-card-wiki-remind", Op: "agenda.read", Ctx: daily,
			Notes: map[string]ops.NoteIn{
				"Notas/Planejar viagem.md": {Text: "# Planejar viagem\n", Meta: map[string]any{"remind": "2026-12-06T09:00"}},
				"Quadro.md":                {Text: "## A fazer\n\n- [ ] [[Planejar viagem]] (@2026-12-06 09:00)\n- [ ] Outra 📅 2026-12-07\n\n", Kind: "board", Meta: map[string]any{"kanban-plugin": "board"}},
			},
			Args: `{"from":"2026-12-02","to":"2026-12-08"}`},
		{Name: "agenda.read/dedupe-dates-differ-keeps-both", Op: "agenda.read", Ctx: daily,
			Notes: map[string]ops.NoteIn{
				"Relatório.md": {Text: "# Relatório\n", Meta: map[string]any{"due": "2026-12-07"}},
				"Tarefas.md":   {Text: "- [ ] [[Relatório]] 📅 2026-12-05\n"},
			},
			Args: `{"from":"2026-12-02","to":"2026-12-08"}`},
		{Name: "agenda.read/dedupe-only-when-task-selected", Op: "agenda.read", Ctx: daily,
			Notes: map[string]ops.NoteIn{
				"Orçamento.md": {Text: "# Orçamento\n", Meta: map[string]any{"due": "2026-12-04"}},
				"Relatório.md": {Text: "# Relatório\n", Meta: map[string]any{"due": "2026-12-05"}},
				"Tarefas.md":   {Text: "- [ ] [[Relatório]] 📅 2026-12-05\n- [x] [Orçamento](Orçamento.md) 📅 2026-12-04\n"},
			},
			Args: `{"from":"2026-12-02","include":["notes"],"to":"2026-12-08"}`},
		{Name: "agenda.read/dedupe-ignores-embeds-and-unresolved", Op: "agenda.read", Ctx: daily,
			Notes: map[string]ops.NoteIn{
				"Ata.md":       {Text: "# Ata\n", Meta: map[string]any{"due": "2026-12-05"}},
				"Orçamento.md": {Text: "# Orçamento\n", Meta: map[string]any{"due": "2026-12-04"}},
				"Tarefas.md":   {Text: "- [ ] ![[Ata]] 📅 2026-12-05\n- [ ] [[Fantasma]] 📅 2026-12-05\n- [x] [Orçamento](<Orçamento.md>) 📅 2026-12-04\n"},
			},
			Args: `{"done":true,"from":"2026-12-02","to":"2026-12-08"}`},
		// closing statuses (SPEC-DATES §3.2): the shared words, folded, and
		// the last workflow lane of the enclosing project
		{Name: "agenda.read/closing-statuses", Op: "agenda.read", Ctx: daily, Notes: closingNotes,
			Args: `{"from":"2026-12-02","to":"2026-12-08"}`},
		{Name: "agenda.read/closing-statuses-done", Op: "agenda.read", Ctx: daily, Notes: closingNotes,
			Args: `{"from":"2026-11-28","to":"2026-12-08","done":true}`},
		// titles read links as their labels
		{Name: "agenda.read/link-titles", Op: "agenda.read", Ctx: daily,
			Notes: map[string]ops.NoteIn{
				"Tarefas.md": {Text: "- [ ] [LUMI-7 Convites do beta](<../notas/LUMI-7 Convites do beta.md>) 📅 2026-12-03\n- [ ] Ler [[Livro|o livro]] e [[Artigo#Resumo]] 📅 2026-12-04\n- [ ] Ver [[#Notas]] e `[[código]]` 📅 2026-12-05\n- [ ] Foto ![[img.png]] 📅 2026-12-05\n"},
				"Quadro.md":  {Text: "## A fazer\n\n- [ ] [[Card alvo|Alvo]] @{2026-12-06}\n\n", Kind: "board", Meta: map[string]any{"kanban-plugin": "board"}},
			},
			Args: `{"from":"2026-12-02","to":"2026-12-08"}`},
	})
	registerConc("dates-concurrency", []CC{
		{Name: "concurrency/dates/set-due-vs-toggle", Ctx: md, Base: dtDoc,
			A:      [2]string{"date.set", `{"target":{"h":"` + dtPagar + `","n":0},"field":"due","value":"2026-12-05"}`},
			B:      [2]string{"task.toggle", `{"task":{"h":"` + dtPagar + `","n":0}}`},
			Merged: rep(dtDoc, "- [ ] Pagar aluguel", "- [x] Pagar aluguel 📅 2026-12-05")},
	})
}
