package projnav

import (
	"strconv"
	"strings"

	"github.com/ViniZap4/lumi-spec/go/ops"
)

// Row is one row of the cycle picker (§6.4). Kind is:
//   - "cycle": a cycle (Path, its identity; Name, its display name);
//   - "label": a section head, Key "planned" or "closed", Count its matches;
//   - "group": a quarter of closed cycles, Key "2026-Q4" (or "none" for
//     cycles without a start), Count its matches, Open whether its rows
//     follow.
//
// The active cycle comes first with no head.
type Row struct {
	Kind  string `json:"kind"`
	Path  string `json:"path,omitempty"`
	Name  string `json:"name,omitempty"`
	Key   string `json:"key,omitempty"`
	Count int    `json:"count,omitempty"`
	Open  bool   `json:"open,omitempty"`
}

// Quarter is a date's quarter key, "YYYY-Qn"; "none" without a date. The
// clients label it "2026 T4" (pt-BR) / "2026 Q4" (en).
func Quarter(date string) string {
	if len(date) < 7 {
		return "none"
	}
	m, err := strconv.Atoi(date[5:7])
	if err != nil || m < 1 || m > 12 {
		return "none"
	}
	return date[:4] + "-Q" + strconv.Itoa((m-1)/3+1)
}

var (
	monthsPt     = []string{"jan", "fev", "mar", "abr", "mai", "jun", "jul", "ago", "set", "out", "nov", "dez"}
	monthsPtLong = []string{"janeiro", "fevereiro", "março", "abril", "maio", "junho", "julho", "agosto", "setembro", "outubro", "novembro", "dezembro"}
	monthsEn     = []string{"jan", "feb", "mar", "apr", "may", "jun", "jul", "aug", "sep", "oct", "nov", "dec"}
	monthsEnLong = []string{"january", "february", "march", "april", "may", "june", "july", "august", "september", "october", "november", "december"}
	stateWords   = map[string]string{"planned": "planejado planned", "active": "ativo active", "closed": "encerrado closed"}
)

func dateWords(date string) string {
	if len(date) < 7 {
		return ""
	}
	m, err := strconv.Atoi(date[5:7])
	if err != nil || m < 1 || m > 12 {
		return ""
	}
	i := m - 1
	return strings.Join([]string{monthsPt[i], monthsPtLong[i], monthsEn[i], monthsEnLong[i], date[:4]}, " ")
}

// Haystack is the folded text a picker query searches: name, aliases, goal, the
// start and end months (pt-BR and English, short and long) and years, and
// the state in both languages.
func Haystack(c Cycle) string {
	return ops.FoldStatus(strings.Join([]string{c.Name(), strings.Join(c.Aliases, " "), c.Goal, dateWords(c.Start), dateWords(c.End), stateWords[c.State()]}, " "))
}

// Matches reports whether every whitespace-separated token of the query,
// folded, is a substring of the cycle's Haystack. An empty query matches.
func Matches(c Cycle, query string) bool {
	h := Haystack(c)
	for _, tok := range strings.Fields(ops.FoldStatus(query)) {
		if !strings.Contains(h, tok) {
			return false
		}
	}
	return true
}

func cycleRow(c Cycle) Row { return Row{Kind: "cycle", Path: c.Path, Name: c.Name()} }

// PickerRows lists the picker for ordered cycles (Order), a query and the
// viewed cycle's path: the active cycle; then "planned" and the planned cycles
// ascending; then "closed" and the closed cycles descending, grouped by the
// quarter of their start. Without a query the most recent quarter and the
// viewed cycle's quarter are open; with one, every group with a match is
// open and sections or groups without matches are left out.
func PickerRows(ordered []Cycle, query, viewed string) []Row {
	q := strings.TrimSpace(query) != ""
	var active, planned, closed, undated []Cycle
	for _, c := range ordered {
		if !Matches(c, query) {
			continue
		}
		switch c.State() {
		case "active":
			active = append(active, c)
		case "closed":
			if c.Start == "" {
				undated = append(undated, c)
			} else {
				closed = append([]Cycle{c}, closed...)
			}
		default:
			planned = append(planned, c)
		}
	}
	closed = append(closed, undated...)
	rows := []Row{}
	for _, c := range active {
		rows = append(rows, cycleRow(c))
	}
	if len(planned) > 0 {
		rows = append(rows, Row{Kind: "label", Key: "planned", Count: len(planned)})
		for _, c := range planned {
			rows = append(rows, cycleRow(c))
		}
	}
	if len(closed) == 0 {
		return rows
	}
	rows = append(rows, Row{Kind: "label", Key: "closed", Count: len(closed)})
	open := map[string]bool{Quarter(closed[0].Start): true}
	for _, c := range closed {
		if c.Path == viewed {
			open[Quarter(c.Start)] = true
		}
	}
	for _, g := range groupByQuarter(closed) {
		isOpen := q || open[g.key]
		rows = append(rows, Row{Kind: "group", Key: g.key, Count: len(g.cycles), Open: isOpen})
		if isOpen {
			for _, c := range g.cycles {
				rows = append(rows, cycleRow(c))
			}
		}
	}
	return rows
}

type quarterGroup struct {
	key    string
	cycles []Cycle
}

// groupByQuarter keeps the closed cycles' order (descending, without a
// start last) and starts a group at each new quarter.
func groupByQuarter(closed []Cycle) []quarterGroup {
	var gs []quarterGroup
	idx := map[string]int{}
	for _, c := range closed {
		k := Quarter(c.Start)
		i, ok := idx[k]
		if !ok {
			i = len(gs)
			idx[k] = i
			gs = append(gs, quarterGroup{key: k})
		}
		gs[i].cycles = append(gs[i].cycles, c)
	}
	return gs
}

// PickerCursor is where the picker's cursor is for rows built from query:
// with an empty query, on the viewed cycle (path) when it has a row;
// after a query change, on the first cycle row whose display name equals
// the query (folded); otherwise on the first cycle row. "" when no row is
// a cycle. It returns the cycle's path.
func PickerCursor(rows []Row, query, viewed string) string {
	q := ops.FoldStatus(query)
	first := ""
	for _, r := range rows {
		if r.Kind != "cycle" {
			continue
		}
		if (q != "" && ops.FoldStatus(r.Name) == q) || (q == "" && r.Path == viewed) {
			return r.Path
		}
		if first == "" {
			first = r.Path
		}
	}
	return first
}
