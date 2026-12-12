package vectors

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// vectorsRoot is the repo's vectors/ directory, relative to this package.
const vectorsRoot = "../../vectors"

// TestVectorsConform is the CI gate: every vector file in a managed family
// validates against its schema and passes the semantic checks.
func TestVectorsConform(t *testing.T) {
	r, err := Check(vectorsRoot)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range r.Problems {
		t.Error(p)
	}
	for _, want := range []string{"bookstatus", "canvas", "crdt", "home", "kanban", "keymap", "lfm", "motion", "projnav", "rest", "syncglyph", "vim"} {
		if !contains(r.Families, want) {
			t.Errorf("family %s has no family.json", want)
		}
	}
	if len(r.Unmanaged) > 0 {
		t.Errorf("families without family.json (not validated): %s", strings.Join(r.Unmanaged, ", "))
	}
	t.Logf("%d files in %d families", r.Files, len(r.Families))
}

// TestCRDTVectorSet pins the recovered protocol table plus the Phase 3
// additions, so a vector cannot disappear silently.
func TestCRDTVectorSet(t *testing.T) {
	entries, err := os.ReadDir(filepath.Join(vectorsRoot, "crdt"))
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, e := range entries {
		if m := vecFile.FindStringSubmatch(e.Name()); m != nil {
			got["V"+strings.TrimLeft(m[1], "0")+m[2]+m[3]] = true
		}
	}
	for _, id := range []string{"V1", "V2", "V3", "V4", "V5", "V6", "V6b", "V7", "V7b", "V8", "V9a", "V9b", "V10",
		"V11", "V12", "V13", "V14", "V15", "V16", "V17", "V17-ext", "V18", "V18b", "V18c"} {
		if !got[id] {
			t.Errorf("missing CRDT vector %s", id)
		}
	}
}

func TestPrefixSuffix(t *testing.T) {
	cases := []struct {
		a, b string
		want []Edit
	}{
		{"abc", "abc", nil},
		{"hello world", "hello brave world", []Edit{{Op: "insert", Index: 6, Text: "brave "}}},
		{"a😀b", "a😁b", []Edit{{Op: "delete", Index: 1, Length: 2}, {Op: "insert", Index: 1, Text: "😁"}}},
		{"😀x", "😁x", []Edit{{Op: "delete", Index: 0, Length: 2}, {Op: "insert", Index: 0, Text: "😁"}}},
	}
	for _, c := range cases {
		if got := PrefixSuffix(c.a, c.b); !reflect.DeepEqual(got, c.want) {
			t.Errorf("PrefixSuffix(%q,%q) = %+v, want %+v", c.a, c.b, got, c.want)
		}
	}
}

func TestApplyEditsRefusesLoneSurrogates(t *testing.T) {
	if _, err := ApplyEdits("a😀b", []Edit{{Op: "delete", Index: 1, Length: 1}}); err == nil {
		t.Error("deleting half a pair must fail")
	}
	if _, err := ApplyEdits("ab", []Edit{{Op: "delete", Index: 1, Length: 5}}); err == nil {
		t.Error("out of range delete must fail")
	}
	if got, err := ApplyEdits("hello", []Edit{{Op: "insert", Index: 5, Text: "!"}}); err != nil || got != "hello!" {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestSchemaSubset(t *testing.T) {
	s, err := CompileSchema([]byte(`{
		"type":"object","required":["a"],"additionalProperties":false,
		"properties":{
			"a":{"oneOf":[{"type":"integer","minimum":1},{"type":"string","pattern":"^x"}]},
			"b":{"type":"array","items":{"$ref":"#/$defs/e"},"maxItems":2,"uniqueItems":true},
			"c":{"type":"object","propertyNames":{"pattern":"^[A-Z]$"},"additionalProperties":{"type":"string"}},
			"d":{"enum":[null,"k"]}
		},
		"$defs":{"e":{"const":1}}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	ok := []string{`{"a":1}`, `{"a":"xy","b":[1],"c":{"A":"s"},"d":null}`}
	bad := map[string]string{
		`{}`:                     "missing required",
		`{"a":0}`:                "no oneOf",
		`{"a":"y"}`:              "no oneOf",
		`{"a":1,"z":1}`:          "unknown property",
		`{"a":1,"b":[2]}`:        "const",
		`{"a":1,"b":[1,1]}`:      "equal",
		`{"a":1,"b":[1,1,1]}`:    "items, want <=",
		`{"a":1,"c":{"ab":"s"}}`: "does not match",
		`{"a":1,"c":{"A":1}}`:    "type",
		`{"a":1,"d":"q"}`:        "enum",
	}
	for _, in := range ok {
		if errs, err := s.ValidateJSON([]byte(in)); err != nil || len(errs) > 0 {
			t.Errorf("%s: unexpected %v %v", in, errs, err)
		}
	}
	for in, want := range bad {
		errs, err := s.ValidateJSON([]byte(in))
		if err != nil {
			t.Fatal(err)
		}
		if len(errs) == 0 || !strings.Contains(strings.Join(errs, "|"), want) {
			t.Errorf("%s: want an error containing %q, got %v", in, want, errs)
		}
	}
}

func TestSchemaIfThenElse(t *testing.T) {
	s, err := CompileSchema([]byte(`{
		"if":{"properties":{"k":{"const":"n"}}},
		"then":{"required":["n"]},
		"else":{"required":["s"]}
	}`))
	if err != nil {
		t.Fatal(err)
	}
	for in, wantErr := range map[string]bool{`{"k":"n","n":1}`: false, `{"k":"n"}`: true, `{"k":"x","s":1}`: false, `{"k":"x"}`: true} {
		errs, err := s.ValidateJSON([]byte(in))
		if err != nil {
			t.Fatal(err)
		}
		if (len(errs) > 0) != wantErr {
			t.Errorf("%s: errors %v, want error=%v", in, errs, wantErr)
		}
	}
}

func TestLoadSchemaSiblingRef(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a.schema.json", `{"type":"object","properties":{"tree":{"$ref":"b.schema.json"}}}`)
	write("b.schema.json", `{"$ref":"#/$defs/n","$defs":{"n":{"type":"object","required":["t"],"properties":{"c":{"type":"array","items":{"$ref":"b.schema.json"}}}}}}`)
	s, err := LoadSchema(filepath.Join(dir, "a.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	if errs, _ := s.ValidateJSON([]byte(`{"tree":{"t":1,"c":[{"t":2}]}}`)); len(errs) > 0 {
		t.Errorf("unexpected %v", errs)
	}
	if errs, _ := s.ValidateJSON([]byte(`{"tree":{"t":1,"c":[{}]}}`)); len(errs) == 0 {
		t.Error("nested missing t accepted")
	}
	if _, err := CompileSchema([]byte(`{"$ref":"b.schema.json"}`)); err == nil {
		t.Error("CompileSchema accepted a sibling ref without a directory")
	}
	write("c.schema.json", `{"$ref":"missing.schema.json"}`)
	if _, err := LoadSchema(filepath.Join(dir, "c.schema.json")); err == nil {
		t.Error("missing sibling schema loaded")
	}
}

func TestSchemaRejectsUnsupportedKeywords(t *testing.T) {
	for _, s := range []string{`{"format":"date"}`, `{"$ref":"other.json"}`, `{"$ref":"../x.schema.json"}`, `{"$ref":"#/$defs/missing"}`, `{"type":"strng"}`, `{"if":{}}`, `{"then":{}}`} {
		if _, err := CompileSchema([]byte(s)); err == nil {
			t.Errorf("%s compiled; want an error", s)
		}
	}
}

func TestDecodeRejectsDuplicateKeysAndTrailingData(t *testing.T) {
	for _, s := range []string{`{"a":1,"a":2}`, `{"x":{"b":1,"b":1}}`, `{} {}`, `[{"k":1,"k":2}]`} {
		if _, err := decodeJSON([]byte(s)); err == nil {
			t.Errorf("%s decoded; want an error", s)
		}
	}
}

// TestCheckCatchesBrokenVectors runs Check on a scratch tree with known
// defects, so the semantic checks are proven to fire.
func TestCheckCatchesBrokenVectors(t *testing.T) {
	root := t.TempDir()
	copyFile := func(src, dst string) {
		b, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write := func(p, s string) {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	crdt := filepath.Join(root, "crdt")
	copyFile(filepath.Join(vectorsRoot, "crdt", "family.json"), filepath.Join(crdt, "family.json"))
	copyFile(filepath.Join(vectorsRoot, "crdt", "vector.schema.json"), filepath.Join(crdt, "vector.schema.json"))
	copyFile(filepath.Join(vectorsRoot, "crdt", "textdiff.schema.json"), filepath.Join(crdt, "textdiff.schema.json"))
	write(filepath.Join(crdt, "textdiff.cases.json"), `{"source":"x","cases":[{"name":"wrong","from":"ab","to":"abc","edits":[{"op":"insert","index":1,"text":"c"}]}]}`)
	write(filepath.Join(crdt, "v03-x.json"), `{"id":"V4","title":"t","spec":"s","level":"crdt","setup":{"seed":"hello"},
		"steps":[{"op":"insert","peer":"Q","index":0,"text":"x"},
		         {"op":"set_text","peer":"S","text":"hello!","before":"hello","expect_edits":[{"op":"insert","index":4,"text":"!"}]}],
		"expect":{"text":{"Z":"x"}}}`)
	write(filepath.Join(crdt, "stray.txt"), "x")
	r, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	all := strings.Join(r.Problems, "\n")
	for _, want := range []string{
		"file name encodes id V3",
		`peer "Q" is not defined`,
		"prefix/suffix gives",
		"do not produce the step's text",
		`expect.text: peer "Z"`,
		"reference gives",
		"stray.txt: not covered",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("Check did not report %q; got:\n%s", want, all)
		}
	}
}
