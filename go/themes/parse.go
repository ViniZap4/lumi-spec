package themes

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const MaxBytes = 8 * 1024

// Diag is an error (the file is not used) or a warning (it is).
type Diag struct {
	Code  string  `json:"code"`
	Line  int     `json:"line,omitempty"`
	Key   string  `json:"key,omitempty"`
	Value string  `json:"value,omitempty"`
	To    string  `json:"to,omitempty"`
	Ratio float64 `json:"ratio,omitempty"`
	Floor float64 `json:"floor,omitempty"`
}

// File is what the text says, before any derivation.
type File struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	Author     string            `json:"author,omitempty"`
	Appearance string            `json:"appearance,omitempty"`
	Extends    string            `json:"extends,omitempty"`
	Pair       string            `json:"pair,omitempty"`
	Slots      map[string]string `json:"slots"`
	Logo       []string          `json:"logo,omitempty"`
	Strong     map[string]string `json:"strong,omitempty"` // tone -> colour
	Fill       bool              `json:"fill_background,omitempty"`
	Legacy     bool              `json:"legacy,omitempty"`
}

var (
	slotNames = []string{"background", "text", "primary", "secondary", "accent", "text-dim", "muted", "border", "separator", "selected", "overlay", "error", "warning", "success", "info"}
	toneSlot  = map[string]string{"primary": "primary", "secondary": "secondary", "accent": "accent", "success": "success", "warning": "warning", "danger": "error", "info": "info"}
	toneOrder = []string{"primary", "secondary", "accent", "success", "warning", "danger", "info"}
	reKey     = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9_-]*):(?:[ ]+(.*))?$`)
	reHex     = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	reBare    = regexp.MustCompile(`^(#[0-9a-fA-F]{6})(?:\s+#.*)?$`)
	reID      = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,39}$`)
	reLegacy  = regexp.MustCompile(`^(#[0-9a-fA-F]{6}|#[0-9a-fA-F]{3}|[0-9]{1,3})(?:["'].*|\s+#.*)?$`)
	reNew     = regexp.MustCompile(`(?m)^lumi-theme[ ]*:`)
)

func isSlot(k string) bool {
	for _, s := range slotNames {
		if s == k {
			return true
		}
	}
	return false
}

// Slug is the id of a file that declares none (§3.2).
func Slug(stem string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(stem) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = false
			b.WriteRune(r)
		} else {
			dash = true
		}
	}
	s := b.String()
	if len(s) > 40 {
		s = strings.TrimRight(s[:40], "-")
	}
	return s
}

func badText(s string, max int) bool {
	if s == "" || utf8.RuneCountInString(s) > max {
		return true
	}
	for _, r := range s {
		if unicode.IsControl(r) || r == 0x2028 || r == 0x2029 || r == 0x200b || r == 0xfeff ||
			r == 0x200e || r == 0x200f || r == 0x061c || r >= 0x202a && r <= 0x202e || r >= 0x2066 && r <= 0x2069 {
			return true
		}
	}
	return false
}

// blank is every code point that draws nothing by itself (§3.2): White_Space,
// Default_Ignorable_Code_Point, the interlinear annotation marks and the blank
// Braille and musical signs. A fixed list, because the Unicode tables of the
// languages differ by version.
var blank = [][2]rune{{0x09, 0x0d}, {0x20, 0x20}, {0x85, 0x85}, {0xa0, 0xa0}, {0xad, 0xad}, {0x34f, 0x34f}, {0x61c, 0x61c},
	{0x115f, 0x1160}, {0x1680, 0x1680}, {0x17b4, 0x17b5}, {0x180b, 0x180f}, {0x2000, 0x200f}, {0x2028, 0x202f}, {0x205f, 0x206f},
	{0x2800, 0x2800}, {0x3000, 0x3000}, {0x3164, 0x3164}, {0xfe00, 0xfe0f}, {0xfeff, 0xfeff}, {0xffa0, 0xffa0}, {0xfff0, 0xfffb},
	{0x1bca0, 0x1bca3}, {0x1d159, 0x1d159}, {0x1d173, 0x1d17a}, {0xe0000, 0xe0fff}}

// visible says whether s has a character a person can see.
func visible(s string) bool {
	for _, r := range s {
		if !slices.ContainsFunc(blank, func(b [2]rune) bool { return r >= b[0] && r <= b[1] }) {
			return true
		}
	}
	return false
}

// scalar reads one value; ok is false on anything outside the subset (§3.1).
func scalar(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", true
	}
	if m := reBare.FindStringSubmatch(s); m != nil {
		return m[1], true
	}
	tail := func(r string) bool {
		t := strings.TrimSpace(r)
		return t == "" || t[0] == '#' && (r[0] == ' ' || r[0] == '\t')
	}
	switch s[0] {
	case '#':
		return "", true // a comment
	case '"':
		var b strings.Builder
		for i := 1; i < len(s); i++ {
			switch s[i] {
			case '\\':
				if i+1 >= len(s) || s[i+1] != '"' && s[i+1] != '\\' {
					return "", false
				}
				i++
				b.WriteByte(s[i])
			case '"':
				return b.String(), tail(s[i+1:])
			default:
				b.WriteByte(s[i])
			}
		}
		return "", false
	case '\'':
		var b strings.Builder
		for i := 1; i < len(s); i++ {
			if s[i] != '\'' {
				b.WriteByte(s[i])
			} else if i+1 < len(s) && s[i+1] == '\'' {
				b.WriteByte('\'')
				i++
			} else {
				return b.String(), tail(s[i+1:])
			}
		}
		return "", false
	}
	if strings.ContainsRune("&*!|>{}[]%@`,?-", rune(s[0])) && s != "-" {
		return "", false
	}
	if i := strings.Index(s, " #"); i >= 0 {
		s = strings.TrimSpace(s[:i])
	}
	return s, !strings.Contains(s, ": ")
}

// Parse reads a theme file. stem is the file name without its extension.
func Parse(data []byte, stem string) (*File, []Diag, []Diag) {
	if len(data) > MaxBytes {
		return nil, []Diag{{Code: "too_large"}}, nil
	}
	if !utf8.Valid(data) || strings.IndexByte(string(data), 0) >= 0 {
		return nil, []Diag{{Code: "not_text"}}, nil
	}
	text := strings.ReplaceAll(strings.TrimPrefix(string(data), "\ufeff"), "\r\n", "\n")
	if !reNew.MatchString(text) {
		return parseLegacy(text)
	}
	f := &File{Slots: map[string]string{}, Strong: map[string]string{}}
	var errs, warns []Diag
	fail := func(code string, line int, key, val string) {
		errs = append(errs, Diag{Code: code, Line: line, Key: key, Value: clip(val)})
	}
	seen := map[string]bool{}
	block, blockIndent, version := "", 0, ""
	hasID := false
	colour := func(line int, key, v string) string {
		if !reHex.MatchString(v) {
			fail("bad_color", line, key, v)
			return ""
		}
		return strings.ToLower(v)
	}
	for i, raw := range strings.Split(text, "\n") {
		n := i + 1
		line := strings.TrimRight(raw, " \t\r")
		body := strings.TrimLeft(line, " ")
		if body == "" || body[0] == '#' || n == 1 && line == "---" {
			continue
		}
		if body[0] == '\t' {
			fail("syntax", n, "", "")
			continue
		}
		indent := len(line) - len(body)
		if indent == 0 && !strings.HasPrefix(body, "- ") {
			block, blockIndent = "", 0
		}
		if strings.HasPrefix(body, "- ") {
			if block == "?" {
				continue
			}
			v, ok := scalar(body[2:])
			if block != "colors.logo" || !ok {
				fail("syntax", n, "", "")
			} else if c := colour(n, "logo", v); c != "" {
				f.Logo = append(f.Logo, c)
			}
			continue
		}
		if block == "?" {
			continue
		}
		m := reKey.FindStringSubmatch(body)
		if m == nil {
			fail("syntax", n, "", "")
			continue
		}
		key, rest := m[1], m[2]
		if block == "colors.logo" {
			block = "colors"
		}
		if indent > 0 {
			if block == "" || blockIndent > 0 && indent != blockIndent {
				fail("syntax", n, "", "")
				continue
			}
			blockIndent = indent
		}
		path := key
		if block != "" {
			path = block + "." + key
		}
		if seen[path] {
			fail("duplicate_key", n, path, "")
			continue
		}
		seen[path] = true
		if path == "colors.logo" {
			if strings.HasPrefix(rest, "[") {
				in := strings.TrimSpace(rest)
				if !strings.HasSuffix(in, "]") {
					fail("syntax", n, "", "")
					continue
				}
				for _, it := range strings.Split(in[1:len(in)-1], ",") {
					if v, ok := scalar(it); !ok {
						fail("syntax", n, "", "")
					} else if c := colour(n, "logo", v); c != "" {
						f.Logo = append(f.Logo, c)
					}
				}
				continue
			}
			if rest == "" || rest[0] == '#' {
				block = "colors.logo"
				continue
			}
			fail("bad_color", n, "logo", rest)
			continue
		}
		v, ok := scalar(rest)
		if !ok {
			fail("syntax", n, "", "")
			continue
		}
		switch path {
		case "lumi-theme":
			version = v
			if v != "1" {
				fail("version", n, key, v)
			}
		case "id":
			hasID = true
			if f.ID = v; !reID.MatchString(v) {
				fail("bad_id", n, key, v)
			}
		case "name":
			if f.Name = v; badText(v, 40) || !visible(v) {
				fail("bad_name", n, key, printable(v))
			}
		case "author":
			if f.Author = v; badText(v, 80) || !visible(v) {
				f.Author = ""
				warns = append(warns, Diag{Code: "bad_value", Line: n, Key: key})
			}
		case "appearance":
			if f.Appearance = v; v != "dark" && v != "light" {
				fail("bad_value", n, key, v)
			}
		case "extends":
			if f.Extends = v; Builtin(v) == nil {
				fail("extends_unknown", n, key, v)
			}
		case "pair":
			if f.Pair = v; !reID.MatchString(v) {
				f.Pair = ""
				warns = append(warns, Diag{Code: "bad_value", Line: n, Key: key, Value: clip(v)})
			}
		case "colors", "tones", "options":
			if v != "" {
				fail("syntax", n, "", "")
			}
			block = key
		case "options.fill-background":
			if v != "true" && v != "false" {
				warns = append(warns, Diag{Code: "bad_value", Line: n, Key: key, Value: clip(v)})
			}
			f.Fill = v == "true"
		default:
			base, strong := strings.CutSuffix(key, "-strong")
			switch {
			case block == "colors" && isSlot(key):
				if c := colour(n, key, v); c != "" {
					f.Slots[key] = c
				}
			case block == "tones" && strong && toneSlot[base] != "":
				if c := colour(n, key, v); c != "" {
					f.Strong[base] = c
				}
			default:
				warns = append(warns, Diag{Code: "unknown_key", Line: n, Key: path})
				if block == "" && v == "" {
					block = "?"
				}
			}
		}
	}
	if version == "1" {
		if !seen["name"] {
			fail("missing_key", 0, "name", "")
		}
		if f.Extends == "" {
			for _, k := range []string{"background", "text", "primary"} {
				if !seen["colors."+k] {
					fail("missing_key", 0, "colors."+k, "")
				}
			}
		}
		if len(f.Logo) > 6 {
			fail("bad_value", 0, "logo", strconv.Itoa(len(f.Logo)))
		}
		if !hasID {
			if f.ID = Slug(stem); f.ID == "" {
				fail("bad_id", 0, "id", clip(stem))
			}
		}
	}
	// A newer major is one message, not a list of the keys this version lacks.
	for _, e := range errs {
		if e.Code == "version" {
			return nil, []Diag{e}, nil
		}
	}
	if len(errs) > 0 {
		return nil, errs, warns
	}
	return f, nil, warns
}

func clip(s string) string {
	s = printable(s)
	if r := []rune(s); len(r) > 40 {
		s = string(r[:39]) + "…"
	}
	return s
}

func printable(s string) string {
	return strings.Map(func(r rune) rune {
		if badText(string(r), 1) {
			return '\ufffd'
		}
		return r
	}, s)
}

var legacyKeys = map[string]string{"primary": "primary", "secondary": "secondary", "accent": "accent", "muted": "muted",
	"background": "background", "selected_bg": "selected", "overlay_bg": "overlay", "text": "text", "text_dim": "text-dim",
	"border": "border", "separator": "separator", "error": "error", "success": "success", "warning": "warning", "info": "info"}

// legacyColour accepts what the terminal draws today: #rrggbb, #rgb, ANSI 0–255.
func legacyColour(v string) string {
	if m := reLegacy.FindStringSubmatch(v); m != nil {
		v = strings.ToLower(m[1])
		if len(v) == 4 && v[0] == '#' {
			v = "#" + v[1:2] + v[1:2] + v[2:3] + v[2:3] + v[3:] + v[3:]
		}
		if v[0] == '#' {
			return v
		}
		if n, _ := strconv.Atoi(v); n < 256 {
			return xterm(n)
		}
	}
	return ""
}

var ansi16 = [16]string{"#000000", "#cd0000", "#00cd00", "#cdcd00", "#0000ee", "#cd00cd", "#00cdcd", "#e5e5e5",
	"#7f7f7f", "#ff0000", "#00ff00", "#ffff00", "#5c5cff", "#ff00ff", "#00ffff", "#ffffff"}

func xterm(n int) string {
	switch {
	case n < 16:
		return ansi16[n]
	case n >= 232:
		g := float64(8 + 10*(n-232))
		return rgb{g, g, g}.hex()
	}
	st := [6]float64{0, 95, 135, 175, 215, 255}
	n -= 16
	return rgb{st[n/36], st[n/6%6], st[n%6]}.hex()
}

// parseLegacy ports tui-client/theme/custom.go: flat keys, indentation ignored.
func parseLegacy(text string) (*File, []Diag, []Diag) {
	f := &File{Slots: map[string]string{}, Strong: map[string]string{}, Legacy: true}
	warns := []Diag{{Code: "legacy_format"}}
	dark, inLogo, nameLine := "", false, 0
	add := func(n int, key, v string) string {
		c := legacyColour(v)
		if c == "" && v != "" {
			warns = append(warns, Diag{Code: "bad_color", Line: n, Key: key, Value: clip(v)})
		}
		return c
	}
	for i, raw := range strings.Split(text, "\n") {
		t := strings.TrimSpace(raw)
		if t == "" || t[0] == '#' {
			inLogo = inLogo && t != ""
			continue
		}
		if inLogo && strings.HasPrefix(t, "- ") {
			if c := add(i+1, "logo_colors", strings.Trim(strings.TrimSpace(t[2:]), `"'`)); c != "" {
				f.Logo = append(f.Logo, c)
			}
			continue
		}
		inLogo = false
		k, v, ok := strings.Cut(t, ":")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), strings.Trim(strings.TrimSpace(v), `"'`)
		switch {
		case k == "name":
			f.Name, f.ID, nameLine = v, v, i+1
		case k == "is_dark":
			dark = v
		case k == "fill_background":
			f.Fill = v == "true"
		case k == "logo_colors":
			inLogo, f.Logo = true, nil
		case legacyKeys[k] != "":
			if c := add(i+1, k, v); c != "" {
				f.Slots[legacyKeys[k]] = c
			}
		}
	}
	if f.Name == "" {
		return nil, []Diag{{Code: "missing_key", Key: "name"}}, nil
	}
	// The id is this text and goes into settings files, so it may be long but not
	// hold control or bidirectional characters, and people must see something.
	shown := f.ID // what is left of the name on screen, before the "…"
	if r := []rune(shown); len(r) > 40 {
		shown = string(r[:39])
	}
	if badText(f.ID, MaxBytes) || !visible(shown) {
		return nil, []Diag{{Code: "bad_name", Line: nameLine, Key: "name", Value: clip(f.ID)}}, nil
	}
	f.Name = clip(f.Name)
	if len(f.Logo) > 6 {
		f.Logo = f.Logo[:6]
	}
	if dark != "" {
		f.Appearance = map[bool]string{true: "dark", false: "light"}[dark == "true"]
	}
	// Unset base slots come from the default built-in of the same appearance.
	bg := f.Slots["background"]
	light := f.Appearance == "light" || f.Appearance == "" && (bg == "" || lum(bg) > 0.18)
	def := baseOf(map[bool]string{true: "tokyo-day", false: "tokyo-night"}[light])
	for _, k := range []string{"background", "text", "primary"} {
		if f.Slots[k] == "" {
			f.Slots[k] = def.Slots[k]
		}
	}
	return f, nil, warns
}
