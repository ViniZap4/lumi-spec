// Command genvectors writes ops/vectors/*.json from the hand-written
// cases in this directory. Each case states its input and the EXPECTED
// OUTPUT TEXT by hand; the generator runs the reference planner, refuses
// to write anything when the planner's output differs from the
// hand-written text (or a round trip through the inverse fails), and
// records the planner's edits, inverse and result as the conformance
// data. Run from the repo root: go -C go run ./cmd/genvectors
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/ViniZap4/lumi-spec/go/ops"
)

// C is one single- or multi-note case.
type C struct {
	Name  string
	Op    string
	Ctx   ops.Ctx
	In    string                // single-note input
	Args  string                // JSON; {{h:<text>}} is replaced by ops.Hash(<text>)
	Out   string                // expected output text (single-note)
	Err   string                // expected error code
	Notes map[string]ops.NoteIn // multi-note input
	Paths []string
	Outs  map[string]string // multi: expected text of every touched note after its step
	Tags  []string          // e.g. "non-bmp", "inline"

	// Change marks a vector whose behaviour shipped clients do not have
	// yet; the clients in ChangesFor run it report-only (SPEC-OPS §8.1).
	Change     string
	ChangesFor []string
}

// CC is a concurrency pair: two ops planned on one base, merged as Yjs would.
type CC struct {
	Name   string
	Ctx    ops.Ctx
	Base   string
	A, B   [2]string // {op, args}
	Merged string
	Tags   []string
	// multi-note pair: Base is Notes[Note].Text; a multi op contributes
	// the edits of its step on Note.
	Note  string
	Notes map[string]ops.NoteIn
}

type family struct {
	name  string
	cases []C
	conc  []CC
}

var families []family

func register(name string, cases []C)   { families = append(families, family{name: name, cases: cases}) }
func registerConc(name string, cs []CC) { families = append(families, family{name: name, conc: cs}) }

var reHash = regexp.MustCompile(`\{\{h:((?:[^}]|\}[^}])*)\}\}`)

func expandArgs(s string) json.RawMessage {
	if s == "" {
		s = "{}"
	}
	s = reHash.ReplaceAllStringFunc(s, func(m string) string {
		inner := reHash.FindStringSubmatch(m)[1]
		var txt string
		if err := json.Unmarshal([]byte(`"`+inner+`"`), &txt); err != nil {
			panic(fmt.Sprintf("bad {{h:}} literal %q: %v", inner, err))
		}
		return ops.Hash(txt)
	})
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		panic(fmt.Sprintf("bad args %s: %v", s, err))
	}
	return json.RawMessage(s)
}

func normalize(v any) any {
	b, _ := json.Marshal(v)
	var out any
	_ = json.Unmarshal(b, &out)
	return out
}

func ctxJSON(c ops.Ctx) any {
	m := normalize(c).(map[string]any)
	if len(m) == 0 {
		return nil
	}
	return m
}

func main() {
	root := "../ops/vectors"
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	failed := 0
	total, concN, nonBMP := 0, 0, 0
	for _, f := range families {
		var vecs []any
		seen := map[string]bool{}
		for _, c := range f.cases {
			if seen[c.Name] {
				fmt.Fprintf(os.Stderr, "duplicate name %s\n", c.Name)
				failed++
			}
			seen[c.Name] = true
			v, err := build(c)
			if err != nil {
				fmt.Fprintf(os.Stderr, "FAIL %s: %v\n", c.Name, err)
				failed++
				continue
			}
			vecs = append(vecs, v)
			total++
			if has(c.Tags, "non-bmp") {
				nonBMP++
			}
		}
		for _, c := range f.conc {
			v, err := buildConc(c)
			if err != nil {
				fmt.Fprintf(os.Stderr, "FAIL %s: %v\n", c.Name, err)
				failed++
				continue
			}
			vecs = append(vecs, v)
			total++
			concN++
			if has(c.Tags, "non-bmp") {
				nonBMP++
			}
		}
		if failed > 0 {
			continue
		}
		doc := map[string]any{"$schema": "./vector.schema.json", "contract": "lumi-ops/1", "family": f.name, "vectors": vecs}
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		if err := enc.Encode(doc); err != nil {
			panic(err)
		}
		if err := os.WriteFile(filepath.Join(root, f.name+".json"), buf.Bytes(), 0o644); err != nil {
			panic(err)
		}
	}
	if failed > 0 {
		fmt.Fprintf(os.Stderr, "%d case(s) failed; nothing trustworthy written\n", failed)
		os.Exit(1)
	}
	fmt.Printf("wrote %d vectors (%d concurrency pairs, %d non-BMP) in %d families\n", total, concN, nonBMP, len(families))
}

func has(s []string, x string) bool {
	for _, v := range s {
		if v == x {
			return true
		}
	}
	return false
}

func build(c C) (any, error) {
	args := expandArgs(c.Args)
	v := map[string]any{"name": c.Name, "op": c.Op, "args": normalize(args)}
	if cj := ctxJSON(c.Ctx); cj != nil {
		v["ctx"] = cj
	}
	if len(c.Tags) > 0 {
		v["tags"] = c.Tags
	}
	if c.Change != "" {
		v["change"], v["changes_for"] = c.Change, c.ChangesFor
	}
	if ops.IsMulti(c.Op) {
		in := ops.MultiIn{Notes: c.Notes, Paths: c.Paths}
		if len(c.Notes) > 0 {
			v["notes"] = c.Notes
		}
		if len(c.Paths) > 0 {
			v["paths"] = c.Paths
		}
		out, err := ops.RunMulti(c.Op, in, args, c.Ctx)
		if c.Err != "" {
			if err == nil || err.Code != c.Err {
				return nil, fmt.Errorf("want error %s, got %v", c.Err, err)
			}
			e := map[string]any{"code": err.Code}
			if _, ok := err.Details["fresh"]; ok {
				e["has_fresh"] = true
			}
			v["expect"] = map[string]any{"error": e}
			return v, nil
		}
		if err != nil {
			return nil, err
		}
		texts := map[string]string{}
		outs := map[string]string{}
		for p, n := range c.Notes {
			texts[p] = n.Text
		}
		for _, s := range out.Steps {
			cur := texts[s.Note]
			if s.Create {
				cur = ""
			}
			next, err := ops.ApplyWire(cur, s.Edits)
			if err != nil {
				return nil, fmt.Errorf("step %s: %v", s.Note, err)
			}
			back, err := ops.ApplyWire(next, s.Inverse)
			if err != nil || back != cur {
				return nil, fmt.Errorf("step %s: inverse does not round-trip", s.Note)
			}
			key := s.Note
			if s.MoveTo != "" {
				delete(texts, s.Note)
				key = s.MoveTo
			}
			texts[key] = next
			outs[key] = next
		}
		for p, want := range c.Outs {
			if outs[p] != want {
				return nil, fmt.Errorf("note %s:\n--- got ---\n%q\n--- want ---\n%q", p, outs[p], want)
			}
		}
		for p := range outs {
			if _, ok := c.Outs[p]; !ok {
				return nil, fmt.Errorf("note %s changed but the case has no expected text:\n%q", p, outs[p])
			}
		}
		v["expect"] = map[string]any{"steps": normalize(out.Steps), "outputs": outs, "result": normalize(out.Result)}
		return v, nil
	}
	v["input"] = c.In
	out, err := ops.Run(c.Op, c.In, args, c.Ctx)
	if c.Err != "" {
		if err == nil || err.Code != c.Err {
			return nil, fmt.Errorf("want error %s, got %v (out %+v)", c.Err, err, out)
		}
		e := map[string]any{"code": err.Code}
		if _, ok := err.Details["fresh"]; ok {
			e["has_fresh"] = true
		}
		v["expect"] = map[string]any{"error": e}
		return v, nil
	}
	if err != nil {
		return nil, err
	}
	got, aerr := ops.ApplyWire(c.In, out.Edits)
	if aerr != nil {
		return nil, aerr
	}
	if got != c.Out {
		return nil, fmt.Errorf("output mismatch:\n--- got ---\n%q\n--- want ---\n%q", got, c.Out)
	}
	back, aerr := ops.ApplyWire(got, out.Inverse)
	if aerr != nil || back != c.In {
		return nil, fmt.Errorf("inverse does not round-trip")
	}
	exp := map[string]any{"edits": normalize(out.Edits), "inverse": normalize(out.Inverse), "output": got}
	if out.Result != nil {
		exp["result"] = normalize(out.Result)
	}
	if out.Meta != nil {
		exp["meta"] = normalize(out.Meta)
		exp["meta_inverse"] = normalize(out.MetaInverse)
	}
	v["expect"] = exp
	return v, nil
}

func buildConc(c CC) (any, error) {
	ca, cb := c.Ctx, c.Ctx
	oa, err := ops.RunOnNote(c.A[0], c.Base, expandArgs(c.A[1]), ca, c.Notes, c.Note)
	if err != nil {
		return nil, fmt.Errorf("a: %v", err)
	}
	ob, err := ops.RunOnNote(c.B[0], c.Base, expandArgs(c.B[1]), cb, c.Notes, c.Note)
	if err != nil {
		return nil, fmt.Errorf("b: %v", err)
	}
	merged, merr := ops.MergeConcurrent(c.Base, oa.Edits, ob.Edits)
	if merr != nil {
		return nil, merr
	}
	if merged != c.Merged {
		return nil, fmt.Errorf("merge mismatch:\n--- got ---\n%q\n--- want ---\n%q", merged, c.Merged)
	}
	check, cerr := structuralCheck(c.Ctx.Kind, merged)
	if cerr != nil {
		return nil, cerr
	}
	v := map[string]any{
		"name": c.Name, "kind": "concurrent", "input": c.Base,
		"a":      map[string]any{"op": c.A[0], "args": normalize(expandArgs(c.A[1]))},
		"b":      map[string]any{"op": c.B[0], "args": normalize(expandArgs(c.B[1]))},
		"expect": map[string]any{"a_edits": normalize(oa.Edits), "b_edits": normalize(ob.Edits), "merged": merged, "check": check},
	}
	if cj := ctxJSON(c.Ctx); cj != nil {
		v["ctx"] = cj
	}
	if len(c.Tags) > 0 {
		v["tags"] = c.Tags
	}
	if c.Note != "" {
		v["note"], v["notes"] = c.Note, c.Notes
	}
	return v, nil
}

// structuralCheck is what every runner asserts on the merged text.
func structuralCheck(kind, text string) (any, error) {
	switch kind {
	case "board":
		out, err := ops.Run("board.read", text, nil, ops.Ctx{Kind: "board"})
		if err != nil {
			return nil, err
		}
		r := normalize(out.Result).(map[string]any)
		var lanes []any
		for _, l := range r["lanes"].([]any) {
			lm := l.(map[string]any)
			cards := []string{}
			for _, c := range lm["cards"].([]any) {
				cards = append(cards, c.(map[string]any)["text"].(string))
			}
			lanes = append(lanes, map[string]any{"title": lm["title"], "cards": cards})
		}
		return map[string]any{"board": lanes}, nil
	case "canvas":
		out, err := ops.Run("canvas.read", text, nil, ops.Ctx{Kind: "canvas"})
		if err != nil {
			return nil, fmt.Errorf("merged canvas does not parse: %v", err)
		}
		r := normalize(out.Result).(map[string]any)
		ids := func(k string) []string {
			s := []string{}
			for _, n := range r[k].([]any) {
				s = append(s, n.(map[string]any)["id"].(string))
			}
			sort.Strings(s)
			return s
		}
		return map[string]any{"canvas": map[string]any{"nodes": ids("nodes"), "edges": ids("edges")}}, nil
	default:
		out, err := ops.Run("note.outline", text, nil, ops.Ctx{})
		if err != nil {
			return nil, err
		}
		r := normalize(out.Result).(map[string]any)
		tasks := []any{}
		for _, t := range r["tasks"].([]any) {
			tm := t.(map[string]any)
			tasks = append(tasks, map[string]any{"text": tm["text"], "checked": tm["checked"]})
		}
		return map[string]any{"tasks": tasks, "lines": strings.Count(text, "\n")}, nil
	}
}
