package ops

import (
	"encoding/json"
	"strings"
	"testing"
)

// A body that ends with a `%% kanban:settings` opener (no inner lines)
// used to panic slicing text[end of line j : start of line j]. Found by
// the TUI's fuzzer.
func TestParseKanbanSettingsOnLastLine(t *testing.T) {
	for _, text := range []string{
		"%%kanban:settings",
		"%% kanban:settings\n",
		"## A\n\n- [ ] x\n\n%% kanban:settings",
		"---\nkanban-plugin: board\n---\n%%kanban:settings",
	} {
		b := ParseKanban(text)
		if b.Settings[0] < 0 {
			t.Errorf("%q: settings block not found", text)
		}
		for _, name := range []string{"board.read", "card.add"} {
			args := `{}`
			if name == "card.add" {
				args = `{"lane":"A","text":"y"}`
			}
			_, _ = Run(name, text, json.RawMessage(args), Ctx{Kind: "board"})
		}
	}
}

// A card added or moved into an empty lane whose heading is followed by
// indented lines (orphan continuations) lands after them; otherwise they
// would become the card's continuation lines (the web's kanban-edits.ts
// fix, found by its property tests).
func TestCardIntoLaneWithOrphanIndent(t *testing.T) {
	text := "## A\n\n  órfã 😀\n\n  outra\n\n## B\n\n- [ ] x\n"
	out, err := Run("card.move", text, json.RawMessage(`{"card":{"lane":"B","h":"`+Hash("- [ ] x")+`","i":0},"to_lane":"A"}`), Ctx{Kind: "board"})
	if err != nil {
		t.Fatal(err)
	}
	got, aerr := ApplyWire(text, out.Edits)
	if aerr != nil {
		t.Fatal(aerr)
	}
	want := "## A\n\n  órfã 😀\n\n  outra\n- [ ] x\n\n## B\n\n"
	if got != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
	b := ParseKanban(got)
	if len(b.Lanes[0].Cards) != 1 || strings.Contains(got[b.Lanes[0].Cards[0].Start:b.Lanes[0].Cards[0].End], "órfã") {
		t.Fatalf("the card swallowed the orphan lines: %q", got)
	}
	back, _ := ApplyWire(got, out.Inverse)
	if back != text {
		t.Fatalf("inverse %q", back)
	}
}
