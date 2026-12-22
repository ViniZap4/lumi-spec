package themes

import (
	"slices"
	"sort"
	"strconv"
)

// Source is one file of the person's themes: its name in the folder (or in the
// browser's storage) and its text.
type Source struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

// Entry is a file that gives a theme, or its errors.
type Entry struct {
	File     string `json:"file"`
	ID       string `json:"id,omitempty"`
	Replaces string `json:"replaces,omitempty"` // the built-in it stands in for
	Shadowed bool   `json:"shadowed,omitempty"` // another file with this id is used
	Errors   []Diag `json:"errors,omitempty"`
	Warnings []Diag `json:"warnings,omitempty"`
	theme    *Theme
}

const maxFiles = 200

// List reads the person's files (§8.3): .yaml and .yml, no dot files, byte order,
// at most 200; with a repeated id the last one is used.
func List(files []Source) []Entry {
	files = append([]Source{}, files...)
	sort.SliceStable(files, func(i, j int) bool { return files[i].Name < files[j].Name })
	var out []Entry
	last := map[string]int{}
	for _, f := range files {
		stem, ok := themeStem(f.Name)
		if !ok || len(out) == maxFiles {
			continue
		}
		e := Entry{File: f.Name}
		if e.theme, e.Errors, e.Warnings = Load([]byte(f.Text), stem); e.theme != nil {
			e.ID = e.theme.ID
			if b := Builtin(e.ID); b != nil && b.ID == e.ID {
				e.Replaces = e.ID
			}
			if i, seen := last[e.ID]; seen {
				out[i].Shadowed = true
			}
			last[e.ID] = len(out)
		}
		out = append(out, e)
	}
	return out
}

func themeStem(name string) (string, bool) {
	if name == "" || name[0] == '.' {
		return "", false
	}
	for _, ext := range []string{".yaml", ".yml"} {
		if len(name) > len(ext) && name[len(name)-len(ext):] == ext {
			return name[:len(name)-len(ext)], true
		}
	}
	return "", false
}

// Choice is the theme a client draws with.
type Choice struct {
	ID      string `json:"id"`
	From    string `json:"from"`              // file | builtin | fallback
	Missing string `json:"missing,omitempty"` // the id the setting names and no theme has
}

// Choose finds the theme a setting names (§8.2): the person's file, the built-in
// (by id, then by alias), else the default of that setting. slot is "dark" or
// "light"; id is "" when the person never chose.
func Choose(entries []Entry, slot, id string) Choice {
	def := Default().Defaults.Dark
	if slot == "light" {
		def = Default().Defaults.Light
	}
	if id == "" {
		id = def
	}
	for _, e := range entries {
		if e.theme != nil && !e.Shadowed && e.ID == id {
			return Choice{ID: id, From: "file"}
		}
	}
	if b := Builtin(id); b != nil {
		return Choice{ID: b.ID, From: "builtin"}
	}
	return Choice{ID: def, From: "fallback", Missing: id}
}

// Taken says which ids a theme being added may not get (§8.1): a built-in's or its
// alias, one of the person's files, and one that a setting names, even when no theme
// here has it. Otherwise a file could switch itself on by carrying a missing id.
func Taken(entries []Entry, named []string) func(string) bool {
	return func(id string) bool {
		return Builtin(id) != nil || slices.Contains(named, id) ||
			slices.ContainsFunc(entries, func(e Entry) bool { return e.ID == id })
	}
}

// FreeID is the id a new theme is saved under: adding never replaces (§8.1).
func FreeID(id string, taken func(string) bool) string {
	if !taken(id) {
		return id
	}
	for n := 2; ; n++ {
		s := "-" + strconv.Itoa(n)
		base := id
		if len(base)+len(s) > 40 {
			base = base[:40-len(s)]
		}
		if c := base + s; !taken(c) {
			return c
		}
	}
}
