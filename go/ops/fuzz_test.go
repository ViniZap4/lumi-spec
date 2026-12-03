package ops

// Fuzz targets (SPEC-OPS §8.4): any successful plan must produce
// ascending, disjoint edits on UTF-16 boundaries, and applying its edits
// then its inverse must restore the input byte for byte.
//
//	go test -run '^$' -fuzz FuzzBoardOps -fuzztime 30s ./ops

import (
	"encoding/json"
	"fmt"
	"testing"
	"unicode/utf8"
)

func checkRoundTrip(t *testing.T, name, text string, args any, ctx Ctx) {
	t.Helper()
	raw, _ := json.Marshal(args)
	out, err := Run(name, text, raw, ctx)
	if err != nil {
		if err.Code == "internal" {
			t.Fatalf("%s: %v", name, err)
		}
		return
	}
	checkWire(t, name, text, out.Edits, out.Inverse)
}

func checkWire(t *testing.T, name, text string, edits, inverse []WireEdit) {
	t.Helper()
	prev := -1
	for _, e := range edits {
		if e.From < prev || e.From > e.To {
			t.Fatalf("%s: edits not ascending/disjoint: %+v", name, edits)
		}
		prev = e.To
	}
	next, err := ApplyWire(text, edits)
	if err != nil {
		t.Fatalf("%s: edits do not apply: %v (%+v)", name, err, edits)
	}
	if !utf8.ValidString(next) {
		t.Fatalf("%s: output is not valid UTF-8", name)
	}
	back, err := ApplyWire(next, inverse)
	if err != nil || back != text {
		t.Fatalf("%s: inverse does not restore the input\n in  %q\n out %q\n back %q", name, text, next, back)
	}
}

func boardSeeds(f *testing.F) {
	for _, s := range []string{
		"## A\n\n- [ ] a\n- [ ] b\n\n## B\n\n- [x] c\n",
		"---\nkanban-plugin: board\n---\n## A\n- [ ] 🎉\n\t𝄞 x\n## B\n**Complete**\n",
		"## A\r\n\r\n- [ ] a\r\n\r\n## B\r\n- [ ] b",
		"## A\n- [ ] a ^abc\n\n***\n\n## Archive\n\n- [x] old\n\n%% kanban:settings\n```\n{}\n```\n%%",
		"",
		"## só\n- x",
	} {
		f.Add(s, uint8(0), uint8(0), uint8(1), "texto 🚀")
	}
}

func FuzzBoardOps(f *testing.F) {
	boardSeeds(f)
	f.Fuzz(func(t *testing.T, text string, opSel, a, b uint8, s string) {
		if !utf8.ValidString(text) || !utf8.ValidString(s) || len(text) > 4096 {
			return
		}
		bd := ParseKanban(text)
		var cards []*Card
		for _, l := range bd.Lanes {
			cards = append(cards, l.Cards...)
		}
		laneTitle := func(i uint8) string {
			if len(bd.Lanes) == 0 {
				return "x"
			}
			return bd.Lanes[int(i)%len(bd.Lanes)].Title
		}
		var addr any = CardAddr{H: "00000000"}
		if len(cards) > 0 {
			addr = addrOf(bd, cards[int(a)%len(cards)])
		}
		ctx := Ctx{Kind: "board", Today: "2026-11-26", Seed: "f", Stamp: func() *bool { v := b%2 == 0; return &v }()}
		if opSel%5 == 0 {
			ctx.Frontmatter = FrontmatterInline
		}
		switch opSel % 14 {
		case 0:
			checkRoundTrip(t, "card.add", text, map[string]any{"lane": laneTitle(b), "text": s, "index": int(a % 5)}, ctx)
		case 1:
			checkRoundTrip(t, "card.edit", text, map[string]any{"card": addr, "text": s}, ctx)
		case 2:
			checkRoundTrip(t, "card.toggle", text, map[string]any{"card": addr}, ctx)
		case 3:
			checkRoundTrip(t, "card.move", text, map[string]any{"card": addr, "to_lane": laneTitle(b), "to_index": int(a % 4)}, ctx)
		case 4:
			checkRoundTrip(t, "card.delete", text, map[string]any{"card": addr}, ctx)
		case 5:
			checkRoundTrip(t, "card.archive", text, map[string]any{"card": addr}, ctx)
		case 6:
			checkRoundTrip(t, "card.setMeta", text, map[string]any{"card": addr, "set": map[string]any{"due": "2026-12-0" + fmt.Sprint(1+a%9), "priority": nil},
				"tags": map[string]any{"add": []string{"t" + fmt.Sprint(b%3)}, "remove": []string{"t1"}}}, ctx)
		case 7:
			checkRoundTrip(t, "lane.add", text, map[string]any{"title": s, "index": int(a % 4)}, ctx)
		case 8:
			checkRoundTrip(t, "lane.rename", text, map[string]any{"lane": laneTitle(a), "title": s}, ctx)
		case 9:
			checkRoundTrip(t, "lane.move", text, map[string]any{"lane": laneTitle(a), "to_index": int(b % 4)}, ctx)
		case 10:
			checkRoundTrip(t, "lane.delete", text, map[string]any{"lane": laneTitle(a)}, ctx)
		case 11:
			checkRoundTrip(t, "lane.setWip", text, map[string]any{"lane": laneTitle(a), "limit": 1 + int(b%3)}, ctx)
		case 12:
			_, _ = Run("board.read", text, nil, ctx)
		case 13:
			checkRoundTrip(t, "board.settings.set", text, map[string]any{"key": "show-checkboxes", "value": a%2 == 0}, ctx)
		}
	})
}

func FuzzMarkdownOps(f *testing.F) {
	for _, s := range []string{
		"# T\n\n- [ ] a\n  - [x] b\n- [ ] a\n\n## S\ntext\n",
		"---\ntitle: x\n---\n- a\n\t- b\n\t- c\n",
		"```\n- [ ] no\n```\n- [ ] 🚀 sim\n",
		"1. [ ] um\n2) [x] dois",
		"",
	} {
		f.Add(s, uint8(0), uint8(0), "novo 𝄞")
	}
	f.Fuzz(func(t *testing.T, text string, opSel, a uint8, s string) {
		if !utf8.ValidString(text) || !utf8.ValidString(s) || len(text) > 4096 {
			return
		}
		ls := scanMarkdown(text)
		var tasks, items []int
		for i, l := range ls {
			if isTask(l) {
				tasks = append(tasks, i)
			}
			if isItem(l) {
				items = append(items, i)
			}
		}
		task, item := LineAddr{H: "00000000"}, LineAddr{H: "00000000"}
		if len(tasks) > 0 {
			task = lineAddrOf(ls, tasks[int(a)%len(tasks)], isTask)
		}
		if len(items) > 0 {
			item = lineAddrOf(ls, items[int(a)%len(items)], isItem)
		}
		ctx := Ctx{Kind: "markdown", Today: "2026-11-26", Stamp: func() *bool { v := a%2 == 0; return &v }()}
		if opSel%3 == 0 {
			ctx.Frontmatter = FrontmatterInline
		}
		switch opSel % 12 {
		case 0:
			checkRoundTrip(t, "task.toggle", text, map[string]any{"task": task}, ctx)
		case 1:
			checkRoundTrip(t, "task.add", text, map[string]any{"text": s, "after": task}, ctx)
		case 2:
			checkRoundTrip(t, "task.add", text, map[string]any{"text": s}, ctx)
		case 3:
			checkRoundTrip(t, "task.edit", text, map[string]any{"task": task, "text": s}, ctx)
		case 4:
			checkRoundTrip(t, "task.delete", text, map[string]any{"task": task}, ctx)
		case 5:
			checkRoundTrip(t, "outline.add", text, map[string]any{"text": s, "parent": item}, ctx)
		case 6:
			checkRoundTrip(t, "outline.indent", text, map[string]any{"item": item}, ctx)
		case 7:
			checkRoundTrip(t, "outline.outdent", text, map[string]any{"item": item}, ctx)
		case 8:
			checkRoundTrip(t, "outline.move", text, map[string]any{"item": item, "dir": []string{"up", "down"}[a%2]}, ctx)
		case 9:
			checkRoundTrip(t, "note.append", text, map[string]any{"text": s}, ctx)
		case 10:
			if len(text) > 0 {
				i := int(a) % len(text)
				for i > 0 && !utf8.RuneStart(text[i]) {
					i--
				}
				j := min(len(text), i+3)
				for j < len(text) && !utf8.RuneStart(text[j]) {
					j++
				}
				checkRoundTrip(t, "note.edit", text, map[string]any{"edits": []any{map[string]any{"old_text": text[i:j], "new_text": s, "occurrence": 1}}}, ctx)
			}
		case 11:
			checkRoundTrip(t, "note.meta.set", text, map[string]any{"set": map[string]any{"status": s, "tags": []string{"a", s}}}, ctx)
		}
	})
}

func FuzzCanvasOps(f *testing.F) {
	f.Add(EmptyCanvas, uint8(0), uint8(0), "nó 🎶")
	f.Add("{\n\t\"nodes\":[\n\t\t{\"id\":\"a\",\"type\":\"text\",\"text\":\"x\",\"x\":0,\"y\":0,\"width\":250,\"height\":60}\n\t\t{\"id\":\"b\",\"type\":\"text\",\"text\":\"y\",\"x\":9.5,\"y\":0,\"width\":250,\"height\":60}\n\t],\n\t\"edges\":[]\n}", uint8(1), uint8(1), "z")
	f.Add("{\"nodes\":[{\"id\":\"a\",\"type\":\"group\",\"x\":0,\"y\":0,\"width\":1,\"height\":1}],\"edges\":[{\"id\":\"e\",\"fromNode\":\"a\",\"toNode\":\"a\"}],\"x\":1e21}\n", uint8(2), uint8(0), "")
	f.Fuzz(func(t *testing.T, text string, opSel, a uint8, s string) {
		if !utf8.ValidString(text) || !utf8.ValidString(s) || len(text) > 4096 {
			return
		}
		p, err := parseCanvasText(text)
		id, eid := "zz", "zz"
		if err == nil && len(p.nodes) > 0 {
			id = p.nodes[int(a)%len(p.nodes)].id
		}
		if err == nil && len(p.edges) > 0 {
			eid = p.edges[int(a)%len(p.edges)].get("id").strOr("zz")
		}
		ctx := Ctx{Kind: "canvas", Seed: "f"}
		switch opSel % 7 {
		case 0:
			checkRoundTrip(t, "canvas.node.add", text, map[string]any{"type": "text", "text": s, "near": id}, ctx)
		case 1:
			checkRoundTrip(t, "canvas.node.update", text, map[string]any{"id": id, "set": map[string]any{"text": s, "x": float64(a) / 3}}, ctx)
		case 2:
			checkRoundTrip(t, "canvas.node.remove", text, map[string]any{"ids": []string{id}}, ctx)
		case 3:
			checkRoundTrip(t, "canvas.edge.add", text, map[string]any{"from": id, "to": id, "label": s}, ctx)
		case 4:
			checkRoundTrip(t, "canvas.edge.remove", text, map[string]any{"ids": []string{eid}}, ctx)
		case 5:
			checkRoundTrip(t, "canvas.group", text, map[string]any{"ids": []string{id}, "label": s}, ctx)
		case 6:
			checkRoundTrip(t, "canvas.layout", text, map[string]any{"algo": []string{"grid", "tree", "radial"}[a%3]}, ctx)
		}
	})
}

func FuzzDiffEdits(f *testing.F) {
	f.Add("a\nb\nc\n", "a\nB\nc\nd\n")
	f.Add("🎉 x\n𝄞\n", "🎊 x\n𝄞 y\n")
	f.Add("", "x")
	f.Fuzz(func(t *testing.T, a, b string) {
		if !utf8.ValidString(a) || !utf8.ValidString(b) || len(a)+len(b) > 8192 {
			return
		}
		es, err := Normalize(a, DiffEdits(a, b))
		if err != nil {
			t.Fatalf("DiffEdits produced bad edits: %v", err)
		}
		if got := Apply(a, es); got != b {
			t.Fatalf("Apply(DiffEdits) = %q, want %q", got, b)
		}
		w := ToWire(a, es)
		inv := ToWire(b, Inverse(a, es))
		checkWire(t, "diff", a, w, inv)
		back, err := FromWire(a, w)
		if err != nil || fmt.Sprint(back) != fmt.Sprint(es) {
			t.Fatalf("wire round trip: %v", err)
		}
	})
}

func FuzzDiffRangeFastPath(f *testing.F) {
	f.Add("abc", "abd")
	f.Add("x𝄞y", "x𝄟y")
	f.Add("aa", "a")
	f.Add("🎉🎉", "🎉")
	f.Fuzz(func(t *testing.T, a, b string) {
		if !utf8.ValidString(a) || !utf8.ValidString(b) {
			return
		}
		e1, ok1 := DiffRange(a, b, 3)
		e2, ok2 := diffRangeExact(a, b, 3)
		if ok1 != ok2 || e1 != e2 {
			t.Fatalf("fast %+v %v, exact %+v %v", e1, ok1, e2, ok2)
		}
	})
}
