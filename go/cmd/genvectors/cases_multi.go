package main

import "github.com/ViniZap4/lumi-spec/go/ops"

// newBoardBody is BuildKanban's text after its frontmatter (external mode).
func newBoardBody(lanes ...string) string {
	s := "\n"
	for _, l := range lanes {
		s += "## " + l + "\n\n\n\n"
	}
	return s + "\n\n" + settings
}

const kanbanFM = "---\n\nkanban-plugin: board\n\n---\n"

var (
	projMeta = map[string]any{"lumi": "project", "key": "LV3", "status": "active", "cadence": "2w", "title": "Lumi v3"}
	backlog  = L("## Ideias", "", "- [ ] Busca FTS", "- [ ] Ink SVG ^ink001", "- [ ] Mind map", "", "## Pronto", "", "")
	sprint49 = L("## A fazer", "", "- [ ] Ops endpoint", "", "## Fazendo", "", "", "## Feito", "", "**Complete**", "- [x] Registry", "")
)

func init() {
	ext := ops.Ctx{}
	inl := ops.Ctx{Frontmatter: "inline"}
	seed := ops.Ctx{Seed: "k1", Today: "2026-12-01"}
	seedWiki := ops.Ctx{Seed: "k1", Today: "2026-12-01", LinkStyle: "wiki"}
	register("multi", []C{
		{Name: "board.create/external", Op: "board.create", Ctx: ext,
			Args: `{"path":"quadros/novo"}`,
			Outs: map[string]string{"quadros/novo.md": newBoardBody("A fazer", "Fazendo", "Feito")}},
		{Name: "board.create/inline-complete-lane", Op: "board.create", Ctx: inl, Tags: []string{"inline"},
			Args: `{"path":"quadros/novo.md","lanes":["Ideias","Feito"],"complete":"Feito"}`,
			Outs: map[string]string{"quadros/novo.md": kanbanFM + "\n## Ideias\n\n\n\n## Feito\n\n**Complete**\n\n\n\n\n" + settings}},
		{Name: "board.create/conflict", Op: "board.create", Ctx: ext, Paths: []string{"quadros/novo.md"},
			Args: `{"path":"quadros/novo"}`, Err: ops.ErrConflict},
		{Name: "canvas.create/empty", Op: "canvas.create", Ctx: ext,
			Args: `{"path":"mapas/ideias"}`, Outs: map[string]string{"mapas/ideias.canvas": ops.EmptyCanvas}},
		{Name: "canvas.create/nodes-and-edge", Op: "canvas.create", Ctx: ext,
			Args: `{"path":"mapas/brainstorm.canvas","nodes":[{"id":"a","type":"text","text":"Centro"},{"id":"b","type":"text","text":"Ramo","x":400,"y":0}],"edges":[{"id":"e","from":"a","to":"b"}]}`,
			Outs: map[string]string{"mapas/brainstorm.canvas": canvasText(
				[]string{`{"id":"a","type":"text","text":"Centro","x":0,"y":0,"width":250,"height":60}`, `{"id":"b","type":"text","text":"Ramo","x":400,"y":0,"width":250,"height":60}`},
				[]string{`{"id":"e","fromNode":"a","fromSide":"right","toNode":"b","toSide":"left"}`})}},
		{Name: "note.create/external-meta", Op: "note.create", Ctx: ext,
			Args: `{"path":"diario/2026-11-26","text":"# Hoje\nNada demais","meta":{"tags":["diario"]}}`,
			Outs: map[string]string{"diario/2026-11-26.md": "# Hoje\nNada demais\n"}},
		{Name: "note.create/inline-meta", Op: "note.create", Ctx: inl, Tags: []string{"inline"},
			Change: noteFileChange, ChangesFor: noteFileClients,
			Args: `{"path":"diario/hoje.md","text":"corpo","meta":{"title":"Hoje","tags":["a"]}}`,
			Outs: map[string]string{"diario/hoje.md": "---\ntags:\n  - a\ntitle: Hoje\n---\n\ncorpo\n"}},
		{Name: "note.create/bad-path", Op: "note.create", Ctx: ext,
			Args: `{"path":"../fora"}`, Err: ops.ErrInvalidArgs},

		{Name: "project.create/external", Op: "project.create", Ctx: ext,
			Args: `{"path":"projetos/lumi-v3","key":"LV3","name":"Lumi v3","owner":"vinizap"}`,
			Outs: map[string]string{
				"projetos/lumi-v3/project.md": "# Lumi v3\n",
				"projetos/lumi-v3/backlog.md": newBoardBody("Ideias", "Pronto", "Refinar")}},
		{Name: "project.create/inline", Op: "project.create", Ctx: inl, Tags: []string{"inline"},
			Change: noteFileChange, ChangesFor: noteFileClients,
			Args: `{"path":"p","key":"PX","cadence":"1w"}`,
			Outs: map[string]string{
				"p/project.md": "---\ncadence: 1w\nkey: PX\nlumi: project\nstatus: active\ntitle: p\n---\n\n# p\n",
				"p/backlog.md": kanbanFM + newBoardBody("Ideias", "Pronto", "Refinar")}},
		{Name: "project.create/bad-key", Op: "project.create", Ctx: ext,
			Args: `{"path":"p","key":"lv3"}`, Err: ops.ErrInvalidArgs},

		{Name: "sprint.create/iso-week-name", Op: "sprint.create", Ctx: ext,
			Notes: map[string]ops.NoteIn{"projetos/lumi-v3/project.md": {Text: "# Lumi v3\n", Meta: projMeta}},
			Args:  `{"project":"projetos/lumi-v3","start":"2026-11-30","goal":"Ops no ar"}`,
			Outs:  map[string]string{"projetos/lumi-v3/sprints/2026-S49.md": "\n## A fazer\n\n\n\n## Fazendo\n\n\n\n## Revisão\n\n\n\n## Feito\n\n**Complete**\n\n\n\n\n" + settings}},
		{Name: "sprint.create/inline-workflow", Op: "sprint.create", Ctx: ops.Ctx{Frontmatter: "inline", Today: "2026-12-14"}, Tags: []string{"inline"},
			Notes: map[string]ops.NoteIn{"p/project.md": {Text: "---\nlumi: project\nkey: PX\ncadence: 1w\nworkflow:\n  - Todo\n  - Done\n---\n# p\n"}},
			Args:  `{"project":"p"}`,
			Outs: map[string]string{"p/sprints/2026-S51.md": "---\n\nkanban-plugin: board\nend: 2026-12-20\nlumi: sprint\nstart: 2026-12-14\nstatus: active\n\n---\n\n" +
				"## Todo\n\n\n\n## Done\n\n**Complete**\n\n\n\n\n" + settings}},
		{Name: "sprint.create/exists", Op: "sprint.create", Ctx: ext,
			Notes: map[string]ops.NoteIn{"projetos/lumi-v3/project.md": {Text: "", Meta: projMeta}},
			Paths: []string{"projetos/lumi-v3/sprints/2026-S49.md"},
			Args:  `{"project":"projetos/lumi-v3","start":"2026-12-02"}`, Err: ops.ErrConflict},

		{Name: "sprint.plan/insert-before-delete", Op: "sprint.plan", Ctx: seed,
			Notes: map[string]ops.NoteIn{
				"projetos/lumi-v3/project.md":          {Text: "", Meta: projMeta},
				"projetos/lumi-v3/backlog.md":          {Text: backlog, Kind: "board"},
				"projetos/lumi-v3/sprints/2026-S49.md": {Text: sprint49, Kind: "board"},
			},
			Args: `{"sprint":"projetos/lumi-v3/sprints/2026-S49.md","cards":[{"lane":"Ideias","h":"{{h:- [ ] Busca FTS}}","i":0},{"id":"ink001"}]}`,
			Outs: map[string]string{
				"projetos/lumi-v3/sprints/2026-S49.md": rep(sprint49, "- [ ] Ops endpoint\n", "- [ ] Ops endpoint\n- [ ] Busca FTS ^"+ops.BlockID("k1", 1)+"\n- [ ] Ink SVG ^ink001\n"),
				"projetos/lumi-v3/backlog.md":          L("## Ideias", "", "- [ ] Mind map", "", "## Pronto", "", ""),
			}},
		{Name: "sprint.plan/stale-card", Op: "sprint.plan", Ctx: seed,
			Notes: map[string]ops.NoteIn{
				"b.md": {Text: backlog, Kind: "board"},
				"s.md": {Text: sprint49, Kind: "board"},
			},
			Args: `{"sprint":"s.md","backlog":"b.md","cards":[{"lane":"Ideias","h":"deadbeef","i":0}]}`, Err: ops.ErrStaleAddress},
		{Name: "sprint.close/carry-to-backlog", Op: "sprint.close", Ctx: seed,
			Notes: map[string]ops.NoteIn{
				"projetos/lumi-v3/project.md":          {Text: "", Meta: projMeta},
				"projetos/lumi-v3/backlog.md":          {Text: backlog, Kind: "board"},
				"projetos/lumi-v3/sprints/2026-S49.md": {Text: sprint49, Kind: "board", Meta: map[string]any{"lumi": "sprint", "status": "active"}},
			},
			Args: `{"sprint":"projetos/lumi-v3/sprints/2026-S49.md"}`,
			Outs: map[string]string{
				"projetos/lumi-v3/backlog.md":          rep(backlog, "- [ ] Mind map\n", "- [ ] Mind map\n- [ ] Ops endpoint ^"+ops.BlockID("k1", 1)+"\n"),
				"projetos/lumi-v3/sprints/2026-S49.md": rep(sprint49, "- [ ] Ops endpoint\n", ""),
			}},
		{Name: "sprint.close/inline-status", Op: "sprint.close", Ctx: ops.Ctx{Frontmatter: "inline", Seed: "k2"}, Tags: []string{"inline"},
			Notes: map[string]ops.NoteIn{
				"s.md": {Text: "---\nlumi: sprint\nstatus: active\nkanban-plugin: board\n---\n" + sprint49},
				"n.md": {Text: "---\nkanban-plugin: board\n---\n## Próximo\n\n"},
			},
			Args: `{"sprint":"s.md","carry":"next","next":"n.md"}`,
			Outs: map[string]string{
				"n.md": "---\nkanban-plugin: board\n---\n## Próximo\n\n- [ ] Ops endpoint ^" + ops.BlockID("k2", 1) + "\n",
				"s.md": "---\nlumi: sprint\nstatus: closed\nkanban-plugin: board\n---\n" + rep(sprint49, "- [ ] Ops endpoint\n", ""),
			}},
		{Name: "sprint.close/already-closed", Op: "sprint.close", Ctx: ext,
			Notes: map[string]ops.NoteIn{"s.md": {Text: sprint49, Kind: "board", Meta: map[string]any{"status": "closed"}}},
			Args:  `{"sprint":"s.md","backlog":"b.md"}`, Outs: map[string]string{}},

		{Name: "card.promote/numbered", Op: "card.promote", Ctx: seedWiki,
			Notes: map[string]ops.NoteIn{
				"projetos/lumi-v3/project.md": {Text: "", Meta: projMeta},
				"projetos/lumi-v3/backlog.md": {Text: rep(backlog, "- [ ] Mind map", "- [ ] Mind map @{2026-12-20} @ana\n\tcom layout radial"), Kind: "board"},
			},
			Paths: []string{"projetos/lumi-v3/notas/LV3-1 Algo.md", "projetos/lumi-v3/notas/LV3-7 Outro.md"},
			Args:  `{"board":"projetos/lumi-v3/backlog.md","card":{"lane":"Ideias","h":"{{h:- [ ] Mind map @{2026-12-20} @ana\n\tcom layout radial}}","i":2}}`,
			Outs: map[string]string{
				"projetos/lumi-v3/notas/LV3-8 Mind map.md": "# Mind map\n\ncom layout radial\n",
				"projetos/lumi-v3/backlog.md":              rep(backlog, "- [ ] Mind map", "- [ ] [[LV3-8 Mind map]] @{2026-12-20} @ana ^"+ops.BlockID("k1", 1)),
			}},
		{Name: "card.promote/markdown-link", Op: "card.promote", Ctx: seed,
			Notes: map[string]ops.NoteIn{
				"projetos/lumi-v3/project.md": {Text: "", Meta: projMeta},
				"projetos/lumi-v3/backlog.md": {Text: rep(backlog, "- [ ] Mind map", "- [ ] Mind map @{2026-12-20} @ana\n\tcom layout radial"), Kind: "board"},
			},
			Paths: []string{"projetos/lumi-v3/notas/LV3-1 Algo.md", "projetos/lumi-v3/notas/LV3-7 Outro.md"},
			Args:  `{"board":"projetos/lumi-v3/backlog.md","card":{"lane":"Ideias","h":"{{h:- [ ] Mind map @{2026-12-20} @ana\n\tcom layout radial}}","i":2}}`,
			Outs: map[string]string{
				"projetos/lumi-v3/notas/LV3-8 Mind map.md": "# Mind map\n\ncom layout radial\n",
				"projetos/lumi-v3/backlog.md":              rep(backlog, "- [ ] Mind map", "- [ ] [Mind map](<notas/LV3-8 Mind map.md>) @{2026-12-20} @ana ^"+ops.BlockID("k1", 1)),
			}},
		{Name: "card.promote/wiki-shortest-unambiguous", Op: "card.promote", Ctx: seedWiki,
			Notes: map[string]ops.NoteIn{"quadro.md": {Text: L("## A", "", "- [ ] Escrever post ^abc123", ""), Kind: "board"}},
			Paths: []string{"arquivo/Post sobre ops.md"},
			Args:  `{"board":"quadro.md","card":{"id":"abc123"},"title":"Post sobre ops","folder":"posts"}`,
			Outs: map[string]string{
				"posts/Post sobre ops.md": "# Post sobre ops\n",
				"quadro.md":               L("## A", "", "- [ ] [[posts/Post sobre ops]] ^abc123", ""),
			}},
		{Name: "card.promote/no-project", Op: "card.promote", Ctx: seedWiki,
			Notes: map[string]ops.NoteIn{"quadro.md": {Text: L("## A", "", "- [ ] Escrever post ^abc123", ""), Kind: "board"}},
			Args:  `{"board":"quadro.md","card":{"id":"abc123"},"title":"Post sobre ops"}`,
			Outs: map[string]string{
				"Post sobre ops.md": "# Post sobre ops\n",
				"quadro.md":         L("## A", "", "- [ ] [[Post sobre ops]] ^abc123", ""),
			}},

		{Name: "project.list/meta", Op: "project.list", Ctx: ext,
			Notes: map[string]ops.NoteIn{
				"projetos/lumi-v3/project.md": {Text: "", Meta: projMeta},
				"outra.md":                    {Text: "x", Meta: map[string]any{"title": "x"}},
			}, Outs: map[string]string{}},
		{Name: "project.status/current-sprint", Op: "project.status", Ctx: ops.Ctx{Today: "2026-12-02"},
			Notes: map[string]ops.NoteIn{
				"projetos/lumi-v3/project.md":          {Text: "", Meta: projMeta},
				"projetos/lumi-v3/backlog.md":          {Text: backlog},
				"projetos/lumi-v3/sprints/2026-S49.md": {Text: sprintBody, Meta: map[string]any{"lumi": "sprint", "start": "2026-11-30", "end": "2026-12-13", "status": "active"}},
			},
			Args: `{"project":"projetos/lumi-v3"}`, Outs: map[string]string{}},
	})
}
