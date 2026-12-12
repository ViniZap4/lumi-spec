package ops

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The Quadro vivo vectors (vectors/quadro, docs/SPEC-QUADRO-VIVO.md §16)
// against the reference: flow.go, trail.go, progress.go, comments.go and
// the comment.* planners.

const quadroDir = "../../vectors/quadro"

type qvFile struct {
	Registries map[string][]IssueStatus `json:"registries"`
}

func qvLoad(t *testing.T, name string, v any) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(quadroDir, name))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

// qvReg resolves a case's registry: a name of the file's registries or an
// inline list.
func qvReg(t *testing.T, regs map[string][]IssueStatus, raw json.RawMessage) []IssueStatus {
	t.Helper()
	var name string
	if json.Unmarshal(raw, &name) == nil {
		r, ok := regs[name]
		if !ok {
			t.Fatalf("unknown registry %q", name)
		}
		return r
	}
	var l []IssueStatus
	if err := json.Unmarshal(raw, &l); err != nil {
		t.Fatal(err)
	}
	return l
}

func qvCheck(t *testing.T, what string, got, want any) {
	t.Helper()
	if !p2eq(got, want) {
		g, _ := json.Marshal(p2norm(got))
		w, _ := json.Marshal(p2norm(want))
		t.Errorf("%s:\n got  %s\n want %s", what, g, w)
	}
}

func TestQuadroFlow(t *testing.T) {
	var d struct {
		qvFile
		Validate []struct {
			Name     string          `json:"name"`
			Registry json.RawMessage `json:"registry"`
			Error    *string         `json:"error"`
		} `json:"validate"`
		Columns []struct {
			Registry json.RawMessage `json:"registry"`
			Columns  [][]string      `json:"columns"`
		} `json:"columns"`
		Transitions []struct {
			Registry    json.RawMessage        `json:"registry"`
			Explicit    bool                   `json:"explicit"`
			Transitions map[string]FlowTargets `json:"transitions"`
		} `json:"transitions"`
		Arrows []struct {
			Registry json.RawMessage `json:"registry"`
			Arrows   []FlowArrow     `json:"arrows"`
		} `json:"arrows"`
		Resolve []struct {
			Name     string          `json:"name"`
			Registry json.RawMessage `json:"registry"`
			Policy   string          `json:"policy"`
			Status   string          `json:"status"`
			Key      string          `json:"key"`
			Trail    any             `json:"trail"`
			Expect   any             `json:"expect"`
		} `json:"resolve"`
		Vertical []struct {
			Name     string          `json:"name"`
			Registry json.RawMessage `json:"registry"`
			Policy   string          `json:"policy"`
			Status   string          `json:"status"`
			Key      string          `json:"key"`
			AtEdge   bool            `json:"at_edge"`
			Expect   any             `json:"expect"`
		} `json:"vertical"`
		Check []struct {
			Name     string          `json:"name"`
			Registry json.RawMessage `json:"registry"`
			Policy   string          `json:"policy"`
			From     string          `json:"from"`
			To       string          `json:"to"`
			Expect   any             `json:"expect"`
		} `json:"check"`
		Picker []struct {
			Name     string          `json:"name"`
			Registry json.RawMessage `json:"registry"`
			Status   string          `json:"status"`
			Expect   []FlowPickRow   `json:"expect"`
		} `json:"picker"`
		NoteBoard []struct {
			Name        string     `json:"name"`
			Frontmatter string     `json:"frontmatter"`
			Lanes       []string   `json:"lanes_in_file"`
			Columns     [][]string `json:"columns"`
		} `json:"note_board"`
	}
	qvLoad(t, "flow.json", &d)
	n := 0
	for _, c := range d.Validate {
		got := ValidateIssueFlow(qvReg(t, d.Registries, c.Registry))
		want := ""
		if c.Error != nil {
			want = *c.Error
		}
		if got != want {
			t.Errorf("validate %s: %q, want %q", c.Name, got, want)
		}
		n++
	}
	for _, c := range d.Columns {
		qvCheck(t, "columns "+string(c.Registry), FlowColumns(qvReg(t, d.Registries, c.Registry)), c.Columns)
		n++
	}
	for _, c := range d.Transitions {
		tr, ex := FlowTransitions(qvReg(t, d.Registries, c.Registry))
		if ex != c.Explicit {
			t.Errorf("transitions %s: explicit %v", c.Registry, ex)
		}
		qvCheck(t, "transitions "+string(c.Registry), tr, c.Transitions)
		n++
	}
	for _, c := range d.Arrows {
		qvCheck(t, "arrows "+string(c.Registry), FlowArrows(qvReg(t, d.Registries, c.Registry)), c.Arrows)
		n++
	}
	for _, c := range d.Resolve {
		qvCheck(t, "resolve "+c.Name, FlowResolve(qvReg(t, d.Registries, c.Registry), c.Policy, c.Status, c.Key, c.Trail), c.Expect)
		n++
	}
	for _, c := range d.Vertical {
		if !c.AtEdge {
			t.Fatalf("vertical %s: only edge cases are pinned", c.Name)
		}
		qvCheck(t, "vertical "+c.Name, FlowResolve(qvReg(t, d.Registries, c.Registry), c.Policy, c.Status, c.Key, nil), c.Expect)
		n++
	}
	for _, c := range d.Check {
		qvCheck(t, "check "+c.Name, FlowCheck(qvReg(t, d.Registries, c.Registry), c.Policy, c.From, c.To), c.Expect)
		n++
	}
	for _, c := range d.Picker {
		qvCheck(t, "picker "+c.Name, FlowPicker(qvReg(t, d.Registries, c.Registry), c.Status), c.Expect)
		n++
	}
	for _, c := range d.NoteBoard {
		f, warn := ReadBoardFlow("---\n"+c.Frontmatter+"---\n", c.Lanes)
		if f == nil || warn != "" {
			t.Errorf("note_board %s: flow %v (%s)", c.Name, f, warn)
			continue
		}
		qvCheck(t, "note_board "+c.Name, f.Columns(c.Lanes), c.Columns)
		// the canonical writer never writes [[ or ]] and reads back the same flow
		w := f.YAML("\n")
		if strings.Contains(w, "[[") || strings.Contains(w, "]]") {
			t.Errorf("note_board %s: canonical form has [[ or ]]: %s", c.Name, w)
		}
		g, warn2 := ReadBoardFlow("---\nkanban-plugin: board\n"+w+"---\n", c.Lanes)
		if g == nil || warn2 != "" {
			t.Errorf("note_board %s: canonical form does not read back (%s): %s", c.Name, warn2, w)
		} else {
			qvCheck(t, "note_board roundtrip "+c.Name, g, f)
		}
		n++
	}
	t.Logf("%d flow cases", n)
}

func TestQuadroTrail(t *testing.T) {
	var d struct {
		qvFile
		Record []struct {
			Name     string          `json:"name"`
			Registry json.RawMessage `json:"registry"`
			Trail    any             `json:"trail"`
			Status   string          `json:"status"`
			To       string          `json:"to"`
			Now      string          `json:"now"`
			Expect   map[string]any  `json:"expect"`
		} `json:"record"`
		Display []struct {
			Name     string          `json:"name"`
			Registry json.RawMessage `json:"registry"`
			Trail    any             `json:"trail"`
			Expect   any             `json:"expect"`
		} `json:"display"`
	}
	qvLoad(t, "trail.json", &d)
	for _, c := range d.Record {
		now, err := time.Parse(time.RFC3339, c.Now)
		if err != nil {
			t.Fatal(err)
		}
		got := TrailRecord(qvReg(t, d.Registries, c.Registry), c.Trail, c.Status, c.To, now)
		if c.Expect == nil {
			if got != nil {
				t.Errorf("record %s: %v, want nothing written", c.Name, got)
			}
			continue
		}
		qvCheck(t, "record "+c.Name, got, c.Expect)
	}
	for _, c := range d.Display {
		v, ok := TrailDisplay(qvReg(t, d.Registries, c.Registry), c.Trail)
		if !ok {
			t.Errorf("display %s: unparsable", c.Name)
			continue
		}
		qvCheck(t, "display "+c.Name, v, c.Expect)
	}
	t.Logf("%d record, %d display cases", len(d.Record), len(d.Display))
}

func TestQuadroProgress(t *testing.T) {
	var d struct {
		Cases []struct {
			Name   string         `json:"name"`
			Text   string         `json:"text"`
			Today  string         `json:"today"`
			Expect map[string]any `json:"expect"`
		} `json:"cases"`
	}
	qvLoad(t, "progress.json", &d)
	for _, c := range d.Cases {
		p := TaskProgress(c.Text, nil, c.Today)
		got := p2norm(p).(map[string]any)
		if l := p.LabelPT(); l != "" {
			got["label_pt"] = l
		} else {
			got["label_pt"] = nil
		}
		qvCheck(t, "progress "+c.Name, got, c.Expect)
	}
	t.Logf("%d progress cases", len(d.Cases))
}

func TestQuadroFollow(t *testing.T) {
	var d struct {
		qvFile
		Cases []struct {
			Name     string          `json:"name"`
			Registry json.RawMessage `json:"registry"`
			Rule     *FollowRule     `json:"rule"`
			Policy   string          `json:"policy"`
			Status   string          `json:"status"`
			Before   TaskCounts      `json:"before"`
			After    TaskCounts      `json:"after"`
			Expect   *struct {
				To      string `json:"to"`
				Trigger string `json:"trigger"`
			} `json:"expect"`
			Reason string `json:"reason"`
		} `json:"cases"`
	}
	qvLoad(t, "follow.json", &d)
	for _, c := range d.Cases {
		to, trig, reason := FollowTasks(qvReg(t, d.Registries, c.Registry), c.Rule, c.Policy, c.Status, c.Before, c.After)
		switch {
		case c.Expect == nil && to != "":
			t.Errorf("follow %s: moved to %s (%s), want nothing", c.Name, to, trig)
		case c.Expect == nil && c.Reason != "" && reason != c.Reason:
			t.Errorf("follow %s: reason %q, want %q", c.Name, reason, c.Reason)
		case c.Expect != nil && (to != c.Expect.To || trig != c.Expect.Trigger):
			t.Errorf("follow %s: %q %q (%s), want %q %q", c.Name, to, trig, reason, c.Expect.To, c.Expect.Trigger)
		}
	}
	t.Logf("%d follow cases", len(d.Cases))
}

func TestQuadroComments(t *testing.T) {
	var d struct {
		Parse []struct {
			Name   string `json:"name"`
			Text   string `json:"text"`
			Expect struct {
				Comments []map[string]any `json:"comments"`
				Threads  []CommentThread  `json:"threads"`
			} `json:"expect"`
		} `json:"parse"`
		Serialize []struct {
			Name    string  `json:"name"`
			Comment Comment `json:"comment"`
			Expect  string  `json:"expect"`
		} `json:"serialize"`
		Roundtrip []struct {
			Name string `json:"name"`
			Text string `json:"text"`
		} `json:"roundtrip"`
		NextID []struct {
			Name   string `json:"name"`
			Text   string `json:"text"`
			Expect string `json:"expect"`
		} `json:"next_id"`
		Section []struct {
			Name    string `json:"name"`
			Text    string `json:"text"`
			Heading string `json:"heading"`
			Expect  *struct {
				Start int `json:"start"`
				End   int `json:"end"`
			} `json:"expect"`
		} `json:"section"`
		Plan []struct {
			Name   string          `json:"name"`
			Op     string          `json:"op"`
			Text   string          `json:"text"`
			Args   json.RawMessage `json:"args"`
			Ctx    Ctx             `json:"ctx"`
			Expect struct {
				Text   string `json:"text"`
				Result any    `json:"result"`
			} `json:"expect"`
		} `json:"plan"`
	}
	qvLoad(t, "comments.json", &d)
	if len(d.Section) == 0 {
		t.Fatal("no section cases")
	}
	for _, c := range d.Section {
		start, end, ok := CommentSectionLines(c.Text, c.Heading)
		switch {
		case c.Expect == nil && ok:
			t.Errorf("section/%s: found [%d, %d), want none", c.Name, start, end)
		case c.Expect != nil && (!ok || start != c.Expect.Start || end != c.Expect.End):
			t.Errorf("section/%s: [%d, %d) ok=%v, want [%d, %d)", c.Name, start, end, ok, c.Expect.Start, c.Expect.End)
		}
	}
	for _, c := range d.Parse {
		cs, ths := ParseComments(c.Text)
		got := []map[string]any{}
		for _, x := range cs {
			if x.Malformed {
				got = append(got, map[string]any{"line": x.Line, "end_line": x.EndLine, "malformed": true})
				continue
			}
			m := map[string]any{"line": x.Line, "end_line": x.EndLine, "id": x.ID, "author": x.Author, "agent": x.Agent,
				"at": x.At, "edited": x.Edited, "fold": x.Fold, "body": x.Body}
			if x.Re != "" {
				m["re"] = x.Re
			}
			got = append(got, m)
		}
		qvCheck(t, "parse "+c.Name+" comments", got, c.Expect.Comments)
		qvCheck(t, "parse "+c.Name+" threads", ths, c.Expect.Threads)
		// the ledger hash never sees the fold sign
		for _, x := range cs {
			if !x.Malformed && CommentHeaderHash(x.Header) != CommentHeaderHash(commentTitle(x)) {
				t.Errorf("parse %s: header of ^%s does not re-serialise", c.Name, x.ID)
			}
		}
	}
	for _, c := range d.Serialize {
		if got := SerializeComment(c.Comment); got != c.Expect {
			t.Errorf("serialize %s:\n got  %q\n want %q", c.Name, got, c.Expect)
		}
		// and it parses back to the same comment
		cs, _ := ParseComments(c.Expect + "\n")
		if len(cs) != 1 || cs[0].Body != c.Comment.Body || cs[0].ID != c.Comment.ID {
			t.Errorf("serialize %s: does not parse back: %+v", c.Name, cs)
		}
	}
	for _, c := range d.Roundtrip {
		lines := strings.Split(c.Text, "\n")
		cs, _ := ParseComments(c.Text)
		for _, x := range cs {
			if x.Malformed {
				continue
			}
			want := strings.Join(lines[x.Line-1:x.EndLine], "\n")
			if got := SerializeComment(x); got != want {
				t.Errorf("roundtrip %s ^%s:\n got  %q\n want %q", c.Name, x.ID, got, want)
			}
		}
	}
	for _, c := range d.NextID {
		if got := NextCommentID(c.Text); got != c.Expect {
			t.Errorf("next_id %s: %s, want %s", c.Name, got, c.Expect)
		}
	}
	for _, c := range d.Plan {
		out, err := Run(c.Op, c.Text, c.Args, c.Ctx)
		if err != nil {
			t.Errorf("plan %s: %v", c.Name, err)
			continue
		}
		after, aerr := ApplyWire(c.Text, out.Edits)
		if aerr != nil {
			t.Errorf("plan %s: %v", c.Name, aerr)
			continue
		}
		if after != c.Expect.Text {
			t.Errorf("plan %s:\n got  %q\n want %q", c.Name, after, c.Expect.Text)
		}
		qvCheck(t, "plan "+c.Name+" result", out.Result, c.Expect.Result)
		// the planner contract: resolve / reopen change one character per comment header
		if c.Op == "comment.resolve" || c.Op == "comment.reopen" {
			for _, e := range out.Edits {
				if e.To-e.From+len([]rune(e.Insert)) != 1 {
					t.Errorf("plan %s: edit %+v is not one character", c.Name, e)
				}
			}
		}
		// every edit stays inside comment blocks or the section insert
		if strings.Contains(c.Op, "resolve") || strings.Contains(c.Op, "reopen") || strings.Contains(c.Op, "reply") {
			assertCommentScoped(t, c.Name, c.Text, out.Edits)
		}
	}
	t.Logf("%d parse, %d serialize, %d plan cases", len(d.Parse), len(d.Serialize), len(d.Plan))
}

// assertCommentScoped checks the executor's defence in depth (§10.2): every
// edit touches only comment callout lines (or inserts right after one).
func assertCommentScoped(t *testing.T, name, text string, es []WireEdit) {
	t.Helper()
	cs, _ := ParseComments(text)
	u := func(b int) int { return Utf16Len(text[:b]) }
	for _, e := range es {
		ok := false
		for _, c := range cs {
			if u(c.start) <= e.From && e.To <= u(c.end) {
				ok = true
			}
		}
		if !ok {
			t.Errorf("plan %s: edit %+v leaves the comment blocks", name, e)
		}
	}
}
