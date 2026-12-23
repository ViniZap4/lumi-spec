package main

// Projects v2.1 (P0.1) vectors: shard.json, rules.json, adopt.json,
// relocate.json, index.json (SPEC-PROJECTS-V2 §3.5, §3.6, §7, §7.1, §10).

import (
	"github.com/ViniZap4/lumi-spec/go/ops"
)

const sp = "America/Sao_Paulo"

// at is m2 with an instant and a book timezone (the executor's ctx.now / ctx.tz).
func at(now, tz string, extra ...func(*ops.Ctx)) ops.Ctx {
	c := m2(extra...)
	c.Now, c.TZ = now, tz
	return c
}

func plainNote(text string, meta M) ops.NoteIn { return ops.NoteIn{Text: text, Meta: meta} }

// ---- shard.json ----------------------------------------------------------------

func shardFile() any {
	type shardCase struct {
		Name    string `json:"name"`
		Instant string `json:"instant"`
		TZ      string `json:"tz"`
		Root    string `json:"root,omitempty"`
		Expect  string `json:"expect,omitempty"`
		Invalid bool   `json:"invalid,omitempty"`
	}
	sc := []shardCase{
		{Name: "december-evening-in-sao-paulo", Instant: "2026-12-31T23:30:00-03:00", TZ: sp, Expect: "Issues/2026/12"},
		{Name: "the-same-instant-in-utc-is-january", Instant: "2026-12-31T23:30:00-03:00", TZ: "UTC", Expect: "Issues/2027/01"},
		{Name: "utc-new-year-is-still-december-in-sao-paulo", Instant: "2027-01-01T02:30:00Z", TZ: sp, Expect: "Issues/2026/12"},
		{Name: "just-before-midnight", Instant: "2026-12-31T23:59:59-03:00", TZ: sp, Expect: "Issues/2026/12"},
		{Name: "just-after-midnight", Instant: "2027-01-01T00:00:00-03:00", TZ: sp, Expect: "Issues/2027/01"},
		{Name: "zero-padded-month", Instant: "2026-01-05T10:00:00-03:00", TZ: sp, Expect: "Issues/2026/01"},
		{Name: "auckland-month-end-is-already-april", Instant: "2026-03-31T11:30:00Z", TZ: "Pacific/Auckland", Expect: "Issues/2026/04"},
		{Name: "auckland-an-hour-earlier-is-still-march", Instant: "2026-03-31T10:30:00Z", TZ: "Pacific/Auckland", Expect: "Issues/2026/03"},
		{Name: "lisbon-dst-month-end", Instant: "2026-03-31T23:30:00Z", TZ: "Europe/Lisbon", Expect: "Issues/2026/04"},
		{Name: "lisbon-last-sunday-of-march-before-the-gap", Instant: "2026-03-29T00:59:59Z", TZ: "Europe/Lisbon", Expect: "Issues/2026/03"},
		{Name: "kolkata-half-hour-offset-last-second", Instant: "2026-06-30T18:29:59Z", TZ: "Asia/Kolkata", Expect: "Issues/2026/06"},
		{Name: "kolkata-half-hour-offset-first-second", Instant: "2026-06-30T18:30:00Z", TZ: "Asia/Kolkata", Expect: "Issues/2026/07"},
		{Name: "leap-day-noon", Instant: "2028-02-29T12:00:00-03:00", TZ: sp, Expect: "Issues/2028/02"},
		{Name: "leap-day-last-second-in-utc-terms", Instant: "2028-03-01T02:59:59Z", TZ: sp, Expect: "Issues/2028/02"},
		{Name: "first-second-of-march-after-a-leap-day", Instant: "2028-03-01T03:00:00Z", TZ: sp, Expect: "Issues/2028/03"},
		{Name: "a-wall-clock-without-a-zone-is-read-in-the-book-zone", Instant: "2026-12-31T23:30", TZ: "Pacific/Auckland", Expect: "Issues/2026/12"},
		{Name: "a-plain-date-is-midnight-in-the-book-zone", Instant: "2026-12-31", TZ: sp, Expect: "Issues/2026/12"},
		{Name: "an-invalid-zone-falls-back-to-sao-paulo", Instant: "2026-12-31T23:30:00-03:00", TZ: "Mars/Phobos", Expect: "Issues/2026/12"},
		{Name: "an-empty-zone-is-sao-paulo", Instant: "2027-01-01T02:30:00Z", TZ: "", Expect: "Issues/2026/12"},
		{Name: "a-custom-issues-folder", Instant: "2026-12-31T23:30:00-03:00", TZ: sp, Root: "Trabalho/Tickets", Expect: "Trabalho/Tickets/2026/12"},
		{Name: "30-february-is-not-an-instant", Instant: "2026-02-30T10:00:00-03:00", TZ: sp, Invalid: true},
		{Name: "month-13-is-not-an-instant", Instant: "2026-13-01T10:00:00-03:00", TZ: sp, Invalid: true},
		{Name: "garbage-is-not-an-instant", Instant: "ontem", TZ: sp, Invalid: true},
	}
	for _, c := range sc {
		root := c.Root
		if root == "" {
			root = "Issues"
		}
		got, ok := ops.ShardFolder(root, c.Instant, c.TZ)
		if c.Invalid {
			if ok {
				fail("shard %s: want no instant, got %s", c.Name, got)
			}
			continue
		}
		if !ok || got != c.Expect {
			fail("shard %s: got %q (%v) want %q", c.Name, got, ok, c.Expect)
		}
	}
	type zoneCase struct {
		TZ     string `json:"tz"`
		Expect bool   `json:"expect"`
	}
	zs := []zoneCase{{sp, true}, {"UTC", true}, {"Europe/Lisbon", true}, {"Asia/Kolkata", true}, {"Mars/Phobos", false}, {"", false}, {"Local", false}, {"America/Sao Paulo", false}}
	for _, z := range zs {
		if ops.ValidTimezone(z.TZ) != z.Expect {
			fail("zone %q", z.TZ)
		}
	}
	type patCase struct {
		Name    string `json:"name"`
		Pattern string `json:"pattern"`
		Project string `json:"project"`
		Instant string `json:"instant"`
		TZ      string `json:"tz"`
		Folder  string `json:"templates_folder,omitempty"`
		Expect  string `json:"expect,omitempty"`
		Valid   bool   `json:"valid"`
	}
	const inst = "2026-12-31T23:30:00-03:00"
	pc := []patCase{
		{"project-year-month", "Issues/{{project}}/YYYY/MM", "Web", inst, sp, "", "Issues/Web/2026/12", true},
		{"project-year-month-in-utc", "Issues/{{project}}/YYYY/MM", "Web", inst, "UTC", "", "Issues/Web/2027/01", true},
		{"year-only", "Issues/YYYY", "Web", inst, sp, "", "Issues/2026", true},
		{"explicit-date-placeholders", "Tickets/{{date:YYYY}}/{{date:MM}}", "Web", inst, sp, "", "Tickets/2026/12", true},
		{"project-stem-with-a-space", "Issues/{{project}}/YYYY/MM", "Apple macOS", inst, sp, "", "Issues/Apple macOS/2026/12", true},
		{"a-literal-folder", "Triagem", "Web", inst, sp, "", "Triagem", true},
		{"parent-segments-are-refused", "../fora/YYYY", "Web", inst, sp, "", "", false},
		{"absolute-is-refused", "/Issues/YYYY", "Web", inst, sp, "", "", false},
		{"hidden-segment-is-refused", "Issues/.lumi/YYYY", "Web", inst, sp, "", "", false},
		{"inside-the-templates-folder-is-refused", "Modelos/YYYY", "Web", inst, sp, "", "", false},
		{"inside-a-custom-templates-folder-is-refused", "Tpl/YYYY", "Web", inst, sp, "Tpl", "", false},
		{"key-placeholder-is-refused", "Issues/{{key}}", "Web", inst, sp, "", "", false},
		{"backslash-is-refused", `Issues\YYYY`, "Web", inst, sp, "", "", false},
		{"empty-is-refused", "", "Web", inst, sp, "", "", false},
	}
	for _, c := range pc {
		got, ok := ops.RenderFolderPattern(c.Pattern, c.Project, c.Instant, c.TZ, c.Folder)
		if ok != c.Valid || got != c.Expect {
			fail("pattern %s: got %q (%v) want %q (%v)", c.Name, got, ok, c.Expect, c.Valid)
		}
	}
	return map[string]any{"version": 1, "shard": sc, "zones": zs, "patterns": pc}
}

// ---- rules.json ----------------------------------------------------------------

const tplNote = "Modelos/Issue Web.md"

func tplIssue() ops.NoteIn {
	return plainNote("## Descrição\n\n## Critérios\n", M{
		"status": "review", "priority": "p3", "labels": L("tpl"), "type": "chore", "tags": L("t1"),
		"key": "HACK-1", "rank": "Z", "lumi": "project", "closed_at": "2020-01-01", "created_at": "x",
		"released_key": "Q-1", "legacy_key": "Q-2",
	})
}

// rulesBook is the fixture with the Web project carrying rules (and the template).
func rulesBook(rules M) map[string]ops.NoteIn {
	meta := M{"lumi": "project", "title": "Web", "status": "active"}
	if rules != nil {
		meta["rules"] = rules
	}
	return with(fx(), map[string]ops.NoteIn{"Projetos/Web.md": N(meta), tplNote: tplIssue(),
		"Projetos/Server.md": N(M{"lumi": "project", "title": "Server", "status": "active", "rules": M{"defaults": M{"type": "chore"}}})})
}

func rulesCases() []OC {
	f := fx()
	var cs []OC
	add := func(c ...OC) {
		for _, x := range c {
			if x.Steps == 0 && x.Err == "" && x.Meta == nil && x.Result == nil && !x.Rerun {
				x.Steps = -1
			}
			cs = append(cs, x)
		}
	}
	const create = `{"title":"Novo","projects":["Web"]}`
	nov := func(dir string) string { return dir + "/LUMI-101 Novo.md" }
	// ---- the month shard from the executor's instant ---------------------------
	add(
		OC{Name: "shard/book-zone-month-and-created_at", Op: "issue.create", Ctx: at("2026-12-31T23:30:00-03:00", sp), Notes: f, Steps: 1, Args: create,
			Meta:   map[string]M{nov("Issues/2026/12"): {"created_at": "2026-12-31T23:30:00-03:00", "key": "LUMI-101"}},
			Result: M{"path": nov("Issues/2026/12")}},
		OC{Name: "shard/the-same-instant-in-utc-is-january", Op: "issue.create", Ctx: at("2026-12-31T23:30:00-03:00", "UTC"), Notes: f, Steps: 1, Args: create,
			Meta:   map[string]M{nov("Issues/2027/01"): {"created_at": "2027-01-01T02:30:00Z"}},
			Result: M{"path": nov("Issues/2027/01")}},
		OC{Name: "shard/utc-new-year-is-december-in-sao-paulo", Op: "issue.create", Ctx: at("2027-01-01T02:30:00Z", sp), Notes: f, Steps: 1, Args: create,
			Meta:   map[string]M{nov("Issues/2026/12"): {"created_at": "2026-12-31T23:30:00-03:00"}},
			Result: M{"path": nov("Issues/2026/12")}},
		OC{Name: "shard/server-instant-wins-for-a-pendente-sent-after-the-boundary", Op: "issue.create", Ctx: at("2027-01-02T09:00:00-03:00", sp), Notes: f, Steps: 1, Args: create,
			Meta:   map[string]M{nov("Issues/2027/01"): {"created_at": "2027-01-02T09:00:00-03:00"}},
			Result: M{"path": nov("Issues/2027/01")}},
		OC{Name: "shard/auckland-month-end", Op: "issue.create", Ctx: at("2026-03-31T11:30:00Z", "Pacific/Auckland"), Notes: f, Steps: 1, Args: create,
			Meta:   map[string]M{nov("Issues/2026/04"): {"created_at": "2026-04-01T00:30:00+13:00"}},
			Result: M{"path": nov("Issues/2026/04")}},
		OC{Name: "shard/lisbon-dst-month-end", Op: "issue.create", Ctx: at("2026-03-31T23:30:00Z", "Europe/Lisbon"), Notes: f, Steps: 1, Args: create,
			Meta:   map[string]M{nov("Issues/2026/04"): {"created_at": "2026-04-01T00:30:00+01:00"}},
			Result: M{"path": nov("Issues/2026/04")}},
		OC{Name: "shard/kolkata-first-second-of-july", Op: "issue.create", Ctx: at("2026-06-30T18:30:00Z", "Asia/Kolkata"), Notes: f, Steps: 1, Args: create,
			Meta:   map[string]M{nov("Issues/2026/07"): {"created_at": "2026-07-01T00:00:00+05:30"}},
			Result: M{"path": nov("Issues/2026/07")}},
		OC{Name: "shard/leap-day-last-second", Op: "issue.create", Ctx: at("2028-03-01T02:59:59Z", sp), Notes: f, Steps: 1, Args: create,
			Result: M{"path": nov("Issues/2028/02")}},
		OC{Name: "shard/an-invalid-book-zone-falls-back", Op: "issue.create", Ctx: at("2026-12-31T23:30:00-03:00", "Mars/Phobos"), Notes: f, Steps: 1, Args: create,
			Result: M{"path": nov("Issues/2026/12")}},
		OC{Name: "shard/custom-issues-folder", Op: "issue.create", Ctx: at("2026-12-31T23:30:00-03:00", sp, func(c *ops.Ctx) {
			c.Projects.Folders = &ops.ProjectFolders{Issues: "Trabalho/Tickets"}
		}), Notes: f, Steps: 1, Args: create, Result: M{"path": nov("Trabalho/Tickets/2026/12")}},
		OC{Name: "shard/no-clock-uses-today-and-writes-no-created_at", Op: "issue.create", Ctx: m2(), Notes: f, Steps: 1, Args: create,
			Meta:   map[string]M{nov("Issues/2026/12"): {"created_at": nil}},
			Result: M{"path": nov("Issues/2026/12")}},
		OC{Name: "shard/same-title-in-two-shards-never-collides", Op: "issue.create", Ctx: at("2027-01-02T09:00:00-03:00", sp, func(c *ops.Ctx) { c.Projects.Seq = 100 }),
			Notes: with(f, map[string]ops.NoteIn{"Issues/2026/12/LUMI-101 Novo.md": iss("LUMI-101", "Novo", "task", "todo", L(wb), M{"rank": "Z"})}),
			Steps: 1, Args: create, Result: M{"path": "Issues/2027/01/LUMI-102 Novo.md", "key": "LUMI-102"}},
	)
	// ---- project rules (§3.6) --------------------------------------------------------
	const now = "2026-12-31T23:30:00-03:00"
	rc := at(now, sp)
	add(
		OC{Name: "rules/folder-pattern-with-project-and-shorthand", Op: "issue.create", Ctx: rc,
			Notes: rulesBook(M{"folder": "Issues/{{project}}/YYYY/MM"}), Steps: 1, Args: create,
			Result: M{"path": nov("Issues/Web/2026/12")}},
		OC{Name: "rules/folder-pattern-uses-the-stem-not-the-title", Op: "issue.create", Ctx: rc,
			Notes: with(rulesBook(M{"folder": "Issues/{{project}}/YYYY/MM"}), map[string]ops.NoteIn{
				"Projetos/Web.md": N(M{"lumi": "project", "title": "Plataforma Web", "status": "active", "rules": M{"folder": "Issues/{{project}}/YYYY/MM"}})}),
			Steps: 1, Args: create, Result: M{"path": nov("Issues/Web/2026/12")}},
		OC{Name: "rules/invalid-folder-falls-back-with-a-warning", Op: "issue.create", Ctx: rc,
			Notes: rulesBook(M{"folder": "Modelos/YYYY"}), Steps: 1, Args: create,
			Result: M{"path": nov("Issues/2026/12"), "rule_warnings": L("folder_invalid:Web")}},
		OC{Name: "rules/explicit-folder-beats-the-rule-folder", Op: "issue.create", Ctx: rc,
			Notes: rulesBook(M{"folder": "Issues/{{project}}/YYYY/MM"}), Steps: 1, Args: `{"title":"Novo","projects":["Web"],"folder":"Triagem/YYYY"}`,
			Result: M{"path": nov("Triagem/2026")}},
		OC{Name: "rules/explicit-invalid-folder-is-an-error-not-a-fallback", Op: "issue.create", Ctx: rc,
			Notes: rulesBook(M{"folder": "Issues/{{project}}/YYYY/MM"}), Err: ops.ErrInvalidArgs, Args: `{"title":"Novo","projects":["Web"],"folder":"../fora"}`},
		OC{Name: "rules/explicit-folder-inside-templates-is-refused", Op: "issue.create", Ctx: rc,
			Notes: rulesBook(nil), Err: ops.ErrInvalidArgs, Args: `{"title":"Novo","projects":["Web"],"folder":"Modelos/x"}`},
		OC{Name: "rules/defaults-apply", Op: "issue.create", Ctx: rc,
			Notes: rulesBook(M{"defaults": M{"type": "bug", "status": "todo", "priority": "p2", "labels": L("web"), "assignee": "ana", "est": 3.0}}), Steps: 1, Args: create,
			Meta: map[string]M{nov("Issues/2026/12"): {"type": "bug", "status": "todo", "priority": "p2", "labels": L("web"), "assignee": "ana", "est": 3.0}}},
		OC{Name: "rules/explicit-beats-the-rule-and-lists-replace", Op: "issue.create", Ctx: rc,
			Notes: rulesBook(M{"defaults": M{"type": "bug", "status": "todo", "priority": "p2", "labels": L("web")}}), Steps: 1,
			Args: `{"title":"Novo","projects":["Web"],"type":"task","labels":["x"]}`,
			Meta: map[string]M{nov("Issues/2026/12"): {"type": "task", "status": "todo", "priority": "p2", "labels": L("x")}}},
		OC{Name: "rules/template-frontmatter-is-below-the-rule-defaults", Op: "issue.create", Ctx: rc,
			Notes: rulesBook(M{"template": tplNote, "defaults": M{"priority": "p2", "labels": L("web")}}), Steps: 1, Args: create,
			Meta: map[string]M{nov("Issues/2026/12"): {"status": "review", "priority": "p2", "labels": L("web"), "type": "chore", "tags": L("t1"),
				"key": "LUMI-101", "lumi": "issue", "closed_at": nil, "released_key": nil, "legacy_key": nil, "created_at": "2026-12-31T23:30:00-03:00"}},
			Result: M{"template": tplNote, "rule": "Projetos/Web.md"}},
		OC{Name: "rules/template-only-registry-default-is-last", Op: "issue.create", Ctx: rc,
			Notes: with(rulesBook(M{"template": "Modelos/Vazio.md"}), map[string]ops.NoteIn{"Modelos/Vazio.md": plainNote("# {{title}}\n", M{"tags": L("so-tags")})}), Steps: 1, Args: create,
			Meta: map[string]M{nov("Issues/2026/12"): {"status": "backlog", "type": "task", "tags": L("so-tags")}}},
		OC{Name: "rules/rules-false-skips-folder-defaults-and-template", Op: "issue.create", Ctx: rc,
			Notes: rulesBook(M{"folder": "Issues/{{project}}/YYYY/MM", "template": tplNote, "defaults": M{"type": "bug", "priority": "p2"}}), Steps: 1,
			Args: `{"title":"Novo","projects":["Web"],"rules":false}`,
			Meta: map[string]M{nov("Issues/2026/12"): {"type": "task", "status": "backlog", "priority": nil, "tags": nil}}, Result: M{"path": nov("Issues/2026/12")}},
		OC{Name: "rules/invalid-defaults-are-dropped-with-warnings", Op: "issue.create", Ctx: rc,
			Notes: rulesBook(M{"defaults": M{"status": "nope", "priority": "p2", "parent": "LUMI-999", "type": "bug"}}), Steps: 1, Args: create,
			Meta:   map[string]M{nov("Issues/2026/12"): {"type": "bug", "status": "backlog", "priority": "p2", "parent": nil}},
			Result: M{"rule_warnings": L("default_dropped:status", "default_dropped:parent")}},
		OC{Name: "rules/a-parent-default-that-breaks-the-level-rule-is-dropped", Op: "issue.create", Ctx: rc,
			Notes: rulesBook(M{"defaults": M{"type": "epic", "parent": "LUMI-30"}}), Steps: 1, Args: create,
			Meta:   map[string]M{nov("Issues/2026/12"): {"type": "epic", "parent": nil}},
			Result: M{"rule_warnings": L("default_dropped:parent")}},
		OC{Name: "rules/a-valid-parent-default-applies", Op: "issue.create", Ctx: rc,
			Notes: rulesBook(M{"defaults": M{"parent": "LUMI-41"}}), Steps: 1, Args: create,
			Meta: map[string]M{nov("Issues/2026/12"): {"parent": i41}}},
		OC{Name: "rules/multi-project-the-context-project-rules", Op: "issue.create", Ctx: rc,
			Notes: rulesBook(M{"defaults": M{"type": "bug"}}), Steps: 1, Args: `{"title":"Novo","project":"Web","projects":["Server","Web"]}`,
			Meta: map[string]M{nov("Issues/2026/12"): {"type": "bug", "projects": L(svP, wbP)}}},
		OC{Name: "rules/multi-project-first-explicit-without-a-context", Op: "issue.create", Ctx: rc,
			Notes: rulesBook(M{"defaults": M{"type": "bug"}}), Steps: 1, Args: `{"title":"Novo","projects":["Server","Web"]}`,
			Meta: map[string]M{nov("Issues/2026/12"): {"type": "chore"}}},
		OC{Name: "rules/multi-project-a-context-outside-the-projects-is-ignored", Op: "issue.create", Ctx: rc,
			Notes: rulesBook(M{"defaults": M{"type": "bug"}}), Steps: 1, Args: `{"title":"Novo","project":"Apple","projects":["Server","Web"]}`,
			Meta: map[string]M{nov("Issues/2026/12"): {"type": "chore"}}},
		OC{Name: "rules/the-context-project-from-ctx", Op: "issue.create", Ctx: at(now, sp, func(c *ops.Ctx) { c.Project = "Web" }),
			Notes: rulesBook(M{"defaults": M{"type": "bug"}}), Steps: 1, Args: `{"title":"Novo","projects":["Server","Web"]}`,
			Meta: map[string]M{nov("Issues/2026/12"): {"type": "bug"}}},
		OC{Name: "rules/the-book-folder-rule-behind-the-resolved-folder", Op: "issue.create",
			Ctx:   at(now, sp, func(c *ops.Ctx) { c.Rules = []ops.FolderRule{{Folder: "Issues/Web", Template: tplNote}} }),
			Notes: rulesBook(M{"folder": "Issues/{{project}}/YYYY/MM"}), Steps: 1, Args: create,
			Meta:   map[string]M{nov("Issues/Web/2026/12"): {"status": "review", "type": "chore"}},
			Result: M{"template": tplNote, "rule": "Issues/Web/2026/12"}},
		OC{Name: "rules/an-invalid-hand-written-rules-object-is-ignored-whole", Op: "issue.create", Ctx: rc,
			Notes: rulesBook(M{"folder": "Issues/x", "defaults": M{"type": "bug"}, "bogus": 1.0}), Steps: 1, Args: create,
			Meta:   map[string]M{nov("Issues/2026/12"): {"type": "task"}},
			Result: M{"path": nov("Issues/2026/12"), "rule_warnings": L("rules_invalid:Web")}},
		OC{Name: "rules/a-rules-value-that-is-not-an-object-is-ignored", Op: "issue.create", Ctx: rc,
			Notes: with(f, map[string]ops.NoteIn{"Projetos/Web.md": N(M{"lumi": "project", "title": "Web", "rules": "Issues/x"})}), Steps: 1, Args: create,
			Result: M{"rule_warnings": L("rules_invalid:Web")}},
		OC{Name: "rules/a-template-outside-the-templates-folder-is-refused-softly", Op: "issue.create", Ctx: rc,
			Notes: rulesBook(M{"template": "Issues/LUMI-30 Configurações.md"}), Steps: 1, Args: create,
			Result: M{"rule_warnings": L("template_invalid:Issues/LUMI-30 Configurações.md")}},
		OC{Name: "rules/a-missing-rule-template-warns-and-the-create-goes-on", Op: "issue.create", Ctx: rc,
			Notes: rulesBook(M{"template": "Modelos/Sumiu.md"}), Steps: 1, Args: create,
			Result: M{"rule_warnings": L("template_missing:Modelos/Sumiu.md")}},
		OC{Name: "rules/an-explicit-missing-template-is-an-error", Op: "issue.create", Ctx: rc,
			Notes: rulesBook(nil), Err: ops.ErrNotFound, Args: `{"title":"Novo","projects":["Web"],"template":"Sumiu"}`},
		OC{Name: "rules/yaml-breaking-title-is-data", Op: "issue.create", Ctx: rc,
			Notes: with(rulesBook(M{"template": "Modelos/Titulo.md"}), map[string]ops.NoteIn{
				"Modelos/Titulo.md": plainNote("# {{title}}\n", M{"labels": L("{{title}}"), "tags": L("t"), "x": "y"})}), Steps: 1,
			Args: `{"title":"a: b","projects":["Web"]}`,
			Meta: map[string]M{"Issues/2026/12/LUMI-101 a b.md": {"title": "a: b", "labels": L("a: b"), "tags": L("t"), "x": nil, "b": nil}}},
		OC{Name: "rules/yaml-breaking-title-in-inline-mode", Op: "issue.create", Tags: []string{"inline"},
			Change: "NOTEFILE", ChangesFor: []string{"apple", "server", "tui", "web"},
			Ctx: at(now, sp, func(c *ops.Ctx) { c.Frontmatter = ops.FrontmatterInline; c.Projects.Seq = 1 }),
			Notes: map[string]ops.NoteIn{
				"Projetos/Web.md":   inl([]string{"lumi: project", "title: Web", "rules:", "  template: Modelos/Titulo.md"}, "# Web\n"),
				"Modelos/Titulo.md": inl([]string{`labels: ["{{title}}"]`, "tags:", "  - t", "key: HACK-9"}, "# {{title}}\n"),
			}, Steps: 1,
			Args: `{"title":"a: b","projects":["Web"]}`,
			Meta: map[string]M{"Issues/2026/12/LUMI-2 a b.md": {"title": "a: b", "labels": L("a: b"), "tags": L("t"), "key": "LUMI-2", "lumi": "issue", "b": nil}}},
		OC{Name: "rules/adding-a-project-later-reapplies-nothing", Op: "issue.set", Ctx: rc,
			Notes: rulesBook(M{"defaults": M{"type": "bug", "priority": "p0", "labels": L("web")}}), Steps: 1, Rerun: true,
			Args: `{"issue":"LUMI-42","field":"projects","value":{"add":["Server"]}}`,
			Meta: map[string]M{i42: {"projects": L(wbP, svP), "type": "chore", "priority": nil, "labels": nil}}},
	)
	return cs
}

// ---- adopt.json -----------------------------------------------------------------

func adoptBook(extra map[string]ops.NoteIn) map[string]ops.NoteIn {
	base := map[string]ops.NoteIn{
		"Notas/Ideia.md":      plainNote("# Ideia\n\ncorpo da nota\n", nil),
		"Notas/Sem título.md": plainNote("# Plano de voo\n\ntexto\n", nil),
		"Notas/Ref.md":        plainNote("ver [a ideia](Ideia.md) e [[Notas/Ideia]]\n", nil),
	}
	return with(with(fx(), base), extra)
}

func adoptCases() []OC {
	f := fx()
	var cs []OC
	add := func(c ...OC) {
		for _, x := range c {
			if x.Steps == 0 && x.Err == "" && x.Meta == nil && x.Result == nil && !x.Rerun {
				x.Steps = -1
			}
			cs = append(cs, x)
		}
	}
	c2 := m2()
	const ad = `{"note":"Notas/Ideia.md","project":"Web"}`
	add(
		OC{Name: "adopt/a-plain-note-is-patched-in-place", Op: "issue.adopt", Ctx: c2, Notes: adoptBook(nil), Steps: 1, Rerun: true, Args: ad,
			Meta:   map[string]M{"Notas/Ideia.md": {"lumi": "issue", "title": "Ideia", "key": "LUMI-101", "type": "task", "status": "backlog", "projects": L(wbP)}},
			Result: M{"path": "Notas/Ideia.md", "key": "LUMI-101", "seq": 101.0}},
		OC{Name: "adopt/title-from-the-first-h1", Op: "issue.adopt", Ctx: c2, Notes: adoptBook(nil), Steps: 1, Args: `{"note":"Notas/Sem título.md","project":"Web"}`,
			Meta: map[string]M{"Notas/Sem título.md": {"title": "Plano de voo"}}},
		OC{Name: "adopt/title-from-the-stem-without-an-h1", Op: "issue.adopt", Ctx: c2,
			Notes: adoptBook(map[string]ops.NoteIn{"Notas/Rascunho.md": plainNote("só texto\n", nil)}), Steps: 1, Args: `{"note":"Notas/Rascunho.md","project":"Web"}`,
			Meta: map[string]M{"Notas/Rascunho.md": {"title": "Rascunho"}}},
		OC{Name: "adopt/the-note-by-wikilink-and-without-the-extension", Op: "issue.adopt", Ctx: c2, Notes: adoptBook(nil), Steps: 1, Args: `{"note":"[[Ideia]]","project":"Web"}`,
			Result: M{"path": "Notas/Ideia.md"}},
		OC{Name: "adopt/valid-existing-fields-are-kept", Op: "issue.adopt", Ctx: c2, Steps: 1,
			Notes: adoptBook(map[string]ops.NoteIn{"Notas/Ideia.md": plainNote("# Ideia\n", M{"title": "Minha ideia", "status": "doing", "priority": "p1", "labels": L("x"),
				"tags": L("a"), "due": "2026-12-20", "est": 3.0, "foo": "bar", "assignee": "ana", "created_at": "2026-11-01T10:00:00-03:00"})}),
			Args: ad, Meta: map[string]M{"Notas/Ideia.md": {"title": "Minha ideia", "status": "doing", "priority": "p1", "labels": L("x"), "tags": L("a"),
				"due": "2026-12-20", "est": 3.0, "foo": "bar", "assignee": "ana", "created_at": "2026-11-01T10:00:00-03:00", "type": "task", "key": "LUMI-101"}},
			Result: M{"replaced": nil}},
		OC{Name: "adopt/invalid-existing-fields-are-replaced-and-reported", Op: "issue.adopt", Ctx: c2, Steps: 1,
			Notes: adoptBook(map[string]ops.NoteIn{"Notas/Ideia.md": plainNote("# Ideia\n", M{"status": "draft", "type": "book", "release": 2021.0, "parent": "[[Nada]]", "est": "muito", "due": "amanhã", "priority": "alta"})}),
			Args:  ad, Meta: map[string]M{"Notas/Ideia.md": {"status": "backlog", "type": "task", "release": nil, "parent": nil, "est": nil, "due": nil, "priority": nil}},
			Result: M{"replaced": M{"status": "draft", "type": "book", "release": 2021.0, "parent": "[[Nada]]", "est": "muito", "due": "amanhã", "priority": "alta"}}},
		OC{Name: "adopt/a-pre-existing-key-becomes-legacy_key", Op: "issue.adopt", Ctx: c2, Steps: 1,
			Notes: adoptBook(map[string]ops.NoteIn{"Notas/Ideia.md": plainNote("# Ideia\n", M{"key": "ABC-9"})}), Args: ad,
			Meta: map[string]M{"Notas/Ideia.md": {"key": "LUMI-101", "legacy_key": "ABC-9"}}, Result: M{"legacy_key": "ABC-9", "key": "LUMI-101"}},
		OC{Name: "adopt/a-huge-hand-typed-key-never-burns-the-counter", Op: "issue.adopt", Ctx: c2, Steps: 1,
			Notes: adoptBook(map[string]ops.NoteIn{"Notas/Ideia.md": plainNote("# Ideia\n", M{"key": "LUMI-99999"})}), Args: ad,
			Meta: map[string]M{"Notas/Ideia.md": {"key": "LUMI-101", "legacy_key": "LUMI-99999"}}},
		OC{Name: "adopt/an-existing-legacy_key-is-kept", Op: "issue.adopt", Ctx: c2, Steps: 1,
			Notes: adoptBook(map[string]ops.NoteIn{"Notas/Ideia.md": plainNote("# Ideia\n", M{"key": "NEW-1", "legacy_key": "OLD-1"})}), Args: ad,
			Meta: map[string]M{"Notas/Ideia.md": {"key": "LUMI-101", "legacy_key": "OLD-1"}}},
		OC{Name: "adopt/already-an-issue-is-a-no-op", Op: "issue.adopt", Ctx: c2, Notes: f, Steps: 0, Args: `{"note":"` + i41 + `"}`, Meta: map[string]M{},
			Result: M{"path": i41, "key": "LUMI-41"}},
		OC{Name: "adopt/an-issue-without-a-key-gets-one", Op: "issue.adopt", Ctx: c2, Steps: 1, Rerun: true,
			Notes: adoptBook(map[string]ops.NoteIn{"Notas/Ideia.md": plainNote("# Ideia\n", M{"lumi": "issue", "title": "Ideia", "type": "task", "status": "todo", "projects": L(wb), "rank": "M"})}),
			Args:  `{"note":"Notas/Ideia.md"}`, Meta: map[string]M{"Notas/Ideia.md": {"key": "LUMI-101", "status": "todo", "rank": "M"}}},
		OC{Name: "adopt/existing-projects-are-unioned-as-paths-and-unresolved-ones-stay", Op: "issue.adopt", Ctx: c2, Steps: 1,
			Notes: adoptBook(map[string]ops.NoteIn{"Notas/Ideia.md": plainNote("# Ideia\n", M{"projects": L(sv, "[[Nada]]")})}), Args: ad,
			Meta: map[string]M{"Notas/Ideia.md": {"projects": L(svP, "[[Nada]]", wbP)}}},
		OC{Name: "adopt/the-overview-entry-is-dropped-and-reported", Op: "issue.adopt", Ctx: c2, Steps: 1,
			Notes: adoptBook(map[string]ops.NoteIn{"Notas/Ideia.md": plainNote("# Ideia\n", M{"projects": L("[[Visão geral]]")})}), Args: ad,
			Meta: map[string]M{"Notas/Ideia.md": {"projects": L(wbP)}}, Result: M{"replaced": M{"projects": L("[[Visão geral]]")}}},
		OC{Name: "adopt/the-rule-defaults-fill-only-what-is-absent", Op: "issue.adopt", Ctx: c2, Steps: 1,
			Notes: with(adoptBook(map[string]ops.NoteIn{"Notas/Ideia.md": plainNote("# Ideia\n", M{"status": "doing"})}), map[string]ops.NoteIn{
				"Projetos/Web.md": N(M{"lumi": "project", "title": "Web", "rules": M{"folder": "Issues/{{project}}/YYYY/MM", "template": tplNote,
					"defaults": M{"status": "todo", "priority": "p2", "labels": L("web")}}}), tplNote: tplIssue()}),
			Args: ad, Meta: map[string]M{"Notas/Ideia.md": {"status": "doing", "priority": "p2", "labels": L("web")}}, Result: M{"path": "Notas/Ideia.md"}},
		OC{Name: "adopt/explicit-arguments-win-over-existing-valid-values", Op: "issue.adopt", Ctx: c2, Steps: 1,
			Notes: adoptBook(map[string]ops.NoteIn{"Notas/Ideia.md": plainNote("# Ideia\n", M{"status": "doing", "priority": "p3"})}),
			Args:  `{"note":"Notas/Ideia.md","project":"Web","status":"todo","priority":"p0","type":"bug","labels":["a"],"est":2}`,
			Meta:  map[string]M{"Notas/Ideia.md": {"status": "todo", "priority": "p0", "type": "bug", "labels": L("a"), "est": 2.0}}},
		OC{Name: "adopt/a-closed-status-writes-closed_at", Op: "issue.adopt", Ctx: c2, Steps: 1,
			Notes: adoptBook(nil), Args: `{"note":"Notas/Ideia.md","project":"Web","status":"done"}`,
			Meta: map[string]M{"Notas/Ideia.md": {"status": "done", "closed_at": "2026-12-08"}}},
		OC{Name: "adopt/placed-before-an-issue", Op: "issue.adopt", Ctx: c2, Steps: 1, Notes: adoptBook(nil),
			Args: `{"note":"Notas/Ideia.md","project":"Web","before":"LUMI-42"}`, Meta: map[string]M{"Notas/Ideia.md": {"rank": "G"}}},
		OC{Name: "adopt/a-project-note-is-refused", Op: "issue.adopt", Ctx: c2, Notes: f, Err: ops.ErrInvalidArgs, Args: `{"note":"Projetos/Web.md","project":"Web"}`},
		OC{Name: "adopt/another-lumi-kind-is-refused", Op: "issue.adopt", Ctx: c2, Err: ops.ErrInvalidArgs, Args: `{"note":"Notas/Ideia.md","project":"Web"}`,
			Notes: adoptBook(map[string]ops.NoteIn{"Notas/Ideia.md": plainNote("# x\n", M{"lumi": "diario"})})},
		OC{Name: "adopt/a-kanban-board-is-refused", Op: "issue.adopt", Ctx: c2, Err: ops.ErrInvalidArgs, Args: `{"note":"Quadros/B.md","project":"Web"}`,
			Notes: adoptBook(map[string]ops.NoteIn{"Quadros/B.md": ops.NoteIn{Text: "## A\n\n- [ ] x\n", Kind: "board", Meta: M{"kanban-plugin": "board"}}})},
		OC{Name: "adopt/a-template-is-refused", Op: "issue.adopt", Ctx: c2, Err: ops.ErrInvalidArgs, Args: `{"note":"Modelos/Nota.md","project":"Web"}`,
			Notes: adoptBook(map[string]ops.NoteIn{"Modelos/Nota.md": plainNote("# {{title}}\n", nil)})},
		OC{Name: "adopt/the-overview-as-target-is-refused", Op: "issue.adopt", Ctx: c2, Notes: adoptBook(nil), Err: ops.ErrInvalidArgs, Args: `{"note":"Notas/Ideia.md","project":"Visão geral"}`},
		OC{Name: "adopt/a-project-is-needed", Op: "issue.adopt", Ctx: c2, Notes: adoptBook(nil), Err: ops.ErrInvalidArgs, Args: `{"note":"Notas/Ideia.md"}`},
		OC{Name: "adopt/the-project-context-is-the-default", Op: "issue.adopt", Ctx: m2(func(c *ops.Ctx) { c.Project = "Server" }), Notes: adoptBook(nil), Steps: 1, Args: `{"note":"Notas/Ideia.md"}`,
			Meta: map[string]M{"Notas/Ideia.md": {"projects": L(svP)}}},
		OC{Name: "adopt/an-unknown-note", Op: "issue.adopt", Ctx: c2, Notes: adoptBook(nil), Err: ops.ErrNotFound, Args: `{"note":"Notas/Nada.md","project":"Web"}`},
		OC{Name: "adopt/an-unknown-project", Op: "issue.adopt", Ctx: c2, Notes: adoptBook(nil), Err: ops.ErrNotFound, Args: `{"note":"Notas/Ideia.md","project":"Nada"}`},
		OC{Name: "adopt/needs-model-2", Op: "issue.adopt", Ctx: ops.Ctx{}, Notes: adoptBook(nil), Err: ops.ErrUnsupportedModel, Args: ad},
		OC{Name: "adopt/inline-mode-patches-the-frontmatter-only", Op: "issue.adopt", Ctx: inlineCtx(), Tags: []string{"inline"}, Steps: 1,
			Notes: map[string]ops.NoteIn{
				"Projetos/Web.md": inl([]string{"lumi: project", "title: Web"}, "# Web\n"),
				"Notas/Ideia.md":  inl([]string{"tags:", "  - a"}, "# Ideia\n\ncorpo\n"),
			}, Args: ad, Meta: map[string]M{"Notas/Ideia.md": {"lumi": "issue", "key": "LUMI-2", "tags": L("a"), "title": "Ideia"}}},
	)
	// relocate: true appends one note.move in the same changeset
	cr := at("2026-12-08T10:00:00-03:00", sp)
	withCreated := adoptBook(map[string]ops.NoteIn{"Notas/Ideia.md": plainNote("# Ideia\n\ncorpo\n", M{"created_at": "2026-11-30T22:00:00-03:00"})})
	add(
		OC{Name: "adopt/relocate-moves-to-the-shard-of-its-creation-instant", Op: "issue.adopt", Ctx: cr, Notes: withCreated, Steps: 3,
			Args:   `{"note":"Notas/Ideia.md","project":"Web","relocate":true}`,
			Result: M{"path": "Issues/2026/11/Ideia.md", "moved": true}, Absent: []string{"Notas/Ideia.md"},
			Meta: map[string]M{"Issues/2026/11/Ideia.md": {"lumi": "issue"}}},
		OC{Name: "adopt/relocate-collision-leaves-it-adopted-in-place", Op: "issue.adopt", Ctx: cr, Steps: 1,
			Notes:  with(withCreated, map[string]ops.NoteIn{"Issues/2026/11/Ideia.md": plainNote("# outra\n", nil)}),
			Args:   `{"note":"Notas/Ideia.md","project":"Web","relocate":true}`,
			Result: M{"path": "Notas/Ideia.md", "moved": false, "conflict": "Issues/2026/11/Ideia.md"}},
		OC{Name: "adopt/relocate-without-an-instant-does-not-move", Op: "issue.adopt", Ctx: m2(), Notes: adoptBook(nil), Steps: 1,
			Args: `{"note":"Notas/Ideia.md","project":"Web","relocate":true}`, Result: M{"path": "Notas/Ideia.md", "moved": false}},
		OC{Name: "adopt/relocate-from-the-row-created_at", Op: "issue.adopt", Ctx: cr, Steps: 3,
			Notes: adoptBook(map[string]ops.NoteIn{"Notas/Ideia.md": {Text: "# Ideia\n", CreatedAt: "2026-10-31T23:59:00-03:00"}}),
			Args:  `{"note":"Notas/Ideia.md","project":"Web","relocate":true}`, Result: M{"path": "Issues/2026/10/Ideia.md", "moved": true}},
	)
	// ---- issue.release ----------------------------------------------------------------
	add(
		OC{Name: "release/strip-removes-the-structure-keys", Op: "issue.release", Ctx: c2, Notes: f, Steps: 1, Rerun: true, Args: `{"issue":"LUMI-43"}`,
			Meta: map[string]M{i43: {"lumi": nil, "key": nil, "released_key": "LUMI-43", "type": nil, "status": nil, "projects": nil, "rank": nil, "cycle": nil,
				"title": "Crash ao abrir canvas", "labels": L("sync"), "assignee": "ana"}}, Result: M{"released": true, "path": i43}},
		OC{Name: "release/strip-also-clears-closed_at-parent-cycle-release", Op: "issue.release", Ctx: c2, Notes: f, Steps: 1, Args: `{"issue":"LUMI-44"}`,
			Meta: map[string]M{i44: {"lumi": nil, "parent": nil, "cycle": nil, "closed_at": nil, "est": 3.0, "released_key": "LUMI-44"}}},
		OC{Name: "release/strip-false-keeps-the-structure-for-a-cheap-adopt", Op: "issue.release", Ctx: c2, Notes: f, Steps: 1, Args: `{"issue":"LUMI-43","strip":false}`,
			Meta: map[string]M{i43: {"lumi": nil, "key": nil, "released_key": "LUMI-43", "type": "bug", "status": "backlog", "projects": L(wb), "rank": "J"}}},
		OC{Name: "release/an-older-released_key-is-replaced", Op: "issue.release", Ctx: c2, Steps: 1, Args: `{"issue":"LUMI-43"}`,
			Notes: with(f, map[string]ops.NoteIn{i43: iss("LUMI-43", "Crash", "bug", "backlog", L(wb), M{"rank": "J", "released_key": "OLD-1"})}),
			Meta:  map[string]M{i43: {"released_key": "LUMI-43"}}},
		OC{Name: "release/a-non-issue-is-a-no-op", Op: "issue.release", Ctx: c2, Steps: 0, Notes: adoptBook(nil), Args: `{"issue":"Notas/Ideia.md"}`,
			Meta: map[string]M{}, Result: M{"released": false}},
		OC{Name: "release/children-are-a-conflict", Op: "issue.release", Ctx: c2, Notes: f, Err: ops.ErrConflict, Args: `{"issue":"LUMI-30"}`},
		OC{Name: "release/orphan-clears-the-parent-of-the-children", Op: "issue.release", Ctx: c2, Notes: f, Steps: 2, Args: `{"issue":"LUMI-41","orphan":true}`,
			Meta: map[string]M{i44: {"parent": nil}, i41: {"lumi": nil, "released_key": "LUMI-41"}}, Result: M{"orphaned": 1.0}},
		OC{Name: "release/unknown-issue", Op: "issue.release", Ctx: c2, Notes: f, Err: ops.ErrNotFound, Args: `{"issue":"LUMI-999"}`},
		OC{Name: "release/needs-model-2", Op: "issue.release", Ctx: ops.Ctx{}, Notes: f, Err: ops.ErrUnsupportedModel, Args: `{"issue":"LUMI-43"}`},
		OC{Name: "release/the-retired-key-is-never-reissued-by-create", Op: "issue.create", Ctx: m2(func(c *ops.Ctx) { c.Projects.Seq = 10 }), Steps: 1,
			Notes: with(without(f, i100), map[string]ops.NoteIn{"Notas/Antiga.md": plainNote("# x\n", M{"title": "Antiga", "released_key": "LUMI-500"})}),
			Args:  `{"title":"Novo","projects":["Web"]}`, Result: M{"key": "LUMI-501", "seq": 501.0}},
		OC{Name: "release/the-retired-key-is-never-reissued-by-adopt", Op: "issue.adopt", Ctx: m2(func(c *ops.Ctx) { c.Projects.Seq = 10 }), Steps: 1,
			Notes: with(f, map[string]ops.NoteIn{"Notas/Antiga.md": plainNote("# x\n", M{"title": "Antiga", "released_key": "LUMI-500"})}),
			Args:  `{"note":"Notas/Antiga.md","project":"Web"}`, Meta: map[string]M{"Notas/Antiga.md": {"key": "LUMI-501", "released_key": "LUMI-500"}}},
	)
	return cs
}

// ---- relocate.json -------------------------------------------------------------

func relocateBook() map[string]ops.NoteIn {
	// flat issues (the v2.0 layout), a migrated <P>/notas one, a sharded one,
	// a hand-filed one and a template-folder issue
	p := func(created string) M { return M{"created_at": created} }
	return with(fx(), map[string]ops.NoteIn{
		"Issues/LUMI-50 Antiga.md":        iss("LUMI-50", "Antiga", "task", "todo", L(wb), merge(M{"rank": "P"}, p("2026-11-30T22:00:00-03:00"))),
		"Issues/LUMI-51 Virada.md":        iss("LUMI-51", "Virada", "task", "todo", L(wb), merge(M{"rank": "Q"}, p("2026-12-31T23:30:00-03:00"))),
		"Issues/2025/03/LUMI-52 Ja.md":    iss("LUMI-52", "Ja", "task", "todo", L(wb), merge(M{"rank": "R"}, p("2025-03-05T10:00:00-03:00"))),
		"Lumi App/notas/LUMI-53 Notas.md": iss("LUMI-53", "Notas", "task", "todo", L(sv), merge(M{"rank": "S"}, p("2026-01-15T12:00:00-03:00"))),
		"Soltas/LUMI-54 Solta.md":         iss("LUMI-54", "Solta", "task", "todo", L(wb), merge(M{"rank": "T"}, p("2026-02-01T09:00:00-03:00"))),
		"Modelos/Issue.md":                iss("LUMI-0", "Modelo", "task", "todo", L(wb), M{}),
	})
}

func relocateCases() []OC {
	var cs []OC
	add := func(c ...OC) {
		for _, x := range c {
			if x.Steps == 0 && x.Err == "" && x.Meta == nil && x.Result == nil && !x.Rerun {
				x.Steps = -1
			}
			cs = append(cs, x)
		}
	}
	rc := at("2026-12-08T10:00:00-03:00", sp)
	rb := relocateBook()
	// the fixture's own flat issues have no created_at: they are skipped (no instant)
	add(
		OC{Name: "relocate/flat-moves-issues-by-creation-instant", Op: "issue.relocate", Ctx: rc, Notes: rb, Steps: 2, Rerun: true,
			Meta: map[string]M{"Issues/2026/11/LUMI-50 Antiga.md": {"key": "LUMI-50"}, "Issues/2026/12/LUMI-51 Virada.md": {"key": "LUMI-51"}}, Args: `{}`,
			Absent: []string{"Issues/LUMI-50 Antiga.md", "Issues/LUMI-51 Virada.md"},
			Result: M{"skipped": 8.0, "dry_run": false}},
		// LUMI-132: limit bounds one request (1 to 500); the rest comes back through next
		OC{Name: "relocate/limit-bounds-the-batch", Op: "issue.relocate", Ctx: rc, Notes: rb, Steps: 1, Args: `{"limit":1}`,
			Meta:   map[string]M{"Issues/2026/11/LUMI-50 Antiga.md": {"key": "LUMI-50"}},
			Result: M{"next": "Issues/LUMI-50 Antiga.md"}},
		OC{Name: "relocate/limit-above-500-is-refused", Op: "issue.relocate", Ctx: rc, Notes: rb, Args: `{"limit":501}`, Err: ops.ErrInvalidArgs},
		OC{Name: "relocate/the-month-follows-the-book-zone", Op: "issue.relocate", Ctx: at("2026-12-08T10:00:00-03:00", "UTC"), Notes: rb, Steps: 2, Args: `{}`,
			Meta: map[string]M{"Issues/2026/12/LUMI-50 Antiga.md": {"key": "LUMI-50"}, "Issues/2027/01/LUMI-51 Virada.md": {"key": "LUMI-51"}}},
		OC{Name: "relocate/dry-run-lists-the-moves-and-writes-nothing", Op: "issue.relocate", Ctx: rc, Notes: rb, Steps: 0, Args: `{"dry_run":true}`,
			Result: M{"dry_run": true, "moves": []any{
				M{"from": "Issues/LUMI-50 Antiga.md", "to": "Issues/2026/11/LUMI-50 Antiga.md", "source": "created_at"},
				M{"from": "Issues/LUMI-51 Virada.md", "to": "Issues/2026/12/LUMI-51 Virada.md", "source": "created_at"}}}},
		OC{Name: "relocate/any-also-takes-notas-and-hand-filed-folders", Op: "issue.relocate", Ctx: rc, Notes: rb, Steps: 4, Rerun: true, Args: `{"from":"any"}`,
			Meta:   map[string]M{"Issues/2026/01/LUMI-53 Notas.md": {"key": "LUMI-53"}, "Issues/2026/02/LUMI-54 Solta.md": {"key": "LUMI-54"}},
			Absent: []string{"Lumi App/notas/LUMI-53 Notas.md", "Soltas/LUMI-54 Solta.md"}},
		OC{Name: "relocate/any-keeps-an-issue-already-in-a-month-shard", Op: "issue.relocate", Ctx: rc, Notes: rb, Args: `{"from":"any","dry_run":true}`,
			Result: M{"dry_run": true}, Steps: 0},
		OC{Name: "relocate/placed-shard-is-stable-when-the-zone-would-say-otherwise", Op: "issue.relocate", Ctx: at("2026-12-08T10:00:00-03:00", "Asia/Kolkata"), Steps: 0,
			Notes: with(rb, map[string]ops.NoteIn{"Issues/2025/03/LUMI-52 Ja.md": iss("LUMI-52", "Ja", "task", "todo", L(wb), M{"rank": "R", "created_at": "2025-03-31T23:30:00-03:00"})}),
			Args:  `{"from":"any","dry_run":true}`,
			Result: M{"skipped": 9.0, "moves": []any{
				M{"from": "Issues/LUMI-50 Antiga.md", "to": "Issues/2026/12/LUMI-50 Antiga.md", "source": "created_at"},
				M{"from": "Issues/LUMI-51 Virada.md", "to": "Issues/2027/01/LUMI-51 Virada.md", "source": "created_at"},
				M{"from": "Lumi App/notas/LUMI-53 Notas.md", "to": "Issues/2026/01/LUMI-53 Notas.md", "source": "created_at"},
				M{"from": "Soltas/LUMI-54 Solta.md", "to": "Issues/2026/02/LUMI-54 Solta.md", "source": "created_at"}}}},
		OC{Name: "relocate/explicit-refs-retarget-even-a-placed-shard", Op: "issue.relocate", Ctx: at("2026-12-08T10:00:00-03:00", "Pacific/Auckland"), Steps: 1,
			Notes: with(rb, map[string]ops.NoteIn{"Issues/2025/03/LUMI-52 Ja.md": iss("LUMI-52", "Ja", "task", "todo", L(wb), M{"rank": "R", "created_at": "2025-03-31T23:30:00-03:00"})}),
			Args:  `{"issues":["LUMI-52"]}`, Meta: map[string]M{"Issues/2025/04/LUMI-52 Ja.md": {"key": "LUMI-52"}}, Absent: []string{"Issues/2025/03/LUMI-52 Ja.md"}},
		OC{Name: "relocate/mtime-is-the-last-source", Op: "issue.relocate", Ctx: rc, Steps: 1,
			Notes: with(fx(), map[string]ops.NoteIn{"Issues/LUMI-60 Sem data.md": {Text: "# x\n", MTime: "2026-09-10T08:00:00-03:00",
				Meta: M{"lumi": "issue", "key": "LUMI-60", "title": "Sem data", "type": "task", "status": "todo", "projects": L(wb), "rank": "U"}}}),
			Args:   `{"issues":["LUMI-60"]}`,
			Result: M{"moves": []any{M{"from": "Issues/LUMI-60 Sem data.md", "to": "Issues/2026/09/LUMI-60 Sem data.md", "source": "mtime"}}}},
		OC{Name: "relocate/the-row-created_at-beats-mtime", Op: "issue.relocate", Ctx: rc, Steps: 1,
			Notes: with(fx(), map[string]ops.NoteIn{"Issues/LUMI-60 Sem data.md": {Text: "# x\n", CreatedAt: "2026-08-01T08:00:00-03:00", MTime: "2026-09-10T08:00:00-03:00",
				Meta: M{"lumi": "issue", "key": "LUMI-60", "title": "Sem data", "type": "task", "status": "todo", "projects": L(wb), "rank": "U"}}}),
			Args:   `{"issues":["LUMI-60"]}`,
			Result: M{"moves": []any{M{"from": "Issues/LUMI-60 Sem data.md", "to": "Issues/2026/08/LUMI-60 Sem data.md", "source": "row"}}}},
		OC{Name: "relocate/the-rule-folder-of-the-first-project", Op: "issue.relocate", Ctx: rc, Steps: 2, Rerun: true,
			Notes: with(rb, map[string]ops.NoteIn{"Projetos/Web.md": N(M{"lumi": "project", "title": "Web", "rules": M{"folder": "Issues/{{project}}/YYYY/MM"}})}),
			Args:  `{}`, Meta: map[string]M{"Issues/Web/2026/11/LUMI-50 Antiga.md": {"key": "LUMI-50"}, "Issues/Web/2026/12/LUMI-51 Virada.md": {"key": "LUMI-51"}}},
		OC{Name: "relocate/only-the-first-project-counts", Op: "issue.relocate", Ctx: rc, Steps: 1,
			Notes: with(rb, map[string]ops.NoteIn{
				"Projetos/Web.md":          N(M{"lumi": "project", "title": "Web"}),
				"Projetos/Server.md":       N(M{"lumi": "project", "title": "Server", "rules": M{"folder": "Srv/YYYY"}}),
				"Issues/LUMI-50 Antiga.md": iss("LUMI-50", "Antiga", "task", "todo", L(wb, sv), M{"rank": "P", "created_at": "2026-11-30T22:00:00-03:00"})}),
			Args: `{"issues":["LUMI-50"]}`, Meta: map[string]M{"Issues/2026/11/LUMI-50 Antiga.md": {"key": "LUMI-50"}}},
		OC{Name: "relocate/a-collision-is-skipped-and-reported", Op: "issue.relocate", Ctx: rc, Steps: 1,
			Notes: with(rb, map[string]ops.NoteIn{"Issues/2026/11/LUMI-50 Antiga.md": plainNote("# outra\n", nil)}), Args: `{}`,
			Result: M{"conflicts": []any{M{"path": "Issues/LUMI-50 Antiga.md", "to": "Issues/2026/11/LUMI-50 Antiga.md"}}},
			Meta:   map[string]M{"Issues/2026/12/LUMI-51 Virada.md": {"key": "LUMI-51"}}},
		OC{Name: "relocate/the-template-folder-is-never-selected", Op: "issue.relocate", Ctx: rc, Notes: rb, Args: `{"from":"any","dry_run":true}`, Steps: 0,
			Result: M{"dry_run": true}},
		OC{Name: "relocate/links-follow-the-move", Op: "issue.relocate", Ctx: rc, Steps: 2, Rerun: true,
			Notes: with(rb, map[string]ops.NoteIn{
				"Notas/Resumo.md": plainNote("stem [[LUMI-50 Antiga]], path [[Issues/LUMI-50 Antiga]], md [x](../Issues/LUMI-50%20Antiga.md)\n", nil)}),
			Args: `{"issues":["LUMI-50"]}`, Result: M{"rewritten": 1.0}},
		OC{Name: "relocate/a-parent-wikilink-that-would-break-follows-the-move", Op: "issue.relocate", Ctx: rc, Steps: 2,
			Notes: with(rb, map[string]ops.NoteIn{
				"Issues/LUMI-55 Filha.md": iss("LUMI-55", "Filha", "task", "todo", L(wb), M{"rank": "V", "parent": "[[Issues/LUMI-50 Antiga]]"})}),
			Args: `{"issues":["LUMI-50"]}`, Meta: map[string]M{"Issues/LUMI-55 Filha.md": {"parent": "Issues/2026/11/LUMI-50 Antiga.md"}}},
		OC{Name: "relocate/an-issue-without-an-instant-is-skipped", Op: "issue.relocate", Ctx: rc, Steps: 0, Notes: fx(), Args: `{}`, Meta: map[string]M{}, Result: M{"skipped": 8.0}},
		OC{Name: "relocate/bad-from", Op: "issue.relocate", Ctx: rc, Notes: rb, Err: ops.ErrInvalidArgs, Args: `{"from":"nowhere"}`},
		OC{Name: "relocate/from-any-with-issues-is-refused", Op: "issue.relocate", Ctx: rc, Notes: rb, Err: ops.ErrInvalidArgs, Args: `{"from":"any","issues":["LUMI-50"]}`},
		OC{Name: "relocate/unknown-issue", Op: "issue.relocate", Ctx: rc, Notes: rb, Err: ops.ErrNotFound, Args: `{"issues":["LUMI-999"]}`},
		OC{Name: "relocate/needs-model-2", Op: "issue.relocate", Ctx: ops.Ctx{}, Notes: rb, Err: ops.ErrUnsupportedModel, Args: `{}`},
	)
	// the batch bound counts moved notes and the notes whose links are rewritten
	linked := with(rb, map[string]ops.NoteIn{
		"Notas/R1.md": plainNote("[[Issues/LUMI-50 Antiga]]\n", nil),
		"Notas/R2.md": plainNote("[[Issues/LUMI-50 Antiga]]\n", nil),
	})
	add(
		OC{Name: "relocate/limit-cuts-the-batch-and-chains-with-next", Op: "issue.relocate", Ctx: rc, Notes: rb, Steps: 1, Args: `{"limit":1}`,
			Result: M{"next": "Issues/LUMI-50 Antiga.md", "moves": []any{M{"from": "Issues/LUMI-50 Antiga.md", "to": "Issues/2026/11/LUMI-50 Antiga.md", "source": "created_at"}}}},
		OC{Name: "relocate/resumed-with-after-moves-the-rest", Op: "issue.relocate", Ctx: rc, Steps: 1, Args: `{"limit":1,"after":"Issues/LUMI-50 Antiga.md"}`,
			Notes:  with(without(rb, "Issues/LUMI-50 Antiga.md"), map[string]ops.NoteIn{"Issues/2026/11/LUMI-50 Antiga.md": rb["Issues/LUMI-50 Antiga.md"]}),
			Result: M{"moves": []any{M{"from": "Issues/LUMI-51 Virada.md", "to": "Issues/2026/12/LUMI-51 Virada.md", "source": "created_at"}}}},
		OC{Name: "relocate/the-bound-counts-the-notes-whose-links-are-rewritten", Op: "issue.relocate", Ctx: rc, Notes: linked, Args: `{"limit":3}`, Steps: 3,
			Result: M{"next": "Issues/LUMI-50 Antiga.md", "rewritten": 2.0}},
		OC{Name: "relocate/limit-out-of-range", Op: "issue.relocate", Ctx: rc, Notes: rb, Err: ops.ErrInvalidArgs, Args: `{"limit":501}`},
	)
	return cs
}

// ---- index.json ------------------------------------------------------------------

func indexFile() any {
	type idxCase struct {
		Name   string          `json:"name"`
		Notes  []ops.IndexNote `json:"notes"`
		Since  int             `json:"since"`
		Head   int             `json:"head"`
		Floor  int             `json:"tombstone_floor"`
		Limit  int             `json:"limit,omitempty"`
		Expect ops.IndexDelta  `json:"expect"`
	}
	n := func(id, p, kind string, seq int) ops.IndexNote {
		return ops.IndexNote{ID: id, Path: p, Kind: kind, ChangeSeq: seq}
	}
	del := func(id string, seq int) ops.IndexNote { return ops.IndexNote{ID: id, ChangeSeq: seq, Deleted: true} }
	d := func(rows []ops.IndexNote, removed []string, head int, more bool) ops.IndexDelta {
		if rows == nil {
			rows = []ops.IndexNote{}
		}
		if removed == nil {
			removed = []string{}
		}
		return ops.IndexDelta{Rows: rows, Removed: removed, Head: head, More: more}
	}
	cs := []idxCase{
		{Name: "nothing-changed", Notes: []ops.IndexNote{n("a", "Issues/a.md", "issue", 5)}, Since: 5, Head: 5, Expect: d(nil, nil, 5, false)},
		{Name: "changed-issues-are-rows-in-seq-order", Since: 3, Head: 9,
			Notes:  []ops.IndexNote{n("b", "Issues/b.md", "issue", 8), n("a", "Issues/a.md", "issue", 4), n("c", "Issues/c.md", "issue", 2)},
			Expect: d([]ops.IndexNote{n("a", "Issues/a.md", "issue", 4), n("b", "Issues/b.md", "issue", 8)}, nil, 9, false)},
		{Name: "a-relocated-note-comes-back-once-with-its-new-path", Since: 3, Head: 7,
			Notes:  []ops.IndexNote{n("a", "Issues/2026/12/a.md", "issue", 7)},
			Expect: d([]ops.IndexNote{n("a", "Issues/2026/12/a.md", "issue", 7)}, nil, 7, false)},
		{Name: "a-deleted-note-is-removed", Since: 3, Head: 7,
			Notes: []ops.IndexNote{del("a", 6)}, Expect: d(nil, []string{"a"}, 7, false)},
		{Name: "a-released-issue-is-removed", Since: 3, Head: 7,
			Notes: []ops.IndexNote{n("a", "Issues/a.md", "", 6)}, Expect: d(nil, []string{"a"}, 7, false)},
		{Name: "a-hand-removed-lumi-key-is-removed", Since: 3, Head: 8,
			Notes: []ops.IndexNote{n("a", "Issues/a.md", "", 7), n("b", "Issues/b.md", "issue", 8)}, Expect: d([]ops.IndexNote{n("b", "Issues/b.md", "issue", 8)}, []string{"a"}, 8, false)},
		{Name: "delete-and-recreate-is-a-removal-plus-a-new-id", Since: 3, Head: 9,
			Notes: []ops.IndexNote{del("old", 8), n("new", "Issues/a.md", "issue", 9)}, Expect: d([]ops.IndexNote{n("new", "Issues/a.md", "issue", 9)}, []string{"old"}, 9, false)},
		{Name: "projects-cycles-and-releases-are-indexed-kinds", Since: 0, Head: 4,
			Notes:  []ops.IndexNote{n("p", "Projetos/Web.md", "project", 1), n("c", "Ciclos/c.md", "cycle", 2), n("r", "Releases/r.md", "release", 3), n("x", "Notas/x.md", "", 4)},
			Expect: d([]ops.IndexNote{n("p", "Projetos/Web.md", "project", 1), n("c", "Ciclos/c.md", "cycle", 2), n("r", "Releases/r.md", "release", 3)}, []string{"x"}, 4, false)},
		{Name: "pages-are-cut-by-seq-and-head-is-the-next-cursor", Since: 0, Head: 9, Limit: 2,
			Notes:  []ops.IndexNote{n("a", "a.md", "issue", 1), n("b", "b.md", "issue", 2), n("c", "c.md", "issue", 3)},
			Expect: d([]ops.IndexNote{n("a", "a.md", "issue", 1), n("b", "b.md", "issue", 2)}, nil, 2, true)},
		{Name: "the-last-page-has-no-more-and-reports-the-head", Since: 2, Head: 9, Limit: 2,
			Notes:  []ops.IndexNote{n("a", "a.md", "issue", 1), n("b", "b.md", "issue", 2), n("c", "c.md", "issue", 3)},
			Expect: d([]ops.IndexNote{n("c", "c.md", "issue", 3)}, nil, 9, false)},
		{Name: "one-seq-is-never-split-across-pages", Since: 0, Head: 9, Limit: 2,
			Notes:  []ops.IndexNote{n("a", "a.md", "issue", 1), n("b", "b.md", "issue", 2), n("c", "c.md", "issue", 2), n("d", "d.md", "issue", 3)},
			Expect: d([]ops.IndexNote{n("a", "a.md", "issue", 1)}, nil, 1, true)},
		{Name: "below-the-tombstone-floor-is-resync_required", Since: 4, Head: 20, Floor: 10, Notes: []ops.IndexNote{n("a", "a.md", "issue", 15)},
			Expect: ops.IndexDelta{Rows: []ops.IndexNote{}, Removed: []string{}, Head: 20, Resync: true}},
		{Name: "at-the-floor-is-served", Since: 10, Head: 20, Floor: 10, Notes: []ops.IndexNote{n("a", "a.md", "issue", 15)},
			Expect: d([]ops.IndexNote{n("a", "a.md", "issue", 15)}, nil, 20, false)},
	}
	for i := range cs {
		c := &cs[i]
		got := ops.ComputeIndexDelta(c.Notes, c.Since, c.Head, c.Floor, c.Limit)
		if !eq(got, c.Expect) {
			fail("index %s: got %v want %v", c.Name, norm(got), norm(c.Expect))
		}
	}
	return map[string]any{"version": 1, "cases": cs}
}

// ---- additions to ops.json: project.set scope/rules and card.promote on model 2 ----------

func p01OpsCases() []OC {
	f := fx()
	var cs []OC
	add := func(c ...OC) {
		for _, x := range c {
			if x.Steps == 0 && x.Err == "" && x.Meta == nil && x.Result == nil && !x.Rerun {
				x.Steps = -1
			}
			cs = append(cs, x)
		}
	}
	c2 := m2()
	rules := `{"folder":"Issues/{{project}}/YYYY/MM","template":"Modelos/Issue Web.md","defaults":{"type":"task","labels":["web"],"est":2}}`
	add(
		OC{Name: "project.set/scope-all-makes-the-overview", Op: "project.set", Ctx: c2, Notes: f, Steps: 1, Rerun: true, Args: `{"project":"Web","field":"scope","value":"all"}`,
			Meta: map[string]M{"Projetos/Web.md": {"scope": "all"}}},
		OC{Name: "project.set/scope-null-makes-it-ordinary", Op: "project.set", Ctx: c2, Notes: f, Steps: 1, Rerun: true, Args: `{"project":"Visão geral","field":"scope","value":null}`,
			Meta: map[string]M{"Projetos/Visão geral.md": {"scope": nil}}},
		OC{Name: "project.set/scope-only-all", Op: "project.set", Ctx: c2, Notes: f, Err: ops.ErrInvalidArgs, Args: `{"project":"Web","field":"scope","value":"web"}`},
		OC{Name: "project.set/rules-sets-the-whole-object", Op: "project.set", Ctx: c2, Notes: f, Steps: 1, Rerun: true, Args: `{"project":"Web","field":"rules","value":` + rules + `}`,
			Meta: map[string]M{"Projetos/Web.md": {"rules": M{"folder": "Issues/{{project}}/YYYY/MM", "template": "Modelos/Issue Web.md", "defaults": M{"type": "task", "labels": L("web"), "est": 2.0}}}}},
		OC{Name: "project.set/rules-null-clears", Op: "project.set", Ctx: c2, Steps: 1, Rerun: true, Args: `{"project":"Web","field":"rules","value":null}`,
			Notes: with(f, map[string]ops.NoteIn{"Projetos/Web.md": N(M{"lumi": "project", "title": "Web", "rules": M{"folder": "x"}})}),
			Meta:  map[string]M{"Projetos/Web.md": {"rules": nil}}},
		OC{Name: "project.set/rules-an-empty-object-clears", Op: "project.set", Ctx: c2, Steps: 1, Args: `{"project":"Web","field":"rules","value":{}}`,
			Notes: with(f, map[string]ops.NoteIn{"Projetos/Web.md": N(M{"lumi": "project", "title": "Web", "rules": M{"folder": "x"}})}),
			Meta:  map[string]M{"Projetos/Web.md": {"rules": nil}}},
		OC{Name: "project.set/rules-unknown-key", Op: "project.set", Ctx: c2, Notes: f, Err: ops.ErrInvalidArgs, Args: `{"project":"Web","field":"rules","value":{"bogus":1}}`},
		OC{Name: "project.set/rules-unknown-default", Op: "project.set", Ctx: c2, Notes: f, Err: ops.ErrInvalidArgs, Args: `{"project":"Web","field":"rules","value":{"defaults":{"key":"X-1"}}}`},
		OC{Name: "project.set/rules-folder-with-dotdot", Op: "project.set", Ctx: c2, Notes: f, Err: ops.ErrInvalidArgs, Args: `{"project":"Web","field":"rules","value":{"folder":"../x"}}`},
		OC{Name: "project.set/rules-folder-with-a-key-placeholder", Op: "project.set", Ctx: c2, Notes: f, Err: ops.ErrInvalidArgs, Args: `{"project":"Web","field":"rules","value":{"folder":"Issues/{{key}}"}}`},
		OC{Name: "project.set/rules-bad-priority-default", Op: "project.set", Ctx: c2, Notes: f, Err: ops.ErrInvalidArgs, Args: `{"project":"Web","field":"rules","value":{"defaults":{"priority":"p9"}}}`},
		OC{Name: "project.set/rules-negative-estimate", Op: "project.set", Ctx: c2, Notes: f, Err: ops.ErrInvalidArgs, Args: `{"project":"Web","field":"rules","value":{"defaults":{"est":-1}}}`},
		OC{Name: "project.set/rules-over-2-kib", Op: "project.set", Ctx: c2, Notes: f, Err: ops.ErrInvalidArgs,
			Args: `{"project":"Web","field":"rules","value":{"defaults":{"labels":["` + bigLabel() + `"]}}}`},
		OC{Name: "project.set/rules-in-inline-mode-writes-nested-yaml", Op: "project.set", Ctx: inlineCtx(), Tags: []string{"inline"}, Steps: 1, Rerun: true,
			Notes: map[string]ops.NoteIn{"Projetos/Web.md": inl([]string{"lumi: project", "title: Web"}, "# Web\n")},
			Args:  `{"project":"Web","field":"rules","value":` + rules + `}`,
			Meta:  map[string]M{"Projetos/Web.md": {"title": "Web", "rules": M{"folder": "Issues/{{project}}/YYYY/MM", "template": "Modelos/Issue Web.md", "defaults": M{"type": "task", "labels": L("web"), "est": 2.0}}}}},
	)
	add(OC{Name: "issue.list/since-is-served-by-the-executor-index", Op: "issue.list", Ctx: c2, Notes: f, Err: ops.ErrInvalidArgs, Args: `{"since":12}`})
	// card.promote into a model-2 book creates a v2 issue
	board := ops.NoteIn{Kind: "board", Meta: M{"kanban-plugin": "board"}, Text: "## A fazer\n\n- [ ] Corrigir login @ana @{2026-12-20} ^abc123\n\tcom detalhe\n\n## Fazendo\n\n- [ ] Outro ^def456\n"}
	pbook := with(f, map[string]ops.NoteIn{"Quadros/Dia.md": board})
	cp := at("2026-12-08T10:00:00-03:00", sp)
	add(
		OC{Name: "card.promote/model-2-creates-a-v2-issue", Op: "card.promote", Ctx: cp, Notes: pbook, Steps: 2,
			Args: `{"board":"Quadros/Dia.md","card":{"id":"abc123"},"projects":["Web"],"type":"bug"}`,
			Meta: map[string]M{"Issues/2026/12/LUMI-101 Corrigir login.md": {"lumi": "issue", "key": "LUMI-101", "type": "bug", "status": "todo", "projects": L(wbP),
				"assignee": "ana", "due": "2026-12-20", "title": "Corrigir login", "created_at": "2026-12-08T10:00:00-03:00"}},
			Result: M{"note": "Issues/2026/12/LUMI-101 Corrigir login.md", "key": "LUMI-101"}},
		OC{Name: "card.promote/model-2-lane-without-a-status-uses-the-default", Op: "card.promote", Ctx: cp, Notes: pbook, Steps: 2,
			Args: `{"board":"Quadros/Dia.md","card":{"id":"def456"},"project":"Server","title":"Terceiro"}`,
			Meta: map[string]M{"Issues/2026/12/LUMI-101 Terceiro.md": {"type": "task", "status": "doing", "projects": L(svP)}}},
		OC{Name: "card.promote/model-2-needs-a-project", Op: "card.promote", Ctx: cp, Notes: pbook, Err: ops.ErrInvalidArgs, Args: `{"board":"Quadros/Dia.md","card":{"id":"abc123"}}`},
		OC{Name: "card.promote/model-2-refuses-the-v1-key", Op: "card.promote", Ctx: cp, Notes: pbook, Err: ops.ErrUnsupportedModel, Args: `{"board":"Quadros/Dia.md","card":{"id":"abc123"},"key":"WEB","projects":["Web"]}`},
		OC{Name: "card.promote/model-2-rule-folder-and-defaults", Op: "card.promote", Ctx: cp, Steps: 2,
			Notes: with(pbook, map[string]ops.NoteIn{"Projetos/Web.md": N(M{"lumi": "project", "title": "Web", "rules": M{"folder": "Issues/{{project}}/YYYY/MM", "defaults": M{"priority": "p2"}}})}),
			Args:  `{"board":"Quadros/Dia.md","card":{"id":"abc123"},"projects":["Web"]}`,
			Meta:  map[string]M{"Issues/Web/2026/12/LUMI-101 Corrigir login.md": {"priority": "p2"}}},
	)
	return cs
}

func bigLabel() string {
	b := make([]byte, 0, 2200)
	for len(b) < 2200 {
		b = append(b, 'x')
	}
	return string(b)
}

// p01File is a case file of the v2.1 ops: every case carries its own book.
func p01File(cs []OC) any {
	return map[string]any{"version": 1, "today": "2026-12-08", "fixture": fx(), "cases": runCases(cs)}
}
