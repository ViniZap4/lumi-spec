package ops

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// The taskstatus family (vectors/taskstatus/cases.json, SPEC-PROJECTS §2)
// against the reference registry, the markdown scanner and the card parser.

type taskStatusVectors struct {
	Defaults  []TaskStatus   `json:"defaults"`
	Modifiers []TaskModifier `json:"modifiers"`
	Parse     []struct {
		Name, Line, Symbol, Modifier, Type, Text string
		Task                                     bool
		Done                                     bool
	} `json:"parse"`
	Cycle []struct {
		Symbol, Next string
	} `json:"cycle"`
	Toggle []struct {
		Symbol string  `json:"symbol"`
		To     *string `json:"to"`
	} `json:"toggle"`
	Validate []struct {
		Name     string       `json:"name"`
		Statuses []TaskStatus `json:"statuses"`
		OK       bool         `json:"ok"`
	} `json:"validate"`
}

func TestTaskStatusVectors(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "vectors", "taskstatus", "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var v taskStatusVectors
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(v.Defaults, DefaultTaskStatuses) {
		t.Errorf("defaults differ from DefaultTaskStatuses")
	}
	if !reflect.DeepEqual(v.Modifiers, TaskModifiers) {
		t.Errorf("modifiers differ from TaskModifiers")
	}
	set := NewStatusSet(nil)
	for _, c := range v.Parse {
		ls := scanMarkdown(c.Line)
		l := ls[0]
		if l.task != c.Task {
			t.Errorf("%s: task=%v, want %v", c.Name, l.task, c.Task)
			continue
		}
		// the board parser agrees (cards: same checkbox rule)
		if c.Line[0] == '-' || c.Line[0] == '*' || c.Line[0] == '+' {
			_, _, box, _, _ := itemMatch(c.Line)
			if (box >= 0) != c.Task {
				t.Errorf("%s: card checkbox=%v, want %v", c.Name, box >= 0, c.Task)
			}
		}
		if !c.Task {
			continue
		}
		st := set.Of(l.status)
		got := [5]any{l.status, l.mod, st.Type, st.Done(), c.Line[l.contentStart:l.cEnd]}
		want := [5]any{c.Symbol, c.Modifier, c.Type, c.Done, c.Text}
		if got != want {
			t.Errorf("%s: got %v, want %v", c.Name, got, want)
		}
	}
	for _, c := range v.Cycle {
		if got := set.Of(c.Symbol).Next; got != c.Next {
			t.Errorf("cycle %q: %q, want %q", c.Symbol, got, c.Next)
		}
	}
	for _, c := range v.Toggle {
		st := set.Of(c.Symbol)
		var got *string
		if st.IsTask() {
			s := set.TodoSymbol()
			if !st.Done() {
				s = set.DoneSymbol()
			}
			got = &s
		}
		if (got == nil) != (c.To == nil) || (got != nil && *got != *c.To) {
			t.Errorf("toggle %q: %v, want %v", c.Symbol, got, c.To)
		}
	}
	for _, c := range v.Validate {
		msg := ValidateTaskStatuses(c.Statuses)
		if (msg == "") != c.OK {
			t.Errorf("validate %s: %q, want ok=%v", c.Name, msg, c.OK)
		}
	}
}
