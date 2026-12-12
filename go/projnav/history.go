package projnav

// Entry is one pane history entry as far as a project is concerned (§5;
// SPEC-NAVEGACAO §1.2 has the full shape). Kind is project | overview |
// issue | note; Target is the book-relative path of the project note, the
// overview note, the issue note or the note. A project or overview entry carries the view state that is
// restored with it; the panel is never part of an entry.
type Entry struct {
	Kind   string `json:"kind"`
	Target string `json:"target"`
	View   View   `json:"view,omitempty"`
	Lens   string `json:"lens,omitempty"`
	Filter string `json:"filter,omitempty"`
	Group  string `json:"group,omitempty"`
	Cursor string `json:"cursor,omitempty"`
	Cycle  string `json:"cycle,omitempty"` // the viewed cycle's path
}

// Op is one action on a pane, as the history vectors spell it.
type Op struct {
	Op         string `json:"op"`
	Target     string `json:"target,omitempty"`
	View       View   `json:"view,omitempty"`
	Remembered View   `json:"remembered,omitempty"`
	Value      string `json:"value,omitempty"`
}

// History is a pane history (SPEC-NAVEGACAO §1.3 limit, dedupe, truncate)
// plus the pane's panel flag, which navigation closes and restore never
// reopens.
type History struct {
	Entries []Entry `json:"entries"`
	At      int     `json:"at"`
	Panel   bool    `json:"panel"`
	Edge    string  `json:"edge,omitempty"` // "start" | "end" after a refused back / forward
}

// Limit is the per-pane history limit (SPEC-NAVEGACAO §1.3).
const Limit = 100

// NewHistory is an empty pane history.
func NewHistory() *History { return &History{At: -1} }

func (h *History) cur() *Entry {
	if h.At < 0 || h.At >= len(h.Entries) {
		return nil
	}
	return &h.Entries[h.At]
}

// viewEntry reports whether the current entry is a project view (project
// or overview), the only entries that view-state ops update.
func (h *History) viewEntry() *Entry {
	if e := h.cur(); e != nil && (e.Kind == "project" || e.Kind == "overview") {
		return e
	}
	return nil
}

// push adds e after the current entry: it truncates the entries ahead,
// keeps at most Limit and closes the panel.
func (h *History) push(e Entry) {
	h.Panel = false
	h.Entries = append(h.Entries[:h.At+1], e)
	if len(h.Entries) > Limit {
		h.Entries = h.Entries[len(h.Entries)-Limit:]
	}
	h.At = len(h.Entries) - 1
}

// same reports whether the current entry is kind/target (dedupe).
func (h *History) same(kind, target string) bool {
	c := h.cur()
	return c != nil && c.Kind == kind && c.Target == target
}

// Apply runs one op. Ops that change view state on a non-project entry are
// ignored; back and forward at an end set Edge and stay.
func (h *History) Apply(op Op) {
	h.Edge = ""
	switch op.Op {
	case "open_project", "overview":
		kind, overview := "project", op.Op == "overview"
		if overview {
			kind = "overview"
		}
		if h.same(kind, op.Target) {
			// Dedupe: reopening the shown project (Space P k on it) is a
			// view change; filter, lens, cursor and the panel stay.
			if op.View != "" {
				h.cur().View = op.View
			}
			return
		}
		v := op.View
		if v == "" {
			v = op.Remembered
		}
		if v == "" {
			v = Default(overview)
		}
		h.push(Entry{Kind: kind, Target: op.Target, View: v})
	case "open_issue", "open_note":
		kind := op.Op[len("open_"):]
		if !h.same(kind, op.Target) {
			h.push(Entry{Kind: kind, Target: op.Target})
		}
	case "view":
		if e := h.viewEntry(); e != nil {
			e.View = op.View
		}
	case "lens", "filter", "group", "cursor", "cycle":
		if e := h.viewEntry(); e != nil {
			setField(e, op.Op, op.Value)
		}
	case "panel_open":
		h.Panel = h.viewEntry() != nil
	case "panel_close":
		h.Panel = false
	case "back":
		h.move(-1, "start")
	case "forward":
		h.move(1, "end")
	}
}

func setField(e *Entry, field, v string) {
	switch field {
	case "lens":
		e.Lens = v
	case "filter":
		e.Filter = v
	case "group":
		e.Group = v
	case "cursor":
		e.Cursor = v
	case "cycle":
		e.Cycle = v
	}
}

func (h *History) move(by int, edge string) {
	to := h.At + by
	if to < 0 || to >= len(h.Entries) {
		h.Edge = edge
		return
	}
	h.At = to
	h.Panel = false
}
