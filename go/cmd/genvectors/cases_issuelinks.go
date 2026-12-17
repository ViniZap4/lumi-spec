package main

// SPEC-PROJECTS §3.4 (registry 1.12.0, LUMI-345): issue.link.add and
// issue.link.remove over the issue frontmatter key `links`.

import "github.com/ViniZap4/lumi-spec/go/ops"

var ilIssue = L(
	"---",
	"lumi: issue",
	"title: Exportar PDF",
	"status: doing",
	"---",
	"",
	"# Exportar PDF",
	"")

var ilIssuePR = L(
	"---",
	"lumi: issue",
	"title: Exportar PDF",
	"status: doing",
	"links:",
	`  - "https://forge.example/acme/app/pull/12"`,
	"---",
	"",
	"# Exportar PDF",
	"")

var ilIssueTwo = L(
	"---",
	"lumi: issue",
	"title: Exportar PDF",
	"links:",
	`  - "https://forge.example/acme/app/pull/12"`,
	`  - "[Build log](https://ci.example/runs/981)"`,
	"status: doing",
	"---",
	"",
	"# Exportar PDF",
	"")

var ilInline = ops.Ctx{Kind: "markdown", Frontmatter: "inline"}

func ilExternal(links ...any) ops.Ctx {
	m := map[string]any{"lumi": "issue", "title": "Exportar PDF"}
	if len(links) > 0 {
		m["links"] = links
	}
	return ops.Ctx{Kind: "markdown", Meta: m}
}

func init() {
	inl := []string{"inline"}
	register("issue-links", []C{
		// adds
		{Name: "issue.link.add/pr-inline", Op: "issue.link.add", Ctx: ilInline, Tags: inl,
			Args: `{"url":"https://forge.example/acme/app/pull/12"}`, In: ilIssue, Out: ilIssuePR},
		{Name: "issue.link.add/titled-appends", Op: "issue.link.add", Ctx: ilInline, Tags: inl,
			Args: `{"url":"https://ci.example/runs/981","title":"  Build log "}`,
			In:   L("---", "lumi: issue", "title: Exportar PDF", "links:", `  - "https://forge.example/acme/app/pull/12"`, "status: doing", "---", "", "# Exportar PDF", ""),
			Out:  ilIssueTwo},
		{Name: "issue.link.add/commit-external", Op: "issue.link.add", Ctx: ilExternal(),
			Args: `{"url":"https://forge.example/acme/app/commit/0123456789ABCDEF0123456789abcdef01234567"}`,
			In:   "# Exportar PDF\n", Out: "# Exportar PDF\n"},
		{Name: "issue.link.add/merge-request-subgroup", Op: "issue.link.add", Ctx: ilExternal("https://forge.example/acme/app/pull/12"),
			Args: `{"url":"https://git.example/grp/sub/app/-/merge_requests/7"}`,
			In:   "# Exportar PDF\n", Out: "# Exportar PDF\n"},
		{Name: "issue.link.add/repo-clone-url", Op: "issue.link.add", Ctx: ilExternal(),
			Args: `{"url":"https://git.example/grp/app.git"}`,
			In:   "# Exportar PDF\n", Out: "# Exportar PDF\n"},
		{Name: "issue.link.add/any-url-canonical", Op: "issue.link.add", Ctx: ilExternal(),
			Args: `{"url":"HTTPS://Docs.Example:443?topic=export#pdf"}`,
			In:   "# Exportar PDF\n", Out: "# Exportar PDF\n"},
		{Name: "issue.link.add/duplicate-is-noop", Op: "issue.link.add", Ctx: ilInline, Tags: inl,
			Args: `{"url":"HTTPS://Forge.Example:443/acme/app/pull/12"}`, In: ilIssuePR, Out: ilIssuePR},
		{Name: "issue.link.add/retitle", Op: "issue.link.add", Ctx: ilInline, Tags: inl,
			Args: `{"url":"https://forge.example/acme/app/pull/12","title":"Fix [export] (PDF)"}`,
			In:   ilIssuePR,
			Out:  L("---", "lumi: issue", "title: Exportar PDF", "status: doing", "links:", `  - "[Fix \\[export\\] (PDF)](https://forge.example/acme/app/pull/12)"`, "---", "", "# Exportar PDF", "")},
		{Name: "issue.link.add/lone-string-becomes-list", Op: "issue.link.add", Ctx: ilInline, Tags: inl,
			Args: `{"url":"https://ci.example/runs/981","title":"Build log"}`,
			In:   L("---", "lumi: issue", "title: Exportar PDF", "links: https://forge.example/acme/app/pull/12", "---", "", "# Exportar PDF", ""),
			Out:  L("---", "lumi: issue", "title: Exportar PDF", "links:", `  - "https://forge.example/acme/app/pull/12"`, `  - "[Build log](https://ci.example/runs/981)"`, "---", "", "# Exportar PDF", "")},
		// refusals
		{Name: "issue.link.add/refuses-http", Op: "issue.link.add", Ctx: ilExternal(), Args: `{"url":"http://forge.example/acme/app/pull/12"}`, In: "x\n", Err: ops.ErrInvalidArgs},
		{Name: "issue.link.add/refuses-javascript", Op: "issue.link.add", Ctx: ilExternal(), Args: `{"url":"javascript:alert(1)"}`, In: "x\n", Err: ops.ErrInvalidArgs},
		{Name: "issue.link.add/refuses-userinfo", Op: "issue.link.add", Ctx: ilExternal(), Args: `{"url":"https://bot:hunter2@forge.example/acme/app"}`, In: "x\n", Err: ops.ErrInvalidArgs},
		{Name: "issue.link.add/refuses-token-param", Op: "issue.link.add", Ctx: ilExternal(), Args: `{"url":"https://forge.example/acme/app/pull/12?private_token=abc123"}`, In: "x\n", Err: ops.ErrInvalidArgs},
		{Name: "issue.link.add/refuses-space", Op: "issue.link.add", Ctx: ilExternal(), Args: `{"url":"https://forge.example/acme/my app"}`, In: "x\n", Err: ops.ErrInvalidArgs},
		{Name: "issue.link.add/refuses-control-title", Op: "issue.link.add", Ctx: ilExternal(), Args: `{"url":"https://ci.example/runs/981","title":"a\nb"}`, In: "x\n", Err: ops.ErrInvalidArgs},
		{Name: "issue.link.add/refuses-non-issue", Op: "issue.link.add", Ctx: ops.Ctx{Kind: "markdown", Meta: map[string]any{"title": "Nota"}},
			Args: `{"url":"https://forge.example/acme/app/pull/12"}`, In: "x\n", Err: ops.ErrInvalidArgs},
		{Name: "note.meta.set/refuses-issue-links", Op: "note.meta.set", Ctx: ilExternal(),
			Args: `{"set":{"links":["javascript:alert(1)"]}}`, In: "x\n", Err: ops.ErrInvalidArgs},
		{Name: "note.meta.set/unsets-issue-links", Op: "note.meta.set", Ctx: ilExternal("https://ci.example/runs/981"),
			Args: `{"unset":["links"]}`, In: "x\n", Out: "x\n"},
		// removes
		{Name: "issue.link.remove/inverse-of-add", Op: "issue.link.remove", Ctx: ilInline, Tags: inl,
			Args: `{"url":"https://forge.example/acme/app/pull/12"}`, In: ilIssuePR, Out: ilIssue},
		{Name: "issue.link.remove/by-equivalent-form", Op: "issue.link.remove", Ctx: ilInline, Tags: inl,
			Args: `{"url":"https://FORGE.example/acme/app/pull/12"}`, In: ilIssueTwo,
			Out: L("---", "lumi: issue", "title: Exportar PDF", "links:", `  - "[Build log](https://ci.example/runs/981)"`, "status: doing", "---", "", "# Exportar PDF", "")},
		{Name: "issue.link.remove/missing-is-noop", Op: "issue.link.remove", Ctx: ilInline, Tags: inl,
			Args: `{"url":"https://forge.example/acme/app/pull/13"}`, In: ilIssuePR, Out: ilIssuePR},
		{Name: "issue.link.remove/invalid-item-by-exact-url", Op: "issue.link.remove", Ctx: ilExternal("http://old.example/x", "https://forge.example/acme/app/pull/12"),
			Args: `{"url":"http://old.example/x"}`, In: "# Exportar PDF\n", Out: "# Exportar PDF\n"},
		{Name: "issue.link.remove/last-unsets-external", Op: "issue.link.remove", Ctx: ilExternal("[Build log](https://ci.example/runs/981)"),
			Args: `{"url":"https://ci.example/runs/981"}`, In: "# Exportar PDF\n", Out: "# Exportar PDF\n"},
	})
}
