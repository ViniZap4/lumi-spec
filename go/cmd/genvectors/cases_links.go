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

// expectChange marks the vectors of `text` beside a position and of
// `at.expect` (registry 1.15.0).
const expectChange = "EXPECT"

// SPEC.md, "Note files" (NF2, NF14): what no shipped client does yet.
const noteFileChange = "NOTEFILE"

var noteFileClients = []string{"apple", "server", "tui", "web"}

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
		// 1.15.0: a position that says which link was there
		{Name: "links.convert/target-line-col-text", Op: "links.convert", Ctx: ext, Change: expectChange, ChangesFor: noteFileClients,
			Notes: lkNotes(map[string]ops.NoteIn{"n.md": {Text: "[[Texto e citações]] [[Texto e citações]]\n"}}),
			Args:  `{"scope":"note","note":"n.md","targets":[{"line":1,"col":25,"text":"[[Texto e citações]]"}]}`,
			Outs:  map[string]string{"n.md": "[[Texto e citações]] [Texto e citações](<Formatação/Texto e citações.md>)\n"}},
		{Name: "links.convert/target-line-col-other-text", Op: "links.convert", Ctx: ext, Change: expectChange, ChangesFor: noteFileClients,
			Notes: lkNotes(map[string]ops.NoteIn{"n.md": {Text: "[[Blocos reutilizáveis]] [[Texto e citações]]\n"}}),
			Args:  `{"scope":"note","note":"n.md","targets":[{"line":1,"col":3,"text":"[[Texto e citações]]"}]}`, Err: ops.ErrStaleAddress},
		{Name: "links.convert/target-line-col-no-link", Op: "links.convert", Ctx: ext, Change: expectChange, ChangesFor: noteFileClients,
			Notes: lkNotes(map[string]ops.NoteIn{"n.md": {Text: "uma linha nova\n[[Texto e citações]]\n"}}),
			Args:  `{"scope":"note","note":"n.md","targets":[{"line":1,"col":3,"text":"[[Texto e citações]]"}]}`, Err: ops.ErrStaleAddress},
		{Name: "links.convert/one-stale-target-converts-nothing", Op: "links.convert", Ctx: ext, Change: expectChange, ChangesFor: noteFileClients,
			Notes: lkNotes(map[string]ops.NoteIn{"n.md": {Text: "[[Texto e citações]] [[Blocos reutilizáveis]]\n"}}),
			Args:  `{"scope":"note","note":"n.md","targets":[{"text":"[[Texto e citações]]"},{"line":1,"col":25,"text":"[[Outra]]"}]}`, Err: ops.ErrStaleAddress},
		{Name: "links.convert/target-line-col-text-needs-a-note", Op: "links.convert", Ctx: ext, Change: expectChange, ChangesFor: noteFileClients,
			Args: `{"scope":"book","targets":[{"line":1,"col":3,"text":"[[Texto e citações]]"}]}`, Err: ops.ErrInvalidArgs},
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
		// SPEC.md, "Note files", NF14: a link that climbs out of the book
		// names nothing, so no move and no conversion rewrites it.
		{Name: "note.move/climbing-links-stay", Op: "note.move", Ctx: ext, Change: noteFileChange, ChangesFor: noteFileClients,
			Notes: map[string]ops.NoteIn{
				"a/nota.md": {Text: "[fora](../../../b/x.md) [mesmo](../../b/x.md) [dentro](../b/x.md) [[../../b/x]] ![[../../b/x]]\n"},
				"b/x.md":    {Text: "[volta](../../a/nota.md) [dentro](../a/nota.md)\n"},
			},
			Args: `{"path":"a/nota.md","to":"nota.md"}`,
			Outs: map[string]string{
				"nota.md": "[fora](../../../b/x.md) [mesmo](../../b/x.md) [dentro](b/x.md) [[../../b/x]] ![[../../b/x]]\n",
				"b/x.md":  "[volta](../../a/nota.md) [dentro](../nota.md)\n",
			}},
		{Name: "links.convert/climbing-links-stay", Op: "links.convert", Ctx: ext, Change: noteFileChange, ChangesFor: noteFileClients,
			Notes: map[string]ops.NoteIn{
				"a/nota.md": {Text: "[[../../b/x]] e [[../b/x]]\n"},
				"b/x.md":    {Text: "x\n"},
			},
			Args: `{"scope":"note","note":"a/nota.md"}`,
			Outs: map[string]string{"a/nota.md": "[[../../b/x]] e [x](../b/x.md)\n"}},
		{Name: "note.move/conflict", Op: "note.move", Ctx: ext,
			Notes: map[string]ops.NoteIn{"a.md": {Text: "a\n"}}, Paths: []string{"b.md"},
			Args: `{"path":"a.md","to":"b.md"}`, Err: ops.ErrConflict},
		{Name: "note.move/not-found", Op: "note.move", Ctx: ext,
			Args: `{"path":"a.md","to":"b.md"}`, Err: ops.ErrNotFound},
		{Name: "note.move/kind-change", Op: "note.move", Ctx: ext,
			Notes: map[string]ops.NoteIn{"a.md": {Text: "a\n"}},
			Args:  `{"path":"a.md","to":"a.canvas"}`, Err: ops.ErrInvalidArgs},

		// ---- note.move: relative images (LUMI-337). Clients write
		// ![x.png](<../attachments/x.png>), relative to the note, so a move
		// recomputes the path; attachments never move.
		{Name: "note.move/images-root-to-deep-folder", Op: "note.move", Ctx: ext,
			Notes: map[string]ops.NoteIn{
				"Diário.md": {Text: L(
					"![x.png](<attachments/x.png>)",
					"![Pôr do sol|400](<attachments/Pôr do sol (1).png> \"Praia\") fim",
					"![plain](attachments/x.png) ![parens](attachments/foto(2).png)",
					"![encoded](attachments/P%C3%B4r%20do%20sol%20%281%29.png)",
					"![rooted](</attachments/x.png>) ![percent](<attachments/100%.png>)",
					"![[attachments/x.png|300]] ![[Pôr do sol (1).png]]",
					"![external](https://example.com/attachments/x.png) ![missing](<attachments/nada.png>)",
					"`![code](<attachments/x.png>)`",
					"")},
			},
			Paths: []string{"attachments/x.png", "attachments/Pôr do sol (1).png", "attachments/foto(2).png", "attachments/100%.png"},
			Args:  `{"path":"Diário.md","to":"Projetos/2026/Viagem à praia (verão)/Diário.md"}`,
			Outs: map[string]string{
				"Projetos/2026/Viagem à praia (verão)/Diário.md": L(
					"![x.png](<../../../attachments/x.png>)",
					"![Pôr do sol|400](<../../../attachments/Pôr do sol (1).png> \"Praia\") fim",
					"![plain](../../../attachments/x.png) ![parens](<../../../attachments/foto(2).png>)",
					"![encoded](../../../attachments/P%C3%B4r%20do%20sol%20%281%29.png)",
					"![rooted](</attachments/x.png>) ![percent](<../../../attachments/100%.png>)",
					"![[attachments/x.png|300]] ![[Pôr do sol (1).png]]",
					"![external](https://example.com/attachments/x.png) ![missing](<attachments/nada.png>)",
					"`![code](<attachments/x.png>)`",
					""),
			}},
		{Name: "note.move/images-deep-folder-to-root", Op: "note.move", Ctx: ext,
			Notes: map[string]ops.NoteIn{
				"Projetos/2026/Viagem à praia (verão)/Diário.md": {Text: L(
					"![x.png](<../../../attachments/x.png>)",
					"![Pôr do sol|400](<../../../attachments/Pôr do sol (1).png> \"Praia\") fim",
					"![plain](../../../attachments/x.png)",
					"![encoded](../../../attachments/P%C3%B4r%20do%20sol%20%281%29.png)",
					"![beside](<mapa.png>) ![[attachments/x.png|300]]",
					"")},
			},
			Paths: []string{"attachments/x.png", "attachments/Pôr do sol (1).png", "Projetos/2026/Viagem à praia (verão)/mapa.png"},
			Args:  `{"path":"Projetos/2026/Viagem à praia (verão)/Diário.md","to":"Diário.md"}`,
			Outs: map[string]string{
				"Diário.md": L(
					"![x.png](<attachments/x.png>)",
					"![Pôr do sol|400](<attachments/Pôr do sol (1).png> \"Praia\") fim",
					"![plain](attachments/x.png)",
					"![encoded](attachments/P%C3%B4r%20do%20sol%20%281%29.png)",
					"![beside](<Projetos/2026/Viagem à praia (verão)/mapa.png>) ![[attachments/x.png|300]]",
					""),
			}},
		{Name: "note.move/image-shared-by-two-notes", Op: "note.move", Ctx: ext,
			Notes: map[string]ops.NoteIn{
				"a/um.md":   {Text: "![x.png](<../attachments/x.png>)\n"},
				"a/dois.md": {Text: "![x.png](<../attachments/x.png>) ![[attachments/x.png]]\n"},
			},
			Paths: []string{"attachments/x.png"},
			Args:  `{"path":"a/um.md","to":"a/b/um.md"}`,
			Outs:  map[string]string{"a/b/um.md": "![x.png](<../../attachments/x.png>)\n"}},
		{Name: "note.move/images-rename-in-place", Op: "note.move", Ctx: ext,
			Notes: map[string]ops.NoteIn{"a/um.md": {Text: "![x.png](<../attachments/x.png>) ![y](y.png)\n"}},
			Paths: []string{"attachments/x.png", "a/y.png"},
			Args:  `{"path":"a/um.md","to":"a/uma nota.md"}`,
			Outs:  map[string]string{"a/uma nota.md": "![x.png](<../attachments/x.png>) ![y](y.png)\n"}},
		// One call of a folder rename (a client sends one per note): the
		// folder's own attachments stay where they are.
		{Name: "note.move/images-of-a-renamed-folder", Op: "note.move", Ctx: ext,
			Notes: map[string]ops.NoteIn{"Pasta/n.md": {Text: "![x](<../attachments/x.png>) ![y](<img/y 1.png>)\n"}},
			Paths: []string{"attachments/x.png", "Pasta/img/y 1.png"},
			Args:  `{"path":"Pasta/n.md","to":"Nova pasta/n.md"}`,
			Outs:  map[string]string{"Nova pasta/n.md": "![x](<../attachments/x.png>) ![y](<../Pasta/img/y 1.png>)\n"}},
		{Name: "note.move/image-embed-shadowed-in-new-folder", Op: "note.move", Ctx: ext,
			Notes: map[string]ops.NoteIn{"n.md": {Text: "![[attachments/x.png|300]] ![x](<attachments/x.png>)\n"}},
			Paths: []string{"attachments/x.png", "p/attachments/x.png"},
			Args:  `{"path":"n.md","to":"p/n.md"}`,
			Outs:  map[string]string{"p/n.md": "![[/attachments/x.png|300]] ![x](<../attachments/x.png>)\n"}},

		{Name: "note.move/scheme-like-and-backtick-names", Op: "note.move", Ctx: ext, Change: escChange, ChangesFor: escClients,
			Notes: map[string]ops.NoteIn{
				"p/n.md": {Text: "![a](<../foto:1.png>) ![b](../foto:1.png) ![c](../https:/other.example/x.png)\n![d](<../a%60b.png>) ![e](../a%60b.png) ![f](<../a b:c.png>) ![web](https://other.example/x.png)\n"},
				"r.md":   {Text: "[n](p/n.md)\n"},
			},
			Paths: []string{"foto:1.png", "https:/other.example/x.png", "a`b.png", "a b:c.png"},
			Args:  `{"path":"p/n.md","to":"n.md"}`,
			Outs: map[string]string{
				"n.md": "![a](<./foto:1.png>) ![b](./foto:1.png) ![c](./https:/other.example/x.png)\n![d](<a%60b.png>) ![e](a%60b.png) ![f](<a b:c.png>) ![web](https://other.example/x.png)\n",
				"r.md": "[n](n.md)\n",
			}},
		{Name: "links.convert/scheme-like-and-backtick-names", Op: "links.convert", Ctx: ext, Change: escChange, ChangesFor: escClients,
			Notes: map[string]ops.NoteIn{
				"n.md":            {Text: "[[a/Nota: um]] [[Usar `go`]] [[Plano#Rodar `go`]]\n"},
				"mail:to/Nota.md": {Text: "[[Plano]]\n"},
				"x.md":            {Text: "[[mail/Dia]] [[Nota|n]]\n"},
				"a/Nota: um.md":   {Text: "n\n"},
				"Usar `go`.md":    {Text: "g\n"},
				"Plano.md":        {Text: "p\n"},
			},
			Args: `{"to":"markdown","scope":"book"}`,
			Outs: map[string]string{
				"n.md":            "[Nota: um](<a/Nota: um.md>) [Usar \\`go\\`](<Usar %60go%60.md>) [Rodar \\`go\\`](<Plano.md#Rodar %60go%60>)\n",
				"mail:to/Nota.md": "[Plano](../Plano.md)\n",
				"x.md":            "[[mail/Dia]] [n](./mail:to/Nota.md)\n",
			}},

		// ---- a path no wikilink can hold (`|`, `#`, `[`, `]`): written as markdown ---
		{Name: "note.move/wikilinks-become-markdown", Op: "note.move", Ctx: ext, Change: escChange, ChangesFor: escClients,
			Notes: map[string]ops.NoteIn{
				"Old/x.md": {Text: "[[Old/x#Fim]]\n"},
				"r.md": {Text: L(
					"[[Old/x]] [[Old/x|o *x*]] [[Old/x#Usar `go`|uso]] [[Old/x#^id]] [[x]]",
					"![[Old/x#Fim|50%]]",
					"| a |",
					"|---|",
					"| [[Old/x\\|o x]] |",
					"")},
			},
			Args: `{"path":"Old/x.md","to":"C#/x.md"}`,
			Outs: map[string]string{
				"C#/x.md": "[Old/x](x.md#Fim)\n",
				"r.md": L(
					"[Old/x](C%23/x.md) [o *x*](C%23/x.md) [uso](<C%23/x.md#Usar %60go%60>) [Old/x](C%23/x.md#^id) [[x]]",
					"![[x#Fim|50%]]",
					"| a |",
					"|---|",
					"| [o x](C%23/x.md) |",
					""),
			}},
		{Name: "note.move/transclusion-left-when-nothing-can-name-it", Op: "note.move", Ctx: ext, Change: escChange, ChangesFor: escClients,
			Notes: map[string]ops.NoteIn{
				"x.md": {Text: "![[x]]\n"},
				"r.md": {Text: "![[x#Fim|50%]] [[x]] ![[x]]\n"},
				"s.md": {Text: "![[x]]\n"},
			},
			Args: `{"path":"x.md","to":"x [1].md"}`,
			Outs: map[string]string{
				"x [1].md": "![[x]]\n",
				"r.md":     "![[x#Fim|50%]] [x](<x [1].md>) ![[x]]\n",
			}},
		{Name: "note.move/wikilink-in-a-table-cell", Op: "note.move", Ctx: ext, Change: escChange, ChangesFor: escClients,
			Notes: map[string]ops.NoteIn{
				"Old/x.md": {Text: "x\n"},
				"r.md":     {Text: "| a |\n|---|\n| [[Old/x\\|o x]] [[Old/x#Fim\\|f]] |\n"},
			},
			Args: `{"path":"Old/x.md","to":"New/x.md"}`,
			Outs: map[string]string{
				"New/x.md": "x\n",
				"r.md":     "| a |\n|---|\n| [[x\\|o x]] [[x#Fim\\|f]] |\n",
			}},
		{Name: "note.move/takes-the-name-a-markdown-link-reads", Op: "note.move", Ctx: ext, Change: escChange, ChangesFor: escClients,
			Notes: map[string]ops.NoteIn{
				"nota.md":     {Text: "n\n"},
				"mapa.canvas": {Text: "{\"nodes\":[],\"edges\":[]}\n"},
				"z/a.md":      {Text: "a\n"},
				"r.md":        {Text: "[n](Nota.md) [m](mapa) [n2](nota.md)\n"},
			},
			Args: `{"path":"z/a.md","to":"Nota.md"}`,
			Outs: map[string]string{"Nota.md": "a\n", "r.md": "[n](nota.md) [m](mapa) [n2](nota.md)\n"}},

		// ---- note.move relink: "own" (1.14.0) --------------------------------------
		{Name: "note.move/relink-own", Op: "note.move", Ctx: ext, Change: escChange, ChangesFor: escClients,
			Notes: map[string]ops.NoteIn{
				"a/n.md":     {Text: "![x](<../attachments/x.png>) ![[attachments/x.png|300]] [r](../r.md) [me](n.md#Fim) [[r]]\n"},
				"r.md":       {Text: "[n](a/n.md) [[a/n]] ![x](attachments/x.png)\n"},
				"b.md":       {Text: "[n](<a/n.md>)\n"},
				"free.md":    {Text: "[[n]] [r](r.md)\n"},
				"Map.canvas": {Text: "{\"nodes\":[{\"id\":\"1\",\"type\":\"file\",\"file\":\"a/n.md\"}],\"edges\":[]}\n"},
			},
			Paths: []string{"attachments/x.png"},
			Args:  `{"path":"a/n.md","to":"b/c/n.md","relink":"own"}`,
			Outs: map[string]string{
				"b/c/n.md": "![x](<../../attachments/x.png>) ![[attachments/x.png|300]] [r](../../r.md) [me](n.md#Fim) [[r]]\n",
			}},
		{Name: "note.move/relink-all-is-the-default", Op: "note.move", Ctx: ext, Change: escChange, ChangesFor: escClients,
			Notes: map[string]ops.NoteIn{
				"n.md": {Text: "![x](attachments/x.png)\n"},
				"r.md": {Text: "[n](n.md)\n"},
			},
			Paths: []string{"attachments/x.png"},
			Args:  `{"path":"n.md","to":"p/n.md","relink":"all"}`,
			Outs:  map[string]string{"p/n.md": "![x](../attachments/x.png)\n", "r.md": "[n](p/n.md)\n"}},
		// A folder moved with "own", one call per note: Old/a.md, then
		// Old/b.md, then the canvas. The vectors are the three calls.
		{Name: "note.move/relink-own-request-1", Op: "note.move", Ctx: ext, Change: escChange, ChangesFor: escClients,
			Notes: map[string]ops.NoteIn{
				"Old/a.md":       {Text: "[b](b.md) ![x](x.png)\n"},
				"Old/b.md":       {Text: "[a](<a.md#Fim>) [[Old/a]] [out](../out.md)\n"},
				"Old/map.canvas": {Text: "{\"nodes\":[{\"id\":\"1\",\"type\":\"file\",\"file\":\"Old/a.md\"},{\"id\":\"2\",\"type\":\"file\",\"file\":\"Old/b.md\"}],\"edges\":[]}\n"},
				"out.md":         {Text: "[a](Old/a.md) [b](Old/b.md)\n"},
			},
			Paths: []string{"Old/x.png"},
			Args:  `{"path":"Old/a.md","to":"New/deep/a.md","relink":"own"}`,
			Outs:  map[string]string{"New/deep/a.md": "[b](../../Old/b.md) ![x](../../Old/x.png)\n"}},
		{Name: "note.move/relink-own-request-2", Op: "note.move", Change: escChange, ChangesFor: escClients,
			Ctx: ops.Ctx{Moved: []ops.NoteMove{{From: "Old/a.md", To: "New/deep/a.md"}}},
			Notes: map[string]ops.NoteIn{
				"New/deep/a.md":  {Text: "[b](../../Old/b.md) ![x](../../Old/x.png)\n"},
				"Old/b.md":       {Text: "[a](<a.md#Fim>) [[Old/a]] [out](../out.md)\n"},
				"Old/map.canvas": {Text: "{\"nodes\":[{\"id\":\"1\",\"type\":\"file\",\"file\":\"Old/a.md\"},{\"id\":\"2\",\"type\":\"file\",\"file\":\"Old/b.md\"}],\"edges\":[]}\n"},
				"out.md":         {Text: "[a](Old/a.md) [b](Old/b.md)\n"},
			},
			Paths: []string{"Old/x.png"},
			Args:  `{"path":"Old/b.md","to":"New/deep/b.md","relink":"own"}`,
			Outs: map[string]string{
				"New/deep/b.md": "[a](<a.md#Fim>) [[a]] [out](../../out.md)\n",
				"New/deep/a.md": "[b](b.md) ![x](../../Old/x.png)\n",
			}},
		{Name: "note.move/relink-own-request-3-canvas", Op: "note.move", Change: escChange, ChangesFor: escClients,
			Ctx: ops.Ctx{Moved: []ops.NoteMove{{From: "Old/a.md", To: "New/deep/a.md"}, {From: "Old/b.md", To: "New/deep/b.md"}}},
			Notes: map[string]ops.NoteIn{
				"New/deep/a.md":  {Text: "[b](b.md)\n"},
				"New/deep/b.md":  {Text: "[a](<a.md#Fim>)\n"},
				"Old/map.canvas": {Text: "{\"nodes\":[{\"id\":\"1\",\"type\":\"file\",\"file\":\"Old/a.md\"},{\"id\":\"2\",\"type\":\"file\",\"file\":\"Old/b.md\"}],\"edges\":[]}\n"},
			},
			Args: `{"path":"Old/map.canvas","to":"New/deep/map.canvas","relink":"own"}`,
			Outs: map[string]string{
				"New/deep/map.canvas": "{\"nodes\":[{\"id\":\"1\",\"type\":\"file\",\"file\":\"New/deep/a.md\"},{\"id\":\"2\",\"type\":\"file\",\"file\":\"New/deep/b.md\"}],\"edges\":[]}\n",
			}},
		{Name: "note.move/relink-own-request-frontmatter", Op: "note.move", Tags: []string{"inline"}, Change: escChange, ChangesFor: escClients,
			Ctx: ops.Ctx{Frontmatter: ops.FrontmatterInline, Moved: []ops.NoteMove{{From: "Old/a.md", To: "New/a.md"}}},
			Notes: map[string]ops.NoteIn{
				"New/a.md": {Text: "---\nlumi: issue\nparent: \"Old/b.md\"\n---\n"},
				"Old/b.md": {Text: "---\nlumi: issue\nparent: \"Old/a.md\"\n---\n[a](a.md)\n"},
				"Old/c.md": {Text: "---\nlumi: issue\nparent: \"Old/b.md\"\n---\n"},
			},
			Args: `{"path":"Old/b.md","to":"New/b.md","relink":"own"}`,
			Outs: map[string]string{
				"New/a.md": "---\nlumi: issue\nparent: \"New/b.md\"\n---\n",
				"New/b.md": "---\nlumi: issue\nparent: \"New/a.md\"\n---\n[a](a.md)\n",
			}},
		{Name: "note.move/relink-unknown", Op: "note.move", Ctx: ext,
			Notes: map[string]ops.NoteIn{"n.md": {Text: "n\n"}},
			Args:  `{"path":"n.md","to":"p/n.md","relink":"none"}`, Err: ops.ErrInvalidArgs},
		{Name: "note.move/relink-empty", Op: "note.move", Ctx: ext,
			Notes: map[string]ops.NoteIn{"n.md": {Text: "n\n"}},
			Args:  `{"path":"n.md","to":"p/n.md","relink":""}`, Err: ops.ErrInvalidArgs},
		{Name: "note.move/relink-null", Op: "note.move", Ctx: ext,
			Notes: map[string]ops.NoteIn{"n.md": {Text: "n\n"}},
			Args:  `{"path":"n.md","to":"p/n.md","relink":null}`, Err: ops.ErrInvalidArgs},
		{Name: "note.move/relink-not-a-string", Op: "note.move", Ctx: ext,
			Notes: map[string]ops.NoteIn{"n.md": {Text: "n\n"}},
			Args:  `{"path":"n.md","to":"p/n.md","relink":true}`, Err: ops.ErrInvalidArgs},

		// ---- `%`, `#` and `?` in a name (SPEC-OPS §7.8 "Escaping") ---------------
		{Name: "note.move/escapes-in-angle-destinations", Op: "note.move", Ctx: ext, Change: escChange, ChangesFor: escClients,
			Notes: map[string]ops.NoteIn{
				"n.md": {Text: L(
					"![hash](<attachments/a%23b.png>) ![query](<attachments/o que%3F.png>)",
					"![literal %20](<attachments/a%2520b.png>) ![percent](<attachments/100%25.png>)",
					"![space](<attachments/a%20b.png>)",
					"[note](<attachments/C%23 notas.md#Fim%20do%20dia>)",
					"")},
			},
			Paths: []string{"attachments/a#b.png", "attachments/o que?.png", "attachments/a%20b.png", "attachments/a b.png", "attachments/100%.png", "attachments/C# notas.md"},
			Args:  `{"path":"n.md","to":"p/n.md"}`,
			Outs: map[string]string{
				"p/n.md": L(
					"![hash](<../attachments/a%23b.png>) ![query](<../attachments/o que%3F.png>)",
					"![literal %20](<../attachments/a%2520b.png>) ![percent](<../attachments/100%25.png>)",
					"![space](<../attachments/a b.png>)",
					"[note](<../attachments/C%23 notas.md#Fim%20do%20dia>)",
					""),
			}},
		{Name: "note.move/escapes-into-folder-with-hash", Op: "note.move", Ctx: ext, Change: escChange, ChangesFor: escClients,
			Notes: map[string]ops.NoteIn{
				"n.md": {Text: "![x](<attachments/x.png>)\n"},
				"r.md": {Text: "[plain](n.md) [angle](<n.md#Fim>) [encoded](%6E.md)\n"},
			},
			Paths: []string{"attachments/x.png"},
			Args:  `{"path":"n.md","to":"C#/n.md"}`,
			Outs: map[string]string{
				"C#/n.md": "![x](<../attachments/x.png>)\n",
				"r.md":    "[plain](C%23/n.md) [angle](<C%23/n.md#Fim>) [encoded](C%23/n.md)\n",
			}},
		{Name: "links.convert/escapes-in-generated-path", Op: "links.convert", Ctx: ext, Change: escChange, ChangesFor: escClients,
			Notes: map[string]ops.NoteIn{
				"n.md":           {Text: "[[Reunião]] [[Meta 100%25]] [[Plano#Fim]]\n"},
				"C#/Reunião.md":  {Text: "r\n"},
				"Meta 100%.md":   {Text: "m\n"},
				"a%20b/Plano.md": {Text: "p\n"},
			},
			Args: `{"to":"markdown","scope":"note","note":"n.md"}`,
			Outs: map[string]string{
				"n.md": "[Reunião](C%23/Reunião.md) [Meta 100%](<Meta 100%.md>) [Fim](a%2520b/Plano.md#Fim)\n",
			}},

		// ---- note.create refuses .canvas ------------------------------------------
		{Name: "note.create/canvas-path", Op: "note.create", Ctx: ext,
			Args: `{"path":"mapas/ideias.canvas"}`, Err: ops.ErrInvalidArgs},
	})
}

// escChange marks the vectors of the escaping rule: the TypeScript and
// Swift ports still write the decoded name back.
const escChange = "LUMI-337"

var escClients = []string{"apple", "web"}
