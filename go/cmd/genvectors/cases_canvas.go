package main

import "github.com/ViniZap4/lumi-spec/go/ops"

const (
	nA1 = `{"id":"a1","type":"text","text":"Ideia","x":0,"y":0,"width":250,"height":60}`
	nB2 = `{"id":"b2","type":"text","text":"Outra","x":400,"y":0,"width":250,"height":60}`
	nC3 = `{"id":"c3","type":"file","file":"notas/x.md","x":0,"y":200,"width":400,"height":400}`
	eE1 = `{"id":"e1","fromNode":"a1","fromSide":"right","toNode":"b2","toSide":"left"}`
)

func canvasText(nodes, edges []string) string {
	s := "{\n\t\"nodes\":"
	list := func(xs []string) string {
		if len(xs) == 0 {
			return "[]"
		}
		out := "[\n"
		for i, x := range xs {
			out += "\t\t" + x
			if i < len(xs)-1 {
				out += ","
			}
			out += "\n"
		}
		return out + "\t]"
	}
	return s + list(nodes) + ",\n\t\"edges\":" + list(edges) + "\n}"
}

var cv = canvasText([]string{nA1, nB2, nC3}, []string{eE1})

var canvas = ops.Ctx{Kind: "canvas"}

var cvPretty = "{\n  \"nodes\": [\n    {\n      \"id\": \"p1\",\n      \"type\": \"text\",\n      \"text\": \"Bonito\",\n      \"x\": 0,\n      \"y\": 0,\n      \"width\": 250,\n      \"height\": 60\n    }\n  ],\n  \"edges\": []\n}\n"

func init() {
	s1 := ops.Ctx{Kind: "canvas", Seed: "s1"}
	register("canvas", []C{
		{Name: "canvas.node.add/explicit", Op: "canvas.node.add", Ctx: canvas, In: cv,
			Args: `{"id":"n9","type":"text","text":"Nova","x":800,"y":0}`,
			Out:  canvasText([]string{nA1, nB2, nC3, `{"id":"n9","type":"text","text":"Nova","x":800,"y":0,"width":250,"height":60}`}, []string{eE1})},
		{Name: "canvas.node.add/auto-place-below", Op: "canvas.node.add", Ctx: s1, In: cv,
			Args: `{"type":"text","text":"Abaixo"}`,
			Out:  canvasText([]string{nA1, nB2, nC3, `{"id":"` + ops.CanvasID("s1", 1) + `","type":"text","text":"Abaixo","x":0,"y":640,"width":250,"height":60}`}, []string{eE1})},
		{Name: "canvas.node.add/near", Op: "canvas.node.add", Ctx: canvas, In: cv,
			Args: `{"id":"n9","type":"text","text":"Ao lado","near":"b2","color":"4"}`,
			Out:  canvasText([]string{nA1, nB2, nC3, `{"id":"n9","type":"text","text":"Ao lado","x":690,"y":0,"width":250,"height":60,"color":"4"}`}, []string{eE1})},
		{Name: "canvas.node.add/group-goes-first", Op: "canvas.node.add", Ctx: canvas, In: cv,
			Args: `{"id":"g1","type":"group","label":"Grupo","x":-20,"y":-20,"width":700,"height":100}`,
			Out:  canvasText([]string{`{"id":"g1","type":"group","label":"Grupo","x":-20,"y":-20,"width":700,"height":100}`, nA1, nB2, nC3}, []string{eE1})},
		{Name: "canvas.node.add/link", Op: "canvas.node.add", Ctx: canvas, In: cv,
			Args: `{"id":"l1","type":"link","url":"https://jsoncanvas.org","x":1000,"y":0}`,
			Out:  canvasText([]string{nA1, nB2, nC3, `{"id":"l1","type":"link","url":"https://jsoncanvas.org","x":1000,"y":0,"width":400,"height":400}`}, []string{eE1})},
		{Name: "canvas.node.add/link-needs-url", Op: "canvas.node.add", Ctx: canvas, In: cv,
			Args: `{"type":"link"}`, Err: ops.ErrInvalidArgs},
		{Name: "canvas.node.add/rounds-geometry", Op: "canvas.node.add", Ctx: canvas, In: ops.EmptyCanvas,
			Args: `{"id":"r","type":"text","text":"","x":10.5,"y":-0.5,"width":99.4,"height":60}`,
			Out:  canvasText([]string{`{"id":"r","type":"text","text":"","x":11,"y":0,"width":99,"height":60}`}, nil)},
		{Name: "canvas.node.add/empty-string-text", Op: "canvas.node.add", Ctx: canvas, In: "",
			Args: `{"id":"z","type":"text","text":"primeiro","x":0,"y":0}`,
			Out:  canvasText([]string{`{"id":"z","type":"text","text":"primeiro","x":0,"y":0,"width":250,"height":60}`}, nil)},
		{Name: "canvas.node.add/non-bmp", Op: "canvas.node.add", Ctx: canvas, In: cv, Tags: []string{"non-bmp"},
			Args: `{"id":"m1","type":"text","text":"𝄞 música 🎶\n\"citação\"","x":0,"y":700}`,
			Out:  canvasText([]string{nA1, nB2, nC3, `{"id":"m1","type":"text","text":"𝄞 música 🎶\n\"citação\"","x":0,"y":700,"width":250,"height":60}`}, []string{eE1})},
		{Name: "canvas.node.add/heals-missing-comma", Op: "canvas.node.add", Ctx: canvas,
			In:   "{\n\t\"nodes\":[\n\t\t" + nA1 + "\n\t\t" + nB2 + "\n\t],\n\t\"edges\":[]\n}",
			Args: `{"id":"n9","type":"text","text":"x","x":0,"y":100}`,
			Out:  canvasText([]string{nA1, nB2, `{"id":"n9","type":"text","text":"x","x":0,"y":100,"width":250,"height":60}`}, nil)},
		{Name: "canvas.node.add/keeps-unknown-top-keys", Op: "canvas.node.add", Ctx: canvas,
			In:   "{\n\t\"nodes\":[],\n\t\"edges\":[],\n\t\"lumi\":{\"v\":1}\n}",
			Args: `{"id":"k","type":"text","text":"k","x":0,"y":0}`,
			Out:  "{\n\t\"nodes\":[\n\t\t{\"id\":\"k\",\"type\":\"text\",\"text\":\"k\",\"x\":0,\"y\":0,\"width\":250,\"height\":60}\n\t],\n\t\"edges\":[],\n\t\"lumi\":{\"v\":1}\n}"},
		{Name: "canvas.node.add/invalid-json", Op: "canvas.node.add", Ctx: canvas, In: "{\"nodes\":[",
			Args: `{"type":"text","text":"x"}`, Err: ops.ErrUnparseable},
		{Name: "canvas.node.add/wrong-kind", Op: "canvas.node.add", Ctx: md, In: "# x\n",
			Args: `{"type":"text","text":"x"}`, Err: ops.ErrWrongKind},
		{Name: "canvas.node.add/duplicate-id", Op: "canvas.node.add", Ctx: canvas, In: cv,
			Args: `{"id":"a1","type":"text","text":"x"}`, Err: ops.ErrConflict},

		{Name: "canvas.node.update/text", Op: "canvas.node.update", Ctx: canvas, In: cv,
			Args: `{"id":"a1","set":{"text":"Ideia boa"}}`,
			Out:  rep(cv, `"text":"Ideia"`, `"text":"Ideia boa"`)},
		// A key that is a whole number keeps its place too (vectors/canvas/README.md).
		{Name: "canvas.node.update/number-like-key", Op: "canvas.node.update", Ctx: canvas,
			In:   "{\n\t\"nodes\":[\n\t\t{\"id\":\"a\",\"type\":\"text\",\"text\":\"x\",\"x\":0,\"y\":0,\"width\":250,\"height\":60,\"2\":true}\n\t],\n\t\"edges\":[]\n}",
			Args: `{"id":"a","set":{"text":"y"}}`,
			Out:  "{\n\t\"nodes\":[\n\t\t{\"id\":\"a\",\"type\":\"text\",\"text\":\"y\",\"x\":0,\"y\":0,\"width\":250,\"height\":60,\"2\":true}\n\t],\n\t\"edges\":[]\n}"},
		{Name: "canvas.node.update/move", Op: "canvas.node.update", Ctx: canvas, In: cv,
			Args: `{"id":"b2","set":{"x":420.4,"y":-20}}`,
			Out:  rep(cv, `"text":"Outra","x":400,"y":0`, `"text":"Outra","x":420,"y":-20`)},
		{Name: "canvas.node.update/add-color", Op: "canvas.node.update", Ctx: canvas, In: cv,
			Args: `{"id":"a1","set":{"color":"#ff8800"}}`,
			Out:  rep(cv, `"width":250,"height":60},`+"\n\t\t"+`{"id":"b2"`, `"width":250,"height":60,"color":"#ff8800"},`+"\n\t\t"+`{"id":"b2"`)},
		{Name: "canvas.node.update/remove-color", Op: "canvas.node.update", Ctx: canvas,
			In:   canvasText([]string{`{"id":"a1","type":"text","text":"x","color":"1","x":0,"y":0,"width":250,"height":60}`}, nil),
			Args: `{"id":"a1","set":{"color":null}}`,
			Out:  canvasText([]string{`{"id":"a1","type":"text","text":"x","x":0,"y":0,"width":250,"height":60}`}, nil)},
		{Name: "canvas.node.update/pretty-style", Op: "canvas.node.update", Ctx: canvas, In: cvPretty,
			Args: `{"id":"p1","set":{"text":"Bonito demais"}}`,
			Out:  rep(cvPretty, `"Bonito"`, `"Bonito demais"`)},
		{Name: "canvas.node.update/non-bmp", Op: "canvas.node.update", Ctx: canvas, Tags: []string{"non-bmp"},
			In:   canvasText([]string{`{"id":"e","type":"text","text":"🎉 festa","x":0,"y":0,"width":250,"height":60}`, `{"id":"f","type":"text","text":"𝄞","x":0,"y":100,"width":250,"height":60}`}, nil),
			Args: `{"id":"f","set":{"text":"𝄞 sol"}}`,
			Out:  canvasText([]string{`{"id":"e","type":"text","text":"🎉 festa","x":0,"y":0,"width":250,"height":60}`, `{"id":"f","type":"text","text":"𝄞 sol","x":0,"y":100,"width":250,"height":60}`}, nil)},
		{Name: "canvas.node.update/missing", Op: "canvas.node.update", Ctx: canvas, In: cv,
			Args: `{"id":"zz","set":{"text":"x"}}`, Err: ops.ErrStaleAddress},
		{Name: "canvas.node.update/bad-key", Op: "canvas.node.update", Ctx: canvas, In: cv,
			Args: `{"id":"a1","set":{"id":"b"}}`, Err: ops.ErrInvalidArgs},

		{Name: "canvas.node.remove/with-edges", Op: "canvas.node.remove", Ctx: canvas, In: cv,
			Args: `{"ids":["b2"]}`, Out: canvasText([]string{nA1, nC3}, nil)},
		{Name: "canvas.node.remove/last", Op: "canvas.node.remove", Ctx: canvas, In: cv,
			Args: `{"ids":["c3"]}`, Out: canvasText([]string{nA1, nB2}, []string{eE1})},
		{Name: "canvas.node.remove/missing", Op: "canvas.node.remove", Ctx: canvas, In: cv,
			Args: `{"ids":["c3","nope"]}`, Err: ops.ErrStaleAddress},

		{Name: "canvas.edge.add/auto-sides", Op: "canvas.edge.add", Ctx: canvas, In: cv,
			Args: `{"id":"e2","from":"a1","to":"c3"}`,
			Out:  canvasText([]string{nA1, nB2, nC3}, []string{eE1, `{"id":"e2","fromNode":"a1","fromSide":"bottom","toNode":"c3","toSide":"top"}`})},
		{Name: "canvas.edge.add/label-arrow", Op: "canvas.edge.add", Ctx: s1, In: cv,
			Args: `{"from":"b2","to":"a1","from_side":"bottom","to_side":"bottom","to_end":"arrow","label":"volta","color":"2"}`,
			Out:  canvasText([]string{nA1, nB2, nC3}, []string{eE1, `{"id":"` + ops.CanvasID("s1", 1) + `","fromNode":"b2","fromSide":"bottom","toNode":"a1","toSide":"bottom","toEnd":"arrow","color":"2","label":"volta"}`})},
		{Name: "canvas.edge.add/missing-endpoint", Op: "canvas.edge.add", Ctx: canvas, In: cv,
			Args: `{"from":"a1","to":"zz"}`, Err: ops.ErrStaleAddress},
		{Name: "canvas.edge.remove/one", Op: "canvas.edge.remove", Ctx: canvas, In: cv,
			Args: `{"ids":["e1"]}`, Out: canvasText([]string{nA1, nB2, nC3}, nil)},

		{Name: "canvas.group/bbox", Op: "canvas.group", Ctx: canvas, In: cv,
			Args: `{"id":"g1","ids":["a1","b2"],"label":"Par"}`,
			Out:  canvasText([]string{`{"id":"g1","type":"group","label":"Par","x":-20,"y":-20,"width":690,"height":100}`, nA1, nB2, nC3}, []string{eE1})},
		{Name: "canvas.layout/grid", Op: "canvas.layout", Ctx: canvas, In: cv,
			Args: `{"algo":"grid"}`,
			Out:  canvasText([]string{nA1, rep(nB2, `"x":400`, `"x":440`), rep(nC3, `"y":200`, `"y":440`)}, []string{eE1})},
		{Name: "canvas.layout/tree", Op: "canvas.layout", Ctx: canvas, In: cv,
			Args: `{"algo":"tree","root":"a1"}`,
			Out:  canvasText([]string{nA1, rep(nB2, `"x":400`, `"x":480`), rep(nC3, `"y":200`, `"y":440`)}, []string{eE1})},
		{Name: "canvas.layout/radial", Op: "canvas.layout", Ctx: canvas, In: cv,
			Args: `{"algo":"radial","root":"a1"}`,
			Out:  canvasText([]string{nA1, rep(nB2, `"x":400`, `"x":480`), rep(rep(nC3, `"x":0`, `"x":165`), `"y":200`, `"y":-170`)}, []string{eE1})},
		{Name: "canvas.layout/bad-algo", Op: "canvas.layout", Ctx: canvas, In: cv,
			Args: `{"algo":"spiral"}`, Err: ops.ErrInvalidArgs},
		{Name: "canvas.read/compact", Op: "canvas.read", Ctx: canvas, In: cv, Out: cv},
	})
}
