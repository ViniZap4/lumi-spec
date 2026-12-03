package main

// SPEC-PROJECTS §2: task statuses, compound markers, task.setStatus /
// card.setStatus, status-aware toggles, reads and agenda.

import "github.com/ViniZap4/lumi-spec/go/ops"

var stDoc = L(
	"# Status",
	"",
	"- [ ] Escrever",
	"- [/] Revisar",
	"- [x!] Publicar",
	"- [-] Traduzir ❌ 2026-12-01",
	"- [i] Nota informativa",
	"- [?] Talvez",
	"")

const (
	stEscrever = `{{h:- [ ] Escrever}}`
	stRevisar  = `{{h:- [/] Revisar}}`
	stPublicar = `{{h:- [x!] Publicar}}`
	stTraduzir = `{{h:- [-] Traduzir ❌ 2026-12-01}}`
	stInfo     = `{{h:- [i] Nota informativa}}`
	stTalvez   = `{{h:- [?] Talvez}}`
)

var stBoard = L(
	"## A fazer",
	"",
	"- [ ] Escrever spec",
	"- Sem caixa",
	"- [/!] Migrar TUI",
	"",
	"",
	"## Feito",
	"",
	"**Complete**",
	"- [x] Planejar",
	"",
	"",
	settings)

func init() {
	stamp := ops.Ctx{Kind: "markdown", Today: "2026-12-03", Stamp: t(true)}
	custom := ops.Ctx{Kind: "markdown", TaskStatuses: []ops.TaskStatus{
		{Symbol: " ", Name: "Aberta", Type: "TODO", Next: "r"},
		{Symbol: "r", Name: "Em revisão", Type: "IN_PROGRESS", Next: "x", Icon: "eye", Tone: "info"},
		{Symbol: "x", Name: "Feita", Type: "DONE", Next: " "},
	}}
	bst := ops.Ctx{Kind: "board", Today: "2026-12-03", Stamp: t(true)}
	register("status", []C{
		// ---- task.setStatus
		{Name: "task.setStatus/in-progress", Op: "task.setStatus", Ctx: md, In: stDoc,
			Args: `{"task":{"h":"` + stEscrever + `","n":0},"symbol":"/"}`,
			Out:  rep(stDoc, "- [ ] Escrever", "- [/] Escrever")},
		{Name: "task.setStatus/cancel-stamps", Op: "task.setStatus", Ctx: stamp, In: stDoc,
			Args: `{"task":{"h":"` + stRevisar + `","n":0},"symbol":"-"}`,
			Out:  rep(stDoc, "- [/] Revisar", "- [-] Revisar ❌ 2026-12-03")},
		{Name: "task.setStatus/done-replaces-cancel-stamp", Op: "task.setStatus", Ctx: stamp, In: stDoc,
			Args: `{"task":{"h":"` + stTraduzir + `","n":0},"symbol":"x"}`,
			Out:  rep(stDoc, "- [-] Traduzir ❌ 2026-12-01", "- [x] Traduzir ✅ 2026-12-03")},
		{Name: "task.setStatus/cycle", Op: "task.setStatus", Ctx: md, In: stDoc,
			Args: `{"task":{"h":"` + stRevisar + `","n":0},"cycle":true}`,
			Out:  rep(stDoc, "- [/] Revisar", "- [x] Revisar")},
		{Name: "task.setStatus/cycle-non-task-stays", Op: "task.setStatus", Ctx: md, In: stDoc,
			Args: `{"task":{"h":"` + stInfo + `","n":0},"cycle":true}`,
			Out:  stDoc},
		{Name: "task.setStatus/modifier-add", Op: "task.setStatus", Ctx: md, In: stDoc,
			Args: `{"task":{"h":"` + stEscrever + `","n":0},"modifier":"!"}`,
			Out:  rep(stDoc, "- [ ] Escrever", "- [ !] Escrever")},
		{Name: "task.setStatus/modifier-clear", Op: "task.setStatus", Ctx: md, In: stDoc,
			Args: `{"task":{"h":"` + stPublicar + `","n":0},"modifier":""}`,
			Out:  rep(stDoc, "- [x!] Publicar", "- [x] Publicar")},
		{Name: "task.setStatus/symbol-and-modifier", Op: "task.setStatus", Ctx: md, In: stDoc,
			Args: `{"task":{"h":"` + stTalvez + `","n":0},"symbol":"/","modifier":"*"}`,
			Out:  rep(stDoc, "- [?] Talvez", "- [/*] Talvez")},
		{Name: "task.setStatus/same-status-noop", Op: "task.setStatus", Ctx: stamp, In: stDoc,
			Args: `{"task":{"h":"` + stRevisar + `","n":0},"symbol":"/"}`,
			Out:  stDoc},
		{Name: "task.setStatus/unknown-symbol", Op: "task.setStatus", Ctx: md, In: stDoc,
			Args: `{"task":{"h":"` + stEscrever + `","n":0},"symbol":"z"}`, Err: ops.ErrInvalidArgs},
		{Name: "task.setStatus/symbol-and-cycle", Op: "task.setStatus", Ctx: md, In: stDoc,
			Args: `{"task":{"h":"` + stEscrever + `","n":0},"symbol":"x","cycle":true}`, Err: ops.ErrInvalidArgs},
		{Name: "task.setStatus/custom-registry", Op: "task.setStatus", Ctx: custom, In: stDoc,
			Args: `{"task":{"h":"` + stEscrever + `","n":0},"cycle":true}`,
			Out:  rep(stDoc, "- [ ] Escrever", "- [r] Escrever")},
		{Name: "task.setStatus/recurring-enters-done", Op: "task.setStatus", Ctx: stamp,
			In:   L("- [/!] Backup 📅 2026-12-03 🔁 every week", ""),
			Args: `{"task":{"h":"{{h:- [/!] Backup 📅 2026-12-03 🔁 every week}}","n":0},"symbol":"x"}`,
			Out:  L("- [ !] Backup 📅 2026-12-10 🔁 every week", "- [x!] Backup 📅 2026-12-03 🔁 every week ✅ 2026-12-03", "")},
		{Name: "task.setStatus/stale", Op: "task.setStatus", Ctx: md, In: stDoc,
			Args: `{"task":{"h":"deadbeef","n":0},"symbol":"x"}`, Err: ops.ErrStaleAddress},

		// ---- task.toggle with statuses
		{Name: "task.toggle/compound-keeps-modifier", Op: "task.toggle", Ctx: md, In: stDoc,
			Args: `{"task":{"h":"` + stPublicar + `","n":0}}`,
			Out:  rep(stDoc, "- [x!] Publicar", "- [ !] Publicar")},
		{Name: "task.toggle/in-progress-to-done", Op: "task.toggle", Ctx: md, In: stDoc,
			Args: `{"task":{"h":"` + stRevisar + `","n":0}}`,
			Out:  rep(stDoc, "- [/] Revisar", "- [x] Revisar")},
		{Name: "task.toggle/cancelled-reopens-and-unstamps", Op: "task.toggle", Ctx: stamp, In: stDoc,
			Args: `{"task":{"h":"` + stTraduzir + `","n":0}}`,
			Out:  rep(stDoc, "- [-] Traduzir ❌ 2026-12-01", "- [ ] Traduzir")},
		{Name: "task.toggle/cancelled-is-checked", Op: "task.toggle", Ctx: md, In: stDoc,
			Args: `{"task":{"h":"` + stTraduzir + `","n":0},"checked":true}`,
			Out:  stDoc},
		{Name: "task.toggle/non-task-refused", Op: "task.toggle", Ctx: md, In: stDoc,
			Args: `{"task":{"h":"` + stInfo + `","n":0}}`, Err: ops.ErrInvalidArgs},
		{Name: "task.toggle/custom-done-symbol", Op: "task.toggle", Ctx: ops.Ctx{Kind: "markdown", TaskStatuses: []ops.TaskStatus{
			{Symbol: " ", Name: "Aberta", Type: "TODO", Next: "x"},
			{Symbol: "x", Name: "Feita", Type: "DONE", Next: " "},
			{Symbol: "?", Name: "Dúvida", Type: "IN_PROGRESS", Next: "x"},
		}}, In: stDoc,
			Args: `{"task":{"h":"` + stTalvez + `","n":0}}`,
			Out:  rep(stDoc, "- [?] Talvez", "- [x] Talvez")},

		// ---- reads
		{Name: "note.outline/statuses", Op: "note.outline", Ctx: md, In: stDoc, Out: stDoc},
		{Name: "board.read/statuses", Op: "board.read", Ctx: board, In: stBoard, Out: stBoard},

		// ---- cards
		{Name: "card.setStatus/in-progress", Op: "card.setStatus", Ctx: board, In: stBoard,
			Args: `{"card":{"lane":"A fazer","h":"{{h:- [ ] Escrever spec}}","i":0},"symbol":"/"}`,
			Out:  rep(stBoard, "- [ ] Escrever spec", "- [/] Escrever spec")},
		{Name: "card.setStatus/no-checkbox", Op: "card.setStatus", Ctx: board, In: stBoard,
			Args: `{"card":{"lane":"A fazer","h":"{{h:- Sem caixa}}","i":1},"symbol":"!","modifier":"?"}`,
			Out:  rep(stBoard, "- Sem caixa", "- [!?] Sem caixa")},
		{Name: "card.setStatus/cancel-stamps", Op: "card.setStatus", Ctx: bst, In: stBoard,
			Args: `{"card":{"lane":"A fazer","h":"{{h:- [/!] Migrar TUI}}","i":2},"symbol":"-"}`,
			Out:  rep(stBoard, "- [/!] Migrar TUI", "- [-!] Migrar TUI ❌ 2026-12-03")},
		{Name: "card.toggle/compound", Op: "card.toggle", Ctx: board, In: stBoard,
			Args: `{"card":{"lane":"A fazer","h":"{{h:- [/!] Migrar TUI}}","i":2}}`,
			Out:  rep(stBoard, "- [/!] Migrar TUI", "- [x!] Migrar TUI")},
		{Name: "card.move/into-complete-keeps-modifier", Op: "card.move", Ctx: board, In: stBoard,
			Args: `{"card":{"lane":"A fazer","h":"{{h:- [/!] Migrar TUI}}","i":2},"to_lane":"Feito"}`,
			Out:  rep(rep(stBoard, "- [/!] Migrar TUI\n", ""), "- [x] Planejar\n", "- [x] Planejar\n- [x!] Migrar TUI\n")},

		// ---- agenda: NON_TASK markers are not items, IN_PROGRESS is reported
		{Name: "agenda.read/statuses", Op: "agenda.read", Ctx: ops.Ctx{Today: "2026-12-03"},
			Notes: map[string]ops.NoteIn{
				"tarefas.md": {Text: L(
					"- [/] Revisar 📅 2026-12-04",
					"- [-] Traduzir 📅 2026-12-04",
					"- [i] Lembrete 📅 2026-12-04",
					"- [x!] Publicar 📅 2026-12-05",
					"- [>] Adiar 📅 2026-12-05",
					"")},
			},
			Args: `{"from":"2026-12-03","to":"2026-12-09","done":true}`, Outs: map[string]string{}},
	})
	registerConc("status-concurrency", []CC{
		{Name: "markdown/status-and-edit-same-task", Ctx: md, Base: stDoc,
			A:      [2]string{"task.setStatus", `{"task":{"h":"` + stEscrever + `","n":0},"symbol":"/","modifier":"!"}`},
			B:      [2]string{"task.edit", `{"task":{"h":"` + stEscrever + `","n":0},"text":"Escrever a spec"}`},
			Merged: rep(stDoc, "- [ ] Escrever", "- [/!] Escrever a spec")},
		{Name: "markdown/two-status-changes-different-tasks", Ctx: md, Base: stDoc,
			A:      [2]string{"task.setStatus", `{"task":{"h":"` + stRevisar + `","n":0},"cycle":true}`},
			B:      [2]string{"task.toggle", `{"task":{"h":"` + stPublicar + `","n":0}}`},
			Merged: rep(rep(stDoc, "- [/] Revisar", "- [x] Revisar"), "- [x!] Publicar", "- [ !] Publicar")},
		{Name: "board/status-and-move", Ctx: board, Base: stBoard,
			A:      [2]string{"card.setStatus", `{"card":{"lane":"A fazer","h":"{{h:- [ ] Escrever spec}}","i":0},"modifier":"*"}`},
			B:      [2]string{"card.add", `{"lane":"A fazer","text":"Nova","index":0}`},
			Merged: rep(stBoard, "- [ ] Escrever spec", "- [ ] Nova\n- [ *] Escrever spec")},
	})
}
