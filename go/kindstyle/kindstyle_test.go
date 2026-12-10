package kindstyle

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"testing"
)

const vdir = "../../vectors/kindstyle"

func load(t *testing.T, name string, v any) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(vdir, name))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

// same compares two values through their JSON form (omitempty normalises).
func same(t *testing.T, name string, got, want any) {
	t.Helper()
	g, _ := json.Marshal(got)
	w, _ := json.Marshal(want)
	var gv, wv any
	_ = json.Unmarshal(g, &gv)
	_ = json.Unmarshal(w, &wv)
	if !reflect.DeepEqual(gv, wv) {
		t.Errorf("%s:\n got  %s\n want %s", name, g, w)
	}
}

func TestResolveCases(t *testing.T) {
	var f struct {
		Cases []struct {
			Name   string `json:"name"`
			Item   Item   `json:"item"`
			Book   Book   `json:"book"`
			Expect Result `json:"expect"`
		} `json:"cases"`
	}
	load(t, "resolve.cases.json", &f)
	for _, c := range f.Cases {
		same(t, c.Name, KindOf(c.Item, c.Book), c.Expect)
	}
	t.Logf("%d resolve cases", len(f.Cases))
}

func TestToneCases(t *testing.T) {
	var f struct {
		Issue []struct {
			Name     string      `json:"name"`
			Type     string      `json:"type"`
			Registry []IssueType `json:"registry"`
			Expect   Style       `json:"expect"`
		} `json:"issue"`
		Folder []struct {
			Name    string        `json:"name"`
			Path    string        `json:"path"`
			Folders []FolderEntry `json:"folders"`
			Expect  Style         `json:"expect"`
		} `json:"folder"`
		Validate []struct {
			Name    string           `json:"name"`
			Folders []map[string]any `json:"folders"`
			OK      bool             `json:"ok"`
			Error   string           `json:"error"`
		} `json:"validate_folders"`
		Rewrite []struct {
			Name    string        `json:"name"`
			Folders []FolderEntry `json:"folders"`
			From    string        `json:"from"`
			To      *string       `json:"to"`
			Expect  []FolderEntry `json:"expect"`
		} `json:"rewrite"`
	}
	load(t, "tone.cases.json", &f)
	for _, c := range f.Issue {
		same(t, "issue/"+c.Name, IssueStyle(c.Type, c.Registry), c.Expect)
	}
	for _, c := range f.Folder {
		same(t, "folder/"+c.Name, FolderStyle(c.Path, c.Folders), c.Expect)
	}
	for _, c := range f.Validate {
		msg := ValidateFolderStyles(c.Folders)
		if (msg == "") != c.OK {
			t.Errorf("validate/%s: got %q, want ok=%v", c.Name, msg, c.OK)
		} else if !c.OK && msg != c.Error {
			t.Logf("validate/%s: message %q differs from the informative %q", c.Name, msg, c.Error)
		}
	}
	for _, c := range f.Rewrite {
		same(t, "rewrite/"+c.Name, RewriteFolderStyles(c.Folders, c.From, c.To), c.Expect)
	}
	t.Logf("%d issue, %d folder, %d validate, %d rewrite cases", len(f.Issue), len(f.Folder), len(f.Validate), len(f.Rewrite))
}

func TestLinkIconCases(t *testing.T) {
	var f struct {
		Book  Book `json:"book"`
		Cases []struct {
			Name       string      `json:"name"`
			From       string      `json:"from"`
			Link       Link        `json:"link"`
			Resolution *Resolution `json:"resolution"`
			Settings   *struct {
				LinkKindIcons *bool `json:"link_kind_icons"`
				KindTones     *bool `json:"kind_tones"`
			} `json:"settings"`
			Expect *LinkResult `json:"expect"`
		} `json:"cases"`
	}
	load(t, "linkicon.cases.json", &f)
	var raw struct {
		Book struct {
			Files []Item `json:"files"`
		} `json:"book"`
	}
	load(t, "linkicon.cases.json", &raw)
	for _, c := range f.Cases {
		s := DefaultSettings()
		if c.Settings != nil {
			if c.Settings.LinkKindIcons != nil {
				s.LinkKindIcons = *c.Settings.LinkKindIcons
			}
			if c.Settings.KindTones != nil {
				s.KindTones = *c.Settings.KindTones
			}
		}
		got := LinkIcon(c.From, c.Link, c.Resolution, raw.Book.Files, f.Book, s)
		same(t, "linkicon/"+c.Name, got, c.Expect)
	}
	t.Logf("%d linkicon cases", len(f.Cases))
}

func TestTonesJSON(t *testing.T) {
	var f struct {
		Grammar string `json:"grammar"`
		Tones   []struct {
			Tone string `json:"tone"`
		} `json:"tones"`
		Strong struct {
			AppliesTo []string `json:"applies_to"`
		} `json:"strong"`
		Palette struct {
			Tokens []string `json:"tokens"`
		} `json:"palette"`
		Validate []struct {
			V  string `json:"v"`
			OK bool   `json:"ok"`
		} `json:"validate"`
	}
	load(t, "tones.json", &f)
	if f.Grammar != ToneGrammar {
		t.Errorf("grammar differs:\n json %s\n go   %s", f.Grammar, ToneGrammar)
	}
	for _, c := range f.Validate {
		if ValidTone(c.V) != c.OK {
			t.Errorf("ValidTone(%q) = %v, want %v", c.V, !c.OK, c.OK)
		}
	}
	// Every name the vocabulary lists is a tone, with and without -strong.
	for _, tn := range f.Tones {
		if !ValidTone(tn.Tone) {
			t.Errorf("tone %q not accepted", tn.Tone)
		}
	}
	for _, tn := range f.Strong.AppliesTo {
		if !ValidTone(tn + "-strong") {
			t.Errorf("%s-strong not accepted", tn)
		}
	}
	for _, p := range f.Palette.Tokens {
		if !ValidTone(p) {
			t.Errorf("palette %s not accepted", p)
		}
	}
}

func TestKindsJSON(t *testing.T) {
	var f struct {
		NoteExtensions []string `json:"note_extensions"`
		Kinds          []struct {
			Kind, Icon, Tone string
		} `json:"kinds"`
		IssueTypes []struct {
			ID       string `json:"id"`
			Icon     string `json:"icon"`
			Tone     string `json:"tone"`
			Registry string `json:"registry"`
		} `json:"issue_types"`
		NewIcons []struct {
			ID string `json:"id"`
		} `json:"new_icons"`
		FolderIcons []struct {
			ID string `json:"id"`
		} `json:"folder_icons"`
	}
	load(t, "kinds.json", &f)

	// kind rows: the Go table and the JSON table are the same set (issues
	// are §5 and not a row).
	got := map[string][2]string{}
	for _, r := range Kinds {
		got[r.Kind] = [2]string{r.Icon, r.Tone}
	}
	want := map[string][2]string{}
	for _, r := range f.Kinds {
		want[r.Kind] = [2]string{r.Icon, r.Tone}
		if !ValidTone(r.Tone) {
			t.Errorf("kind %s: invalid tone %q", r.Kind, r.Tone)
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("kind table differs:\n go   %v\n json %v", got, want)
	}

	// note extensions
	a, b := append([]string{}, NoteExtensions...), append([]string{}, f.NoteExtensions...)
	sort.Strings(a)
	sort.Strings(b)
	if !reflect.DeepEqual(a, b) {
		t.Errorf("note extensions: %v vs %v", a, b)
	}

	// issue defaults: every registry row matches issueDefaults; hotfix/test/
	// docs are presets, teste an alias, the five defaults are `default`.
	for _, it := range f.IssueTypes {
		d, ok := issueDefaults[it.ID]
		if !ok || d.Icon != it.Icon || d.Tone != it.Tone {
			t.Errorf("issue default %s: go %v, json %s/%s", it.ID, d, it.Icon, it.Tone)
		}
		if !ValidTone(it.Tone) {
			t.Errorf("issue default %s: invalid tone", it.ID)
		}
	}
	if len(f.IssueTypes) != len(issueDefaults) {
		t.Errorf("issue defaults: %d in json, %d in go", len(f.IssueTypes), len(issueDefaults))
	}

	// icon registries
	ids := func(n int, get func(i int) string) []string {
		var o []string
		for i := 0; i < n; i++ {
			o = append(o, get(i))
		}
		sort.Strings(o)
		return o
	}
	fi := ids(len(f.FolderIcons), func(i int) string { return f.FolderIcons[i].ID })
	gi := append([]string{}, FolderIcons...)
	sort.Strings(gi)
	if !reflect.DeepEqual(fi, gi) {
		t.Errorf("folder icons: %v vs %v", fi, gi)
	}
	for _, n := range f.NewIcons {
		if !contains(IssueIcons, n.ID) {
			t.Errorf("new icon %s missing from IssueIcons", n.ID)
		}
	}

	// icons.json: every other icon id referenced exists there; attachment
	// extension table equals the Go one.
	var ic struct {
		Icons []struct {
			ID string `json:"id"`
		} `json:"icons"`
		Ext map[string][]string `json:"attachment_extensions"`
	}
	b2, err := os.ReadFile("../../vectors/icons/icons.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b2, &ic); err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, i := range ic.Icons {
		have[i.ID] = true
	}
	for _, n := range f.NewIcons {
		have[n.ID] = true
	}
	for _, r := range f.Kinds {
		if !have[r.Icon] {
			t.Errorf("kind %s: icon %s not in icons.json or new_icons", r.Kind, r.Icon)
		}
	}
	if !reflect.DeepEqual(ic.Ext, AttachmentExtensions) {
		t.Errorf("attachment extensions differ from icons.json")
	}
}

func TestToneGrammarSource(t *testing.T) {
	if _, err := regexp.Compile(ToneGrammar); err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{"danger\n", "ink-strong", "#ff0000", "red", "", "7"} {
		if ValidTone(v) {
			t.Errorf("%q must not be a tone", v)
		}
	}
}
