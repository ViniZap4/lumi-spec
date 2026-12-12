package projnav

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/ViniZap4/lumi-spec/go/ops"
)

// MaxCount caps a count or a cycle number (SPEC-KEYMAP §3).
const MaxCount = 9999

// Command is a parsed command-line or key result.
type Command struct {
	ID   string         `json:"command"`
	Args map[string]any `json:"args,omitempty"`
}

// activeWords name the active cycle on the command line (pt-BR and en).
var activeWords = map[string]bool{"ativo": true, "atual": true, "active": true, "current": true}

// projectVerbs are the bar actions hidden from the bar (§8), by their
// command-line words in pt-BR and English.
var projectVerbs = map[string]string{
	"regras": "project.rules", "rules": "project.rules",
	"adotar": "project.adopt", "adopt": "project.adopt",
	"nota": "project.note", "note": "project.note",
}

// ParseCommand reads lumi's command line in a project view (a leading `:`
// is allowed; words split on any whitespace): the cycle command `ciclo` /
// `cycle` (§6.3), and the bar verbs `regras` / `rules`, `adotar` / `adopt`,
// `nota` / `note` (§8), which take no argument. ok is false for any other
// line.
func ParseCommand(line string) (Command, bool) {
	s := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), ":"))
	word, rest := s, ""
	if i := strings.IndexFunc(s, unicode.IsSpace); i >= 0 {
		word, rest = s[:i], strings.TrimSpace(s[i:])
	}
	w := strings.ToLower(word)
	if id, ok := projectVerbs[w]; ok && rest == "" {
		return Command{ID: id}, true
	}
	if w != "ciclo" && w != "cycle" {
		return Command{}, false
	}
	return parseCiclo(rest), true
}

// parseCiclo reads the cycle command's argument: nothing opens Ciclo on
// its default cycle; `ativo` / `atual` / `active` / `current` the active
// cycle; a number (an optional `#` before it, capped at 9999) jumps by
// number; anything else is a name.
func parseCiclo(rest string) Command {
	switch {
	case rest == "":
		return Command{ID: "project.tab", Args: map[string]any{"view": string(ViewCycle)}}
	case activeWords[ops.FoldStatus(rest)]:
		return Command{ID: "cycle.active"}
	}
	if n, ok := number(strings.TrimPrefix(rest, "#")); ok {
		return Command{ID: "cycle.goto", Args: map[string]any{"n": n}}
	}
	return Command{ID: "cycle.goto", Args: map[string]any{"name": rest}}
}

// number parses a run of ASCII digits, capped at MaxCount.
func number(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	n := 0
	for i := 0; i < len(s); i++ {
		if !isDigit(s[i]) {
			return 0, false
		}
		n = min(MaxCount, n*10+int(s[i]-'0'))
	}
	return n, true
}

// GotoResult is what `g` followed by digits does (§6.3, D4):
//   - goto: `g` digits `<CR>` jumps to cycle N (opens Ciclo from another view);
//   - pending: the sequence is unfinished, Text is the legend ("g42");
//   - cancel: `<Esc>` dropped it; Rest is handled as new keys;
//   - drop: another key ended it; that key and the rest are handled alone;
//   - other: not a `g`-digit sequence (`g g`, `g a`, …): the keymap decides.
type GotoResult struct {
	Result string   `json:"result"`
	N      int      `json:"n,omitempty"`
	Text   string   `json:"text,omitempty"`
	Rest   []string `json:"rest,omitempty"`
}

// GotoKeys runs the `g`-digits machine over a key sequence in Vim
// notation. After `g` the first digit must be 1–9 (as for counts, `0`
// alone is not a number); later digits 0–9 extend it, capped at 9999.
// After `g`, digits never pick a view.
func GotoKeys(keys []string) GotoResult {
	if len(keys) == 0 || keys[0] != "g" {
		return GotoResult{Result: "other"}
	}
	if len(keys) == 1 {
		return GotoResult{Result: "pending", Text: "g"}
	}
	if len(keys[1]) != 1 || keys[1][0] < '1' || keys[1][0] > '9' {
		return GotoResult{Result: "other"}
	}
	n := 0
	for i, k := range keys[1:] {
		switch {
		case len(k) == 1 && isDigit(k[0]):
			n = min(MaxCount, n*10+int(k[0]-'0'))
		case k == "<CR>":
			return GotoResult{Result: "goto", N: n, Rest: tail(keys, i+2)}
		case k == "<Esc>":
			return GotoResult{Result: "cancel", Rest: tail(keys, i+2)}
		default:
			return GotoResult{Result: "drop", Rest: tail(keys, i+1)}
		}
	}
	return GotoResult{Result: "pending", Text: "g" + strconv.Itoa(n)}
}

func tail(keys []string, from int) []string {
	if from >= len(keys) {
		return nil
	}
	return append([]string(nil), keys[from:]...)
}
