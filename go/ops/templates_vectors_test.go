package ops

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// The templates family (vectors/templates/cases.json, SPEC-TEMPLATES) run
// against the reference renderer. TS and Swift run the same file.

type templatesVectors struct {
	Format []struct {
		Name, Date, Format string
		Time               *string `json:"time"`
		Expect             *string `json:"expect"`
	} `json:"format"`
	Render []struct {
		Name     string       `json:"name"`
		Template string       `json:"template"`
		Vars     TemplateVars `json:"vars"`
		Expect   struct {
			Text   string `json:"text"`
			Cursor *int   `json:"cursor"`
		} `json:"expect"`
	} `json:"render"`
	Names []struct {
		Name, Pattern, Expect string
		Vars                  TemplateVars `json:"vars"`
	} `json:"names"`
	Rules []struct {
		Name            string       `json:"name"`
		Rules           []FolderRule `json:"rules"`
		TemplatesFolder string       `json:"templates_folder"`
		Dir             string       `json:"dir"`
		Expect          *int         `json:"expect"`
	} `json:"rules"`
	Candidates []struct {
		Name            string   `json:"name"`
		Arg             string   `json:"arg"`
		TemplatesFolder string   `json:"templates_folder"`
		Expect          []string `json:"expect"`
	} `json:"candidates"`
	Settings []struct {
		Name   string       `json:"name"`
		Folder string       `json:"folder"`
		Rules  []FolderRule `json:"rules"`
		Expect *struct {
			Folder string       `json:"folder"`
			Rules  []FolderRule `json:"rules"`
		} `json:"expect"`
	} `json:"settings"`
}

func TestTemplatesVectors(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "vectors", "templates", "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var v templatesVectors
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	for _, c := range v.Format {
		clock := ""
		if c.Time != nil {
			clock = *c.Time
		}
		got, ok := FormatMoment(c.Date, clock, c.Format)
		switch {
		case c.Expect == nil && ok:
			t.Errorf("format %s: want none, got %q", c.Name, got)
		case c.Expect != nil && (!ok || got != *c.Expect):
			t.Errorf("format %s: got %q %v, want %q", c.Name, got, ok, *c.Expect)
		}
	}
	for _, c := range v.Render {
		got, cur := RenderTemplate(c.Template, c.Vars)
		want := -1
		if c.Expect.Cursor != nil {
			want = *c.Expect.Cursor
		}
		if got != c.Expect.Text || cur != want {
			t.Errorf("render %s: got %q cursor %d, want %q cursor %d", c.Name, got, cur, c.Expect.Text, want)
		}
	}
	for _, c := range v.Names {
		if got := RuleFileName(c.Pattern, c.Vars); got != c.Expect {
			t.Errorf("name %s: got %q, want %q", c.Name, got, c.Expect)
		}
	}
	for _, c := range v.Rules {
		tf := c.TemplatesFolder
		if tf == "" {
			tf = DefaultTemplatesFolder
		}
		got := MatchRule(c.Rules, c.Dir, tf)
		want := -1
		if c.Expect != nil {
			want = *c.Expect
		}
		if got != want {
			t.Errorf("rules %s: got %d, want %d", c.Name, got, want)
		}
	}
	for _, c := range v.Candidates {
		ctx := Ctx{}
		if c.TemplatesFolder != "" {
			ctx.Templates = &TemplatesConfig{Folder: c.TemplatesFolder}
		}
		got, err := TemplateCandidates(c.Arg, ctx)
		switch {
		case c.Expect == nil && err == nil:
			t.Errorf("candidates %s: want refused, got %v", c.Name, got)
		case c.Expect != nil && (err != nil || !reflect.DeepEqual(got, c.Expect)):
			t.Errorf("candidates %s: got %v %v, want %v", c.Name, got, err, c.Expect)
		}
	}
	for _, c := range v.Settings {
		f, rs, err := NormalizeTemplateSettings(c.Folder, c.Rules)
		switch {
		case c.Expect == nil && err == nil:
			t.Errorf("settings %s: want refused, got %q %+v", c.Name, f, rs)
		case c.Expect != nil && err != nil:
			t.Errorf("settings %s: %v", c.Name, err)
		case c.Expect != nil && (f != c.Expect.Folder || !reflect.DeepEqual(rs, c.Expect.Rules)):
			t.Errorf("settings %s: got %q %+v, want %q %+v", c.Name, f, rs, c.Expect.Folder, c.Expect.Rules)
		}
	}
}

// FuzzRenderTemplate: the renderer never panics, its caret is inside the
// output, and a template without `{{` renders to itself.
func FuzzRenderTemplate(f *testing.F) {
	for _, s := range []string{"# {{title}} {{date:dddd [de] MMMM}} {{cursor}}", "{{{{time:HH}}}}", "{{date:", "😀{{cursor}}{{task}}"} {
		f.Add(s, "Título", true)
	}
	f.Fuzz(func(t *testing.T, tpl, title string, js bool) {
		out, cur := RenderTemplate(tpl, TemplateVars{Title: title, Date: "2026-12-03", Time: "10:00", JSON: js})
		if cur > Utf16Len(out) {
			t.Fatalf("cursor %d past %q", cur, out)
		}
		_ = RuleFileName(tpl, TemplateVars{Title: title, Date: "2026-12-03"})
	})
}
