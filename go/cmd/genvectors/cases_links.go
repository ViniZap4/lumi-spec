package main

import "github.com/ViniZap4/lumi-spec/go/ops"

// links.convert and note.move (SPEC-OPS §7.8): the links contract of
// 2026-12-02. One book, written like the owner's "Comece aqui" book.

var (
	lkAttachments = []string{"attachments/foto.png", "Formatação/img/g.png", "Projetos/Mapa.canvas", "a/nota.md", "b/nota.md", "Ação.md", "Projetos/Quadro (v2).md"}
	lkTexto       = ops.NoteIn{Text: "# Texto e citações\n\n## Citações em bloco\n\nUm bloco. ^bloco\n", Meta: map[string]any{"title": "Texto e citações"}}
	lkBlocos      = ops.NoteIn{Text: "# Blocos\n\nA regra. ^regra-de-ouro\n", Meta: map[string]any{"title": "Blocos de reuso"}}
	lkStart       = L(
		"# Início",
		"",
		"Veja [[Texto e citações]] e [[Texto e citações|o guia]].",
		"Seção: [[Texto e citações#Citações em bloco]] e bloco [[Blocos reutilizáveis#^regra-de-ouro]].",
		"Quadro: [[Quadro (v2)]]. Ambíguo: [[nota]]. Falta: [[Nada aqui]].",
		"Embed: ![[Blocos reutilizáveis#^regra-de-ouro]] ![[foto.png|300]]",
		"`[[Texto e citações]]` fica.",
		"")
	lkStartMD = L(
		"# Início",
		"",
		"Veja [Texto e citações](<Formatação/Texto e citações.md>) e [o guia](<Formatação/Texto e citações.md>).",
		"Seção: [Citações em bloco](<Formatação/Texto e citações.md#Citações em bloco>) e bloco [Blocos de reuso](<Componentes/Blocos reutilizáveis.md#^regra-de-ouro>).",
		"Quadro: [Quadro (v2)](<Projetos/Quadro (v2).md>). Ambíguo: [[nota]]. Falta: [[Nada aqui]].",
		"Embed: ![[Blocos reutilizáveis#^regra-de-ouro]] ![[foto.png|300]]",
		"`[[Texto e citações]]` fica.",
		"")
	lkAlin   = "Ver [[Blocos reutilizáveis]] e [[Texto e citações]].\n"
	lkAlinMD = "Ver [Blocos de reuso](<../Componentes/Blocos reutilizáveis.md>) e [Texto e citações](<Texto e citações.md>).\n"
)

func lkNotes(extra map[string]ops.NoteIn) map[string]ops.NoteIn {
	m := map[string]ops.NoteIn{
		"Formatação/Texto e citações.md":      lkTexto,
		"Componentes/Blocos reutilizáveis.md": lkBlocos,
	}
	for k, v := range extra {
		m[k] = v
	}
	return m
}

func init() {
	ext := ops.Ctx{}
	inl := ops.Ctx{Frontmatter: "inline"}
	register("links", []C{
		// ---- links.convert → markdown -------------------------------------------
		{Name: "links.convert/note-markdown", Op: "links.convert", Ctx: ext,
			Notes: lkNotes(map[string]ops.NoteIn{"Comece aqui.md": {Text: lkStart}}),
			Paths: lkAttachments,
			Args:  `{"to":"markdown","scope":"note","note":"Comece aqui.md"}`,
			Outs:  map[string]string{"Comece aqui.md": lkStartMD}},
		{Name: "links.convert/default-to-markdown", Op: "links.convert", Ctx: ext,
			Notes: lkNotes(map[string]ops.NoteIn{"Formatação/Alinhamento e mídia.md": {Text: lkAlin}}),
			Paths: lkAttachments,
			Args:  `{"scope":"note","note":"Formatação/Alinhamento e mídia.md"}`,
			Outs:  map[string]string{"Formatação/Alinhamento e mídia.md": lkAlinMD}},
		{Name: "links.convert/bare-accents-canvas", Op: "links.convert", Ctx: ext,
			Notes: lkNotes(map[string]ops.NoteIn{"a/x.md": {Text: "[[Mapa]] · [[Ação]] · [[Ação#Por quê?|por quê]]\n"}}),
			Paths: lkAttachments,
			Args:  `{"scope":"note","note":"a/x.md"}`,
			Outs:  map[string]string{"a/x.md": "[Mapa](../Projetos/Mapa.canvas) · [Ação](../Ação.md) · [por quê](<../Ação.md#Por quê?>)\n"}},
		{Name: "links.convert/include-embeds-full-path", Op: "links.convert", Ctx: ext,
			Notes: lkNotes(map[string]ops.NoteIn{"Comece aqui.md": {Text: "![[Blocos reutilizáveis#^regra-de-ouro]] e ![[foto.png|300|center]] e ![[Nada.png]]\n"}}),
			Paths: lkAttachments,
			Args:  `{"scope":"note","note":"Comece aqui.md","include_embeds":true}`,
			Outs:  map[string]string{"Comece aqui.md": "![[Componentes/Blocos reutilizáveis#^regra-de-ouro]] e ![[attachments/foto.png|300|center]] e ![[Nada.png]]\n"}},
		{Name: "links.convert/target-text", Op: "links.convert", Ctx: ext,
			Notes: lkNotes(map[string]ops.NoteIn{"Comece aqui.md": {Text: lkStart}}),
			Paths: lkAttachments,
			Args:  `{"scope":"note","note":"Comece aqui.md","targets":[{"text":"[[Texto e citações|o guia]]"}]}`,
			Outs:  map[string]string{"Comece aqui.md": rep(lkStart, "[[Texto e citações|o guia]]", "[o guia](<Formatação/Texto e citações.md>)")}},
		{Name: "links.convert/target-line-col", Op: "links.convert", Ctx: ext,
			Notes: lkNotes(map[string]ops.NoteIn{"Comece aqui.md": {Text: lkStart}}),
			Paths: lkAttachments,
			Args:  `{"scope":"note","note":"Comece aqui.md","targets":[{"line":4,"col":60}]}`,
			Outs:  map[string]string{"Comece aqui.md": rep(lkStart, "[[Blocos reutilizáveis#^regra-de-ouro]].", "[Blocos de reuso](<Componentes/Blocos reutilizáveis.md#^regra-de-ouro>).")}},
		{Name: "links.convert/book", Op: "links.convert", Ctx: ext,
			Notes: lkNotes(map[string]ops.NoteIn{
				"Comece aqui.md":                    {Text: lkStart},
				"Formatação/Alinhamento e mídia.md": {Text: lkAlin},
				"Projetos/Mapa.canvas":              {Text: ops.EmptyCanvas},
			}),
			Paths: lkAttachments,
			Args:  `{"to":"markdown","scope":"book"}`,
			Outs:  map[string]string{"Comece aqui.md": lkStartMD, "Formatação/Alinhamento e mídia.md": lkAlinMD}},
		{Name: "links.convert/idempotent", Op: "links.convert", Ctx: ext,
			Notes: lkNotes(map[string]ops.NoteIn{"Comece aqui.md": {Text: lkStartMD}}),
			Paths: lkAttachments,
			Args:  `{"scope":"book"}`,
			Outs:  map[string]string{}},
		{Name: "links.convert/inline-frontmatter-untouched", Op: "links.convert", Ctx: inl, Tags: []string{"inline"},
			Notes: lkNotes(map[string]ops.NoteIn{"n.md": {Text: "---\ntitle: N\nrelated: \"[[Texto e citações]]\"\n---\n[[Texto e citações]]\n"}}),
			Paths: lkAttachments,
			Args:  `{"scope":"note","note":"n.md"}`,
			Outs:  map[string]string{"n.md": "---\ntitle: N\nrelated: \"[[Texto e citações]]\"\n---\n[Texto e citações](<Formatação/Texto e citações.md>)\n"}},
		{Name: "links.convert/non-bmp", Op: "links.convert", Ctx: ext, Tags: []string{"non-bmp"},
			Notes: lkNotes(map[string]ops.NoteIn{"🎉 festa.md": {Text: "🎉 [[Texto e citações]] 🎉 [[🎉 festa#Fim 😀]]\n"}}),
			Paths: lkAttachments,
			Args:  `{"scope":"note","note":"🎉 festa.md"}`,
			Outs:  map[string]string{"🎉 festa.md": "🎉 [Texto e citações](<Formatação/Texto e citações.md>) 🎉 [Fim 😀](<🎉 festa.md#Fim 😀>)\n"}},
		{Name: "links.convert/scope-note-needs-note", Op: "links.convert", Ctx: ext,
			Args: `{"scope":"note"}`, Err: ops.ErrInvalidArgs},
		{Name: "links.convert/note-not-found", Op: "links.convert", Ctx: ext,
			Args: `{"scope":"note","note":"nada.md"}`, Err: ops.ErrNotFound},

		// ---- links.convert → wiki ------------------------------------------------
		{Name: "links.convert/to-wiki", Op: "links.convert", Ctx: ext,
			Notes: lkNotes(map[string]ops.NoteIn{"Comece aqui.md": {Text: L(
				"[o guia](<Formatação/Texto e citações.md>) e [Texto e citações](Formata%C3%A7%C3%A3o/Texto%20e%20cita%C3%A7%C3%B5es.md#Cita%C3%A7%C3%B5es%20em%20bloco)",
				"[nota](a/nota.md) [Mapa](Projetos/Mapa.canvas) [Ação](Ação.md)",
				"[x](https://e.com/a.md) ![img](attachments/foto.png) [f](nada.md) [topo](#Início)",
				"")}}),
			Paths: lkAttachments,
			Args:  `{"to":"wiki","scope":"note","note":"Comece aqui.md"}`,
			Outs: map[string]string{"Comece aqui.md": L(
				"[[Texto e citações|o guia]] e [[Texto e citações#Citações em bloco|Texto e citações]]",
				"[[a/nota|nota]] [[Mapa.canvas|Mapa]] [[Ação]]",
				"[x](https://e.com/a.md) ![img](attachments/foto.png) [f](nada.md) [topo](#Início)",
				"")}},

		// ---- note.move ------------------------------------------------------------
		{Name: "note.move/rewrites-inbound-own-canvas", Op: "note.move", Ctx: ext,
			Notes: map[string]ops.NoteIn{
				"Comece aqui.md": {Text: L(
					"Veja [[Texto e citações]], [guia](<Formatação/Texto e citações.md#Citações em bloco>) e ![[Formatação/Texto e citações#^bloco|400]].",
					"Outro: [[Formatação/Texto e citações|alias]] e [cod](`[[Formatação/Texto e citações]]`)",
					"")},
				"Formatação/Texto e citações.md":    {Text: "[[Alinhamento e mídia]] [img](img/g.png) [alin](<Alinhamento e mídia.md>) [raiz](../Comece%20aqui.md) [eu](<Texto e citações.md#Fim>) ![[foto.png]]\n"},
				"Formatação/Alinhamento e mídia.md": {Text: "Ver [[Texto e citações]] e [t](<Texto e citações.md>) e [x](Texto%20e%20cita%C3%A7%C3%B5es.md)\n"},
				"Mapa.canvas":                       {Text: "{\n\t\"nodes\":[\n\t\t{\"id\":\"a\",\"type\":\"file\",\"file\":\"Formatação/Texto e citações.md\",\"x\":0,\"y\":0,\"width\":400,\"height\":400}\n\t],\n\t\"edges\":[]\n}\n"},
			},
			Paths: []string{"Formatação/img/g.png", "attachments/foto.png"},
			Args:  `{"path":"Formatação/Texto e citações.md","to":"Guias/Texto e citações.md"}`,
			Outs: map[string]string{
				"Comece aqui.md": L(
					"Veja [[Texto e citações]], [guia](<Guias/Texto e citações.md#Citações em bloco>) e ![[Guias/Texto e citações#^bloco|400]].",
					"Outro: [[Texto e citações|alias]] e [cod](`[[Formatação/Texto e citações]]`)",
					""),
				"Guias/Texto e citações.md":         "[[Alinhamento e mídia]] [img](../Formatação/img/g.png) [alin](<../Formatação/Alinhamento e mídia.md>) [raiz](../Comece%20aqui.md) [eu](<Texto e citações.md#Fim>) ![[foto.png]]\n",
				"Formatação/Alinhamento e mídia.md": "Ver [[Texto e citações]] e [t](<../Guias/Texto e citações.md>) e [x](../Guias/Texto%20e%20cita%C3%A7%C3%B5es.md)\n",
				"Mapa.canvas":                       "{\n\t\"nodes\":[\n\t\t{\"id\":\"a\",\"type\":\"file\",\"file\":\"Guias/Texto e citações.md\",\"x\":0,\"y\":0,\"width\":400,\"height\":400}\n\t],\n\t\"edges\":[]\n}\n",
			}},
		{Name: "note.move/rename-keeps-links-from-retargeting", Op: "note.move", Ctx: ext,
			Notes: map[string]ops.NoteIn{
				"a/nota.md": {Text: "# Nota A\n"},
				"a/x.md":    {Text: "[[nota]] e [[nota#Topo|topo]]\n"},
				"r.md":      {Text: "[[a/nota]] [[b/nota]] [n](a/nota.md)\n"},
			},
			Paths: []string{"b/nota.md"},
			Args:  `{"path":"a/nota","to":"a/nota antiga"}`,
			Outs: map[string]string{
				"a/nota antiga.md": "# Nota A\n",
				"a/x.md":           "[[nota antiga]] e [[nota antiga#Topo|topo]]\n",
				"r.md":             "[[nota antiga]] [[b/nota]] [n](<a/nota antiga.md>)\n",
			}},
		{Name: "note.move/new-name-would-capture-links", Op: "note.move", Ctx: ext,
			Notes: map[string]ops.NoteIn{
				"rascunho/esboço.md": {Text: "rascunho\n"},
				"c/q.md":             {Text: "[[Plano]] e [[esboço]]\n"},
			},
			Paths: []string{"docs/Plano.md"},
			Args:  `{"path":"rascunho/esboço.md","to":"Plano.md"}`,
			Outs: map[string]string{
				"Plano.md": "rascunho\n",
				"c/q.md":   "[[docs/Plano]] e [[Plano]]\n",
			}},
		{Name: "note.move/into-folder-inline", Op: "note.move", Ctx: inl, Tags: []string{"inline"},
			Notes: map[string]ops.NoteIn{
				"n.md":   {Text: "---\ntitle: N\nrel: \"[x](a.md)\"\n---\n[a](a.md) [[a]]\n"},
				"a.md":   {Text: "a\n"},
				"o/p.md": {Text: "[n](../n.md)\n"},
			},
			Args: `{"path":"n.md","to":"arquivo/"}`,
			Outs: map[string]string{
				"arquivo/n.md": "---\ntitle: N\nrel: \"[x](a.md)\"\n---\n[a](../a.md) [[a]]\n",
				"o/p.md":       "[n](../arquivo/n.md)\n",
			}},
		{Name: "note.move/non-bmp", Op: "note.move", Ctx: ext, Tags: []string{"non-bmp"},
			Notes: map[string]ops.NoteIn{
				"🎉.md":   {Text: "😀 [[x]]\n"},
				"x.md":   {Text: "😀 [f](<🎉.md#Fim 😀>) [[🎉]]\n"},
				"d/y.md": {Text: "y\n"},
			},
			Args: `{"path":"🎉.md","to":"d/🎉 festa.md"}`,
			Outs: map[string]string{
				"d/🎉 festa.md": "😀 [[x]]\n",
				"x.md":         "😀 [f](<d/🎉 festa.md#Fim 😀>) [[🎉 festa]]\n",
			}},
		{Name: "note.move/conflict", Op: "note.move", Ctx: ext,
			Notes: map[string]ops.NoteIn{"a.md": {Text: "a\n"}}, Paths: []string{"b.md"},
			Args: `{"path":"a.md","to":"b.md"}`, Err: ops.ErrConflict},
		{Name: "note.move/not-found", Op: "note.move", Ctx: ext,
			Args: `{"path":"a.md","to":"b.md"}`, Err: ops.ErrNotFound},
		{Name: "note.move/kind-change", Op: "note.move", Ctx: ext,
			Notes: map[string]ops.NoteIn{"a.md": {Text: "a\n"}},
			Args:  `{"path":"a.md","to":"a.canvas"}`, Err: ops.ErrInvalidArgs},

		// ---- note.create refuses .canvas ------------------------------------------
		{Name: "note.create/canvas-path", Op: "note.create", Ctx: ext,
			Args: `{"path":"mapas/ideias.canvas"}`, Err: ops.ErrInvalidArgs},
	})
}
