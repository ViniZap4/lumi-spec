package main

import (
	"strings"

	"github.com/ViniZap4/lumi-spec/go/ops"
)

// L joins lines with "\n" (no trailing break unless the last line is "").
func L(lines ...string) string { return strings.Join(lines, "\n") }

var settings = L("%% kanban:settings", "```", `{"kanban-plugin":"board"}`, "```", "%%")

// bBody is a board as the server CRDT holds it (frontmatter outside).
var bBody = L(
	"## A fazer",
	"",
	"- [ ] Escrever spec",
	"- [ ] Revisar PR @{2026-12-05} #p1",
	"",
	"",
	"## Fazendo",
	"",
	"- [ ] Migrar TUI",
	"\tcom detalhes",
	"",
	"",
	"## Feito",
	"",
	"**Complete**",
	"- [x] Planejar",
	"",
	"",
	settings)

// bFile is the same board as a whole file (inline frontmatter).
var bFile = "---\n\nkanban-plugin: board\n\n---\n\n" + bBody

var board = ops.Ctx{Kind: "board"}
var boardInline = ops.Ctx{Kind: "board", Frontmatter: "inline"}

func t(b bool) *bool { return &b }

func rep(s, old, new string) string {
	if !strings.Contains(s, old) {
		panic("rep: missing " + old)
	}
	return strings.Replace(s, old, new, 1)
}

const (
	hEscrever = `{{h:- [ ] Escrever spec}}`
	hRevisar  = `{{h:- [ ] Revisar PR @{2026-12-05} #p1}}`
	hMigrar   = `{{h:- [ ] Migrar TUI\n\tcom detalhes}}`
	hPlanejar = `{{h:- [x] Planejar}}`
)

func init() {
	register("board", []C{
		// ---- card.add
		{Name: "card.add/end-of-lane", Op: "card.add", Ctx: board, In: bBody,
			Args: `{"lane":"A fazer","text":"Nova tarefa"}`,
			Out:  rep(bBody, "#p1\n", "#p1\n- [ ] Nova tarefa\n")},
		{Name: "card.add/index-0", Op: "card.add", Ctx: board, In: bBody,
			Args: `{"lane":"Fazendo","text":"Primeira","index":0}`,
			Out:  rep(bBody, "- [ ] Migrar", "- [ ] Primeira\n- [ ] Migrar")},
		{Name: "card.add/index-clamped", Op: "card.add", Ctx: board, In: bBody,
			Args: `{"lane":"Fazendo","text":"Depois","index":99}`,
			Out:  rep(bBody, "com detalhes\n", "com detalhes\n- [ ] Depois\n")},
		{Name: "card.add/empty-lane", Op: "card.add", Ctx: board, In: L("## Vazia", "", "", "## Outra", "", "- [ ] x", ""),
			Args: `{"lane":"Vazia","text":"novo"}`,
			Out:  L("## Vazia", "", "- [ ] novo", "", "## Outra", "", "- [ ] x", "")},
		{Name: "card.add/empty-lane-after-complete-flag", Op: "card.add", Ctx: board, In: L("## Feito", "", "**Complete**", "", "## Outra", ""),
			Args: `{"lane":"Feito","text":"fim","checked":true}`,
			Out:  L("## Feito", "", "**Complete**", "- [x] fim", "", "## Outra", "")},
		{Name: "card.add/heading-at-eof", Op: "card.add", Ctx: board, In: "## Só",
			Args: `{"lane":"Só","text":"a"}`,
			Out:  "## Só\n\n- [ ] a"},
		{Name: "card.add/multi-line", Op: "card.add", Ctx: board, In: bBody,
			Args: `{"lane":"A fazer","text":"Linha 1\nLinha 2"}`,
			Out:  rep(bBody, "#p1\n", "#p1\n- [ ] Linha 1\n\tLinha 2\n")},
		{Name: "card.add/stamp-created", Op: "card.add", Ctx: ops.Ctx{Kind: "board", Stamp: t(true), Today: "2026-11-26"}, In: bBody,
			Args: `{"lane":"A fazer","text":"Nova"}`,
			Out:  rep(bBody, "#p1\n", "#p1\n- [ ] Nova ➕ 2026-11-26\n")},
		{Name: "card.add/non-bmp", Op: "card.add", Ctx: board, In: bBody, Tags: []string{"non-bmp"},
			Args: `{"lane":"A fazer","text":"🎉 Lançar 𝄞","index":1}`,
			Out:  rep(bBody, "- [ ] Revisar", "- [ ] 🎉 Lançar 𝄞\n- [ ] Revisar")},
		{Name: "card.add/crlf", Op: "card.add", Ctx: board, In: "## A\r\n\r\n- [ ] a\r\n- [ ] b\r\n",
			Args: `{"lane":"A","text":"c"}`,
			Out:  "## A\r\n\r\n- [ ] a\r\n- [ ] b\r\n- [ ] c\r\n"},
		{Name: "card.add/missing-lane", Op: "card.add", Ctx: board, In: bBody,
			Args: `{"lane":"Inexistente","text":"x"}`, Err: ops.ErrStaleAddress},
		{Name: "card.add/empty-text", Op: "card.add", Ctx: board, In: bBody,
			Args: `{"lane":"A fazer","text":"  "}`, Err: ops.ErrInvalidArgs},
		{Name: "card.add/wrong-kind", Op: "card.add", Ctx: ops.Ctx{Kind: "markdown"}, In: bBody,
			Args: `{"lane":"A fazer","text":"x"}`, Err: ops.ErrWrongKind},

		// ---- card.edit
		{Name: "card.edit/trimmed", Op: "card.edit", Ctx: board, In: bBody,
			Args: `{"card":{"lane":"A fazer","h":"` + hEscrever + `","i":0},"text":"Escrever SPEC-OPS"}`,
			Out:  rep(bBody, "Escrever spec", "Escrever SPEC-OPS")},
		{Name: "card.edit/multi-line", Op: "card.edit", Ctx: board, In: bBody,
			Args: `{"card":{"lane":"Fazendo","h":"` + hMigrar + `","i":0},"text":"Migrar TUI\ncom mais detalhes"}`,
			Out:  rep(bBody, "com detalhes", "com mais detalhes")},
		{Name: "card.edit/hint-moved", Op: "card.edit", Ctx: board, In: bBody,
			Args: `{"card":{"lane":"A fazer","h":"` + hRevisar + `","i":0},"text":"Revisar PR @{2026-12-05} #p2"}`,
			Out:  rep(bBody, "#p1", "#p2")},
		{Name: "card.edit/keeps-block-id", Op: "card.edit", Ctx: board, In: L("## A", "", "- [ ] Velho ^k3f9a1", ""),
			Args: `{"card":{"id":"k3f9a1"},"text":"Novo"}`,
			Out:  L("## A", "", "- [ ] Novo ^k3f9a1", "")},
		{Name: "card.edit/stale", Op: "card.edit", Ctx: board, In: bBody,
			Args: `{"card":{"lane":"A fazer","h":"00000000","i":0},"text":"x"}`, Err: ops.ErrStaleAddress},
		{Name: "card.edit/ambiguous-tie", Op: "card.edit", Ctx: board, In: L("## A", "", "- [ ] dup", "- [ ] outro", "- [ ] dup", ""),
			Args: `{"card":{"lane":"A","h":"{{h:- [ ] dup}}","i":1},"text":"x"}`, Err: ops.ErrAmbiguous},
		{Name: "card.edit/duplicate-nearest-hint", Op: "card.edit", Ctx: board, In: L("## A", "", "- [ ] dup", "- [ ] outro", "- [ ] dup", ""),
			Args: `{"card":{"lane":"A","h":"{{h:- [ ] dup}}","i":5},"text":"dup 2"}`,
			Out:  L("## A", "", "- [ ] dup", "- [ ] outro", "- [ ] dup 2", "")},

		// ---- card.toggle
		{Name: "card.toggle/check", Op: "card.toggle", Ctx: board, In: bBody,
			Args: `{"card":{"lane":"A fazer","h":"` + hEscrever + `","i":0}}`,
			Out:  rep(bBody, "- [ ] Escrever", "- [x] Escrever")},
		{Name: "card.toggle/uncheck", Op: "card.toggle", Ctx: board, In: bBody,
			Args: `{"card":{"lane":"Feito","h":"` + hPlanejar + `","i":0}}`,
			Out:  rep(bBody, "- [x] Planejar", "- [ ] Planejar")},
		{Name: "card.toggle/set-idempotent", Op: "card.toggle", Ctx: board, In: bBody,
			Args: `{"card":{"lane":"Feito","h":"` + hPlanejar + `","i":0},"checked":true}`,
			Out:  bBody},
		{Name: "card.toggle/stamp-done", Op: "card.toggle", Ctx: ops.Ctx{Kind: "board", Stamp: t(true), Today: "2026-11-26"}, In: bBody,
			Args: `{"card":{"lane":"A fazer","h":"` + hEscrever + `","i":0}}`,
			Out:  rep(bBody, "- [ ] Escrever spec", "- [x] Escrever spec ✅ 2026-11-26")},
		{Name: "card.toggle/unstamp", Op: "card.toggle", Ctx: ops.Ctx{Kind: "board", Stamp: t(true), Today: "2026-11-26"},
			In:   L("## A", "", "- [x] Feito ✅ 2026-11-20 ^abc123", ""),
			Args: `{"card":{"id":"abc123"}}`,
			Out:  L("## A", "", "- [ ] Feito ^abc123", "")},
		{Name: "card.toggle/no-checkbox", Op: "card.toggle", Ctx: board, In: L("## L", "", "- sem caixa", ""),
			Args: `{"card":{"lane":"L","h":"{{h:- sem caixa}}","i":0}}`,
			Out:  L("## L", "", "- [x] sem caixa", "")},

		// ---- card.move
		// Indented lines under an empty lane's heading stay orphans: the
		// card lands after them instead of adopting them as continuations.
		{Name: "card.move/into-lane-with-orphan-indent", Op: "card.move", Ctx: board,
			In:   "## A\n\n  órfã 😀\n\n  outra\n\n## B\n\n- [ ] x\n",
			Args: `{"card":{"lane":"B","h":"` + ops.Hash("- [ ] x") + `","i":0},"to_lane":"A"}`,
			Out:  "## A\n\n  órfã 😀\n\n  outra\n- [ ] x\n\n## B\n\n"},
		{Name: "card.move/other-lane-end", Op: "card.move", Ctx: board, In: bBody,
			Args: `{"card":{"lane":"A fazer","h":"` + hEscrever + `","i":0},"to_lane":"Fazendo"}`,
			Out:  rep(rep(bBody, "- [ ] Escrever spec\n", ""), "com detalhes\n", "com detalhes\n- [ ] Escrever spec\n")},
		{Name: "card.move/same-lane-down", Op: "card.move", Ctx: board, In: bBody,
			Args: `{"card":{"lane":"A fazer","h":"` + hEscrever + `","i":0},"to_index":1}`,
			Out:  rep(rep(bBody, "- [ ] Escrever spec\n", ""), "#p1\n", "#p1\n- [ ] Escrever spec\n")},
		{Name: "card.move/same-place-noop", Op: "card.move", Ctx: board, In: bBody,
			Args: `{"card":{"lane":"A fazer","h":"` + hEscrever + `","i":0},"to_lane":"A fazer","to_index":0}`,
			Out:  bBody},
		{Name: "card.move/into-complete-lane-checks", Op: "card.move", Ctx: board, In: bBody,
			Args: `{"card":{"lane":"A fazer","h":"` + hEscrever + `","i":0},"to_lane":"Feito"}`,
			Out:  rep(rep(bBody, "- [ ] Escrever spec\n", ""), "- [x] Planejar\n", "- [x] Planejar\n- [x] Escrever spec\n")},
		{Name: "card.move/out-of-complete-unstamps", Op: "card.move", Ctx: ops.Ctx{Kind: "board", Stamp: t(true), Today: "2026-11-26"},
			In:   L("## A fazer", "", "- [ ] a", "", "## Feito", "", "**Complete**", "- [x] Planejar ✅ 2026-11-20", ""),
			Args: `{"card":{"lane":"Feito","h":"{{h:- [x] Planejar ✅ 2026-11-20}}","i":0},"to_lane":"A fazer","to_index":0}`,
			Out:  L("## A fazer", "", "- [ ] Planejar", "- [ ] a", "", "## Feito", "", "**Complete**", "")},
		{Name: "card.move/multi-line-card", Op: "card.move", Ctx: board, In: bBody,
			Args: `{"card":{"lane":"Fazendo","h":"` + hMigrar + `","i":0},"to_lane":"A fazer","to_index":0}`,
			Out:  rep(rep(bBody, "- [ ] Migrar TUI\n\tcom detalhes\n", ""), "- [ ] Escrever", "- [ ] Migrar TUI\n\tcom detalhes\n- [ ] Escrever")},
		{Name: "card.move/last-card-at-eof", Op: "card.move", Ctx: board, In: L("## A", "", "- [ ] a", "", "## B", "", "- [ ] b"),
			Args: `{"card":{"lane":"B","h":"{{h:- [ ] b}}","i":0},"to_lane":"A"}`,
			Out:  L("## A", "", "- [ ] a", "- [ ] b", "", "## B", "")},
		{Name: "card.move/crlf", Op: "card.move", Ctx: board, In: "## A\r\n\r\n- [ ] a\r\n- [ ] b\r\n",
			Args: `{"card":{"lane":"A","h":"{{h:- [ ] a}}","i":0},"to_index":1}`,
			Out:  "## A\r\n\r\n- [ ] b\r\n- [ ] a\r\n"},
		{Name: "card.move/non-bmp", Op: "card.move", Ctx: board, Tags: []string{"non-bmp"},
			In:   L("## A", "", "- [ ] 🎉 festa", "- [ ] 𝄞 música", "", "## B", "", "- [ ] 🚀 foguete", ""),
			Args: `{"card":{"lane":"A","h":"{{h:- [ ] 🎉 festa}}","i":0},"to_lane":"B","to_index":1}`,
			Out:  L("## A", "", "- [ ] 𝄞 música", "", "## B", "", "- [ ] 🚀 foguete", "- [ ] 🎉 festa", "")},
		{Name: "card.move/missing-lane", Op: "card.move", Ctx: board, In: bBody,
			Args: `{"card":{"lane":"A fazer","h":"` + hEscrever + `","i":0},"to_lane":"Nada"}`, Err: ops.ErrStaleAddress},

		// ---- card.delete / archive
		{Name: "card.delete/one-line", Op: "card.delete", Ctx: board, In: bBody,
			Args: `{"card":{"lane":"A fazer","h":"` + hRevisar + `","i":1}}`,
			Out:  rep(bBody, "- [ ] Revisar PR @{2026-12-05} #p1\n", "")},
		{Name: "card.delete/multi-line", Op: "card.delete", Ctx: board, In: bBody,
			Args: `{"card":{"lane":"Fazendo","h":"` + hMigrar + `","i":0}}`,
			Out:  rep(bBody, "- [ ] Migrar TUI\n\tcom detalhes\n", "")},
		{Name: "card.delete/stale", Op: "card.delete", Ctx: board, In: bBody,
			Args: `{"card":{"id":"nope00"}}`, Err: ops.ErrStaleAddress},
		{Name: "card.archive/creates-section", Op: "card.archive", Ctx: board, In: bBody,
			Args: `{"card":{"lane":"Feito","h":"` + hPlanejar + `","i":0}}`,
			Out:  rep(rep(bBody, "- [x] Planejar\n", ""), "%% kanban", "***\n\n## Archive\n\n- [x] Planejar\n\n\n%% kanban")},
		{Name: "card.archive/existing-section", Op: "card.archive", Ctx: board,
			In:   L("## A", "", "- [x] Pronto", "", "***", "", "## Archive", "", "- [x] Velho", "", settings),
			Args: `{"card":{"lane":"A","h":"{{h:- [x] Pronto}}","i":0}}`,
			Out:  L("## A", "", "", "***", "", "## Archive", "", "- [x] Velho", "- [x] Pronto", "", settings)},

		// ---- card.setMeta
		{Name: "card.setMeta/add-due", Op: "card.setMeta", Ctx: board, In: bBody,
			Args: `{"card":{"lane":"A fazer","h":"` + hEscrever + `","i":0},"set":{"due":"2026-12-01"}}`,
			Out:  rep(bBody, "Escrever spec", "Escrever spec @{2026-12-01}")},
		{Name: "card.setMeta/change-due-trimmed", Op: "card.setMeta", Ctx: board, In: bBody,
			Args: `{"card":{"lane":"A fazer","h":"` + hRevisar + `","i":1},"set":{"due":"2026-12-10"}}`,
			Out:  rep(bBody, "2026-12-05", "2026-12-10")},
		{Name: "card.setMeta/unset-priority", Op: "card.setMeta", Ctx: board, In: bBody,
			Args: `{"card":{"lane":"A fazer","h":"` + hRevisar + `","i":1},"set":{"priority":null}}`,
			Out:  rep(bBody, " #p1", "")},
		{Name: "card.setMeta/tags-assignee-est", Op: "card.setMeta", Ctx: board, In: bBody,
			Args: `{"card":{"lane":"A fazer","h":"` + hEscrever + `","i":0},"set":{"est":3},"tags":{"add":["spec"]},"assignees":{"add":["ana"]}}`,
			Out:  rep(bBody, "Escrever spec", "Escrever spec #spec @ana [est:: 3]")},
		{Name: "card.setMeta/before-block-id", Op: "card.setMeta", Ctx: board, In: L("## A", "", "- [ ] Card com id ^k3f9a1", ""),
			Args: `{"card":{"id":"k3f9a1"},"set":{"due":"2026-12-01"},"assignees":{"add":["@vinizap"]}}`,
			Out:  L("## A", "", "- [ ] Card com id @{2026-12-01} @vinizap ^k3f9a1", "")},
		{Name: "card.setMeta/dataview-due-form-kept", Op: "card.setMeta", Ctx: board, In: L("## A", "", "- [ ] x [due:: 2026-01-02]", ""),
			Args: `{"card":{"lane":"A","h":"{{h:- [ ] x [due:: 2026-01-02]}}","i":0},"set":{"due":"2026-01-09"}}`,
			Out:  L("## A", "", "- [ ] x [due:: 2026-01-09]", "")},
		{Name: "card.setMeta/non-bmp-emoji-due", Op: "card.setMeta", Ctx: board, Tags: []string{"non-bmp"},
			In:   L("## A", "", "- [ ] 🎉 Lançar 📅 2026-12-01 #p2", ""),
			Args: `{"card":{"lane":"A","h":"{{h:- [ ] 🎉 Lançar 📅 2026-12-01 #p2}}","i":0},"set":{"due":"2026-12-24","priority":"p1"}}`,
			Out:  L("## A", "", "- [ ] 🎉 Lançar 📅 2026-12-24 #p1", "")},
		{Name: "card.setMeta/remove-missing-tag-noop", Op: "card.setMeta", Ctx: board, In: bBody,
			Args: `{"card":{"lane":"A fazer","h":"` + hEscrever + `","i":0},"tags":{"remove":["nada"]}}`,
			Out:  bBody},
		{Name: "card.setMeta/bad-date", Op: "card.setMeta", Ctx: board, In: bBody,
			Args: `{"card":{"lane":"A fazer","h":"` + hEscrever + `","i":0},"set":{"due":"amanhã"}}`, Err: ops.ErrInvalidArgs},

		// ---- lanes
		{Name: "lane.add/end", Op: "lane.add", Ctx: board, In: bBody,
			Args: `{"title":"Revisão"}`,
			Out:  rep(bBody, "%% kanban", "## Revisão\n\n\n%% kanban")},
		{Name: "lane.add/index-1", Op: "lane.add", Ctx: board, In: bBody,
			Args: `{"title":"Bloqueado","index":1}`,
			Out:  rep(bBody, "## Fazendo", "## Bloqueado\n\n\n## Fazendo")},
		{Name: "lane.add/empty-title", Op: "lane.add", Ctx: board, In: bBody,
			Args: `{"title":" "}`, Err: ops.ErrInvalidArgs},
		{Name: "lane.rename/trimmed", Op: "lane.rename", Ctx: board, In: bBody,
			Args: `{"lane":"Fazendo","title":"Em andamento"}`,
			Out:  rep(bBody, "## Fazendo", "## Em andamento")},
		{Name: "lane.rename/moves-wip-meta", Op: "lane.rename", Ctx: ops.Ctx{Kind: "board", Meta: map[string]any{"lumi-wip": map[string]any{"Fazendo": 3.0}}}, In: bBody,
			Args: `{"lane":"Fazendo","title":"Doing"}`,
			Out:  rep(bBody, "## Fazendo", "## Doing")},
		{Name: "lane.rename/ambiguous", Op: "lane.rename", Ctx: board, In: L("## X", "", "## X", ""),
			Args: `{"lane":"X","title":"Y"}`, Err: ops.ErrAmbiguous},
		{Name: "lane.rename/duplicate-with-index", Op: "lane.rename", Ctx: board, In: L("## X", "", "## X", ""),
			Args: `{"lane":{"title":"X","i":1},"title":"Y"}`,
			Out:  L("## X", "", "## Y", "")},
		{Name: "lane.move/to-front", Op: "lane.move", Ctx: board, In: bBody,
			Args: `{"lane":"Feito","to_index":0}`,
			Out:  "## Feito\n\n**Complete**\n- [x] Planejar\n\n\n" + rep(bBody, "## Feito\n\n**Complete**\n- [x] Planejar\n\n\n", "")},
		{Name: "lane.move/to-end", Op: "lane.move", Ctx: board, In: bBody,
			Args: `{"lane":"A fazer","to_index":2}`,
			Out: rep(rep(bBody, "## A fazer\n\n- [ ] Escrever spec\n- [ ] Revisar PR @{2026-12-05} #p1\n\n\n", ""),
				"%% kanban", "## A fazer\n\n- [ ] Escrever spec\n- [ ] Revisar PR @{2026-12-05} #p1\n\n\n%% kanban")},
		{Name: "lane.delete/with-cards", Op: "lane.delete", Ctx: board, In: bBody,
			Args: `{"lane":"Fazendo"}`,
			Out:  rep(bBody, "## Fazendo\n\n- [ ] Migrar TUI\n\tcom detalhes\n\n\n", "")},
		{Name: "lane.setWip/external", Op: "lane.setWip", Ctx: board, In: bBody,
			Args: `{"lane":"Fazendo","limit":3}`, Out: bBody},
		{Name: "lane.setWip/inline", Op: "lane.setWip", Ctx: boardInline, In: bFile, Tags: []string{"inline"},
			Args: `{"lane":"Fazendo","limit":3}`,
			Out:  rep(bFile, "kanban-plugin: board\n", "kanban-plugin: board\nlumi-wip:\n  Fazendo: 3\n")},
		{Name: "lane.setWip/inline-clear", Op: "lane.setWip", Ctx: boardInline, Tags: []string{"inline"},
			In:   rep(bFile, "kanban-plugin: board\n", "kanban-plugin: board\nlumi-wip:\n  Fazendo: 3\n"),
			Args: `{"lane":"Fazendo","limit":null}`,
			Out:  bFile},
		{Name: "lane.setWip/bad-limit", Op: "lane.setWip", Ctx: board, In: bBody,
			Args: `{"lane":"Fazendo","limit":0}`, Err: ops.ErrInvalidArgs},

		// ---- inline-mode card ops (whole file)
		{Name: "card.add/inline-file", Op: "card.add", Ctx: boardInline, In: bFile, Tags: []string{"inline"},
			Args: `{"lane":"Feito","text":"Fechado","checked":true}`,
			Out:  rep(bFile, "- [x] Planejar\n", "- [x] Planejar\n- [x] Fechado\n")},

		// ---- reads
		{Name: "board.read/body", Op: "board.read", Ctx: ops.Ctx{Kind: "board", Meta: map[string]any{"lumi-wip": map[string]any{"Fazendo": 2.0}}}, In: bBody, Out: bBody},
		{Name: "board.read/inline-file", Op: "board.read", Ctx: boardInline, In: rep(bFile, "kanban-plugin: board\n", "kanban-plugin: board\nlumi-wip:\n  Fazendo: 1\n"), Out: rep(bFile, "kanban-plugin: board\n", "kanban-plugin: board\nlumi-wip:\n  Fazendo: 1\n"), Tags: []string{"inline"}},
		{Name: "sprint.status/burndown", Op: "sprint.status", Ctx: ops.Ctx{Kind: "board", Today: "2026-12-02",
			Meta: map[string]any{"lumi": "sprint", "start": "2026-11-30", "end": "2026-12-04", "status": "active"}},
			In: sprintBody, Out: sprintBody},
	})
}

var sprintBody = L(
	"## A fazer",
	"",
	"- [ ] Busca FTS [est:: 3] ➕ 2026-11-30",
	"- [ ] Atrasada @{2026-12-01} ➕ 2026-12-01",
	"",
	"## Fazendo",
	"",
	"- [ ] Ops endpoint [est:: 5] ➕ 2026-11-30",
	"",
	"## Feito",
	"",
	"**Complete**",
	"- [x] Registry [est:: 2] ➕ 2026-11-30 ✅ 2026-12-01",
	"")
