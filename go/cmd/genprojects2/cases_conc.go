package main

import (
	"encoding/json"

	"github.com/ViniZap4/lumi-spec/go/ops"
)

// concurrencyFile: two peers plan against the same book. In "lww" mode the
// meta patches of different keys merge key by key (last writer wins per key);
// in "serial" mode the second plan runs on the result of the first.
func concurrencyFile() any {
	f := fx()
	type peer struct {
		Op   string          `json:"op"`
		Args json.RawMessage `json:"args"`
	}
	type cc struct {
		Name   string                `json:"name"`
		Mode   string                `json:"mode"`
		Notes  map[string]ops.NoteIn `json:"notes"`
		Ctx    any                   `json:"ctx,omitempty"`
		A      peer                  `json:"a"`
		B      peer                  `json:"b"`
		Expect map[string]M          `json:"expect"`
	}
	ctx := m2()
	plan := func(notes map[string]ops.NoteIn, p peer) *ops.MultiOutput {
		out, err := ops.RunMulti(p.Op, ops.MultiIn{Notes: notes}, p.Args, ctx)
		if err != nil {
			fail("concurrency: %s: %v", p.Op, err)
			return &ops.MultiOutput{}
		}
		return out
	}
	mk := func(name, mode string, a, b peer, expect map[string]M) cc {
		c := cc{Name: name, Mode: mode, Notes: f, A: a, B: b, Expect: expect}
		var got map[string]ops.NoteIn
		switch mode {
		case "lww":
			ra, rb := plan(f, a), plan(f, b)
			x, e1 := ops.ApplyMultiOutput(f, ra)
			y, e2 := ops.ApplyMultiOutput(x, rb)
			if e1 != nil || e2 != nil {
				fail("concurrency %s: apply %v %v", name, e1, e2)
			}
			got = y
		default:
			x, _ := ops.ApplyMultiOutput(f, plan(f, a))
			y, e := ops.ApplyMultiOutput(x, plan(x, b))
			if e != nil {
				fail("concurrency %s: apply %v", name, e)
			}
			got = y
		}
		for p, want := range expect {
			meta := ops.NoteMetaOf(got[p], false)
			for k, wv := range want {
				gv, has := meta[k]
				if wv == nil && has {
					fail("concurrency %s: %s.%s should be absent, is %v", name, p, k, gv)
				} else if wv != nil && !eq(gv, wv) {
					fail("concurrency %s: %s.%s = %v want %v", name, p, k, norm(gv), norm(wv))
				}
			}
		}
		return c
	}
	pe := func(op, args string) peer { return peer{op, json.RawMessage(args)} }
	cs := []cc{
		mk("different-fields-both-survive", "lww",
			pe("issue.set", `{"issue":"LUMI-42","field":"assignee","value":"ana"}`), pe("issue.set", `{"issue":"LUMI-42","field":"due","value":"2026-12-20"}`),
			map[string]M{i42: {"assignee": "ana", "due": "2026-12-20"}}),
		mk("same-field-last-writer-wins", "lww",
			pe("issue.set", `{"issue":"LUMI-42","field":"priority","value":"p1"}`), pe("issue.set", `{"issue":"LUMI-42","field":"priority","value":"p2"}`),
			map[string]M{i42: {"priority": "p2"}}),
		mk("status-and-rank-move-by-different-peers", "lww",
			pe("issue.move", `{"issue":"LUMI-42","status":"doing"}`), pe("issue.move", `{"issue":"LUMI-42","after":"LUMI-30"}`),
			map[string]M{i42: {"status": "doing"}}),
		mk("two-issues-placed-in-one-gap-get-different-ranks", "serial",
			pe("issue.move", `{"issue":"LUMI-42","after":"LUMI-41","before":"LUMI-43"}`), pe("issue.move", `{"issue":"LUMI-100","after":"LUMI-41","before":"LUMI-43"}`),
			map[string]M{}),
		mk("add-and-remove-projects-compose-serially", "serial",
			pe("issue.set", `{"issue":"LUMI-41","field":"projects","value":{"remove":["Web"]}}`), pe("issue.set", `{"issue":"LUMI-41","field":"projects","value":{"add":["Web"],"remove":["Server"]}}`),
			map[string]M{i41: {"projects": L(apP, wbP)}}),
	}
	return map[string]any{"version": 1, "today": "2026-12-08", "cases": cs}
}
