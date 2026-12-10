package ops

import (
	"reflect"
	"testing"
)

// rules.follow (SPEC-QUADRO-VIVO §8.1): false or an object of the three
// triggers, each a status id or null; anything else is refused.
func TestNormalizeProjectRules_Follow(t *testing.T) {
	n, msg := NormalizeProjectRules(map[string]any{"follow": false, "folder": "Web"})
	if msg != "" || n["follow"] != false || n["folder"] != "Web" {
		t.Fatalf("false: %v %q", n, msg)
	}
	n, msg = NormalizeProjectRules(map[string]any{"follow": map[string]any{"all_done": " review ", "started": nil}})
	if want := map[string]any{"all_done": "review", "started": nil}; msg != "" || !reflect.DeepEqual(n["follow"], want) {
		t.Fatalf("object: %v %q", n, msg)
	}
	for _, bad := range []any{true, "doing", []any{"doing"}, map[string]any{"later": "doing"}, map[string]any{"started": ""}, map[string]any{"started": 3}} {
		if _, msg := NormalizeProjectRules(map[string]any{"follow": bad}); msg == "" {
			t.Fatalf("accepted %v", bad)
		}
	}
}
