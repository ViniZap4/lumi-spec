package ops

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// Budgets (SPEC-OPS §9): a planner takes ≤ 1 ms on a 500-card board and
// ≤ 3 ms on a 1,000-node canvas.

func bigBoard(n int) string {
	var sb strings.Builder
	for l := 0; l < 5; l++ {
		fmt.Fprintf(&sb, "## Lane %d\n\n", l)
		for c := 0; c < n/5; c++ {
			fmt.Fprintf(&sb, "- [ ] Card %d-%d @{2026-12-0%d} #t%d\n", l, c, 1+c%9, c%7)
		}
		sb.WriteString("\n\n")
	}
	return sb.String()
}

func BenchmarkCardMove500(b *testing.B) {
	text := bigBoard(500)
	bd := ParseKanban(text)
	c := bd.Lanes[0].Cards[50]
	args, _ := json.Marshal(map[string]any{"card": addrOf(bd, c), "to_lane": "Lane 3", "to_index": 10})
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Run("card.move", text, args, Ctx{Kind: "board"}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCanvasUpdate1000(b *testing.B) {
	var nodes []string
	for i := 0; i < 1000; i++ {
		nodes = append(nodes, fmt.Sprintf(`{"id":"n%d","type":"text","text":"nó %d","x":%d,"y":%d,"width":250,"height":60}`, i, i, (i%40)*300, (i/40)*100))
	}
	text := "{\n\t\"nodes\":[\n\t\t" + strings.Join(nodes, ",\n\t\t") + "\n\t],\n\t\"edges\":[]\n}"
	args := json.RawMessage(`{"id":"n500","set":{"x":12345}}`)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Run("canvas.node.update", text, args, Ctx{Kind: "canvas"}); err != nil {
			b.Fatal(err)
		}
	}
}
