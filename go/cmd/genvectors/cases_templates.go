package main

// Templates and folder rules (docs/SPEC-TEMPLATES.md): note.create with
// templates, kinds and rules; template.insert; template.list;
// task.promote; card.promote with templates and rules; daily.open on the
// shared renderer.

import (
	"fmt"

	"github.com/ViniZap4/lumi-spec/go/ops"
)

const tplBoardExt = "\n## A fazer\n\n\n\n## Fazendo\n\n\n\n## Feito\n\n\n\n\n\n%% kanban:settings\n```\n{\"kanban-plugin\":\"board\"}\n```\n%%"

func init() {
	base := ops.Ctx{Seed: "t1", Today: "2026-12-03", Now: "2026-12-03T14:05:09", Book: "Pessoal"}
	noClock := ops.Ctx{Seed: "t1", Today: "2026-12-03"}
	inl := base
	inl.Frontmatter = ops.FrontmatterInline
	rules := []ops.FolderRule{
		{Folder: "Projetos", Template: "Modelos/Projeto.md", Name: "{{date:YYYY-MM-DD}} {{title}}"},
		{Folder: "Projetos/Arquivo"},
		{Folder: "Quadros", Kind: "board"},
		{Folder: "Mapas/", Kind: "canvas", Template: "Modelos/Mapa.canvas"},
		{Folder: "Inbox", PromoteTarget: true, Template: "Modelos/Tarefa.md"},
	}
	withRules := base
	withRules.Rules = rules
	wikiRules := withRules
	wikiRules.LinkStyle = ops.LinkStyleWiki
	rootRule := base
	rootRule.Rules = []ops.FolderRule{{Folder: "", Template: "Modelos/T.md"}}

	tpls := map[string]ops.NoteIn{
		"Modelos/Projeto.md": {Text: "# {{title}}\n\nCriado em {{date:DD [de] MMMM [de] YYYY}} às {{time}} no livro {{book}}.\n\n## Próximos passos\n\n- [ ] {{cursor}}\n",
			Meta: map[string]any{"id": "projeto", "title": "Projeto", "created_at": "2026-11-01T10:00:00Z", "tags": []any{"projeto"}, "status": "ativo"}},
		"Modelos/Mapa.canvas": {Text: "{\n\t\"nodes\":[\n\t\t{\"id\":\"n1\",\"type\":\"text\",\"text\":\"# {{title}}\\n{{folder}}\",\"x\":0,\"y\":0,\"width\":250,\"height\":60}\n\t],\n\t\"edges\":[]\n}"},
		"Modelos/Tarefa.md":   {Text: "Origem: {{source}}\n\n> {{task}}\n", Meta: map[string]any{"title": "{{title}}", "tags": []any{"tarefa"}}},
		"Modelos/T.md":        {Text: "{{title}}|{{folder}}|{{source}}|{{task}}\n"},
		"Modelos/Cru.md":      {Text: "{{nope}} {{title:x}} {{book}} {{time}} {{date:HH:mm}} {{date}} {{cursor:x}}\n"},
		"Modelos/Post.md":     {Text: "# {{title}}\n\nDe: {{source}}\n", Meta: map[string]any{"tags": []any{"post"}}},
	}
	with := func(extra map[string]ops.NoteIn) map[string]ops.NoteIn {
		out := map[string]ops.NoteIn{}
		for k, v := range tpls {
			out[k] = v
		}
		for k, v := range extra {
			out[k] = v
		}
		return out
	}
	projBody := func(title string) string {
		return "# " + title + "\n\nCriado em 03 de dezembro de 2026 às 14:05 no livro Pessoal.\n\n## Próximos passos\n\n- [ ] \n"
	}

	semana := "# Semana\n\n- [ ] Ligar para Ana sobre o orçamento 📅 2026-12-04 ⏳ 2026-12-03 (@2026-12-04 09:30) 🔁 every week #trabalho @ana\n  - detalhe 1\n    - sub\n  - detalhe 2\n\n- [ ] Outra\n"
	semanaLine := "- [ ] Ligar para Ana sobre o orçamento 📅 2026-12-04 ⏳ 2026-12-03 (@2026-12-04 09:30) 🔁 every week #trabalho @ana"
	id1 := ops.BlockID("t1", 1)
	listaInl := "---\ntitle: Lista\n---\n- [ ] Projeto novo #ideia\n\tcom tab\n"

	register("templates", []C{
		// ---- note.create
		{Name: "note.create/template-bare-name", Op: "note.create", Ctx: base, Notes: tpls,
			Args: `{"path":"Notas/Ideia","template":"Projeto"}`,
			Outs: map[string]string{"Notas/Ideia.md": projBody("Ideia")}},
		{Name: "note.create/rule-name-template-text-meta", Op: "note.create", Ctx: withRules, Notes: tpls,
			Args: `{"path":"Projetos/Lumi","text":"Contexto inicial.","meta":{"due":"2026-12-20","tags":["lumi"]}}`,
			Outs: map[string]string{"Projetos/2026-12-03 Lumi.md": "# Lumi\n\nCriado em 03 de dezembro de 2026 às 14:05 no livro Pessoal.\n\n## Próximos passos\n\n- [ ] \n\nContexto inicial.\n"}},
		{Name: "note.create/rule-longest-prefix", Op: "note.create", Ctx: withRules, Notes: tpls,
			Args: `{"path":"Projetos/Arquivo/Velho.md"}`,
			Outs: map[string]string{"Projetos/Arquivo/Velho.md": ""}},
		{Name: "note.create/rules-off", Op: "note.create", Ctx: withRules, Notes: tpls,
			Args: `{"path":"Projetos/Cru","rules":false}`,
			Outs: map[string]string{"Projetos/Cru.md": ""}},
		{Name: "note.create/rule-board-kind", Op: "note.create", Ctx: withRules, Notes: tpls,
			Args: `{"path":"Quadros/Sprint"}`,
			Outs: map[string]string{"Quadros/Sprint.md": tplBoardExt}},
		{Name: "note.create/rule-canvas-template-json-escaped", Op: "note.create", Ctx: withRules, Notes: tpls,
			Args: `{"path":"Mapas/Plano \"A\""}`,
			Outs: map[string]string{"Mapas/Plano \"A\".canvas": "{\n\t\"nodes\":[\n\t\t{\"id\":\"n1\",\"type\":\"text\",\"text\":\"# Plano \\\"A\\\"\\nMapas\",\"x\":0,\"y\":0,\"width\":250,\"height\":60}\n\t],\n\t\"edges\":[]\n}"}},
		{Name: "note.create/explicit-extension-skips-rule-kind", Op: "note.create", Ctx: withRules, Notes: tpls,
			Args: `{"path":"Mapas/Notas.md"}`,
			Outs: map[string]string{"Mapas/Notas.md": ""}},
		{Name: "note.create/kind-canvas-empty", Op: "note.create", Ctx: base,
			Args: `{"path":"Livre/Quadro branco","kind":"canvas"}`,
			Outs: map[string]string{"Livre/Quadro branco.canvas": ops.EmptyCanvas}},
		{Name: "note.create/kind-board-inline", Op: "note.create", Ctx: inl,
			Args: `{"path":"Quadros/Novo","kind":"board"}`, Tags: []string{"inline"},
			Outs: map[string]string{"Quadros/Novo.md": ops.BuildKanban([]string{"A fazer", "Fazendo", "Feito"}, nil)}},
		{Name: "note.create/inline-template-frontmatter-pt-names", Op: "note.create", Ctx: inl, Tags: []string{"inline"},
			Change: noteFileChange, ChangesFor: noteFileClients,
			Notes: map[string]ops.NoteIn{"Modelos/Diário de bordo.md": {Text: "---\nid: x\ntitle: \"{{title}} — {{date:ddd, D MMM}}\"\naliases: [bordo]\n---\n# {{title}}\n{{date:dddd}}\n"}},
			Args:  `{"path":"Bordo/Hoje","template":"Diário de bordo"}`,
			Outs:  map[string]string{"Bordo/Hoje.md": "---\naliases:\n  - bordo\ntitle: \"Hoje — qui, 3 dez\"\n---\n\n# Hoje\nquinta-feira\n"}},
		// NF5: the empty line after the template's header is not doubled.
		{Name: "note.create/inline-template-with-separator", Op: "note.create", Ctx: inl, Tags: []string{"inline"},
			Notes: map[string]ops.NoteIn{"Modelos/Ata.md": {Text: "---\ntags: [ata]\n---\n\n# {{title}}\n"}},
			Args:  `{"path":"Hoje","template":"Ata"}`,
			Outs:  map[string]string{"Hoje.md": "---\ntags:\n  - ata\n---\n\n# Hoje\n"}},
		{Name: "note.create/no-clock-unknown-left", Op: "note.create", Ctx: noClock, Notes: tpls,
			Args: `{"path":"Cru","template":"Cru"}`,
			Outs: map[string]string{"Cru.md": "{{nope}} {{title:x}} {{book}} {{time}} {{date:HH:mm}} 2026-12-03 {{cursor:x}}\n"}},
		{Name: "note.create/values-not-rescanned", Op: "note.create", Ctx: base, Notes: tpls,
			Args: `{"path":"a/{{date}}","template":"Modelos/T"}`,
			Outs: map[string]string{"a/{{date}}.md": "{{date}}|a||\n"}},
		{Name: "note.create/root-rule", Op: "note.create", Ctx: rootRule, Notes: tpls,
			Args: `{"path":"Outro"}`,
			Outs: map[string]string{"Outro.md": "Outro|||\n"}},
		{Name: "note.create/templates-folder-exempt", Op: "note.create", Ctx: rootRule, Notes: tpls,
			Args: `{"path":"Modelos/Novo"}`,
			Outs: map[string]string{"Modelos/Novo.md": ""}},
		{Name: "note.create/template-not-found", Op: "note.create", Ctx: base, Notes: tpls,
			Args: `{"path":"x","template":"Nada"}`, Err: ops.ErrNotFound},
		{Name: "note.create/kind-vs-extension", Op: "note.create", Ctx: base,
			Args: `{"path":"x.canvas","kind":"note"}`, Err: ops.ErrInvalidArgs},
		{Name: "note.create/canvas-template-md-path", Op: "note.create", Ctx: base, Notes: tpls,
			Args: `{"path":"x.md","template":"Mapa"}`, Err: ops.ErrInvalidArgs},
		{Name: "note.create/conflict-after-rule-name", Op: "note.create", Ctx: withRules, Notes: tpls,
			Paths: []string{"Projetos/2026-12-03 Lumi.md"},
			Args:  `{"path":"Projetos/Lumi"}`, Err: ops.ErrConflict},

		// ---- template.list
		{Name: "template.list/default-folder", Op: "template.list", Ctx: base,
			Notes: with(map[string]ops.NoteIn{
				"Modelos/Sub/Ata.md": {Text: "\n\n# Ata\n1\n2\n3\n4\n5\n6\n7\n8\n9\n"},
				"Modelos/Quadro.md":  {Text: tplBoardExt, Meta: map[string]any{"kanban-plugin": "board"}},
				"Notas/x.md":         {Text: "nada"},
			}), Outs: map[string]string{}},
		{Name: "template.list/folder-setting", Op: "template.list", Ctx: ops.Ctx{Templates: &ops.TemplatesConfig{Folder: "_tpl/"}},
			Notes: map[string]ops.NoteIn{"_tpl/a.md": {Text: "A"}, "Modelos/b.md": {Text: "B"}}, Outs: map[string]string{}},

		// ---- task.promote
		{Name: "task.promote/basic", Op: "task.promote", Ctx: base, Tags: []string{"non-bmp"},
			Notes: map[string]ops.NoteIn{"Semana.md": {Text: semana}},
			Args:  fmt.Sprintf(`{"note":"Semana.md","task":{"h":"%s","n":0}}`, ops.Hash(semanaLine)),
			Outs: map[string]string{
				"Ligar para Ana sobre o orçamento.md": "# Ligar para Ana sobre o orçamento\n\n- detalhe 1\n  - sub\n- detalhe 2\n",
				"Semana.md":                           "# Semana\n\n- [ ] [Ligar para Ana sobre o orçamento](<Ligar para Ana sobre o orçamento.md>) 📅 2026-12-04 ⏳ 2026-12-03 (@2026-12-04 09:30) 🔁 every week #trabalho @ana ^" + id1 + "\n\n- [ ] Outra\n",
			}},
		{Name: "task.promote/promote-target-rule-template-wiki", Op: "task.promote", Ctx: wikiRules,
			Notes: with(map[string]ops.NoteIn{"Diário/2026-12-03.md": {Text: "- [x] Comprar livro de Go ^lv1\n"}}),
			Paths: []string{"Arquivo/outra.md"},
			Args:  `{"note":"Diário/2026-12-03.md","task":{"id":"lv1"}}`,
			Outs: map[string]string{
				"Inbox/Comprar livro de Go.md": "Origem: [[2026-12-03#^lv1]]\n\n> Comprar livro de Go\n",
				"Diário/2026-12-03.md":         "- [x] [[Comprar livro de Go]] ^lv1\n",
			}},
		{Name: "task.promote/inline-folder-name-rule-nested-tab", Op: "task.promote", Tags: []string{"inline"},
			Change: noteFileChange, ChangesFor: noteFileClients,
			Ctx: func() ops.Ctx {
				c := inl
				c.Rules = []ops.FolderRule{{Folder: "Projetos", Template: "Modelos/P.md", Name: "{{date:YYYY-MM-DD}} {{title}}"}}
				return c
			}(),
			Notes: map[string]ops.NoteIn{
				"Modelos/P.md":   {Text: "---\ntags: [p]\n---\n{{source}} | {{task}}\n"},
				"Notas/Lista.md": {Text: listaInl},
			},
			Args: `{"note":"Notas/Lista.md","task":{"h":"{{h:- [ ] Projeto novo #ideia}}","n":0},"folder":"Projetos"}`,
			Outs: map[string]string{
				"Projetos/2026-12-03 Projeto novo.md": "---\ntags:\n  - p\n  - ideia\ntitle: Projeto novo\n---\n\n[Lista](../Notas/Lista.md#^" + id1 + ") | Projeto novo\n\ncom tab\n",
				"Notas/Lista.md":                      "---\ntitle: Lista\n---\n- [ ] [Projeto novo](<../Projetos/2026-12-03 Projeto novo.md>) #ideia ^" + id1 + "\n",
			}},
		{Name: "task.promote/title-arg", Op: "task.promote", Ctx: base,
			Notes: map[string]ops.NoteIn{"a/b.md": {Text: "- [ ] x 📅 2026-12-09\n"}},
			Args:  `{"note":"a/b.md","task":{"h":"{{h:- [ ] x 📅 2026-12-09}}","n":0},"title":"Viagem: plano/rota"}`,
			Outs: map[string]string{
				"a/Viagem plano rota.md": "# Viagem plano rota\n",
				"a/b.md":                 "- [ ] [Viagem plano rota](<Viagem plano rota.md>) 📅 2026-12-09 ^" + id1 + "\n",
			}},
		{Name: "task.promote/stale", Op: "task.promote", Ctx: base,
			Notes: map[string]ops.NoteIn{"Semana.md": {Text: semana}},
			Args:  `{"note":"Semana.md","task":{"h":"00000000","n":0}}`, Err: ops.ErrStaleAddress},
		{Name: "task.promote/board-wrong-kind", Op: "task.promote", Ctx: base,
			Notes: map[string]ops.NoteIn{"q.md": {Text: "## A\n\n- [ ] c ^c1\n", Kind: "board"}},
			Args:  `{"note":"q.md","task":{"id":"c1"}}`, Err: ops.ErrWrongKind},
		{Name: "task.promote/conflict", Op: "task.promote", Ctx: base,
			Notes: map[string]ops.NoteIn{"Semana.md": {Text: semana}},
			Paths: []string{"Ligar para Ana sobre o orçamento.md"},
			Args:  fmt.Sprintf(`{"note":"Semana.md","task":{"h":"%s","n":0}}`, ops.Hash(semanaLine)), Err: ops.ErrConflict},

		// ---- card.promote with templates and rules
		{Name: "card.promote/rule-template-name", Op: "card.promote",
			Ctx: func() ops.Ctx {
				c := base
				c.Rules = []ops.FolderRule{{Folder: "posts", Template: "Modelos/Post.md", Name: "{{date:YYYY}} {{title}}"}}
				return c
			}(),
			Notes: with(map[string]ops.NoteIn{"quadro.md": {Text: L("## A", "", "- [ ] Escrever post @{2026-12-20} ^abc123", "\tcom rascunho", ""), Kind: "board"}}),
			Args:  `{"board":"quadro.md","card":{"id":"abc123"},"folder":"posts"}`,
			Outs: map[string]string{
				"posts/2026 Escrever post.md": "# Escrever post\n\nDe: [quadro](../quadro.md#^abc123)\n\ncom rascunho\n",
				"quadro.md":                   L("## A", "", "- [ ] [Escrever post](<posts/2026 Escrever post.md>) @{2026-12-20} ^abc123", ""),
			}},
		{Name: "card.promote/promote-target-explicit-template", Op: "card.promote", Ctx: withRules,
			Notes: with(map[string]ops.NoteIn{"q/quadro.md": {Text: L("## A", "", "- [ ] Ler artigo", ""), Kind: "board"}}),
			Args:  `{"board":"q/quadro.md","card":{"lane":"A","h":"{{h:- [ ] Ler artigo}}","i":0},"template":"T"}`,
			Outs: map[string]string{
				"Inbox/Ler artigo.md": "Ler artigo|Inbox|[quadro](../q/quadro.md#^" + id1 + ")|Ler artigo\n",
				"q/quadro.md":         L("## A", "", "- [ ] [Ler artigo](<../Inbox/Ler artigo.md>) ^"+id1, ""),
			}},

		// ---- daily.open on the shared renderer
		{Name: "daily.open/renderer-names-time-cursor", Op: "daily.open",
			Ctx: func() ops.Ctx {
				c := base
				c.Daily = &ops.DailyConfig{Folder: "Diário", Format: "YYYY-MM-DD", Template: "Modelos/Dia.md"}
				return c
			}(),
			Notes: map[string]ops.NoteIn{"Modelos/Dia.md": {Text: "# {{date:dddd, D [de] MMMM}}\n\n{{time}} — {{cursor}}\n", Meta: map[string]any{"title": "Dia", "tags": []any{"diário", "{{date:YYYY}}"}}}},
			Args:  `{"date":"2026-12-05"}`,
			Outs:  map[string]string{"Diário/2026-12-05.md": "# sábado, 5 de dezembro\n\n14:05 — \n"}},
	})

	// single-note: template.insert
	ata := &ops.TemplateNote{Path: "Modelos/Ata.md", Text: "## Ata {{date:DD/MM}}\n\n- Presentes: {{cursor}}\n- Livro: {{book}} ({{folder}})\n",
		Meta: map[string]any{"tags": []any{"ata", "trabalho"}, "status": "aberta", "title": "Ata"}}
	insExt := base
	insExt.Kind, insExt.Path, insExt.Template = "markdown", "Trabalho/Reunião.md", ata
	insExt.Meta = map[string]any{"title": "Reunião semanal", "tags": []any{"trabalho"}}
	insInl := inl
	insInl.Kind, insInl.Path = "markdown", "Diário.md"
	insInl.Template = &ops.TemplateNote{Path: "Modelos/Linha.md", Text: "---\ntags: [x]\n---\nInserido {{title}}\n"}
	insCur := base
	insCur.Kind, insCur.Path = "markdown", "Notas/x.md"
	insCur.Template = &ops.TemplateNote{Path: "Modelos/C.md", Text: "[{{cursor}}]"}
	insTop := inl
	insTop.Kind, insTop.Path = "markdown", "y.md"
	insTop.Template = &ops.TemplateNote{Path: "Modelos/Topo.md", Text: "---\ntags: [a]\n---\nTopo\n"}
	insCanvas := base
	insCanvas.Kind, insCanvas.Template = "markdown", &ops.TemplateNote{Path: "Modelos/Mapa.canvas", Text: ops.EmptyCanvas}
	insBoard := base
	insBoard.Kind, insBoard.Template = "board", ata
	cases := []C{
		{Name: "template.insert/append-meta-merge", Op: "template.insert", Ctx: insExt,
			In:   "# Reunião\n\nPauta inicial.\n",
			Args: `{"template":"Ata"}`,
			Out:  "# Reunião\n\nPauta inicial.\n\n## Ata 03/12\n\n- Presentes: \n- Livro: Pessoal (Trabalho)\n"},
		{Name: "template.insert/at-line-inline", Op: "template.insert", Ctx: insInl, Tags: []string{"inline"},
			In:   "---\ntitle: Diário\n---\n# Hoje\nlinha 2\n",
			Args: `{"template":"Modelos/Linha.md","at":{"line":5}}`,
			Out:  "---\ntitle: Diário\ntags:\n  - x\n---\n# Hoje\nInserido Diário\nlinha 2\n"},
		{Name: "template.insert/at-line-in-frontmatter-clamped", Op: "template.insert", Ctx: insInl, Tags: []string{"inline"},
			In:   "---\ntitle: Diário\n---\n# Hoje\n",
			Args: `{"template":"Modelos/Linha.md","at":{"line":2}}`,
			Out:  "---\ntitle: Diário\ntags:\n  - x\n---\nInserido Diário\n# Hoje\n"},
		{Name: "template.insert/at-cursor-non-bmp", Op: "template.insert", Ctx: insCur, Tags: []string{"non-bmp"},
			In:   "Olá 😀 mundo\n",
			Args: `{"template":"C","at":{"cursor":7}}`,
			Out:  "Olá 😀 []mundo\n"},
		{Name: "template.insert/no-frontmatter-at-zero-inline", Op: "template.insert", Ctx: insTop, Tags: []string{"inline"},
			Change: noteFileChange, ChangesFor: noteFileClients,
			In:   "corpo\n",
			Args: `{"template":"Topo","at":{"cursor":0}}`,
			Out:  "---\ntags:\n  - a\n---\n\nTopo\ncorpo\n"},
		{Name: "template.insert/crlf-note", Op: "template.insert", Ctx: insExt,
			In:   "# Reunião\r\n",
			Args: `{"template":"Ata","at":{"line":2}}`,
			Out:  "# Reunião\r\n## Ata 03/12\r\n\r\n- Presentes: \r\n- Livro: Pessoal (Trabalho)\r\n"},
		// 1.15.0: the text the position was read in
		{Name: "template.insert/at-cursor-expect", Op: "template.insert", Ctx: insCur, Change: expectChange, ChangesFor: noteFileClients,
			In: "Olá mundo\n", Args: `{"template":"C","at":{"cursor":4,"expect":"{{h:Olá mundo\n}}"}}`, Out: "Olá []mundo\n"},
		{Name: "template.insert/at-cursor-expect-stale", Op: "template.insert", Ctx: insCur, Change: expectChange, ChangesFor: noteFileClients,
			In: "Olá, mundo\n", Args: `{"template":"C","at":{"cursor":4,"expect":"{{h:Olá mundo\n}}"}}`, Err: ops.ErrStaleAddress},
		{Name: "template.insert/at-line-expect-stale-inline", Op: "template.insert", Ctx: insInl, Tags: []string{"inline"}, Change: expectChange, ChangesFor: noteFileClients,
			In: "---\ntitle: Outro\n---\n# Hoje\n", Args: `{"template":"Modelos/Linha.md","at":{"line":4,"expect":"00000000"}}`, Err: ops.ErrStaleAddress},
		{Name: "template.insert/template-not-handed", Op: "template.insert", Ctx: insExt,
			In: "x\n", Args: `{"template":"Outro"}`, Err: ops.ErrNotFound},
		{Name: "template.insert/canvas-template", Op: "template.insert", Ctx: insCanvas,
			In: "x\n", Args: `{"template":"Mapa"}`, Err: ops.ErrInvalidArgs},
		{Name: "template.insert/board-wrong-kind", Op: "template.insert", Ctx: insBoard,
			In: "## A\n", Args: `{"template":"Ata"}`, Err: ops.ErrWrongKind},
		{Name: "template.insert/both-positions", Op: "template.insert", Ctx: insCur,
			In: "x\n", Args: `{"template":"C","at":{"line":1,"cursor":0}}`, Err: ops.ErrInvalidArgs},
	}
	families[len(families)-1].cases = append(families[len(families)-1].cases, cases...)
}
