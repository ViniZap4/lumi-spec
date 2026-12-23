package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/ViniZap4/lumi-spec/go/ops"
)

// OC is one op case: the inputs, and what the hand-written expectation
// pins. The recorded vector additionally holds the planner's whole output.
type OC struct {
	Name  string
	Op    string
	Ctx   ops.Ctx
	Args  string
	Notes map[string]ops.NoteIn
	Paths []string
	Tags  []string
	// Change marks a vector that shipped clients do not pass yet; the
	// clients in ChangesFor run it report-only (SPEC-OPS §8.1).
	Change     string
	ChangesFor []string
	// Err is the expected error code ("" = success).
	Err string
	// Meta is, per touched note, the frontmatter keys expected after the
	// plan (a nil value = the key is absent). Notes not listed are not checked.
	Meta map[string]M
	// Result is a subset of the op's result.
	Result M
	// Steps is the expected number of steps (-1 = unchecked).
	Steps int
	// Rerun: planning again over the result changes nothing.
	Rerun bool
	// Absent lists paths that must not exist after the plan (a move).
	Absent []string
}

func sc(n int) int { return n }

type vecExpect struct {
	Error  *vecErr    `json:"error,omitempty"`
	Steps  []ops.Step `json:"steps,omitempty"`
	Result any        `json:"result,omitempty"`
	Rerun  bool       `json:"rerun,omitempty"`
	Absent []string   `json:"absent,omitempty"`
}

type vecErr struct {
	Code string `json:"code"`
}

type opVector struct {
	Name   string                `json:"name"`
	Change string                `json:"change,omitempty"`
	For    []string              `json:"changes_for,omitempty"`
	Tags   []string              `json:"tags,omitempty"`
	Op     string                `json:"op"`
	Ctx    any                   `json:"ctx,omitempty"`
	Args   json.RawMessage       `json:"args"`
	Base   string                `json:"base,omitempty"`
	Notes  map[string]ops.NoteIn `json:"notes"`
	Remove []string              `json:"remove,omitempty"`
	Paths  []string              `json:"paths,omitempty"`
	Expect vecExpect             `json:"expect"`
}

// delta stores a book as the fixture plus the notes that differ from it
// (Base "fixture", Notes = added or changed, Remove = dropped), when the
// two share most notes; otherwise the notes stand alone.
func delta(notes map[string]ops.NoteIn) (base string, add map[string]ops.NoteIn, remove []string) {
	f := fx()
	shared := 0
	for k, n := range notes {
		if o, ok := f[k]; ok && sameNote(o, n) {
			shared++
		}
	}
	if shared < 8 {
		return "", notes, nil
	}
	add = map[string]ops.NoteIn{}
	for k, n := range notes {
		if o, ok := f[k]; !ok || !sameNote(o, n) {
			add[k] = n
		}
	}
	for k := range f {
		if _, ok := notes[k]; !ok {
			remove = append(remove, k)
		}
	}
	sort.Strings(remove)
	return "fixture", add, remove
}

func sameNote(a, b ops.NoteIn) bool {
	return a.Text == b.Text && a.Kind == b.Kind && eq(a.Meta, b.Meta)
}

func isInline(c ops.Ctx) bool { return c.Frontmatter == ops.FrontmatterInline }

func subset(got, want any) bool {
	g, w := norm(got), norm(want)
	wm, ok := w.(map[string]any)
	if !ok {
		return reflect.DeepEqual(g, w)
	}
	gm, ok := g.(map[string]any)
	if !ok {
		return false
	}
	for k, wv := range wm {
		if _, isMap := wv.(map[string]any); isMap {
			if !subset(gm[k], wv) {
				return false
			}
			continue
		}
		if !reflect.DeepEqual(gm[k], wv) {
			return false
		}
	}
	return true
}

func runCases(cs []OC) []opVector {
	var out []opVector
	seen := map[string]bool{}
	for _, c := range cs {
		if seen[c.Name] {
			fail("duplicate case name %s", c.Name)
		}
		seen[c.Name] = true
		out = append(out, runCase(c))
	}
	return out
}

func runCase(c OC) opVector {
	args := json.RawMessage("{}")
	if c.Args != "" {
		args = json.RawMessage(c.Args)
		var v any
		if err := json.Unmarshal(args, &v); err != nil {
			fail("%s: bad args: %v", c.Name, err)
		}
	}
	v := opVector{Name: c.Name, Change: c.Change, For: c.ChangesFor, Tags: c.Tags, Op: c.Op, Args: args, Paths: c.Paths}
	v.Base, v.Notes, v.Remove = delta(c.Notes)
	if raw := norm(c.Ctx); raw != nil {
		if m, ok := raw.(map[string]any); ok && len(m) > 0 {
			v.Ctx = m
		}
	}
	res, err := ops.RunMulti(c.Op, ops.MultiIn{Notes: c.Notes, Paths: c.Paths}, args, c.Ctx)
	if c.Err != "" {
		if err == nil || err.Code != c.Err {
			fail("%s: want error %s, got %v", c.Name, c.Err, errOrOK(err, res))
			return v
		}
		v.Expect.Error = &vecErr{Code: err.Code}
		return v
	}
	if err != nil {
		fail("%s: unexpected error %v", c.Name, err)
		return v
	}
	if c.Steps >= 0 && len(res.Steps) != c.Steps {
		fail("%s: %d steps, want %d", c.Name, len(res.Steps), c.Steps)
	}
	after, aerr := ops.ApplyMultiOutput(c.Notes, res)
	if aerr != nil {
		fail("%s: applying the plan: %v", c.Name, aerr)
		return v
	}
	for _, p := range SortedPaths(c.Meta) {
		want := c.Meta[p]
		n, ok := after[p]
		if !ok {
			fail("%s: %s does not exist after the plan", c.Name, p)
			continue
		}
		meta := ops.NoteMetaOf(n, isInline(c.Ctx))
		for k, wv := range want {
			gv, has := meta[k]
			if wv == nil {
				if has {
					fail("%s: %s.%s should be absent, is %v", c.Name, p, k, gv)
				}
				continue
			}
			if !has || !eq(gv, wv) {
				fail("%s: %s.%s = %v, want %v", c.Name, p, k, norm(gv), norm(wv))
			}
		}
	}
	for _, p := range c.Absent {
		if _, ok := after[p]; ok {
			fail("%s: %s should not exist after the plan", c.Name, p)
		}
	}
	if c.Result != nil && !subset(res.Result, c.Result) {
		fail("%s: result %v does not contain %v", c.Name, norm(res.Result), norm(c.Result))
	}
	// the inverse of the plan restores the input exactly
	back, rerr := ops.RevertMultiOutput(after, res)
	if rerr != nil {
		fail("%s: reverting: %v", c.Name, rerr)
	} else if !sameBook(back, c.Notes) {
		fail("%s: the inverse does not restore the input", c.Name)
	}
	if c.Rerun {
		again, err := ops.RunMulti(c.Op, ops.MultiIn{Notes: after, Paths: c.Paths}, args, c.Ctx)
		if err != nil || len(again.Steps) != 0 {
			fail("%s: a re-run is not a no-op (%v, %d steps)", c.Name, err, stepCount(again))
		}
	}
	v.Expect = vecExpect{Steps: res.Steps, Result: res.Result, Rerun: c.Rerun, Absent: c.Absent}
	if v.Expect.Steps == nil {
		v.Expect.Steps = []ops.Step{}
	}
	return v
}

func stepCount(r *ops.MultiOutput) int {
	if r == nil {
		return -1
	}
	return len(r.Steps)
}

func errOrOK(err *ops.OpError, res *ops.MultiOutput) any {
	if err != nil {
		return err
	}
	return fmt.Sprintf("ok (%d steps)", len(res.Steps))
}

func SortedPaths(m map[string]M) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func sameBook(a, b map[string]ops.NoteIn) bool {
	if len(a) != len(b) {
		return false
	}
	for k, x := range a {
		y, ok := b[k]
		if !ok || x.Text != y.Text || !eq(x.Meta, y.Meta) {
			return false
		}
	}
	return true
}

// inl builds a whole-file note (inline mode): frontmatter lines + body.
func inl(front []string, body string) ops.NoteIn {
	return ops.NoteIn{Text: "---\n" + strings.Join(front, "\n") + "\n---\n" + body}
}
