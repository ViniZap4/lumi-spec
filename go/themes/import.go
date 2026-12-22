package themes

import (
	"cmp"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"math"
	"path"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// MaxImportBytes is the size limit of a source file (§9.1).
const MaxImportBytes = 1 << 20

const maxDepth = 32

// maxPath is the longest key, and the longest full path of a key, of a YAML or TOML
// source, in bytes (§9.1). Every child repeats the path of its parent, so without a
// limit one long key with many children takes gigabytes.
const maxPath = 256

// Imported is one theme found in a source file. The colours are the source's own:
// contrast is corrected when the theme is drawn, never here.
type Imported struct {
	File *File             `json:"-"`
	Text string            `json:"text"` // the lumi-theme/1 file to save
	From map[string]string `json:"from"` // slot -> where it came from
}

// Detect names the format of a theme file by its content (§9.1), "" when unknown.
// A `lumi-theme:` line is looked for first: lumi's own files also have a `colors:`
// block, which is all that tells the older Alacritty files. "lumi-theme" is read
// with Load, never imported.
func Detect(data []byte) string {
	text := strings.TrimPrefix(string(data), "\ufeff")
	head := strings.TrimSpace(text)
	switch {
	case reNew.MatchString(text):
		return "lumi-theme"
	case strings.HasPrefix(head, "<"):
		return "itermcolors"
	case strings.HasPrefix(head, "{") || strings.HasPrefix(head, "/"):
		return "vscode"
	case reBaseKey.MatchString(text):
		return "base16"
	case reTOMLColors.MatchString(text), reYAMLColors.MatchString(text):
		return "alacritty"
	}
	return ""
}

// Import recognises the format by content and maps it to slots (§9). A failure is
// one Diag; nothing named inside the source is ever opened.
func Import(data []byte, filename string) (format string, out []Imported, fail *Diag) {
	if len(data) > MaxImportBytes {
		return "", nil, &Diag{Code: "import_too_large"}
	}
	text := strings.TrimPrefix(string(data), "\ufeff")
	if !utf8.ValidString(text) || strings.IndexByte(text, 0) >= 0 {
		return "", nil, &Diag{Code: "import_unsupported"}
	}
	stem := strings.TrimSuffix(path.Base(strings.ReplaceAll(filename, `\`, "/")), path.Ext(filename))
	var err error
	head := strings.TrimSpace(text)
	switch format = Detect(data); format {
	case "itermcolors":
		out, err = importITerm(head)
	case "vscode":
		out, err = importVSCode(head)
	case "base16":
		out, err = importBase(text)
		if err == nil && out[0].From["overlay"] != "" {
			format = "base24"
		}
	case "alacritty":
		read := readNested
		if reTOMLColors.MatchString(text) {
			read = readTOML
		}
		var v map[string]string
		if v, err = read(text); err == nil {
			out, err = importAlacritty(v)
		}
	default: // unknown, or already a lumi theme
		return format, nil, &Diag{Code: "import_unsupported"}
	}
	var inc includeError
	switch {
	case errors.As(err, &inc):
		return format, nil, &Diag{Code: "import_include", Value: clip(string(inc))}
	case errors.Is(err, errNoColours):
		return format, nil, &Diag{Code: "import_unsupported"}
	case err != nil:
		return format, nil, &Diag{Code: "import_invalid"}
	}
	for i := range out {
		f := out[i].File
		suffix := ""
		if len(out) == 2 {
			suffix = map[string]string{"dark": " Dark", "light": " Light"}[f.Appearance]
		}
		f.Name = cmp.Or(cleanName(f.Name, 40-len(suffix)), cleanName(stem, 40-len(suffix)), "Theme") + suffix
		if f.ID = Slug(f.Name); f.ID == "" {
			f.ID = "theme"
		}
		f.Author = cleanName(f.Author, 80)
	}
	if len(out) == 2 {
		out[0].File.Pair, out[1].File.Pair = out[1].File.ID, out[0].File.ID
	}
	for i := range out {
		out[i].Text = Write(out[i].File)
	}
	return format, out, nil
}

var (
	errNoColours = errors.New("no background and text")
	errShape     = errors.New("damaged")
	reBaseKey    = regexp.MustCompile(`(?m)^\s*["']?base0[0-9A-Fa-f]["']?\s*:`)
	reTOMLColors = regexp.MustCompile(`(?m)^\s*(\[\s*colors[\s.\]]|colors\s*[.=])`)
	reYAMLColors = regexp.MustCompile(`(?m)^colors\s*:`)
)

type includeError string

func (e includeError) Error() string { return "include " + string(e) }

// cleanName removes what a name may not hold and cuts it; "" when nothing
// a person can see is left, which counts as no name.
func cleanName(s string, limit int) string {
	s = strings.Map(func(r rune) rune {
		if badText(string(r), 1) {
			return -1
		}
		return r
	}, s)
	r := []rune(strings.TrimSpace(s))
	if len(r) > limit {
		r = r[:limit]
	}
	if s = strings.TrimSpace(string(r)); !visible(s) {
		return ""
	}
	return s
}

// ---- mapping (§9.2, §9.3) ----

// Terminal is what .itermcolors and Alacritty share.
type Terminal struct {
	Background, Foreground, Selection string
	ANSI                              [16]string
}

func coloured(c string) bool { _, ch, _ := toLCH(c); return ch >= 0.05 }

func hueGap(a, b string) float64 {
	_, _, x := toLCH(a)
	_, _, y := toLCH(b)
	d := math.Abs(x - y)
	return math.Min(d, 360-d)
}

// FromTerminal maps a 16-colour palette. Absent colours are left out and derived later.
func FromTerminal(t Terminal) Imported {
	bg := t.Background
	f := &File{Slots: map[string]string{"background": bg, "text": t.Foreground}, Strong: map[string]string{}}
	from := map[string]string{"background": "background", "text": "foreground"}
	put := func(slot string, n int) {
		f.Slots[slot], from[slot] = t.ANSI[n], "ansi "+strconv.Itoa(n)
	}
	for _, m := range []struct {
		slot string
		n    int
	}{{"error", 1}, {"success", 2}, {"warning", 3}, {"primary", 4}, {"secondary", 5}, {"accent", 6}} {
		x, y := t.ANSI[m.n], t.ANSI[m.n+8]
		switch {
		case x == "" && y != "":
			put(m.slot, m.n+8)
		case x == "":
		case y != "" && Contrast(x, bg) < 3 && Contrast(y, bg) >= 3 && coloured(y) && hueGap(x, y) <= 40:
			put(m.slot, m.n+8) // only when it reads and keeps the hue: some palettes keep greys there
		default:
			put(m.slot, m.n)
		}
	}
	if b := t.ANSI[12]; b != "" && b != f.Slots["primary"] && coloured(b) && Contrast(b, bg) >= 3 {
		put("info", 12)
	} else if f.Slots["accent"] != "" {
		f.Slots["info"], from["info"] = f.Slots["accent"], from["accent"]
	}
	if d := t.ANSI[8]; d != "" && Contrast(d, bg) >= 2 && Contrast(d, bg) < Contrast(t.Foreground, bg) {
		put("text-dim", 8)
	}
	if t.Selection != "" && Contrast(t.Foreground, t.Selection) >= 4.5 {
		f.Slots["selected"], from["selected"] = t.Selection, "selection"
	}
	return Imported{File: f, From: from}
}

func complete(im Imported) error {
	for _, k := range []string{"background", "text"} {
		if im.File.Slots[k] == "" {
			return errNoColours
		}
	}
	if im.File.Slots["primary"] == "" {
		im.File.Slots["primary"], im.From["primary"] = im.File.Slots["text"], im.From["text"]
	}
	return nil
}

var baseSlots = [][2]string{{"background", "00"}, {"separator", "01"}, {"selected", "02"}, {"text-dim", "03"}, {"muted", "04"},
	{"text", "05"}, {"error", "08"}, {"warning", "0a"}, {"success", "0b"}, {"accent", "0c"}, {"primary", "0d"}, {"secondary", "0e"}, {"info", "0c"}}

func importBase(text string) ([]Imported, error) {
	v, err := readNested(text)
	if err != nil {
		return nil, err
	}
	get := func(n string) (string, bool) {
		up := strings.ToUpper(n)
		for _, k := range []string{"palette.base" + up, "base" + up, "palette.base" + n, "base" + n} {
			if s, ok := v[k]; ok {
				c := sourceColour(s, "", true)
				return c, c != ""
			}
		}
		return "", false
	}
	for i := range 16 {
		if _, ok := get("0" + strconv.FormatInt(int64(i), 16)); !ok {
			return nil, errShape
		}
	}
	im := Imported{File: &File{Slots: map[string]string{}, Strong: map[string]string{}}, From: map[string]string{}}
	slots := baseSlots
	if _, ok := get("10"); ok {
		if _, ok = get("16"); ok {
			slots = append(append([][2]string{}, slots...), [2]string{"overlay", "10"}, [2]string{"info", "16"})
		}
	}
	for _, m := range slots {
		im.File.Slots[m[0]], _ = get(m[1])
		im.From[m[0]] = "base" + strings.ToUpper(m[1])
	}
	for _, k := range []string{"name", "scheme"} {
		if im.File.Name == "" {
			im.File.Name = v[k]
		}
	}
	im.File.Author = v["author"]
	if a := v["variant"]; a == "dark" || a == "light" {
		im.File.Appearance = a
	}
	return []Imported{im}, nil
}

var ansiNames = [8]string{"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white"}

func importAlacritty(v map[string]string) ([]Imported, error) {
	bad := false
	get := func(k string) string {
		s, ok := v["colors."+k]
		if !ok || strings.HasPrefix(s, "Cell") {
			return ""
		}
		c := sourceColour(s, "", false)
		bad = bad || c == ""
		return c
	}
	t := Terminal{Background: get("primary.background"), Foreground: get("primary.foreground"), Selection: get("selection.background")}
	for i, n := range ansiNames {
		t.ANSI[i], t.ANSI[i+8] = get("normal."+n), get("bright."+n)
	}
	if bad {
		return nil, errShape
	}
	if t.Background == "" || t.Foreground == "" {
		return nil, errNoColours
	}
	im := FromTerminal(t)
	return []Imported{im}, complete(im)
}

// ---- colours ----

var reSource = regexp.MustCompile(`^(?:#|0[xX])?([0-9a-fA-F]{3,8})$`)

// sourceColour reads #rgb, #rgba, #rrggbb, #rrggbbaa and 0xrrggbb; bare hex only for base16.
// Alpha is composited over `over` (dropped when that is empty). "" is not a colour.
func sourceColour(s, over string, bare bool) string {
	s = strings.TrimSpace(s)
	m := reSource.FindStringSubmatch(s)
	if m == nil || !bare && len(m[1]) == len(s) {
		return ""
	}
	h := strings.ToLower(m[1])
	if len(h) == 3 || len(h) == 4 {
		d := ""
		for _, r := range h {
			d += string(r) + string(r)
		}
		h = d
	}
	switch len(h) {
	case 6:
		return "#" + h
	case 8:
		if over == "" {
			return "#" + h[:6]
		}
		a, _ := strconv.ParseUint(h[6:], 16, 8)
		return Mix("#"+h[:6], over, float64(a)/255)
	}
	return ""
}

// ---- .itermcolors ----

// plainDoctype tells whether a <!…> is a DOCTYPE without an internal subset. A quoted
// address may hold any character, so only a "[" outside quotes opens a subset.
func plainDoctype(d []byte) bool {
	if len(d) < 7 || !strings.EqualFold(string(d[:7]), "DOCTYPE") {
		return false
	}
	quote := byte(0)
	for _, c := range d {
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '[':
			return false
		}
	}
	return true
}

func importITerm(text string) ([]Imported, error) {
	if strings.Contains(strings.ToUpper(text), "<!ENTITY") {
		return nil, errShape
	}
	d := xml.NewDecoder(strings.NewReader(text))
	colours := map[string]map[string]string{}
	var stack []string
	var key [2]string // the pending key at dict depth 1 and 2
	dict := 0
	var chars strings.Builder
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch x := tok.(type) {
		case xml.Directive: // the decoder finds its end with quotes in mind, and opens nothing
			if !plainDoctype(x) {
				return nil, errShape
			}
		case xml.StartElement:
			if len(stack) == 0 && x.Name.Local != "plist" {
				return nil, errNoColours
			}
			if stack = append(stack, x.Name.Local); len(stack) > maxDepth {
				return nil, errShape
			}
			chars.Reset()
			if x.Name.Local == "dict" {
				if dict++; dict == 2 {
					colours[key[0]] = map[string]string{}
				}
			}
		case xml.CharData:
			if chars.Len() < 256 {
				chars.Write(x)
			}
		case xml.EndElement:
			switch x.Name.Local {
			case "dict":
				dict--
			case "key":
				if dict == 1 || dict == 2 {
					key[dict-1] = strings.TrimSpace(chars.String())
				}
			case "real", "integer", "string":
				if dict == 2 {
					colours[key[0]][key[1]] = strings.TrimSpace(chars.String())
				}
			}
			stack = stack[:len(stack)-1]
			chars.Reset()
		}
	}
	bad := false
	read := func(name, over string) string {
		c, ok := colours[name]
		if !ok {
			return ""
		}
		var v rgb
		for i, k := range []string{"Red Component", "Green Component", "Blue Component"} {
			x, err := strconv.ParseFloat(c[k], 64)
			if err != nil || math.IsNaN(x) || math.IsInf(x, 0) {
				bad = true
				return ""
			}
			v[i] = math.Max(0, math.Min(1, x))
		}
		if c["Color Space"] == "P3" {
			v = p3ToSRGB(v)
		}
		hex := rgb{v[0] * 255, v[1] * 255, v[2] * 255}.hex()
		if a, err := strconv.ParseFloat(c["Alpha Component"], 64); err == nil && a >= 0 && a < 1 && over != "" {
			return Mix(hex, over, a)
		}
		return hex
	}
	variant := func(suffix string) (Imported, error) {
		at := func(n, over string) string {
			if _, ok := colours[n+suffix]; ok {
				return read(n+suffix, over)
			}
			return read(n, over)
		}
		t := Terminal{Background: at("Background Color", "")}
		t.Foreground, t.Selection = at("Foreground Color", t.Background), at("Selection Color", t.Background)
		for i := range 16 {
			t.ANSI[i] = at("Ansi "+strconv.Itoa(i)+" Color", t.Background)
		}
		if bad {
			return Imported{}, errShape
		}
		if t.Background == "" || t.Foreground == "" {
			return Imported{}, errNoColours
		}
		im := FromTerminal(t)
		return im, complete(im)
	}
	if colours["Background Color (Dark)"] != nil && colours["Background Color (Light)"] != nil {
		a, err := variant(" (Dark)")
		b, err2 := variant(" (Light)")
		a.setAppearance("dark")
		b.setAppearance("light")
		return []Imported{a, b}, errors.Join(err, err2)
	}
	im, err := variant("")
	return []Imported{im}, err
}

func (im *Imported) setAppearance(a string) {
	if im.File != nil {
		im.File.Appearance = a
	}
}

// p3ToSRGB converts Display P3 (same transfer curve) to sRGB and clips.
func p3ToSRGB(c rgb) rgb {
	r, g, b := lin(c[0]), lin(c[1]), lin(c[2])
	f := func(x float64) float64 { return gam(math.Max(0, math.Min(1, x))) }
	return rgb{f(1.2249401763*r - 0.2249401763*g), f(-0.0420569547*r + 1.0420569547*g), f(-0.0196375546*r - 0.0786360456*g + 1.0982736001*b)}
}

// ---- VS Code ----

var vscodeSlots = []struct {
	slot string
	keys []string
}{
	{"text", []string{"editor.foreground", "foreground"}},
	{"overlay", []string{"editorWidget.background", "sideBar.background"}},
	{"selected", []string{"list.activeSelectionBackground", "editor.selectionBackground"}},
	{"text-dim", []string{"descriptionForeground", "editorLineNumber.foreground"}},
	{"border", []string{"editorWidget.border", "panel.border", "sideBar.border"}},
	{"primary", []string{"textLink.foreground", "terminal.ansiBlue", "focusBorder", "button.background"}},
	{"secondary", []string{"terminal.ansiMagenta"}},
	{"accent", []string{"terminal.ansiCyan"}},
	{"error", []string{"editorError.foreground", "errorForeground", "terminal.ansiRed"}},
	{"warning", []string{"editorWarning.foreground", "terminal.ansiYellow"}},
	{"success", []string{"gitDecoration.addedResourceForeground", "terminal.ansiGreen"}},
	{"info", []string{"editorInfo.foreground", "terminal.ansiBrightBlue", "terminal.ansiCyan"}},
}

func importVSCode(text string) ([]Imported, error) {
	clean, err := stripJSONC(text)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Name    string                     `json:"name"`
		Type    string                     `json:"type"`
		Include string                     `json:"include"`
		Colors  map[string]json.RawMessage `json:"colors"`
	}
	if err := json.Unmarshal([]byte(clean), &doc); err != nil {
		return nil, err
	}
	get := func(k, over string) string {
		var s string
		if json.Unmarshal(doc.Colors[k], &s) != nil {
			return "" // absent, or null ("use the default")
		}
		return sourceColour(s, over, false)
	}
	im := Imported{File: &File{Name: doc.Name, Slots: map[string]string{}, Strong: map[string]string{}}, From: map[string]string{}}
	bg := get("editor.background", "")
	if bg != "" {
		im.File.Slots["background"], im.From["background"] = bg, "editor.background"
	}
	for _, m := range vscodeSlots {
		for _, k := range m.keys {
			if c := get(k, bg); c != "" && (m.slot != "info" || coloured(c)) {
				im.File.Slots[m.slot], im.From[m.slot] = c, k
				break
			}
		}
	}
	if doc.Type == "dark" || doc.Type == "light" {
		im.File.Appearance = doc.Type
	}
	if err := complete(im); err != nil {
		if doc.Include != "" {
			return nil, includeError(doc.Include)
		}
		return nil, err
	}
	return []Imported{im}, nil
}

// stripJSONC removes comments and trailing commas and refuses deep nesting.
func stripJSONC(s string) (string, error) {
	b := make([]byte, 0, len(s))
	comma, depth := -1, 0 // the offset in b of a comma with nothing after it yet
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '"':
			j := i + 1
			for ; j < len(s) && s[j] != '"'; j++ {
				if s[j] == '\\' {
					j++
				}
			}
			if j >= len(s) {
				return "", errShape
			}
			b = append(b, s[i:j+1]...)
			i, comma = j, -1
		case c == '/' && i+1 < len(s) && s[i+1] == '/':
			for i < len(s) && s[i] != '\n' {
				i++
			}
			b = append(b, '\n')
		case c == '/' && i+1 < len(s) && s[i+1] == '*':
			e := strings.Index(s[i+2:], "*/")
			if e < 0 {
				return "", errShape
			}
			i += e + 3
			b = append(b, ' ')
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			b = append(b, c)
		default:
			if c == '{' || c == '[' {
				if depth++; depth > maxDepth {
					return "", errShape
				}
			}
			if c == '}' || c == ']' {
				depth--
				if comma >= 0 {
					b[comma] = ' ' // in place: a copy for each comma would take quadratic time
				}
			}
			comma = -1
			if c == ',' {
				comma = len(b)
			}
			b = append(b, c)
		}
	}
	return string(b), nil
}

// ---- key/value readers ----

var reNestedKey = regexp.MustCompile(`^["']?([A-Za-z0-9_.-]+)["']?\s*:(?:\s+(.*))?$`)

// wanted tells whether an importer reads this path; the readers keep no other.
func wanted(p string) bool {
	switch p {
	case "name", "scheme", "author", "variant":
		return true
	}
	return strings.HasPrefix(p, "colors.") || strings.HasPrefix(p, "palette.base") || strings.HasPrefix(p, "base")
}

// inArray marks the path of a TOML [[table]], which is never one of ours.
const inArray = "[]"

// join adds a key to a path; false, and nothing built, when the result is over maxPath.
func join(p, key string) (string, bool) {
	if p == "" {
		return key, len(key) <= maxPath
	}
	if len(strings.TrimPrefix(p, inArray))+1+len(key) > maxPath {
		return "", false
	}
	return p + "." + key, true
}

// readNested reads the maps of scalars of a YAML file into dotted paths, with the
// values of §3.1. Lists are skipped; anchors, aliases, tags and merges are refused.
func readNested(text string) (map[string]string, error) {
	type level struct {
		indent int
		path   string
	}
	out := map[string]string{}
	stack := []level{}
	for n, raw := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line := strings.TrimRight(raw, " \t\r")
		body := strings.TrimLeft(line, " ")
		if body == "" || body[0] == '#' || body == "---" && n < 5 || strings.HasPrefix(body, "- ") || body == "-" {
			continue
		}
		if body[0] == '\t' {
			return nil, errShape
		}
		m := reNestedKey.FindStringSubmatch(body)
		if m == nil {
			return nil, errShape
		}
		indent := len(line) - len(body)
		for len(stack) > 0 && stack[len(stack)-1].indent >= indent {
			stack = stack[:len(stack)-1]
		}
		parent := ""
		if len(stack) > 0 {
			parent = stack[len(stack)-1].path
		}
		p, ok := join(parent, m[1])
		if !ok {
			return nil, errShape
		}
		v, ok := scalar(m[2])
		if !ok {
			if strings.ContainsRune("&*!", rune(strings.TrimSpace(m[2])[0])) {
				return nil, errShape
			}
			continue // a value this reader does not need
		}
		if strings.TrimSpace(m[2]) == "" || m[2][0] == '#' && v == "" {
			if stack = append(stack, level{indent, p}); len(stack) > maxDepth {
				return nil, errShape
			}
			continue
		}
		if !wanted(p) {
			continue
		}
		if _, dup := out[p]; dup {
			return nil, errShape
		}
		out[p] = v
	}
	return out, nil
}

// readTOML reads the string values of a TOML file into dotted paths; other values are skipped.
func readTOML(s string) (map[string]string, error) {
	t := &toml{s: s, out: map[string]string{}}
	table := ""
	for {
		t.space(true)
		if t.i >= len(s) {
			return t.out, nil
		}
		if s[t.i] == '[' {
			array := strings.HasPrefix(s[t.i:], "[[")
			t.i++
			if array {
				t.i++
			}
			k, ok := t.key()
			if !ok || !t.take(']') || array && !t.take(']') {
				return nil, errShape
			}
			if table = k; array {
				table = inArray + k
			}
			continue
		}
		if !t.pair(table, 0) {
			return nil, errShape
		}
	}
}

type toml struct {
	s   string
	i   int
	out map[string]string
}

func (t *toml) space(lines bool) {
	for t.i < len(t.s) {
		switch c := t.s[t.i]; {
		case c == ' ' || c == '\t' || c == '\r' || lines && c == '\n':
			t.i++
		case c == '#' && lines:
			for t.i < len(t.s) && t.s[t.i] != '\n' {
				t.i++
			}
		default:
			return
		}
	}
}

func (t *toml) take(c byte) bool {
	t.space(false)
	if t.i < len(t.s) && t.s[t.i] == c {
		t.i++
		return true
	}
	return false
}

func (t *toml) key() (string, bool) {
	whole := ""
	for n := 1; ; n++ {
		t.space(false)
		start := t.i
		part := ""
		if t.i < len(t.s) && (t.s[t.i] == '"' || t.s[t.i] == '\'') {
			v, ok := t.str()
			if !ok {
				return "", false
			}
			part = v
		} else {
			for t.i < len(t.s) && (t.s[t.i] == '_' || t.s[t.i] == '-' || t.s[t.i] >= '0' && t.s[t.i] <= '9' ||
				t.s[t.i] >= 'a' && t.s[t.i] <= 'z' || t.s[t.i] >= 'A' && t.s[t.i] <= 'Z') {
				t.i++
			}
			if t.i == start {
				return "", false
			}
			part = t.s[start:t.i]
		}
		var ok bool
		if whole, ok = join(whole, part); !ok || n > maxDepth {
			return "", false
		}
		if !t.take('.') {
			return whole, true
		}
	}
}

func (t *toml) str() (string, bool) {
	q := t.s[t.i : t.i+1]
	if strings.HasPrefix(t.s[t.i:], q+q+q) {
		e := strings.Index(t.s[t.i+3:], q+q+q)
		if e < 0 {
			return "", false
		}
		v := t.s[t.i+3 : t.i+3+e]
		t.i += e + 6
		return v, true
	}
	var b strings.Builder
	for t.i++; t.i < len(t.s); t.i++ {
		switch c := t.s[t.i]; {
		case c == q[0]:
			t.i++
			return b.String(), true
		case c == '\n':
			return "", false
		case c == '\\' && q == `"`:
			if t.i++; t.i < len(t.s) {
				b.WriteByte(t.s[t.i]) // no colour or name we read needs more
			}
		default:
			b.WriteByte(c)
		}
	}
	return "", false
}

func (t *toml) pair(table string, depth int) bool {
	k, ok := t.key()
	if !ok || !t.take('=') || depth > maxDepth {
		return false
	}
	t.space(false)
	if t.i >= len(t.s) {
		return false
	}
	if k, ok = join(table, k); !ok {
		return false
	}
	switch t.s[t.i] {
	case '"', '\'':
		v, ok := t.str()
		if !ok || !wanted(k) {
			return ok
		}
		if _, dup := t.out[k]; dup {
			return false
		}
		t.out[k] = v
		return true
	case '{':
		t.i++
		for {
			if t.space(true); t.take('}') {
				return true
			}
			if !t.pair(k, depth+1) {
				return false
			}
			if t.space(true); !t.take(',') {
				return t.take('}')
			}
		}
	case '[':
		return t.skipArray()
	}
	start := t.i
	for t.i < len(t.s) && !strings.ContainsRune(",}\n#", rune(t.s[t.i])) {
		t.i++
	}
	return strings.TrimSpace(t.s[start:t.i]) != ""
}

func (t *toml) skipArray() bool {
	depth := 0
	for t.i < len(t.s) {
		switch t.s[t.i] {
		case '"', '\'':
			if _, ok := t.str(); !ok {
				return false
			}
			continue
		case '#':
			t.space(true)
			continue
		case '[':
			if depth++; depth > maxDepth {
				return false
			}
		case ']':
			if depth--; depth == 0 {
				t.i++
				return true
			}
		}
		t.i++
	}
	return false
}
