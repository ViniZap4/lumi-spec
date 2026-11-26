package main

import "github.com/ViniZap4/lumi-spec/go/ops"

func init() {
	cb := ops.Ctx{Kind: "board"}
	cm := ops.Ctx{Kind: "markdown"}
	cc := ops.Ctx{Kind: "canvas"}
	esc := `{"lane":"A fazer","h":"` + hEscrever + `","i":0}`
	emojiBoard := L("## A", "", "- [ ] 🎉 festa", "- [ ] 🚀 foguete", "")
	registerConc("concurrency", []CC{
		{Name: "board/two-adds-same-slot", Ctx: cb, Base: bBody,
			A:      [2]string{"card.add", `{"lane":"A fazer","text":"X"}`},
			B:      [2]string{"card.add", `{"lane":"A fazer","text":"Y"}`},
			Merged: rep(bBody, "#p1\n", "#p1\n- [ ] X\n- [ ] Y\n")},
		{Name: "board/two-toggles", Ctx: cb, Base: bBody,
			A:      [2]string{"card.toggle", `{"card":` + esc + `}`},
			B:      [2]string{"card.toggle", `{"card":{"lane":"A fazer","h":"` + hRevisar + `","i":1}}`},
			Merged: rep(rep(bBody, "- [ ] Escrever", "- [x] Escrever"), "- [ ] Revisar", "- [x] Revisar")},
		{Name: "board/move-and-add-elsewhere", Ctx: cb, Base: bBody,
			A:      [2]string{"card.move", `{"card":` + esc + `,"to_lane":"Feito"}`},
			B:      [2]string{"card.add", `{"lane":"Fazendo","text":"Paralelo","index":0}`},
			Merged: rep(rep(rep(bBody, "- [ ] Escrever spec\n", ""), "- [x] Planejar\n", "- [x] Planejar\n- [x] Escrever spec\n"), "- [ ] Migrar", "- [ ] Paralelo\n- [ ] Migrar")},
		{Name: "board/meta-and-toggle-same-card", Ctx: cb, Base: bBody,
			A:      [2]string{"card.setMeta", `{"card":` + esc + `,"set":{"due":"2026-12-01"}}`},
			B:      [2]string{"card.toggle", `{"card":` + esc + `}`},
			Merged: rep(bBody, "- [ ] Escrever spec", "- [x] Escrever spec @{2026-12-01}")},
		{Name: "board/lane-add-and-card-add", Ctx: cb, Base: bBody,
			A:      [2]string{"lane.add", `{"title":"Nova"}`},
			B:      [2]string{"card.add", `{"lane":"Feito","text":"Fim","checked":true}`},
			Merged: rep(rep(bBody, "%% kanban", "## Nova\n\n\n%% kanban"), "- [x] Planejar\n", "- [x] Planejar\n- [x] Fim\n")},
		{Name: "board/two-moves-different-cards", Ctx: cb, Base: bBody,
			A: [2]string{"card.move", `{"card":` + esc + `,"to_lane":"Fazendo","to_index":0}`},
			B: [2]string{"card.move", `{"card":{"lane":"Fazendo","h":"` + hMigrar + `","i":0},"to_lane":"Feito","to_index":0}`},
			Merged: rep(rep(rep(bBody, "- [ ] Escrever spec\n", ""), "- [ ] Migrar TUI\n\tcom detalhes\n", "- [ ] Escrever spec\n"),
				"**Complete**\n", "**Complete**\n- [x] Migrar TUI\n\tcom detalhes\n")},
		// Documented hazard (SPEC-OPS §8.3): an edit inside a card that a
		// peer moved concurrently survives as an orphan fragment where the
		// card was. Executors detect it through the next stale_address.
		{Name: "board/hazard-edit-vs-move", Ctx: cb, Base: bBody, Tags: []string{"hazard"},
			A:      [2]string{"card.move", `{"card":` + esc + `,"to_lane":"Fazendo"}`},
			B:      [2]string{"card.edit", `{"card":` + esc + `,"text":"Escrever spec v2"}`},
			Merged: rep(rep(bBody, "- [ ] Escrever spec\n", " v2"), "com detalhes\n", "com detalhes\n- [ ] Escrever spec\n")},
		{Name: "board/non-bmp-toggle-and-edit", Ctx: cb, Base: emojiBoard, Tags: []string{"non-bmp"},
			A:      [2]string{"card.toggle", `{"card":{"lane":"A","h":"{{h:- [ ] 🎉 festa}}","i":0}}`},
			B:      [2]string{"card.edit", `{"card":{"lane":"A","h":"{{h:- [ ] 🚀 foguete}}","i":1},"text":"🚀 foguete 🌕 lua"}`},
			Merged: L("## A", "", "- [x] 🎉 festa", "- [ ] 🚀 foguete 🌕 lua", "")},
		{Name: "markdown/toggle-and-append-task", Ctx: cm, Base: mdDoc,
			A:      [2]string{"task.toggle", `{"task":{"h":"` + hCafe + `","n":0}}`},
			B:      [2]string{"task.add", `{"text":"Nova","heading":"Tarefas"}`},
			Merged: rep(rep(mdDoc, "- [ ] Comprar café", "- [x] Comprar café"), "- [ ] Comprar café\n\n## Notas", "- [ ] Comprar café\n- [ ] Nova\n\n## Notas")},
		{Name: "markdown/two-appends", Ctx: cm, Base: "# Diário\n",
			A:      [2]string{"note.append", `{"text":"Manhã."}`},
			B:      [2]string{"note.append", `{"text":"Tarde."}`},
			Merged: "# Diário\n\nManhã.\n\nTarde.\n"},
		{Name: "canvas/two-adds-append", Ctx: cc, Base: cv,
			A:      [2]string{"canvas.node.add", `{"id":"n1","type":"text","text":"A","x":0,"y":700}`},
			B:      [2]string{"canvas.node.add", `{"id":"n2","type":"text","text":"B","x":300,"y":700}`},
			Merged: canvasText([]string{nA1, nB2, nC3, `{"id":"n1","type":"text","text":"A","x":0,"y":700,"width":250,"height":60}`, `{"id":"n2","type":"text","text":"B","x":300,"y":700,"width":250,"height":60}`}, []string{eE1})},
		{Name: "canvas/update-two-nodes", Ctx: cc, Base: cv,
			A:      [2]string{"canvas.node.update", `{"id":"a1","set":{"text":"Ideia A"}}`},
			B:      [2]string{"canvas.node.update", `{"id":"b2","set":{"y":50}}`},
			Merged: rep(rep(cv, `"text":"Ideia"`, `"text":"Ideia A"`), `"text":"Outra","x":400,"y":0`, `"text":"Outra","x":400,"y":50`)},
		{Name: "canvas/first-nodes-missing-comma-tolerated", Ctx: cc, Base: ops.EmptyCanvas,
			A:      [2]string{"canvas.node.add", `{"id":"n1","type":"text","text":"A","x":0,"y":0}`},
			B:      [2]string{"canvas.node.add", `{"id":"n2","type":"text","text":"B","x":300,"y":0}`},
			Merged: "{\n\t\"nodes\":[\n\t\t{\"id\":\"n1\",\"type\":\"text\",\"text\":\"A\",\"x\":0,\"y\":0,\"width\":250,\"height\":60}\n\t\n\t\t{\"id\":\"n2\",\"type\":\"text\",\"text\":\"B\",\"x\":300,\"y\":0,\"width\":250,\"height\":60}\n\t],\n\t\"edges\":[]\n}"},
		{Name: "canvas/remove-and-edge-add", Ctx: cc, Base: cv,
			A:      [2]string{"canvas.node.remove", `{"ids":["c3"]}`},
			B:      [2]string{"canvas.edge.add", `{"id":"e2","from":"b2","to":"a1","label":"volta"}`},
			Merged: canvasText([]string{nA1, nB2}, []string{eE1, `{"id":"e2","fromNode":"b2","fromSide":"left","toNode":"a1","toSide":"right","label":"volta"}`})},
	})
}
