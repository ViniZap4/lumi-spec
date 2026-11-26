package vectors

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

// Schema is a compiled JSON Schema restricted to the subset lumi-spec uses.
//
// Supported keywords: $schema, $id, $comment, title, description, $defs,
// $ref (local "#/$defs/<name>", or a whole sibling "<name>.schema.json" in
// the same directory when loaded with LoadSchema), type, enum, const,
// properties, required, additionalProperties, propertyNames, items,
// minItems, maxItems, uniqueItems, minLength, maxLength, pattern, minimum,
// maximum, oneOf, anyOf, allOf, not, if/then/else (if needs then or else).
// Any other keyword is a compile error, so a
// schema can never silently rely on something this validator ignores.
// Keeping the subset small keeps the module dependency-free (no cgo, no
// third-party packages), so the TUI and the server can import it.
type Schema struct {
	root *node
	ext  map[string]*Schema // sibling-file refs, resolved by LoadSchema
}

// siblingRef is the only non-local $ref form: a whole schema file next to
// the referring one (no directories, no fragment).
var siblingRef = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9._-]*\.schema\.json$`)

type node struct {
	boolean   *bool // true/false schema
	ref       string
	extRef    string
	types     []string
	enum      []any
	constVal  any
	hasConst  bool
	props     map[string]*node
	required  []string
	addl      *node // nil: allowed
	propNames *node
	items     *node
	minItems  *int
	maxItems  *int
	unique    bool
	minLen    *int
	maxLen    *int
	pattern   *regexp.Regexp
	minimum   *float64
	maximum   *float64
	oneOf     []*node
	anyOf     []*node
	allOf     []*node
	not       *node
	ifN       *node
	thenN     *node
	elseN     *node
	defs      map[string]*node
}

var knownTypes = map[string]bool{"null": true, "boolean": true, "object": true, "array": true, "number": true, "string": true, "integer": true}

// LoadSchema reads and compiles a schema file.
// Sibling "<name>.schema.json" refs resolve against the file's directory;
// reference cycles between files are allowed.
func LoadSchema(path string) (*Schema, error) {
	return loadSchema(filepath.Clean(path), map[string]*Schema{})
}

func loadSchema(path string, cache map[string]*Schema) (*Schema, error) {
	if s, ok := cache[path]; ok {
		return s, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	s, err := compileSchema(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	cache[path] = s
	for _, name := range s.extRefs() {
		dep, err := loadSchema(filepath.Join(filepath.Dir(path), name), cache)
		if err != nil {
			return nil, fmt.Errorf("%s: $ref %s: %w", filepath.Base(path), name, err)
		}
		s.ext[name] = dep
	}
	return s, nil
}

// CompileSchema compiles schema JSON. Sibling-file refs need a directory,
// so they are rejected here; use LoadSchema.
func CompileSchema(data []byte) (*Schema, error) {
	s, err := compileSchema(data)
	if err != nil {
		return nil, err
	}
	if refs := s.extRefs(); len(refs) > 0 {
		return nil, fmt.Errorf("$ref %s: sibling-file refs need LoadSchema", refs[0])
	}
	return s, nil
}

func compileSchema(data []byte) (*Schema, error) {
	v, err := decodeJSON(data)
	if err != nil {
		return nil, fmt.Errorf("schema: %w", err)
	}
	n, err := compile(v, "#")
	if err != nil {
		return nil, err
	}
	s := &Schema{root: n, ext: map[string]*Schema{}}
	if err := s.checkRefs(n, map[*node]bool{}); err != nil {
		return nil, err
	}
	return s, nil
}

// extRefs lists the distinct sibling files this schema refers to, sorted.
func (s *Schema) extRefs() []string {
	set := map[string]bool{}
	s.walk(s.root, map[*node]bool{}, func(n *node) {
		if n.extRef != "" {
			set[n.extRef] = true
		}
	})
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func (s *Schema) walk(n *node, seen map[*node]bool, f func(*node)) {
	if n == nil || seen[n] {
		return
	}
	seen[n] = true
	f(n)
	for _, c := range n.children() {
		s.walk(c, seen, f)
	}
}

func (n *node) children() []*node {
	kids := []*node{n.addl, n.propNames, n.items, n.not, n.ifN, n.thenN, n.elseN}
	for _, m := range []map[string]*node{n.props, n.defs} {
		names := make([]string, 0, len(m))
		for k := range m {
			names = append(names, k)
		}
		sort.Strings(names)
		for _, k := range names {
			kids = append(kids, m[k])
		}
	}
	return append(append(append(kids, n.oneOf...), n.anyOf...), n.allOf...)
}

func compile(v any, at string) (*node, error) {
	if b, ok := v.(bool); ok {
		return &node{boolean: &b}, nil
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%s: schema must be an object or boolean", at)
	}
	n := &node{}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		val := m[k]
		p := at + "/" + k
		var err error
		switch k {
		case "$schema", "$id", "$comment", "title", "description", "examples":
		case "$ref":
			s, ok := val.(string)
			switch {
			case ok && strings.HasPrefix(s, "#/$defs/"):
				n.ref = strings.TrimPrefix(s, "#/$defs/")
			case ok && siblingRef.MatchString(s):
				n.extRef = s
			default:
				return nil, fmt.Errorf("%s: only local #/$defs/<name> or sibling <name>.schema.json refs are supported", p)
			}
		case "$defs":
			dm, ok := val.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("%s: must be an object", p)
			}
			n.defs = map[string]*node{}
			for name, d := range dm {
				if n.defs[name], err = compile(d, p+"/"+name); err != nil {
					return nil, err
				}
			}
		case "type":
			switch t := val.(type) {
			case string:
				n.types = []string{t}
			case []any:
				for _, x := range t {
					s, ok := x.(string)
					if !ok {
						return nil, fmt.Errorf("%s: type entries must be strings", p)
					}
					n.types = append(n.types, s)
				}
			default:
				return nil, fmt.Errorf("%s: type must be a string or array", p)
			}
			for _, t := range n.types {
				if !knownTypes[t] {
					return nil, fmt.Errorf("%s: unknown type %q", p, t)
				}
			}
		case "enum":
			arr, ok := val.([]any)
			if !ok || len(arr) == 0 {
				return nil, fmt.Errorf("%s: enum must be a non-empty array", p)
			}
			n.enum = arr
		case "const":
			n.constVal, n.hasConst = val, true
		case "properties":
			pm, ok := val.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("%s: must be an object", p)
			}
			n.props = map[string]*node{}
			for name, d := range pm {
				if n.props[name], err = compile(d, p+"/"+name); err != nil {
					return nil, err
				}
			}
		case "required":
			arr, ok := val.([]any)
			if !ok {
				return nil, fmt.Errorf("%s: must be an array", p)
			}
			for _, x := range arr {
				s, ok := x.(string)
				if !ok {
					return nil, fmt.Errorf("%s: entries must be strings", p)
				}
				n.required = append(n.required, s)
			}
		case "additionalProperties":
			n.addl, err = compile(val, p)
		case "propertyNames":
			n.propNames, err = compile(val, p)
		case "items":
			n.items, err = compile(val, p)
		case "not":
			n.not, err = compile(val, p)
		case "if":
			n.ifN, err = compile(val, p)
		case "then":
			n.thenN, err = compile(val, p)
		case "else":
			n.elseN, err = compile(val, p)
		case "minItems", "maxItems", "minLength", "maxLength":
			f, ok := val.(float64)
			if !ok || f < 0 || f != math.Trunc(f) {
				return nil, fmt.Errorf("%s: must be a non-negative integer", p)
			}
			i := int(f)
			switch k {
			case "minItems":
				n.minItems = &i
			case "maxItems":
				n.maxItems = &i
			case "minLength":
				n.minLen = &i
			case "maxLength":
				n.maxLen = &i
			}
		case "uniqueItems":
			b, ok := val.(bool)
			if !ok {
				return nil, fmt.Errorf("%s: must be a boolean", p)
			}
			n.unique = b
		case "pattern":
			s, ok := val.(string)
			if !ok {
				return nil, fmt.Errorf("%s: must be a string", p)
			}
			if n.pattern, err = regexp.Compile(s); err != nil {
				return nil, fmt.Errorf("%s: %w", p, err)
			}
		case "minimum", "maximum":
			f, ok := val.(float64)
			if !ok {
				return nil, fmt.Errorf("%s: must be a number", p)
			}
			if k == "minimum" {
				n.minimum = &f
			} else {
				n.maximum = &f
			}
		case "oneOf", "anyOf", "allOf":
			arr, ok := val.([]any)
			if !ok || len(arr) == 0 {
				return nil, fmt.Errorf("%s: must be a non-empty array", p)
			}
			var list []*node
			for i, x := range arr {
				c, err := compile(x, fmt.Sprintf("%s/%d", p, i))
				if err != nil {
					return nil, err
				}
				list = append(list, c)
			}
			switch k {
			case "oneOf":
				n.oneOf = list
			case "anyOf":
				n.anyOf = list
			default:
				n.allOf = list
			}
		default:
			return nil, fmt.Errorf("%s: unsupported keyword %q", at, k)
		}
		if err != nil {
			return nil, err
		}
	}
	if n.ifN != nil && n.thenN == nil && n.elseN == nil {
		return nil, fmt.Errorf("%s: if without then or else has no effect", at)
	}
	if n.ifN == nil && (n.thenN != nil || n.elseN != nil) {
		return nil, fmt.Errorf("%s: then/else without if", at)
	}
	return n, nil
}

func (s *Schema) checkRefs(n *node, seen map[*node]bool) error {
	if n == nil || seen[n] {
		return nil
	}
	seen[n] = true
	if n.ref != "" {
		if _, ok := s.root.defs[n.ref]; !ok {
			return fmt.Errorf("unresolved $ref #/$defs/%s", n.ref)
		}
	}
	for _, c := range n.children() {
		if err := s.checkRefs(c, seen); err != nil {
			return err
		}
	}
	return nil
}

// Validate checks an instance (decoded with UseNumber-free float64s, as
// decodeJSON does) and returns every violation as "<json pointer>: msg".
func (s *Schema) Validate(v any) []string {
	var out []string
	s.validate(s.root, v, "", &out)
	return out
}

// ValidateJSON decodes data and validates it.
func (s *Schema) ValidateJSON(data []byte) ([]string, error) {
	v, err := decodeJSON(data)
	if err != nil {
		return nil, err
	}
	return s.Validate(v), nil
}

func (s *Schema) validate(n *node, v any, at string, out *[]string) {
	fail := func(f string, a ...any) { *out = append(*out, ptr(at)+": "+fmt.Sprintf(f, a...)) }
	if n.boolean != nil {
		if !*n.boolean {
			fail("not allowed")
		}
		return
	}
	if n.ref != "" {
		s.validate(s.root.defs[n.ref], v, at, out)
	}
	if n.extRef != "" {
		ext := s.ext[n.extRef]
		ext.validate(ext.root, v, at, out)
	}
	if len(n.types) > 0 {
		ok := false
		for _, t := range n.types {
			if typeMatches(t, v) {
				ok = true
				break
			}
		}
		if !ok {
			fail("type %s, want %s", typeName(v), strings.Join(n.types, "|"))
			return
		}
	}
	if n.enum != nil {
		ok := false
		for _, e := range n.enum {
			if reflect.DeepEqual(e, v) {
				ok = true
				break
			}
		}
		if !ok {
			fail("value %s not in enum", short(v))
		}
	}
	if n.hasConst && !reflect.DeepEqual(n.constVal, v) {
		fail("value %s, want const %s", short(v), short(n.constVal))
	}
	switch x := v.(type) {
	case map[string]any:
		for _, r := range n.required {
			if _, ok := x[r]; !ok {
				fail("missing required property %q", r)
			}
		}
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if n.propNames != nil {
				s.validate(n.propNames, k, at+"/"+k+"(name)", out)
			}
			if p, ok := n.props[k]; ok {
				s.validate(p, x[k], at+"/"+k, out)
			} else if n.addl != nil {
				if n.addl.boolean != nil && !*n.addl.boolean {
					fail("unknown property %q", k)
				} else {
					s.validate(n.addl, x[k], at+"/"+k, out)
				}
			}
		}
	case []any:
		if n.minItems != nil && len(x) < *n.minItems {
			fail("%d items, want >= %d", len(x), *n.minItems)
		}
		if n.maxItems != nil && len(x) > *n.maxItems {
			fail("%d items, want <= %d", len(x), *n.maxItems)
		}
		if n.unique {
			for i := range x {
				for j := i + 1; j < len(x); j++ {
					if reflect.DeepEqual(x[i], x[j]) {
						fail("items %d and %d are equal", i, j)
					}
				}
			}
		}
		if n.items != nil {
			for i, e := range x {
				s.validate(n.items, e, fmt.Sprintf("%s/%d", at, i), out)
			}
		}
	case string:
		l := utf8.RuneCountInString(x)
		if n.minLen != nil && l < *n.minLen {
			fail("length %d, want >= %d", l, *n.minLen)
		}
		if n.maxLen != nil && l > *n.maxLen {
			fail("length %d, want <= %d", l, *n.maxLen)
		}
		if n.pattern != nil && !n.pattern.MatchString(x) {
			fail("%q does not match %s", x, n.pattern)
		}
	case float64:
		if n.minimum != nil && x < *n.minimum {
			fail("%v < minimum %v", x, *n.minimum)
		}
		if n.maximum != nil && x > *n.maximum {
			fail("%v > maximum %v", x, *n.maximum)
		}
	}
	if len(n.allOf) > 0 {
		for _, c := range n.allOf {
			s.validate(c, v, at, out)
		}
	}
	if len(n.anyOf) > 0 {
		ok := false
		var first []string
		for i, c := range n.anyOf {
			var sub []string
			s.validate(c, v, at, &sub)
			if len(sub) == 0 {
				ok = true
				break
			}
			if i == 0 {
				first = sub
			}
		}
		if !ok {
			fail("matches no anyOf branch (first branch: %s)", strings.Join(first, "; "))
		}
	}
	if len(n.oneOf) > 0 {
		matched := 0
		var best []string
		for _, c := range n.oneOf {
			var sub []string
			s.validate(c, v, at, &sub)
			if len(sub) == 0 {
				matched++
			} else if best == nil || len(sub) < len(best) {
				best = sub
			}
		}
		switch {
		case matched == 0:
			fail("matches no oneOf branch (closest: %s)", strings.Join(best, "; "))
		case matched > 1:
			fail("matches %d oneOf branches, want exactly 1", matched)
		}
	}
	if n.not != nil {
		var sub []string
		s.validate(n.not, v, at, &sub)
		if len(sub) == 0 {
			fail("matches a schema it must not match")
		}
	}
	if n.ifN != nil {
		var sub []string
		s.validate(n.ifN, v, at, &sub)
		if len(sub) == 0 && n.thenN != nil {
			s.validate(n.thenN, v, at, out)
		} else if len(sub) > 0 && n.elseN != nil {
			s.validate(n.elseN, v, at, out)
		}
	}
}

func typeMatches(t string, v any) bool {
	switch t {
	case "null":
		return v == nil
	case "boolean":
		_, ok := v.(bool)
		return ok
	case "object":
		_, ok := v.(map[string]any)
		return ok
	case "array":
		_, ok := v.([]any)
		return ok
	case "string":
		_, ok := v.(string)
		return ok
	case "number":
		_, ok := v.(float64)
		return ok
	case "integer":
		f, ok := v.(float64)
		return ok && f == math.Trunc(f) && !math.IsInf(f, 0)
	}
	return false
}

func typeName(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case map[string]any:
		return "object"
	case []any:
		return "array"
	case string:
		return "string"
	case float64:
		if x == math.Trunc(x) {
			return "integer"
		}
		return "number"
	}
	return fmt.Sprintf("%T", v)
}

func short(v any) string {
	b, _ := json.Marshal(v)
	if len(b) > 60 {
		return string(b[:57]) + "..."
	}
	return string(b)
}

func ptr(at string) string {
	if at == "" {
		return "/"
	}
	return at
}

// decodeJSON decodes exactly one JSON value and rejects trailing data and
// duplicate object keys (a duplicate key would make the vector ambiguous
// between runtimes whose parsers keep the first or the last value).
func decodeJSON(data []byte) (any, error) {
	if err := checkDuplicateKeys(data); err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	if dec.More() {
		return nil, fmt.Errorf("trailing data after the JSON value")
	}
	if _, err := dec.Token(); err == nil {
		return nil, fmt.Errorf("trailing data after the JSON value")
	}
	return v, nil
}

func checkDuplicateKeys(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	var walk func(path string) error
	walk = func(path string) error {
		t, err := dec.Token()
		if err != nil {
			return err
		}
		d, ok := t.(json.Delim)
		if !ok {
			return nil
		}
		switch d {
		case '{':
			seen := map[string]bool{}
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return err
				}
				k := kt.(string)
				if seen[k] {
					return fmt.Errorf("duplicate key %q at %s", k, ptr(path))
				}
				seen[k] = true
				if err := walk(path + "/" + k); err != nil {
					return err
				}
			}
			_, err = dec.Token()
			return err
		case '[':
			for i := 0; dec.More(); i++ {
				if err := walk(fmt.Sprintf("%s/%d", path, i)); err != nil {
					return err
				}
			}
			_, err = dec.Token()
			return err
		}
		return nil
	}
	return walk("")
}
