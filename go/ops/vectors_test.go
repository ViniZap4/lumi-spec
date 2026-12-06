package ops

// The conformance runner (SPEC-OPS §8). TS and Swift runners do the same
// over the same files; concurrency pairs there merge through real Yjs docs.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

type vecFile struct {
	Family  string            `json:"family"`
	Vectors []json.RawMessage `json:"vectors"`
}

type vector struct {
	Name  string            `json:"name"`
	Kind  string            `json:"kind"`
	Op    string            `json:"op"`
	Args  json.RawMessage   `json:"args"`
	Ctx   Ctx               `json:"ctx"`
	Tags  []string          `json:"tags"`
	Input string            `json:"input"`
	Note  string            `json:"note"`
	Notes map[string]NoteIn `json:"notes"`
	Paths []string          `json:"paths"`
	A, B  struct {
		Op   string          `json:"op"`
		Args json.RawMessage `json:"args"`
	}
	Expect map[string]json.RawMessage `json:"expect"`
}

func loadVectors(t testing.TB) map[string][]vector {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(specRoot, "vectors", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]vector{}
	for _, f := range files {
		if strings.HasSuffix(f, ".schema.json") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var vf vecFile
		if err := json.Unmarshal(b, &vf); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, raw := range vf.Vectors {
			var v vector
			dec := json.NewDecoder(strings.NewReader(string(raw)))
			if err := dec.Decode(&v); err != nil {
				t.Fatalf("%s: %v", f, err)
			}
			out[vf.Family] = append(out[vf.Family], v)
		}
	}
	return out
}

func jsonEq(t *testing.T, what string, got any, want json.RawMessage) {
	t.Helper()
	var g, w any
	b, _ := json.Marshal(got)
	_ = json.Unmarshal(b, &g)
	if len(want) == 0 {
		want = json.RawMessage("null")
	}
	if err := json.Unmarshal(want, &w); err != nil {
		t.Fatalf("%s: bad expectation: %v", what, err)
	}
	if !reflect.DeepEqual(g, w) {
		t.Errorf("%s:\n got  %s\n want %s", what, b, want)
	}
}

func TestVectors(t *testing.T) {
	all := loadVectors(t)
	total, conc, nonBMP := 0, 0, 0
	covered := map[string]bool{}
	for fam, vs := range all {
		for _, v := range vs {
			v := v
			total++
			for _, tg := range v.Tags {
				if tg == "non-bmp" {
					nonBMP++
				}
			}
			t.Run(fam+"/"+v.Name, func(t *testing.T) {
				switch {
				case v.Kind == "concurrent":
					conc++
					covered[v.A.Op], covered[v.B.Op] = true, true
					runConcurrent(t, v)
				case IsMulti(v.Op):
					covered[v.Op] = true
					runMulti(t, v)
				default:
					covered[v.Op] = true
					runSingle(t, v)
				}
			})
		}
	}
	if total < 120 || conc < 10 || nonBMP < 5 {
		t.Errorf("vector floor not met: %d vectors (≥120), %d concurrency pairs (≥10), %d non-BMP (≥5)", total, conc, nonBMP)
	}
	for op := range projects2Covered(t) {
		covered[op] = true
	}
	single, multi := Planners()
	for _, n := range append(single, multi...) {
		if !covered[n] {
			t.Errorf("op %s has no vector", n)
		}
	}
}

func runSingle(t *testing.T, v vector) {
	out, err := Run(v.Op, v.Input, v.Args, v.Ctx)
	if raw, ok := v.Expect["error"]; ok {
		var e struct {
			Code     string `json:"code"`
			HasFresh bool   `json:"has_fresh"`
		}
		_ = json.Unmarshal(raw, &e)
		if err == nil || err.Code != e.Code {
			t.Fatalf("want error %s, got %v", e.Code, err)
		}
		if e.HasFresh {
			if _, ok := err.Details["fresh"]; !ok {
				t.Errorf("error lacks details.fresh")
			}
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	jsonEq(t, "edits", out.Edits, v.Expect["edits"])
	jsonEq(t, "inverse", out.Inverse, v.Expect["inverse"])
	if r, ok := v.Expect["result"]; ok {
		jsonEq(t, "result", out.Result, r)
	}
	if m, ok := v.Expect["meta"]; ok {
		jsonEq(t, "meta", out.Meta, m)
		jsonEq(t, "meta_inverse", out.MetaInverse, v.Expect["meta_inverse"])
	} else if out.Meta != nil {
		t.Errorf("unexpected meta %+v", out.Meta)
	}
	var want string
	_ = json.Unmarshal(v.Expect["output"], &want)
	got, aerr := ApplyWire(v.Input, out.Edits)
	if aerr != nil || got != want {
		t.Fatalf("output %q (err %v), want %q", got, aerr, want)
	}
	back, aerr := ApplyWire(got, out.Inverse)
	if aerr != nil || back != v.Input {
		t.Fatalf("inverse does not restore the input")
	}
}

func runMulti(t *testing.T, v vector) {
	out, err := RunMulti(v.Op, MultiIn{Notes: v.Notes, Paths: v.Paths}, v.Args, v.Ctx)
	if raw, ok := v.Expect["error"]; ok {
		var e struct {
			Code     string `json:"code"`
			HasFresh bool   `json:"has_fresh"`
		}
		_ = json.Unmarshal(raw, &e)
		if err == nil || err.Code != e.Code {
			t.Fatalf("want error %s, got %v", e.Code, err)
		}
		if e.HasFresh {
			if _, ok := err.Details["fresh"]; !ok {
				t.Errorf("error lacks details.fresh")
			}
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	jsonEq(t, "steps", out.Steps, v.Expect["steps"])
	jsonEq(t, "result", out.Result, v.Expect["result"])
	var outs map[string]string
	_ = json.Unmarshal(v.Expect["outputs"], &outs)
	texts := map[string]string{}
	for p, n := range v.Notes {
		texts[p] = n.Text
	}
	for i, s := range out.Steps {
		cur := texts[s.Note]
		if s.Create {
			cur = ""
		}
		next, err := ApplyWire(cur, s.Edits)
		if err != nil {
			t.Fatal(err)
		}
		if back, _ := ApplyWire(next, s.Inverse); back != cur {
			t.Errorf("step %d (%s): inverse does not restore", i, s.Note)
		}
		key := s.Note
		if s.MoveTo != "" {
			// note.move: the file is renamed; its text continues at the new path.
			delete(texts, s.Note)
			key = s.MoveTo
		}
		texts[key] = next
		if outs[key] != next {
			t.Errorf("step %d (%s): output %q, want %q", i, key, next, outs[key])
		}
	}
	// insert-before-delete: a step that only deletes never precedes one that inserts card text.
	lastInsert, firstDelete := -1, len(out.Steps)
	for i, s := range out.Steps {
		ins, del := false, false
		for _, e := range s.Edits {
			if e.Insert != "" {
				ins = true
			}
			if e.To > e.From && e.Insert == "" {
				del = true
			}
		}
		if ins {
			lastInsert = i
		}
		if del && !ins && i < firstDelete {
			firstDelete = i
		}
	}
	if firstDelete < lastInsert {
		t.Errorf("a delete-only step (%d) runs before an insert step (%d)", firstDelete, lastInsert)
	}
}

func runConcurrent(t *testing.T, v vector) {
	oa, err := RunOnNote(v.A.Op, v.Input, v.A.Args, v.Ctx, v.Notes, v.Note)
	if err != nil {
		t.Fatalf("a: %v", err)
	}
	ob, err := RunOnNote(v.B.Op, v.Input, v.B.Args, v.Ctx, v.Notes, v.Note)
	if err != nil {
		t.Fatalf("b: %v", err)
	}
	jsonEq(t, "a_edits", oa.Edits, v.Expect["a_edits"])
	jsonEq(t, "b_edits", ob.Edits, v.Expect["b_edits"])
	merged, merr := MergeConcurrent(v.Input, oa.Edits, ob.Edits)
	if merr != nil {
		t.Fatal(merr)
	}
	var want string
	_ = json.Unmarshal(v.Expect["merged"], &want)
	if merged != want {
		t.Fatalf("merged %q, want %q", merged, want)
	}
	var check map[string]json.RawMessage
	_ = json.Unmarshal(v.Expect["check"], &check)
	switch {
	case check["board"] != nil:
		out, err := Run("board.read", merged, nil, Ctx{Kind: "board"})
		if err != nil {
			t.Fatal(err)
		}
		var lanes []map[string]any
		for _, l := range out.Result.(boardView).Lanes {
			cards := []string{}
			for _, c := range l.Cards {
				cards = append(cards, c.Text)
			}
			lanes = append(lanes, map[string]any{"title": l.Title, "cards": cards})
		}
		jsonEq(t, "check.board", lanes, check["board"])
	case check["canvas"] != nil:
		out, err := Run("canvas.read", merged, nil, Ctx{Kind: "canvas"})
		if err != nil {
			t.Fatalf("merged canvas does not parse: %v", err)
		}
		r := out.Result.(map[string]any)
		ids := func(k string) []string {
			s := []string{}
			for _, n := range r[k].([]map[string]any) {
				s = append(s, n["id"].(string))
			}
			sort.Strings(s)
			return s
		}
		jsonEq(t, "check.canvas", map[string]any{"nodes": ids("nodes"), "edges": ids("edges")}, check["canvas"])
	case check["tasks"] != nil:
		out, err := Run("note.outline", merged, nil, Ctx{})
		if err != nil {
			t.Fatal(err)
		}
		tasks := []map[string]any{}
		for _, tk := range out.Result.(outlineView).Tasks {
			tasks = append(tasks, map[string]any{"text": tk["text"], "checked": tk["checked"]})
		}
		jsonEq(t, "check.tasks", tasks, check["tasks"])
	default:
		t.Fatalf("vector has no structural check")
	}
}

func TestVectorFilesMatchSchemas(t *testing.T) {
	vs := &schemaValidator{root: readJSON(t, filepath.Join(specRoot, "vectors", "vector.schema.json"))}
	reg := loadRegistry(t)
	rv := &schemaValidator{root: reg}
	argSchema := map[string]any{}
	for _, o := range reg["ops"].([]any) {
		op := o.(map[string]any)
		argSchema[op["name"].(string)] = op["args"]
	}
	files, _ := filepath.Glob(filepath.Join(specRoot, "vectors", "*.json"))
	for _, f := range files {
		if strings.HasSuffix(f, ".schema.json") {
			continue
		}
		doc := readJSON(t, f)
		if err := vs.validate(vs.root, doc, filepath.Base(f)); err != nil {
			t.Errorf("%v", err)
			continue
		}
		for _, x := range doc.(map[string]any)["vectors"].([]any) {
			v := x.(map[string]any)
			exp := v["expect"].(map[string]any)
			if errv, ok := exp["error"].(map[string]any); ok && (errv["code"] == ErrInvalidArgs || errv["code"] == ErrImmutable) {
				continue // invalid args on purpose
			}
			check := func(op string, args any) {
				s, ok := argSchema[op]
				if !ok {
					t.Errorf("%s: op %s is not in the registry", v["name"], op)
					return
				}
				if err := rv.validate(s, args, v["name"].(string)); err != nil {
					t.Errorf("args do not match the registry: %v", err)
				}
			}
			if v["kind"] == "concurrent" {
				check(v["a"].(map[string]any)["op"].(string), v["a"].(map[string]any)["args"])
				check(v["b"].(map[string]any)["op"].(string), v["b"].(map[string]any)["args"])
			} else {
				check(v["op"].(string), v["args"])
			}
		}
	}
}
