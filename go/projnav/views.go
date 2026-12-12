// Package projnav is the Go reference of docs/SPEC-NAVEGACAO-PROJETOS.md
// (moving around a v2 project): the six views and their digits, the pane
// history a project writes (a view change updates the entry, D2), the
// cursor each view shows, the sprint ruler's window, positions, ticks and
// steps, cycle jumps by number or name (`g42⏎`, `:ciclo 42`, D4) and the
// cycle picker's rows. Every function is pure; the vectors in
// vectors/projnav hold the web, Apple and TUI ports to the same answers.
package projnav

// View is a project view id (§2). The digit is its index in Views plus one.
type View string

// The six views, in bar order (§2.1).
const (
	ViewBoard   View = "board"   // Quadro, the default
	ViewList    View = "list"    // Lista
	ViewTree    View = "tree"    // Árvore
	ViewCycle   View = "cycle"   // Ciclo
	ViewRoadmap View = "roadmap" // Roadmap
	ViewReports View = "reports" // Relatórios
)

// Views is the bar order; `1`–`6` pick them in this order.
var Views = []View{ViewBoard, ViewList, ViewTree, ViewCycle, ViewRoadmap, ViewReports}

// Labels are the pt-BR bar labels (the English catalog has Board, List,
// Tree, Cycle, Roadmap, Reports).
var Labels = map[View]string{
	ViewBoard: "Quadro", ViewList: "Lista", ViewTree: "Árvore",
	ViewCycle: "Ciclo", ViewRoadmap: "Roadmap", ViewReports: "Relatórios",
}

// ByDigit returns the view for a digit key 1–6.
func ByDigit(d int) (View, bool) {
	if d < 1 || d > len(Views) {
		return "", false
	}
	return Views[d-1], true
}

// Digit is the view's digit key, 0 for an unknown view.
func Digit(v View) int {
	for i, x := range Views {
		if x == v {
			return i + 1
		}
	}
	return 0
}

// StepView moves through the bar with wrap (`]v` = +1, `[v` = -1). An unknown
// view steps from the default.
func StepView(v View, by int) View {
	i := Digit(v) - 1
	if i < 0 {
		i = 0
	}
	n := len(Views)
	return Views[((i+by)%n+n)%n]
}

// Default is the view a project opens in with nothing remembered: Quadro,
// and Lista for the overview (§2.1).
func Default(overview bool) View {
	if overview {
		return ViewList
	}
	return ViewBoard
}

// Parse reads a stored view preference or a web hash: `view` is one of the
// six ids, or the legacy `issues` whose `display` (list | board | tree)
// names the view (Lista when absent or unknown). Anything else is not a
// view.
func Parse(view, display string) (View, bool) {
	if Digit(View(view)) > 0 {
		return View(view), true
	}
	if view == "issues" {
		switch View(display) {
		case ViewList, ViewBoard, ViewTree:
			return View(display), true
		}
		return ViewList, true
	}
	return "", false
}

// CursorIn is the item a view shows the cursor on (§2.1, shared cursor).
// shared is the pane's cursor issue, visible the view's items in display
// order, ancestors the shared issue's parent chain nearest first. The
// shared issue itself never changes on a view switch: a view without it
// shows a fallback and the next view that has it shows it again.
//   - Relatórios has no issue cursor: "".
//   - The shared issue when the view shows it.
//   - Roadmap: the nearest ancestor it shows (an epic bar), else its first bar.
//   - Otherwise the view's first item, "" when it is empty.
func CursorIn(v View, shared string, visible, ancestors []string) string {
	if v == ViewReports {
		return ""
	}
	in := map[string]bool{}
	for _, x := range visible {
		in[x] = true
	}
	if shared != "" && in[shared] {
		return shared
	}
	if v == ViewRoadmap {
		for _, a := range ancestors {
			if in[a] {
				return a
			}
		}
	}
	if len(visible) > 0 {
		return visible[0]
	}
	return ""
}
