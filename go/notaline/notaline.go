// Package notaline is the reference for the two quiet lines of a note
// (docs/SPEC-QUADRO-VIVO.md §10.5 and §11.1, docs/SPEC-PROPRIEDADES.md §7):
// the properties line under the title and the conversation line at the
// bottom of the note column. Vectors: vectors/notaline.
//
// The functions are pure and locale-free: they say which values show, in
// what order, what overflows into "+N" for a width budget, and what the
// conversation line summarises. Clients format the text (date chips,
// relative times, plurals) from their catalogs and measure it themselves.
package notaline

import (
	"sort"
	"strconv"
	"strings"
)

// Prop is one visible property of the note (hidden keys already removed
// by PropResolve, SPEC-PROPRIEDADES §2), in file order.
type Prop struct {
	Key   string `json:"key"`
	Type  string `json:"type"`
	Value any    `json:"value"`
}

// Tasks are the note's task counts (SPEC-QUADRO-VIVO §6).
type Tasks struct {
	Total int `json:"total"`
	Done  int `json:"done"`
	Late  int `json:"late"`
}

// Input is what the properties line is composed from.
type Input struct {
	Today  string `json:"today"`  // YYYY-MM-DD, book timezone
	Closed bool   `json:"closed"` // the issue's status is in a done stage
	Props  []Prop `json:"props"`
	Tasks  Tasks  `json:"tasks"`
}

// Item is one item of the line. Drop is the rank at which it leaves the
// line when the line is too wide (1 first); nil means it never leaves.
// Prop items join "+N" when dropped.
type Item map[string]any

// Line is the composed properties line.
type Line struct {
	Items []Item `json:"items"`
	More  int    `json:"more"`
}

// Drop ranks (§11.1): progress leaves first, then the assignee, then a
// date that is not overdue, then an urgent priority. Status, an overdue
// date and late tasks never leave.
const (
	dropProgress = 1
	dropPerson   = 2
	dropDate     = 3
	dropPriority = 4
)

// Empty: null, "" (after trimming) and an empty list. false and 0 are values.
func Empty(v any) bool {
	switch x := v.(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(x) == ""
	case []any:
		return len(x) == 0
	case []string:
		return len(x) == 0
	}
	return false
}

func list(v any) []string {
	var out []string
	add := func(s string) {
		s = strings.TrimPrefix(strings.TrimSpace(s), "@")
		if s != "" {
			out = append(out, s)
		}
	}
	switch x := v.(type) {
	case string:
		add(x)
	case []string:
		for _, s := range x {
			add(s)
		}
	case []any:
		for _, s := range x {
			if str, ok := s.(string); ok {
				add(str)
			}
		}
	}
	return out
}

func tagList(v any) []string {
	var out []string
	for _, s := range list(v) {
		out = append(out, strings.TrimPrefix(s, "#"))
	}
	return out
}

// day is the date part of a date or datetime value ("" when it is not one).
func day(v any) string {
	s, ok := v.(string)
	if !ok || len(s) < 10 {
		return ""
	}
	d := s[:10]
	if d[4] != '-' || d[7] != '-' {
		return ""
	}
	return d
}

func ptr(n int) *int { return &n }

// Compose builds the properties line (§11.1).
func Compose(in Input) Line {
	get := map[string]Prop{}
	for _, p := range in.Props {
		if !Empty(p.Value) {
			get[p.Key] = p
		}
	}
	_, issue := get["status"]
	shown := map[string]bool{}
	var items []Item
	if p, ok := get["status"]; ok {
		items = append(items, Item{"kind": "status", "key": "status", "value": p.Value, "drop": nil, "prop": true})
		shown["status"] = true
	}
	if issue {
		shown["type"] = true // the kind icon before the key, never a line item
		if p, ok := get["priority"]; ok {
			if v, _ := p.Value.(string); v == "p0" || v == "p1" {
				tone := "danger"
				if v == "p1" {
					tone = "warning"
				}
				items = append(items, Item{"kind": "priority", "key": "priority", "value": v, "tone": tone, "drop": ptr(dropPriority), "prop": true})
				shown["priority"] = true
			}
		}
		if p, ok := get["assignee"]; ok {
			if us := list(p.Value); len(us) > 0 {
				items = append(items, Item{"kind": "assignee", "key": "assignee", "value": us, "drop": ptr(dropPerson), "prop": true})
				shown["assignee"] = true
			}
		}
	} else if p, ok := get["tags"]; ok {
		if ts := tagList(p.Value); len(ts) > 0 {
			items = append(items, Item{"kind": "tags", "key": "tags", "value": ts, "drop": ptr(dropPerson), "prop": true})
			shown["tags"] = true
		}
	}
	if issue {
		for _, k := range []string{"due", "target", "start"} {
			p, ok := get[k]
			if !ok {
				continue
			}
			d := day(p.Value)
			if d == "" {
				continue
			}
			overdue := k == "due" && !in.Closed && d < in.Today
			it := Item{"kind": "date", "key": k, "value": d, "overdue": overdue, "drop": ptr(dropDate), "prop": true}
			if overdue {
				it["drop"] = nil
			}
			items = append(items, it)
			shown[k] = true
			break
		}
	}
	if in.Tasks.Total > 0 {
		items = append(items, Item{"kind": "progress", "done": in.Tasks.Done, "total": in.Tasks.Total, "drop": ptr(dropProgress), "prop": false})
	}
	if in.Tasks.Late > 0 && !in.Closed {
		items = append(items, Item{"kind": "late", "n": in.Tasks.Late, "drop": nil, "prop": false})
	}
	more := 0
	seen := map[string]bool{}
	for _, p := range in.Props {
		if seen[p.Key] || shown[p.Key] || p.Key == "title" || Empty(p.Value) {
			continue
		}
		seen[p.Key] = true
		more++
	}
	if items == nil {
		items = []Item{}
	}
	return Line{Items: items, More: more}
}

// FitItem is an item's measured width and how it leaves the line.
type FitItem struct {
	W    int  `json:"w"`
	Drop *int `json:"drop"`
	Prop bool `json:"prop"`
}

// MoreWidth is the width of "+N" in cells (clients measure their own).
func MoreWidth(n int) int { return 1 + len(strconv.Itoa(n)) }

// Fit drops items until the line fits budget (§11.1): lowest drop rank
// first, the rightmost of a rank first; a dropped property joins "+N".
// The "+N" item is separated like any item. When nothing more can leave
// and the line is still too wide, clipped is true (clients end it with
// an ellipsis).
func Fit(items []FitItem, sep, budget, more int) (kept []int, outMore int, clipped bool) {
	alive := make([]bool, len(items))
	for i := range alive {
		alive[i] = true
	}
	width := func() int {
		w, n := 0, 0
		for i, it := range items {
			if alive[i] {
				w += it.W
				n++
			}
		}
		if more > 0 {
			w += MoreWidth(more)
			n++
		}
		if n > 1 {
			w += sep * (n - 1)
		}
		return w
	}
	for width() > budget {
		best := -1
		for i, it := range items {
			if !alive[i] || it.Drop == nil {
				continue
			}
			if best < 0 || *it.Drop < *items[best].Drop || (*it.Drop == *items[best].Drop && i > best) {
				best = i
			}
		}
		if best < 0 {
			clipped = true
			break
		}
		alive[best] = false
		if items[best].Prop {
			more++
		}
	}
	kept = []int{}
	for i := range items {
		if alive[i] {
			kept = append(kept, i)
		}
	}
	return kept, more, clipped
}

// Comment is one parsed comment (SPEC-QUADRO-VIVO §10.1).
type Comment struct {
	ID     string `json:"id"`
	Author string `json:"author"`
	Agent  bool   `json:"agent,omitempty"`
	At     string `json:"at"` // YYYY-MM-DD HH:MM, floating
}

// Thread is a root and its replies, in file order.
type Thread struct {
	Root     string    `json:"root"`
	Resolved bool      `json:"resolved"`
	Comments []Comment `json:"comments"`
}

// ConvInput is what the conversation line summarises.
type ConvInput struct {
	Me         string   `json:"me"`
	LastSeen   *string  `json:"last_seen"` // this device's read marker for the note; nil = never opened
	Draft      bool     `json:"draft"`     // an unsent draft for this note on this device
	Pending    int      `json:"pending"`   // comments queued offline
	CanComment bool     `json:"can_comment"`
	Threads    []Thread `json:"threads"`
}

// Last is the latest comment of the open threads.
type Last struct {
	ID     string `json:"id"`
	Author string `json:"author"`
	Agent  bool   `json:"agent"`
	At     string `json:"at"`
}

// Conv is the conversation line (§10.5).
type Conv struct {
	Show     bool  `json:"show"`
	Open     int   `json:"open"`
	Resolved int   `json:"resolved"`
	Last     *Last `json:"last"`
	Unread   bool  `json:"unread"`
	Draft    bool  `json:"draft"`
	Pending  int   `json:"pending"`
	Hint     bool  `json:"hint"`
}

// Summarise builds the conversation line. Only open threads make news:
// the latest activity and the new-activity dot read open threads only;
// your own comments are never news (an agent's are, even under your name).
// A note never opened on this device has no dot.
func Summarise(in ConvInput) Conv {
	out := Conv{Draft: in.Draft, Pending: in.Pending}
	type at struct {
		c   Comment
		ord int
	}
	var news []at
	ord := 0
	for _, t := range in.Threads {
		if t.Resolved {
			out.Resolved++
		} else {
			out.Open++
		}
		for _, c := range t.Comments {
			ord++
			if !t.Resolved {
				news = append(news, at{c, ord})
			}
		}
	}
	sort.SliceStable(news, func(i, j int) bool {
		if news[i].c.At != news[j].c.At {
			return news[i].c.At < news[j].c.At
		}
		return news[i].ord < news[j].ord
	})
	if len(news) > 0 {
		c := news[len(news)-1].c
		out.Last = &Last{ID: c.ID, Author: c.Author, Agent: c.Agent, At: c.At}
	}
	if in.LastSeen != nil {
		for _, n := range news {
			own := n.c.Author == in.Me && !n.c.Agent
			if !own && n.c.At > *in.LastSeen {
				out.Unread = true
				break
			}
		}
	}
	out.Show = len(in.Threads) > 0 || in.Draft || in.Pending > 0
	out.Hint = !out.Show && in.CanComment
	return out
}
