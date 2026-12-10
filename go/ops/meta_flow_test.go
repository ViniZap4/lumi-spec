package ops

import (
	"reflect"
	"testing"
)

// ReadFrontmatter keeps nested flow collections whole: lumi-flow's
// canonical steps `[ [A], [B, C] ]` (SPEC-QUADRO-VIVO §2.2) used to be
// split at every comma.
func TestReadFrontmatterNestedFlow(t *testing.T) {
	text := "---\n" +
		"kanban-plugin: board\n" +
		"lumi-flow:\n" +
		"  steps: [ [Backlog], [A fazer], [Revisão, Reprovado], [Concluído] ]\n" +
		"  to: {Revisão: [Concluído, Reprovado], Reprovado: [Fazendo]}\n" +
		"  policy: free\n" +
		"grid: [[1, 2], [3]]\n" +
		"quoted: [\"a, b\", 'c, d', [e]]\n" +
		"tags: [x, y]\n" +
		"tpl: '{{date}}'\n" +
		"raw: {not a map}\n" +
		"---\n\nbody\n"
	m := ReadFrontmatter(text)
	flow, _ := m[BoardFlowKey].(map[string]any)
	wantSteps := []any{[]any{"Backlog"}, []any{"A fazer"}, []any{"Revisão", "Reprovado"}, []any{"Concluído"}}
	if !reflect.DeepEqual(flow["steps"], wantSteps) {
		t.Fatalf("steps %#v", flow["steps"])
	}
	wantTo := map[string]any{"Revisão": []any{"Concluído", "Reprovado"}, "Reprovado": []any{"Fazendo"}}
	if !reflect.DeepEqual(flow["to"], wantTo) {
		t.Fatalf("to %#v", flow["to"])
	}
	if !reflect.DeepEqual(m["grid"], []any{[]any{1.0, 2.0}, []any{3.0}}) {
		t.Fatalf("grid %#v", m["grid"])
	}
	if !reflect.DeepEqual(m["quoted"], []any{"a, b", "c, d", []any{"e"}}) {
		t.Fatalf("quoted %#v", m["quoted"])
	}
	if !reflect.DeepEqual(m["tags"], []any{"x", "y"}) {
		t.Fatalf("tags %#v", m["tags"])
	}
	if m["tpl"] != "{{date}}" || m["raw"] != "{not a map}" {
		t.Fatalf("scalars %#v %#v", m["tpl"], m["raw"])
	}
	// the external meta now validates like the inline reader
	lanes := []string{"Backlog", "A fazer", "Fazendo", "Revisão", "Reprovado", "Concluído"}
	f, err := NormalizeBoardFlow(m[BoardFlowKey], lanes)
	if err != nil {
		t.Fatalf("NormalizeBoardFlow: %v", err)
	}
	g, _ := ReadBoardFlow(text, lanes)
	if !reflect.DeepEqual(f, g) {
		t.Fatalf("external %+v != inline %+v", f, g)
	}
}
