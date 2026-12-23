// Package notefile is the reference for note files (SPEC.md, "Note files",
// NF1 to NF13): the split into header and body, what the header says, the id
// of a file without one, and what a save writes. It proves vectors/notefile;
// it is no YAML library.
package notefile

import (
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

const bom = "\uFEFF"

// Parts is a note file cut in pieces: Head + Body is the file.
type Parts struct {
	BOM    bool
	Header bool   // whether there is a header
	YAML   string // the lines between the fences, with their endings
	Head   string // BOM, fences and separator
	Body   string
	open   string // the opening line
	close  string // the closing line
	sep    string // the empty line after it, or ""
}

// line is the first line of s with its ending (NF1), and what it says.
func line(s string) (whole, text string) {
	i := strings.IndexByte(s, '\n')
	if i < 0 {
		return s, s
	}
	return s[:i+1], strings.TrimSuffix(s[:i], "\r")
}

func ending(s string) string {
	switch {
	case strings.HasSuffix(s, "\r\n"):
		return "\r\n"
	case strings.HasSuffix(s, "\n"):
		return "\n"
	}
	return ""
}

// fence reports whether a line is `---` and blanks (NF3).
func fence(text string) bool { return strings.TrimRight(text, " \t") == "---" }

// Split cuts a note file (NF1 to NF5).
func Split(file string) Parts {
	rest, hasBOM := strings.CutPrefix(file, bom)
	p := Parts{BOM: hasBOM, Body: rest, Head: file[:len(file)-len(rest)]}
	open, text := line(rest)
	if !fence(text) || ending(open) == "" {
		return p
	}
	for at := len(open); at < len(rest); {
		whole, text := line(rest[at:])
		if fence(text) {
			end := at + len(whole)
			sep := ""
			if w, t := line(rest[end:]); t == "" && w != "" {
				sep = w
				end += len(w)
			}
			return Parts{
				BOM: hasBOM, Header: true, YAML: rest[len(open):at],
				Head: file[:len(file)-len(rest)+end], Body: rest[end:],
				open: open, close: whole, sep: sep,
			}
		}
		at += len(whole)
	}
	return p
}

// ---- what the header says ----------------------------------------------------

// Meta is what a file says of its note.
type Meta struct {
	ID     *string  `json:"id"` // nil: the header's id names no note (NF7)
	Title  string   `json:"title"`
	Tags   []string `json:"tags"`
	Import string   `json:"import"` // the error an import answers, or ""
}

var reID = regexp.MustCompile(`^[\pL\pN][\pL\pN._-]{0,127}$`)

// Read is the id, title and tags of the file at path (NF6 to NF9).
func Read(path, file string) Meta {
	id := PathID(path)
	m := Meta{ID: &id, Title: stem(path), Tags: []string{}}
	p := Split(file)
	if !p.Header {
		return m
	}
	keys, err := mapping(p.YAML)
	if err != nil {
		m.Import = "invalid_frontmatter"
		return m
	}
	if v, has := keys["id"]; has {
		s := strings.TrimSpace(v.text)
		if v.kind != scalar || !reID.MatchString(s) || strings.HasSuffix(s, ".md") || strings.HasSuffix(s, ".canvas") {
			m.ID, m.Import = nil, "invalid_id"
		} else {
			m.ID = &s
		}
	}
	if v := keys["title"]; v.kind == scalar && strings.TrimSpace(v.text) != "" {
		m.Title = strings.TrimSpace(v.text)
	}
	items := keys["tags"].items
	if v := keys["tags"]; v.kind == scalar {
		items = strings.Split(v.text, ",")
	}
	for _, t := range items {
		if t = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(t), "#")); t != "" {
			m.Tags = append(m.Tags, t)
		}
	}
	return m
}

type kind int

const (
	null kind = iota
	scalar
	list
	other // a map
)

type value struct {
	kind  kind
	text  string
	items []string
}

var (
	errYAML = errors.New("not a YAML mapping")
	reKey   = regexp.MustCompile(`^([^\s:#\[\]{}"'-][^:]*|"[^"]*"|'[^']*'):(?:[ \t]+(.*))?$`)
)

// mapping reads the part of YAML the vectors need: top-level keys with
// scalars, flow lists and block lists. Nested maps are only told apart.
func mapping(yaml string) (map[string]value, error) {
	out := map[string]value{}
	last := ""
	for rest := yaml; rest != ""; {
		whole, text := line(rest)
		rest = rest[len(whole):]
		t := strings.TrimSpace(text)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		item := t == "-" || strings.HasPrefix(t, "- ")
		if last != "" && (item || text != strings.TrimLeft(text, " ")) {
			v := out[last]
			switch {
			case v.kind == scalar: // a block text or a folded line: its text is not needed
			case item && v.kind != other:
				s, err := parse(strings.TrimPrefix(t, "-"))
				if err != nil {
					return nil, err
				}
				v.kind, v.items = list, append(v.items, s.text)
			case v.kind == null:
				v.kind = other
			}
			out[last] = v
			continue
		}
		m := reKey.FindStringSubmatch(text)
		if m == nil {
			return nil, errYAML
		}
		key := strings.Trim(strings.TrimSpace(m[1]), `"'`)
		if _, twice := out[key]; twice {
			return nil, errYAML
		}
		v, err := parse(m[2])
		if err != nil {
			return nil, err
		}
		out[key], last = v, key
	}
	return out, nil
}

func parse(s string) (value, error) {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, `"`) || strings.HasPrefix(s, "'") {
		q := s[:1]
		end := strings.Index(s[1:], q)
		if end < 0 {
			return value{}, errYAML
		}
		if after := strings.TrimSpace(s[end+2:]); after != "" && !strings.HasPrefix(after, "#") {
			return value{}, errYAML
		}
		return value{kind: scalar, text: s[1 : end+1]}, nil
	}
	if i := strings.Index(s, " #"); i >= 0 && !strings.HasPrefix(s, "[") {
		s = strings.TrimSpace(s[:i])
	}
	switch {
	case s == "", s == "~", s == "null", strings.HasPrefix(s, "#"):
		return value{}, nil
	case strings.HasPrefix(s, "{"):
		return value{kind: other}, nil
	case strings.HasPrefix(s, "["):
		end := strings.LastIndexByte(s, ']')
		if end < 0 || !strings.HasPrefix(strings.TrimSpace(s[end+1:])+"#", "#") {
			return value{}, errYAML
		}
		v := value{kind: list}
		for _, part := range strings.Split(s[1:end], ",") {
			item, err := parse(part)
			if err != nil {
				return value{}, err
			}
			v.items = append(v.items, item.text)
		}
		return v, nil
	}
	return value{kind: scalar, text: s}, nil
}

func stem(path string) string {
	name := path[strings.LastIndexByte(path, '/')+1:]
	if i := strings.LastIndexByte(name, '.'); i > 0 {
		name = name[:i]
	}
	return name
}

// PathID is the id of a file without one (NF8).
func PathID(path string) string {
	var b strings.Builder
	for _, r := range strings.TrimSuffix(path, ".md") {
		r = unicode.ToLower(r)
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case b.Len() > 0 && !strings.HasSuffix(b.String(), "-"):
			b.WriteByte('-')
		}
	}
	id := b.String()
	if len(id) > 80 {
		id = id[:80]
	}
	if id = strings.Trim(id, "-"); id == "" {
		return "untitled"
	}
	return id
}

// Match finds the file of a client's record: the one with the same id, else
// the only one whose id has the same value as a YAML number (NF7).
func Match(record string, files map[string]string) (string, bool) {
	for path, id := range files {
		if id == record {
			return path, true
		}
	}
	found, n := "", 0
	if want, err := strconv.ParseInt(record, 10, 64); err == nil {
		for path, id := range files {
			// Base 0 reads a leading 0 as octal, like the older servers.
			if got, err := strconv.ParseInt(id, 0, 64); err == nil && got == want {
				found = path
				n++
			}
		}
	}
	return found, n == 1
}

// ---- writing -----------------------------------------------------------------

// ErrHeader refuses a change to a header that cannot be read (NF6).
var ErrHeader = errors.New("invalid_frontmatter")

// SetBody gives the file a body, byte for byte (NF10, NF12), and stamps
// `updated_at` with now when the header has it (NF13).
func SetBody(file, body, now string) string {
	p := Split(file)
	if !p.Header {
		if Split(body).Header {
			body = "\n" + body
		}
		return p.Head + body
	}
	yaml := p.YAML
	if keys, err := mapping(yaml); err == nil && body != p.Body {
		if _, has := keys["updated_at"]; has {
			yaml = setKey(yaml, "updated_at", "updated_at: "+quoted(now), ending(p.open))
		}
	}
	if body != "" {
		if ending(p.close) == "" {
			p.close += ending(p.open)
		}
		if w, t := line(body); p.sep == "" && t == "" && w != "" {
			p.sep = ending(p.open)
		}
	}
	head := p.open + yaml + p.close + p.sep
	if p.BOM {
		head = bom + head
	}
	return head + body
}

// SetText is SetBody for an editor that knows only `\n` (NF10).
func SetText(file, text, now string) string {
	p := Split(file)
	old := lines(p.Body)
	usual := usualEnding(old)
	if usual == "" {
		if usual = ending(p.open); !p.Header || usual == "" {
			usual = "\n"
		}
	}
	next := lines(text)
	same := func(a, b string) bool {
		_, x := line(a)
		_, y := line(b)
		return x == y && (ending(a) == "") == (ending(b) == "")
	}
	from := 0
	for from < len(old) && from < len(next) && same(old[from], next[from]) {
		from++
	}
	tail := 0
	for tail < len(old)-from && tail < len(next)-from && same(old[len(old)-1-tail], next[len(next)-1-tail]) {
		tail++
	}
	var b strings.Builder
	for i, l := range next {
		switch {
		case i < from:
			b.WriteString(old[i])
		case i >= len(next)-tail:
			b.WriteString(old[len(old)-(len(next)-i)])
		default:
			_, t := line(l)
			b.WriteString(t)
			if ending(l) != "" {
				b.WriteString(usual)
			}
		}
	}
	return SetBody(file, b.String(), now)
}

func lines(s string) []string {
	var out []string
	for s != "" {
		w, _ := line(s)
		out = append(out, w)
		s = s[len(w):]
	}
	return out
}

// usualEnding is the ending of most lines, on a tie the first one's.
func usualEnding(ls []string) string {
	n := map[string]int{}
	first := ""
	for _, l := range ls {
		if e := ending(l); e != "" {
			if first == "" {
				first = e
			}
			n[e]++
		}
	}
	for _, e := range []string{"\n", "\r\n"} {
		if n[e] > n[first] {
			return e
		}
	}
	return first
}

// SetKey sets one key of the header to a text, on its own line, and nothing
// else; a file without a header gets one with that key alone (NF13). The key
// has no more than one line.
func SetKey(file, key, text string) (string, error) {
	return setLine(file, key, key+": "+quoted(text))
}

// AddList adds a key the header does not have, with a list. Like SetKey it
// adds nothing else (NF13).
func AddList(file, key string, items []string) (string, error) {
	eol := ending(Split(file).open)
	if eol == "" {
		eol = "\n"
	}
	written := key + ":"
	for _, item := range items {
		written += eol + "  - " + quoted(item)
	}
	return setLine(file, key, written)
}

func setLine(file, key, written string) (string, error) {
	p := Split(file)
	if !p.Header {
		return p.Head + "---\n" + written + "\n---\n\n" + p.Body, nil
	}
	if _, err := mapping(p.YAML); err != nil {
		return "", ErrHeader
	}
	at := strings.Index(file, p.open) + len(p.open)
	return file[:at] + setKey(p.YAML, key, written, ending(p.open)) + file[at+len(p.YAML):], nil
}

func setKey(yaml, key, written, eol string) string {
	at, end := 0, 0
	for rest := yaml; rest != ""; {
		whole, t := line(rest)
		if strings.HasPrefix(t, key+":") {
			return yaml[:at] + written + ending(whole) + rest[len(whole):]
		}
		at += len(whole)
		if strings.TrimSpace(t) != "" {
			end = at
		}
		rest = rest[len(whole):]
	}
	return yaml[:end] + written + eol + yaml[end:]
}

var reOther = regexp.MustCompile(`^(?:[-+.]?[0-9][0-9_.:eExXa-fA-FoO+-]*|(?i:true|false|yes|no|on|off|null|~))$`)

// quoted writes a text so that YAML reads that text (NF7).
func quoted(s string) string {
	if s == "" || strings.TrimSpace(s) != s || strings.ContainsAny(s[:1], "\"'#[]{}&*!|>%@`,?-") ||
		strings.Contains(s, ": ") || strings.Contains(s, " #") || strings.HasSuffix(s, ":") ||
		reOther.MatchString(s) && !reStamp.MatchString(s) {
		b, _ := json.Marshal(s)
		return string(b)
	}
	return s
}

var reStamp = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T`)

// New is a new file (NF11). With no key it has no header.
func New(key, text, body string) string {
	if body != "" && ending(body) == "" {
		body += "\n"
	}
	if key == "" {
		return SetBody("", body, "")
	}
	return "---\n" + key + ": " + quoted(text) + "\n---\n\n" + body
}
