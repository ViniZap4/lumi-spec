package main

import (
	"encoding/json"

	"github.com/ViniZap4/lumi-spec/go/ops"
)

// ---- refs.json ---------------------------------------------------------------

func refsFile() any {
	book := with(fx(), map[string]ops.NoteIn{
		"Notas/Server.md":     N(M{"title": "Um Server qualquer"}),
		"Projetos/Dup.md":     N(M{"lumi": "project", "title": "Dup"}),
		"Arquivo/Dup.md":      N(M{"lumi": "project", "title": "Dup"}),
		"Issues/LUMI-77 A.md": iss("LUMI-77", "A", "task", "todo", L("[[Web]]"), M{}),
		"Issues/LUMI-77 B.md": iss("LUMI-77", "B", "task", "todo", L("[[Web]]"), M{}),
		"Projetos/Backend.md": N(M{"lumi": "project", "title": "Backend", "aliases": L("API", "Servidor")}),
		"Issues/x.md":         iss("LUMI-90", "x", "task", "todo", L("[[Web]]"), M{}),
	})
	type refCase struct {
		Name   string  `json:"name"`
		Kind   string  `json:"kind"`
		From   string  `json:"from"`
		Ref    string  `json:"ref"`
		Expect ops.Ref `json:"expect"`
	}
	cs := []refCase{
		{"wikilink-stem", "project", "Issues/x.md", "[[Web]]", ops.Ref{Path: "Projetos/Web.md", State: "ok"}},
		{"wikilink-with-folder", "project", "Issues/x.md", "[[Projetos/Web]]", ops.Ref{Path: "Projetos/Web.md", State: "ok"}},
		{"wikilink-alias-and-fragment-ignored", "project", "Issues/x.md", "[[Web#Visão|o app web]]", ops.Ref{Path: "Projetos/Web.md", State: "ok"}},
		{"markdown-link", "project", "Issues/x.md", "[Web](<../Projetos/Web.md>)", ops.Ref{Path: "Projetos/Web.md", State: "ok"}},
		{"kind-scoping-an-unrelated-note-never-captures", "project", "Issues/x.md", "[[Server]]", ops.Ref{Path: "Projetos/Server.md", State: "ok"}},
		{"same-stem-two-projects-is-ambiguous", "project", "Issues/x.md", "[[Dup]]", ops.Ref{State: "ambiguous"}},
		{"full-path-disambiguates", "project", "Issues/x.md", "[[Arquivo/Dup]]", ops.Ref{Path: "Arquivo/Dup.md", State: "ok"}},
		{"unknown-is-broken", "project", "Issues/x.md", "[[Web2]]", ops.Ref{State: "broken"}},
		{"empty-is-broken", "project", "Issues/x.md", "", ops.Ref{State: "broken"}},
		{"bare-title-is-stale", "project", "Issues/x.md", "Apple macOS", ops.Ref{Path: "Projetos/Apple.md", State: "stale"}},
		{"title-folded-case-and-accents", "project", "Issues/x.md", "apple MACOS", ops.Ref{Path: "Projetos/Apple.md", State: "stale"}},
		{"alias-after-a-rename", "project", "Issues/x.md", "[[API]]", ops.Ref{Path: "Projetos/Backend.md", State: "stale"}},
		{"another-alias", "project", "Issues/x.md", "Servidor", ops.Ref{Path: "Projetos/Backend.md", State: "stale"}},
		{"wikilink-to-a-note-of-another-kind-is-broken", "project", "Issues/x.md", "[[LUMI-30 Configurações]]", ops.Ref{State: "broken"}},
		{"parent-by-link", "issue", "Issues/x.md", "[[LUMI-30 Configurações]]", ops.Ref{Path: "Issues/LUMI-30 Configurações.md", State: "ok"}},
		{"parent-key-token-after-a-title-rename", "issue", "Issues/x.md", "[[LUMI-30 Título antigo]]", ops.Ref{Path: "Issues/LUMI-30 Configurações.md", State: "stale"}},
		{"parent-bare-key", "issue", "Issues/x.md", "LUMI-30", ops.Ref{Path: "Issues/LUMI-30 Configurações.md", State: "stale"}},
		{"parent-key-in-a-markdown-label", "issue", "Issues/x.md", "[LUMI-41 velho](<LUMI-41 velho.md>)", ops.Ref{Path: "Issues/LUMI-41 S3 Escopo de conta.md", State: "stale"}},
		{"duplicate-key-is-ambiguous", "issue", "Issues/x.md", "LUMI-77", ops.Ref{State: "ambiguous"}},
		{"unknown-key-falls-to-the-name-stage-and-breaks", "issue", "Issues/x.md", "LUMI-999", ops.Ref{State: "broken"}},
		{"cycle-link", "cycle", "Issues/x.md", "[[2026-12 sem 2]]", ops.Ref{Path: "Ciclos/2026-12 sem 2.md", State: "ok"}},
		{"cycle-by-folded-name", "cycle", "Issues/x.md", "2026-12 SEM 3", ops.Ref{Path: "Ciclos/2026-12 sem 3.md", State: "stale"}},
		{"release-folded", "release", "Issues/x.md", "V0.3.0", ops.Ref{Path: "Releases/v0.3.0.md", State: "stale"}},
		{"project-link-never-matches-a-cycle", "cycle", "Issues/x.md", "[[Web]]", ops.Ref{State: "broken"}},
	}
	for _, c := range cs {
		got, err := ops.ResolveRefInBook(c.Kind, c.From, c.Ref, book, m2())
		if err != nil || got != c.Expect {
			fail("refs %s: got %+v %v, want %+v", c.Name, got, err, c.Expect)
		}
	}
	return map[string]any{"version": 1, "notes": book, "cases": cs}
}

// ---- query.json --------------------------------------------------------------

func queryFile() any {
	type parseCase struct {
		Name   string    `json:"name"`
		Query  string    `json:"query"`
		Expect ops.Query `json:"expect"`
	}
	t := func(f string, neg bool, v ...string) ops.QueryTerm {
		return ops.QueryTerm{Field: f, Values: v, Negate: neg}
	}
	parse := []parseCase{
		{"empty", "", ops.Query{Terms: []ops.QueryTerm{}}},
		{"or-list-and-and", "type:bug,chore status:open", ops.Query{Terms: []ops.QueryTerm{t("type", false, "bug", "chore"), t("status", false, "open")}}},
		{"negation", "type:!epic", ops.Query{Terms: []ops.QueryTerm{t("type", true, "epic")}}},
		{"negated-list", "type:!epic,feature", ops.Query{Terms: []ops.QueryTerm{t("type", true, "epic", "feature")}}},
		{"quoted-value-with-a-space", `project:"Apple macOS"`, ops.Query{Terms: []ops.QueryTerm{t("project", false, "Apple macOS")}}},
		{"quoted-comma-stays", `label:"a,b",c`, ops.Query{Terms: []ops.QueryTerm{t("label", false, "a,b", "c")}}},
		{"bare-words-and-quoted-phrase", `login "canvas aberto"`, ops.Query{Terms: []ops.QueryTerm{}, Text: []string{"login", "canvas aberto"}}},
		{"unknown-field-is-text", "foo:bar", ops.Query{Terms: []ops.QueryTerm{}, Text: []string{"foo:bar"}}},
		{"empty-value-is-text", "status:", ops.Query{Terms: []ops.QueryTerm{}, Text: []string{"status:"}}},
		{"field-names-fold-case", "TYPE:Bug", ops.Query{Terms: []ops.QueryTerm{t("type", false, "Bug")}}},
		{"dates-and-priorities", "due:7d,overdue priority:p0,p1 assignee:me", ops.Query{Terms: []ops.QueryTerm{t("due", false, "7d", "overdue"), t("priority", false, "p0", "p1"), t("assignee", false, "me")}}},
		{"two-terms-of-one-field-are-anded", "label:a label:b", ops.Query{Terms: []ops.QueryTerm{t("label", false, "a"), t("label", false, "b")}}},
		// #tag is an alias of label:tag (§6.1)
		{"hash-tag-is-a-label-term", "#sync", ops.Query{Terms: []ops.QueryTerm{t("label", false, "sync")}}},
		{"negated-hash-tag", "-#sync", ops.Query{Terms: []ops.QueryTerm{t("label", true, "sync")}}},
		{"hash-tags-are-anded", "#sync #spec", ops.Query{Terms: []ops.QueryTerm{t("label", false, "sync"), t("label", false, "spec")}}},
		{"hash-tag-or-list", "#sync,spec", ops.Query{Terms: []ops.QueryTerm{t("label", false, "sync", "spec")}}},
		{"hash-tag-or-list-with-hashes", "#sync,#spec", ops.Query{Terms: []ops.QueryTerm{t("label", false, "sync", "spec")}}},
		{"quoted-hash-tag-with-a-space", `#"duas palavras"`, ops.Query{Terms: []ops.QueryTerm{t("label", false, "duas palavras")}}},
		{"hash-tag-beside-other-terms", "type:bug #sync login", ops.Query{Terms: []ops.QueryTerm{t("type", false, "bug"), t("label", false, "sync")}, Text: []string{"login"}}},
		{"hash-tag-and-label-term-are-the-same", "#a label:b -#c", ops.Query{Terms: []ops.QueryTerm{t("label", false, "a"), t("label", false, "b"), t("label", true, "c")}}},
		{"a-lone-hash-is-text", "# x", ops.Query{Terms: []ops.QueryTerm{}, Text: []string{"#", "x"}}},
		{"a-lone-minus-hash-is-text", "-#", ops.Query{Terms: []ops.QueryTerm{}, Text: []string{"-#"}}},
		{"a-minus-word-is-text", "-sync", ops.Query{Terms: []ops.QueryTerm{}, Text: []string{"-sync"}}},
	}
	for _, c := range parse {
		if got := ops.ParseQuery(c.Query); !eq(got, c.Expect) {
			fail("query.parse %s: got %v want %v", c.Name, norm(got), norm(c.Expect))
		}
	}
	type matchCase struct {
		Name   string   `json:"name"`
		Query  string   `json:"query"`
		Expect []string `json:"expect"`
	}
	mc := []matchCase{
		{"default-is-open", "", []string{"LUMI-30", "LUMI-41", "LUMI-42", "LUMI-43", "LUMI-100", "LUMI-45", "LUMI-46"}},
		{"status-all", "status:all", []string{"LUMI-30", "LUMI-41", "LUMI-42", "LUMI-43", "LUMI-100", "LUMI-44", "LUMI-45", "LUMI-46"}},
		{"type", "type:bug", []string{"LUMI-43"}},
		{"type-negated", "type:!epic", []string{"LUMI-41", "LUMI-42", "LUMI-43", "LUMI-100", "LUMI-45", "LUMI-46"}},
		{"type-or-list", "type:feature,epic", []string{"LUMI-30", "LUMI-41"}},
		{"type-by-folded-name", "type:Épico", []string{"LUMI-30"}},
		{"status-category-backlog", "status:backlog", []string{"LUMI-43", "LUMI-100", "LUMI-45"}},
		{"status-category-todo", "status:todo", []string{"LUMI-42", "LUMI-46"}},
		{"status-id", "status:doing", []string{"LUMI-30", "LUMI-41"}},
		{"status-done", "status:done", []string{"LUMI-44"}},
		{"status-negated-needs-no-open-default", "status:!done", []string{"LUMI-30", "LUMI-41", "LUMI-42", "LUMI-43", "LUMI-100", "LUMI-45", "LUMI-46"}},
		{"project", "project:Web", []string{"LUMI-30", "LUMI-41", "LUMI-42", "LUMI-43"}},
		{"project-quoted-title", `project:"Apple macOS"`, []string{"LUMI-41"}},
		{"project-or", "project:web,apple", []string{"LUMI-30", "LUMI-41", "LUMI-42", "LUMI-43"}},
		{"project-none", "project:none", []string{"LUMI-45"}},
		{"assignee-me", "assignee:me", []string{"LUMI-41"}},
		{"assignee-user", "assignee:ana", []string{"LUMI-43"}},
		{"assignee-none", "assignee:none", []string{"LUMI-30", "LUMI-42", "LUMI-100", "LUMI-45", "LUMI-46"}},
		{"cycle-current", "cycle:current", []string{"LUMI-41"}},
		{"cycle-next-empty", "cycle:next", []string{}},
		{"cycle-none", "cycle:none", []string{"LUMI-30", "LUMI-42", "LUMI-43", "LUMI-100", "LUMI-45", "LUMI-46"}},
		{"cycle-by-name", `cycle:"2026-12 sem 2"`, []string{"LUMI-41"}},
		{"release", "release:v0.3.0", []string{"LUMI-41"}},
		{"parent-key", "parent:LUMI-30", []string{"LUMI-41"}},
		{"parent-none-roots", "parent:none", []string{"LUMI-30", "LUMI-42", "LUMI-43", "LUMI-100", "LUMI-45", "LUMI-46"}},
		{"label", "label:sync", []string{"LUMI-41", "LUMI-43"}},
		{"priority-or", "priority:p0,p1", []string{"LUMI-41"}},
		{"due-overdue-open-only", "due:overdue", []string{}},
		{"due-within-7-days", "due:7d", []string{"LUMI-41", "LUMI-42"}},
		{"due-none", "due:none", []string{"LUMI-30", "LUMI-43", "LUMI-100", "LUMI-45", "LUMI-46"}},
		{"due-exact", "due:2026-12-09", []string{"LUMI-42"}},
		{"text-title-folded", "cache icones", []string{"LUMI-42"}},
		{"text-matches-the-key", "lumi-4", []string{"LUMI-41", "LUMI-42", "LUMI-43", "LUMI-45", "LUMI-46"}},
		{"terms-are-anded", "assignee:me type:feature", []string{"LUMI-41"}},
		{"closed-tasks", "status:all type:task", []string{"LUMI-100", "LUMI-44", "LUMI-45", "LUMI-46"}},
		{"roots-of-epics", "type:epic status:all parent:none", []string{"LUMI-30"}},
		{"hash-tag", "#sync", []string{"LUMI-41", "LUMI-43"}},
		{"hash-tag-folds-case", "#SYNC", []string{"LUMI-41", "LUMI-43"}},
		{"hash-tag-single-holder", "#spec", []string{"LUMI-41"}},
		{"negated-hash-tag", "-#sync", []string{"LUMI-30", "LUMI-42", "LUMI-100", "LUMI-45", "LUMI-46"}},
		{"hash-tags-combine-with-and", "#sync #spec", []string{"LUMI-41"}},
		{"hash-tag-or-list", "#spec,sync", []string{"LUMI-41", "LUMI-43"}},
		{"hash-tag-with-a-negation", "#sync -#spec", []string{"LUMI-43"}},
		{"hash-tag-equals-the-label-term", "label:sync", []string{"LUMI-41", "LUMI-43"}},
		{"hash-tag-with-a-type-term", "#sync type:bug", []string{"LUMI-43"}},
		{"hash-tag-nobody-has", "#nada", []string{}},
		{"negation-of-a-tag-nobody-has-keeps-the-open-set", "-#nada", []string{"LUMI-30", "LUMI-41", "LUMI-42", "LUMI-43", "LUMI-100", "LUMI-45", "LUMI-46"}},
	}
	notes := fx()
	for _, c := range mc {
		rows, err := queryRows(notes, c.Query, false)
		if err != nil {
			fail("query.match %s: %v", c.Name, err)
			continue
		}
		var got []string
		for _, r := range rows {
			got = append(got, r["key"].(string))
		}
		if len(got) == 0 {
			got = []string{}
		}
		if !eq(got, c.Expect) {
			fail("query.match %s (%q): got %v want %v", c.Name, c.Query, got, c.Expect)
		}
	}
	return map[string]any{"version": 1, "today": "2026-12-08", "me": "vinizap", "notes": notes, "parse": parse, "match": mc}
}

func queryRows(notes map[string]ops.NoteIn, query string, tree bool) ([]map[string]any, error) {
	raw, _ := json.Marshal(map[string]any{"query": query, "tree": tree, "limit": 1000})
	out, err := ops.RunMulti("issue.list", ops.MultiIn{Notes: notes}, raw, m2())
	if err != nil {
		return nil, err
	}
	return out.Result.(map[string]any)["rows"].([]map[string]any), nil
}

// ---- capture.json ------------------------------------------------------------

func captureFile() any {
	type capCase struct {
		Name   string           `json:"name"`
		Line   string           `json:"line"`
		Types  []ops.IssueType  `json:"types,omitempty"`
		Labels []ops.IssueLabel `json:"labels_registry,omitempty"`
		Expect ops.Capture      `json:"expect"`
	}
	est := func(f float64) *float64 { return &f }
	e := func(c ops.Capture) ops.Capture {
		if c.Labels == nil {
			c.Labels = []string{}
		}
		if c.Projects == nil {
			c.Projects = []string{}
		}
		if c.Warnings == nil {
			c.Warnings = []string{}
		}
		return c
	}
	custom := []ops.IssueType{{ID: "bug", Name: "Defeito", Level: 2}, {ID: "bugfix", Name: "Correção", Level: 2}, {ID: "tarefa", Name: "Tarefa", Level: 2, Default: true}}
	cs := []capCase{
		{Name: "title-only", Line: "Cache de ícones", Expect: e(ops.Capture{Title: "Cache de ícones"})},
		{Name: "type-assignee-priority-project", Line: "!bug Crash ao abrir canvas @ana p1 +Web",
			Expect: e(ops.Capture{Title: "Crash ao abrir canvas", Type: "bug", Assignee: "ana", Priority: "p1", Projects: []string{"Web"}})},
		{Name: "unique-prefix-labels-projects-parent-estimate", Line: "!feat S3 #sync #spec +Web +Server >LUMI-30 ~5",
			Expect: e(ops.Capture{Title: "S3", Type: "feature", Labels: []string{"sync", "spec"}, Projects: []string{"Web", "Server"}, Parent: "LUMI-30", Est: est(5)})},
		{Name: "quoted-project", Line: `+"Apple macOS" login`, Expect: e(ops.Capture{Title: "login", Projects: []string{"Apple macOS"}})},
		{Name: "escape-keeps-a-token-literal", Line: `\p1 é uma prioridade literal`, Expect: e(ops.Capture{Title: "p1 é uma prioridade literal"})},
		{Name: "escape-every-sigil", Line: `Corrigir \@ana \#x \!bug \+Web`, Expect: e(ops.Capture{Title: "Corrigir @ana #x !bug +Web"})},
		{Name: "priority-is-a-whole-word", Line: "o p1 do plano", Expect: e(ops.Capture{Title: "o do plano", Priority: "p1"})},
		{Name: "p10-and-p4-are-words", Line: "p10 itens e p4", Expect: e(ops.Capture{Title: "p10 itens e p4"})},
		{Name: "unknown-type-stays-in-the-title", Line: "!zzz x", Expect: e(ops.Capture{Title: "!zzz x", Warnings: []string{"unknown_type:zzz"}})},
		{Name: "single-letter-prefix-chore", Line: "!c limpar", Expect: e(ops.Capture{Title: "limpar", Type: "chore"})},
		{Name: "exact-id-wins-over-prefix", Line: "!bug x", Types: custom, Expect: e(ops.Capture{Title: "x", Type: "bug"})},
		{Name: "ambiguous-prefix", Line: "!bu x", Types: custom, Expect: e(ops.Capture{Title: "!bu x", Warnings: []string{"unknown_type:bu"}})},
		{Name: "folded-display-name", Line: "!correção x", Types: custom, Expect: e(ops.Capture{Title: "x", Type: "bugfix"})},
		{Name: "bad-estimate", Line: "~abc x", Expect: e(ops.Capture{Title: "~abc x", Warnings: []string{"bad_estimate:abc"}})},
		{Name: "fractional-estimate", Line: "~0.5 x", Expect: e(ops.Capture{Title: "x", Est: est(0.5)})},
		{Name: "bad-parent", Line: ">nokey x", Expect: e(ops.Capture{Title: ">nokey x", Warnings: []string{"bad_parent:nokey"}})},
		{Name: "last-assignee-wins", Line: "@a @b x", Expect: e(ops.Capture{Title: "x", Assignee: "b"})},
		{Name: "labels-dedupe-folded", Line: "#a #A x", Expect: e(ops.Capture{Title: "x", Labels: []string{"a"}})},
		{Name: "empty", Line: "", Expect: e(ops.Capture{})},
		{Name: "lone-plus-is-text", Line: "+ x", Expect: e(ops.Capture{Title: "+ x"})},
		{Name: "type-only", Line: "!bug", Expect: e(ops.Capture{Type: "bug"})},
		// #tag tokens become labels (§6.1)
		{Name: "hash-tags-become-labels-in-order", Line: "Ajustar login #sync #spec", Expect: e(ops.Capture{Title: "Ajustar login", Labels: []string{"sync", "spec"}})},
		{Name: "hash-tags-in-the-middle-of-the-title", Line: "Ajustar #sync o login", Expect: e(ops.Capture{Title: "Ajustar o login", Labels: []string{"sync"}})},
		{Name: "hash-tags-fold-case-and-keep-the-first-spelling", Line: "x #Sync #sync #SYNC", Expect: e(ops.Capture{Title: "x", Labels: []string{"Sync"}})},
		{Name: "an-escaped-hash-stays-in-the-title", Line: `Corrigir \#123 no login #sync`, Expect: e(ops.Capture{Title: "Corrigir #123 no login", Labels: []string{"sync"}})},
		{Name: "a-lone-hash-is-text", Line: "# x", Expect: e(ops.Capture{Title: "# x"})},
		{Name: "hash-tags-beside-every-other-token", Line: "!bug Crash @ana p1 #sync +Web ~2", Expect: e(ops.Capture{Title: "Crash", Type: "bug", Assignee: "ana", Priority: "p1", Labels: []string{"sync"}, Projects: []string{"Web"}, Est: est(2)})},
		{Name: "registry-spelling-wins", Line: "x #sync #WEB #novo", Labels: []ops.IssueLabel{{ID: "Sync"}, {ID: "web", Color: "blue"}},
			Expect: e(ops.Capture{Title: "x", Labels: []string{"Sync", "web", "novo"}})},
		{Name: "registry-folds-accents", Line: "x #refinacao", Labels: []ops.IssueLabel{{ID: "refinação"}}, Expect: e(ops.Capture{Title: "x", Labels: []string{"refinação"}})},
		{Name: "registry-collapses-two-spellings", Line: "x #sync #Sync", Labels: []ops.IssueLabel{{ID: "SYNC"}}, Expect: e(ops.Capture{Title: "x", Labels: []string{"SYNC"}})},
	}
	for _, c := range cs {
		if got := ops.ParseCaptureLabels(c.Line, c.Types, c.Labels); !eq(got, c.Expect) {
			fail("capture %s: got %v want %v", c.Name, norm(got), norm(c.Expect))
		}
	}
	return map[string]any{"version": 1, "cases": cs}
}

// ---- tree.json ---------------------------------------------------------------

func treeFile() any {
	type trow struct {
		Key          string      `json:"key"`
		Depth        int         `json:"depth"`
		Ghost        bool        `json:"ghost,omitempty"`
		BrokenParent bool        `json:"broken_parent,omitempty"`
		Broken       bool        `json:"broken,omitempty"`
		Rollup       *ops.Rollup `json:"rollup,omitempty"`
	}
	type tcase struct {
		Name   string                `json:"name"`
		Notes  map[string]ops.NoteIn `json:"notes"`
		Query  string                `json:"query"`
		Expect []trow                `json:"expect"`
	}
	pj := L("[[Web]]")
	base := map[string]ops.NoteIn{"Projetos/Web.md": N(M{"lumi": "project", "title": "Web"})}
	r := func(k string, d int) trow { return trow{Key: k, Depth: d} }
	cases := []tcase{
		{"fixture-tree", fx(), "status:all", []trow{
			{Key: "LUMI-30", Depth: 0, Rollup: &ops.Rollup{Leaves: 1, Done: 1, Est: 3, DoneEst: 3, Percent: 100}},
			{Key: "LUMI-41", Depth: 1, Rollup: &ops.Rollup{Leaves: 1, Done: 1, Est: 3, DoneEst: 3, Percent: 100}},
			r("LUMI-44", 2), r("LUMI-42", 0), r("LUMI-43", 0), r("LUMI-100", 0), r("LUMI-45", 0), r("LUMI-46", 0)}},
		{"filtered-child-shows-under-ghost-ancestors", fx(), "assignee:me", []trow{
			{Key: "LUMI-30", Depth: 0, Ghost: true, Rollup: &ops.Rollup{Leaves: 1, Done: 1, Est: 3, DoneEst: 3, Percent: 100}},
			{Key: "LUMI-41", Depth: 1, Rollup: &ops.Rollup{Leaves: 1, Done: 1, Est: 3, DoneEst: 3, Percent: 100}}}},
		{"only-the-leaf-matches", fx(), "status:done", []trow{
			{Key: "LUMI-30", Depth: 0, Ghost: true, Rollup: &ops.Rollup{Leaves: 1, Done: 1, Est: 3, DoneEst: 3, Percent: 100}},
			{Key: "LUMI-41", Depth: 1, Ghost: true, Rollup: &ops.Rollup{Leaves: 1, Done: 1, Est: 3, DoneEst: 3, Percent: 100}},
			r("LUMI-44", 2)}},
		{"same-level-nesting-is-broken-and-shown-at-the-root", with(base, map[string]ops.NoteIn{
			"I/A-1 a.md": iss("A-1", "a", "task", "todo", pj, M{"rank": "C"}),
			"I/A-2 b.md": iss("A-2", "b", "task", "todo", pj, M{"rank": "F", "parent": "[[A-1 a]]"}),
		}), "", []trow{r("A-1", 0), {Key: "A-2", Depth: 0, BrokenParent: true}}},
		{"a-two-issue-cycle-breaks-at-the-level-violation", with(base, map[string]ops.NoteIn{
			"I/A-1 a.md": iss("A-1", "a", "feature", "todo", pj, M{"rank": "C", "parent": "[[A-2 b]]"}),
			"I/A-2 b.md": iss("A-2", "b", "epic", "todo", pj, M{"rank": "F", "parent": "[[A-1 a]]"}),
		}), "", []trow{
			{Key: "A-2", Depth: 0, BrokenParent: true, Rollup: &ops.Rollup{Leaves: 1, Est: 1}}, {Key: "A-1", Depth: 1}}},
		{"self-parent", with(base, map[string]ops.NoteIn{
			"I/A-1 a.md": iss("A-1", "a", "feature", "todo", pj, M{"parent": "[[A-1 a]]"}),
		}), "", []trow{{Key: "A-1", Depth: 0, BrokenParent: true}}},
		{"missing-parent-is-broken-not-a-broken-parent", with(base, map[string]ops.NoteIn{
			"I/A-1 a.md": iss("A-1", "a", "task", "todo", pj, M{"parent": "[[A-99 gone]]"}),
		}), "", []trow{{Key: "A-1", Depth: 0, Broken: true}}},
		{"unknown-type-reads-as-a-leaf-of-the-default-level", with(base, map[string]ops.NoteIn{
			"I/A-1 e.md": iss("A-1", "e", "epic", "todo", pj, M{"rank": "C"}),
			"I/A-2 s.md": iss("A-2", "s", "story", "todo", pj, M{"rank": "F", "parent": "[[A-1 e]]"}),
		}), "", []trow{{Key: "A-1", Depth: 0, Rollup: &ops.Rollup{Leaves: 1, Est: 1, Percent: 0}}, r("A-2", 1)}},
		{"rollup-counts-leaves-with-est-1-by-default-and-skips-canceled", with(base, map[string]ops.NoteIn{
			"I/A-1 e.md": iss("A-1", "e", "epic", "doing", pj, M{"rank": "C", "est": 99.0}),
			"I/A-2 a.md": iss("A-2", "a", "task", "done", pj, M{"rank": "F", "parent": "[[A-1 e]]", "est": 3.0}),
			"I/A-3 b.md": iss("A-3", "b", "task", "todo", pj, M{"rank": "H", "parent": "[[A-1 e]]"}),
			"I/A-4 c.md": iss("A-4", "c", "task", "canceled", pj, M{"rank": "J", "parent": "[[A-1 e]]", "est": 8.0}),
		}), "status:all", []trow{
			{Key: "A-1", Depth: 0, Rollup: &ops.Rollup{Leaves: 2, Done: 1, Est: 4, DoneEst: 3, Percent: 75}}, r("A-2", 1), r("A-3", 1), r("A-4", 1)}},
		{"the-overview-is-never-a-membership", with(fx(), map[string]ops.NoteIn{
			"Issues/LUMI-50 x.md": iss("LUMI-50", "x", "task", "todo", L("[[Visão geral]]"), M{"rank": "Z"}),
		}), "project:none LUMI-5", []trow{r("LUMI-50", 0)}},
	}
	for _, c := range cases {
		rows, err := queryRows(c.Notes, c.Query, true)
		if err != nil {
			fail("tree %s: %v", c.Name, err)
			continue
		}
		var got []trow
		for _, row := range rows {
			t := trow{Key: row["key"].(string), Depth: row["depth"].(int)}
			t.Ghost, _ = row["ghost"].(bool)
			t.BrokenParent, _ = row["broken_parent"].(bool)
			t.Broken, _ = row["broken"].(bool)
			if ru, ok := row["rollup"].(ops.Rollup); ok {
				t.Rollup = &ru
			}
			got = append(got, t)
		}
		if !eq(got, c.Expect) {
			fail("tree %s:\n got  %v\n want %v", c.Name, norm(got), norm(c.Expect))
		}
	}
	return map[string]any{"version": 1, "today": "2026-12-08", "cases": cases}
}

// ---- registry.json -----------------------------------------------------------

func registryFile() any {
	st := ops.DefaultIssueStatuses
	type vs struct {
		Name   string            `json:"name"`
		List   []ops.IssueStatus `json:"list"`
		Expect bool              `json:"expect"`
	}
	mod := func(f func(l []ops.IssueStatus) []ops.IssueStatus) []ops.IssueStatus { return f(st()) }
	statuses := []vs{
		{"defaults", st(), true},
		{"the-default-need-not-be-in-backlog", mod(func(l []ops.IssueStatus) []ops.IssueStatus { l[0].Default, l[1].Default = false, true; return l }), true},
		{"several-share-a-category", append(st(), ops.IssueStatus{ID: "refinar", Name: "Refinar", Category: "backlog"}), true},
		{"empty", nil, false},
		{"one-entry", st()[:1], false},
		{"more-than-12", func() []ops.IssueStatus {
			l := st()
			for i := 0; i < 7; i++ {
				l = append(l, ops.IssueStatus{ID: "s" + itoa(i), Name: "S", Category: "todo"})
			}
			return l
		}(), false},
		{"duplicate-id", append(st(), ops.IssueStatus{ID: "todo", Name: "Outra", Category: "todo"}), false},
		{"uppercase-id", mod(func(l []ops.IssueStatus) []ops.IssueStatus { l[4].ID = "Done"; return l }), false},
		{"unknown-category", mod(func(l []ops.IssueStatus) []ops.IssueStatus { l[2].Category = "wip"; return l }), false},
		{"no-done-entry", mod(func(l []ops.IssueStatus) []ops.IssueStatus { return append(l[:4:4], l[5]) }), false},
		{"no-todo-entry", mod(func(l []ops.IssueStatus) []ops.IssueStatus { l[1].Category = "active"; return l }), false},
		{"two-defaults", mod(func(l []ops.IssueStatus) []ops.IssueStatus { l[1].Default = true; return l }), false},
		{"no-default", mod(func(l []ops.IssueStatus) []ops.IssueStatus { l[0].Default = false; return l }), false},
		{"empty-name", mod(func(l []ops.IssueStatus) []ops.IssueStatus { l[2].Name = ""; return l }), false},
		{"bad-tone", mod(func(l []ops.IssueStatus) []ops.IssueStatus { l[2].Tone = "Not A Tone"; return l }), false},
		{"good-tone-and-icon", mod(func(l []ops.IssueStatus) []ops.IssueStatus { l[2].Tone, l[2].Icon = "3", "◐"; return l }), true},
	}
	for _, c := range statuses {
		if got := ops.ValidateIssueStatuses(c.List) == ""; got != c.Expect {
			fail("registry.statuses %s: valid=%v want %v (%s)", c.Name, got, c.Expect, ops.ValidateIssueStatuses(c.List))
		}
	}
	ty := ops.DefaultIssueTypes
	type vt struct {
		Name   string          `json:"name"`
		List   []ops.IssueType `json:"list"`
		Expect bool            `json:"expect"`
	}
	types := []vt{
		{"defaults", ty(), true},
		{"one-type", []ops.IssueType{{ID: "task", Name: "Tarefa", Level: 0, Default: true}}, true},
		{"empty", nil, false},
		{"level-4", []ops.IssueType{{ID: "task", Name: "Tarefa", Level: 4, Default: true}}, false},
		{"negative-level", []ops.IssueType{{ID: "task", Name: "Tarefa", Level: -1, Default: true}}, false},
		{"duplicate-id", append(ty(), ops.IssueType{ID: "bug", Name: "Outro", Level: 2}), false},
		{"no-default", []ops.IssueType{{ID: "task", Name: "Tarefa", Level: 2}}, false},
		{"two-defaults", []ops.IssueType{{ID: "a", Name: "A", Level: 1, Default: true}, {ID: "b", Name: "B", Level: 2, Default: true}}, false},
		{"bad-id", []ops.IssueType{{ID: "Task!", Name: "Tarefa", Level: 2, Default: true}}, false},
	}
	for _, c := range types {
		if got := ops.ValidateIssueTypes(c.List) == ""; got != c.Expect {
			fail("registry.types %s: valid=%v want %v", c.Name, got, c.Expect)
		}
	}
	type read struct {
		Name     string            `json:"name"`
		Statuses []ops.IssueStatus `json:"statuses,omitempty"`
		Types    []ops.IssueType   `json:"types,omitempty"`
		Kind     string            `json:"kind"`
		Value    string            `json:"value"`
		Expect   map[string]any    `json:"expect"`
	}
	custom := append(st(), ops.IssueStatus{ID: "refinar", Name: "Refinar", Category: "backlog"})
	customTypes := []ops.IssueType{{ID: "story", Name: "História", Level: 1}, {ID: "task", Name: "Tarefa", Level: 2, Default: true}}
	reads := []read{
		{Name: "id", Kind: "status", Value: "doing", Expect: M{"id": "doing", "category": "active", "known": true}},
		{Name: "display-name-folded", Kind: "status", Value: "FAZENDO", Expect: M{"id": "doing", "category": "active", "known": true}},
		{Name: "accent-folded-name", Kind: "status", Value: "revisao", Expect: M{"id": "review", "category": "active", "known": true}},
		{Name: "unknown-reads-as-todo", Kind: "status", Value: "bloqueado", Expect: M{"category": "todo", "known": false}},
		{Name: "empty-reads-as-todo", Kind: "status", Value: "", Expect: M{"category": "todo", "known": false}},
		{Name: "custom-entry", Statuses: custom, Kind: "status", Value: "refinar", Expect: M{"id": "refinar", "category": "backlog", "known": true}},
		{Name: "canceled", Kind: "status", Value: "Cancelado", Expect: M{"id": "canceled", "category": "canceled", "known": true}},
		{Name: "type-level", Kind: "type", Value: "bug", Expect: M{"id": "bug", "level": 2, "known": true}},
		{Name: "type-by-folded-name", Kind: "type", Value: "épico", Expect: M{"id": "epic", "level": 0, "known": true}},
		{Name: "unknown-type-reads-with-the-default-level", Kind: "type", Value: "story", Expect: M{"level": 2, "known": false}},
		{Name: "custom-types", Types: customTypes, Kind: "type", Value: "história", Expect: M{"id": "story", "level": 1, "known": true}},
		{Name: "unknown-type-with-a-custom-default", Types: []ops.IssueType{{ID: "story", Name: "História", Level: 1, Default: true}}, Kind: "type", Value: "x", Expect: M{"level": 1, "known": false}},
	}
	for _, c := range reads {
		reg, msg := ops.NewIssueRegistry(c.Statuses, c.Types)
		if reg == nil {
			fail("registry.reads %s: %s", c.Name, msg)
			continue
		}
		got := M{}
		if c.Kind == "status" {
			cat, known := reg.Category(c.Value)
			got["category"], got["known"] = cat, known
			if s, ok := reg.Status(c.Value); ok {
				got["id"] = s.ID
			}
		} else {
			lv, known := reg.Level(c.Value)
			got["level"], got["known"] = lv, known
			if t, ok := reg.Type(c.Value); ok {
				got["id"] = t.ID
			}
		}
		if !eq(got, c.Expect) {
			fail("registry.reads %s: got %v want %v", c.Name, got, c.Expect)
		}
	}
	type inUse struct {
		Name    string         `json:"name"`
		Values  []string       `json:"values"`
		Removed []string       `json:"removed"`
		Expect  map[string]int `json:"expect"`
	}
	use := []inUse{
		{"counts-only-removed-ids", []string{"todo", "doing", "doing", "review", "bloqueado"}, []string{"doing", "review"}, map[string]int{"doing": 2, "review": 1}},
		{"nothing-removed", []string{"todo"}, []string{}, map[string]int{}},
		{"removed-but-unused", []string{"todo"}, []string{"review"}, map[string]int{}},
	}
	for _, c := range use {
		if got := ops.RegistryInUse(c.Values, c.Removed); !eq(got, c.Expect) {
			fail("registry.in_use %s: got %v want %v", c.Name, got, c.Expect)
		}
	}
	// the optional label (tag) registry, issues.labels (§4.3)
	type vl struct {
		Name   string           `json:"name"`
		List   []ops.IssueLabel `json:"list"`
		Expect bool             `json:"expect"`
	}
	many := func(n int) []ops.IssueLabel {
		var l []ops.IssueLabel
		for i := 0; i < n; i++ {
			l = append(l, ops.IssueLabel{ID: "l" + itoa(i)})
		}
		return l
	}
	labels := []vl{
		{"empty-is-valid", nil, true},
		{"ids-and-palette-colours", []ops.IssueLabel{{ID: "sync", Color: "blue"}, {ID: "spec", Color: "3"}, {ID: "refinação"}}, true},
		{"hex-is-refused", []ops.IssueLabel{{ID: "sync", Color: "#ff0000"}}, false},
		{"uppercase-colour-is-refused", []ops.IssueLabel{{ID: "sync", Color: "Blue"}}, false},
		{"duplicate-ignoring-case", []ops.IssueLabel{{ID: "Sync"}, {ID: "sync"}}, false},
		{"duplicate-ignoring-accents", []ops.IssueLabel{{ID: "refinação"}, {ID: "refinacao"}}, false},
		{"id-with-a-space", []ops.IssueLabel{{ID: "duas palavras"}}, false},
		{"id-with-a-comma", []ops.IssueLabel{{ID: "a,b"}}, false},
		{"id-with-a-hash", []ops.IssueLabel{{ID: "#a"}}, false},
		{"id-with-a-colon", []ops.IssueLabel{{ID: "a:b"}}, false},
		{"empty-id", []ops.IssueLabel{{ID: ""}}, false},
		{"id-over-32-characters", []ops.IssueLabel{{ID: "abcdefghijklmnopqrstuvwxyzabcdefg"}}, false},
	}
	// the 200-entry bound is checked here, not stored (400 entries would only bloat the file)
	if ops.ValidateIssueLabels(many(200)) != "" || ops.ValidateIssueLabels(many(201)) == "" {
		fail("registry.labels: the 200-entry bound")
	}
	for _, c := range labels {
		if got := ops.ValidateIssueLabels(c.List) == ""; got != c.Expect {
			fail("registry.labels %s: valid=%v want %v", c.Name, got, c.Expect)
		}
	}
	return map[string]any{"version": 1, "statuses": statuses, "types": types, "reads": reads, "in_use": use, "labels": labels}
}
