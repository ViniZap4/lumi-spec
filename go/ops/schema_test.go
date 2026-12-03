package ops

// A small JSON Schema (2020-12 subset) validator, enough for the
// registry, its meta-schema and the vector schema. Test-only: the
// planners never depend on it. Keywords outside the subset fail loudly
// so the contract cannot silently use something unchecked.

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

type schemaValidator struct {
	root any
}

var knownKeywords = map[string]bool{
	"$schema": true, "$id": true, "$defs": true, "$ref": true, "title": true, "description": true,
	"type": true, "enum": true, "const": true, "properties": true, "required": true, "additionalProperties": true,
	"items": true, "minItems": true, "maxItems": true, "minLength": true, "maxLength": true, "pattern": true,
	"minimum": true, "maximum": true, "oneOf": true, "anyOf": true, "propertyNames": true,
	"minProperties": true, "maxProperties": true,
}

func (v *schemaValidator) resolve(ref string) (any, error) {
	if !strings.HasPrefix(ref, "#") {
		return nil, fmt.Errorf("only local refs: %s", ref)
	}
	cur := v.root
	for _, part := range strings.Split(strings.TrimPrefix(ref, "#"), "/")[1:] {
		part = strings.NewReplacer("~1", "/", "~0", "~").Replace(part)
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("bad ref %s", ref)
		}
		if cur, ok = m[part]; !ok {
			return nil, fmt.Errorf("missing ref %s", ref)
		}
	}
	return cur, nil
}

func jsonType(x any) string {
	switch t := x.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case float64:
		if t == math.Trunc(t) {
			return "integer"
		}
		return "number"
	case string:
		return "string"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	}
	return "?"
}

func (v *schemaValidator) validate(s any, x any, at string) error {
	if b, ok := s.(bool); ok {
		if !b {
			return fmt.Errorf("%s: schema false", at)
		}
		return nil
	}
	sm, ok := s.(map[string]any)
	if !ok {
		return fmt.Errorf("%s: schema is not an object", at)
	}
	for k := range sm {
		if !knownKeywords[k] {
			return fmt.Errorf("%s: unsupported keyword %q", at, k)
		}
	}
	if ref, ok := sm["$ref"].(string); ok {
		t, err := v.resolve(ref)
		if err != nil {
			return err
		}
		if err := v.validate(t, x, at); err != nil {
			return err
		}
	}
	if ty, ok := sm["type"].(string); ok {
		jt := jsonType(x)
		if !(jt == ty || (ty == "number" && jt == "integer")) {
			return fmt.Errorf("%s: want %s, got %s", at, ty, jt)
		}
	}
	if en, ok := sm["enum"].([]any); ok {
		found := false
		for _, e := range en {
			if fmt.Sprint(e) == fmt.Sprint(x) && jsonType(e) == jsonType(x) {
				found = true
			}
		}
		if !found {
			return fmt.Errorf("%s: %v not in enum", at, x)
		}
	}
	if c, ok := sm["const"]; ok && fmt.Sprint(c) != fmt.Sprint(x) {
		return fmt.Errorf("%s: want const %v", at, c)
	}
	switch t := x.(type) {
	case string:
		n := len([]rune(t))
		if m, ok := sm["minLength"].(float64); ok && n < int(m) {
			return fmt.Errorf("%s: shorter than %v", at, m)
		}
		if m, ok := sm["maxLength"].(float64); ok && n > int(m) {
			return fmt.Errorf("%s: longer than %v", at, m)
		}
		if p, ok := sm["pattern"].(string); ok {
			re, err := regexp.Compile(p)
			if err != nil {
				return fmt.Errorf("%s: pattern %q: %v", at, p, err)
			}
			if !re.MatchString(t) {
				return fmt.Errorf("%s: %q does not match %s", at, t, p)
			}
		}
	case float64:
		if m, ok := sm["minimum"].(float64); ok && t < m {
			return fmt.Errorf("%s: %v < %v", at, t, m)
		}
		if m, ok := sm["maximum"].(float64); ok && t > m {
			return fmt.Errorf("%s: %v > %v", at, t, m)
		}
	case []any:
		if m, ok := sm["minItems"].(float64); ok && len(t) < int(m) {
			return fmt.Errorf("%s: fewer than %v items", at, m)
		}
		if m, ok := sm["maxItems"].(float64); ok && len(t) > int(m) {
			return fmt.Errorf("%s: more than %v items", at, m)
		}
		if it, ok := sm["items"]; ok {
			for i, e := range t {
				if err := v.validate(it, e, fmt.Sprintf("%s[%d]", at, i)); err != nil {
					return err
				}
			}
		}
	case map[string]any:
		if m, ok := sm["minProperties"].(float64); ok && len(t) < int(m) {
			return fmt.Errorf("%s: fewer than %v properties", at, m)
		}
		if m, ok := sm["maxProperties"].(float64); ok && len(t) > int(m) {
			return fmt.Errorf("%s: more than %v properties", at, m)
		}
		if req, ok := sm["required"].([]any); ok {
			for _, r := range req {
				if _, ok := t[r.(string)]; !ok {
					return fmt.Errorf("%s: missing %q", at, r)
				}
			}
		}
		props, _ := sm["properties"].(map[string]any)
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if pn, ok := sm["propertyNames"]; ok {
				if err := v.validate(pn, k, at+"{"+k+"}"); err != nil {
					return err
				}
			}
			if ps, ok := props[k]; ok {
				if err := v.validate(ps, t[k], at+"."+k); err != nil {
					return err
				}
				continue
			}
			if ap, ok := sm["additionalProperties"]; ok {
				if err := v.validate(ap, t[k], at+"."+k); err != nil {
					return fmt.Errorf("%s: unexpected property %q (%v)", at, k, err)
				}
			}
		}
	}
	if one, ok := sm["oneOf"].([]any); ok {
		n := 0
		var last error
		for _, o := range one {
			if err := v.validate(o, x, at); err == nil {
				n++
			} else {
				last = err
			}
		}
		if n != 1 {
			return fmt.Errorf("%s: matches %d of oneOf (last error: %v)", at, n, last)
		}
	}
	if anyOf, ok := sm["anyOf"].([]any); ok {
		okAny := false
		for _, o := range anyOf {
			if v.validate(o, x, at) == nil {
				okAny = true
			}
		}
		if !okAny {
			return fmt.Errorf("%s: matches none of anyOf", at)
		}
	}
	return nil
}

func readJSON(t *testing.T, p string) any {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatalf("%s: %v", p, err)
	}
	return v
}

const specRoot = "../../ops"

func loadRegistry(t *testing.T) map[string]any {
	return readJSON(t, filepath.Join(specRoot, "registry.json")).(map[string]any)
}

func TestRegistryMatchesMetaSchema(t *testing.T) {
	meta := readJSON(t, filepath.Join(specRoot, "registry.schema.json"))
	reg := loadRegistry(t)
	v := &schemaValidator{root: meta}
	if err := v.validate(meta, reg, "registry"); err != nil {
		t.Fatal(err)
	}
	// Every arg schema only uses supported keywords and resolves its refs.
	rv := &schemaValidator{root: reg}
	for _, o := range reg["ops"].([]any) {
		op := o.(map[string]any)
		if err := rv.checkSchema(op["args"], op["name"].(string)); err != nil {
			t.Error(err)
		}
	}
}

// checkSchema walks a schema checking keywords and refs.
func (v *schemaValidator) checkSchema(s any, at string) error {
	sm, ok := s.(map[string]any)
	if !ok {
		return nil
	}
	for k, x := range sm {
		if !knownKeywords[k] {
			return fmt.Errorf("%s: unsupported keyword %q", at, k)
		}
		switch k {
		case "$ref":
			if _, err := v.resolve(x.(string)); err != nil {
				return fmt.Errorf("%s: %v", at, err)
			}
		case "properties":
			for pk, ps := range x.(map[string]any) {
				if err := v.checkSchema(ps, at+"."+pk); err != nil {
					return err
				}
			}
		case "items", "additionalProperties", "propertyNames":
			if err := v.checkSchema(x, at+"/"+k); err != nil {
				return err
			}
		case "oneOf", "anyOf":
			for i, o := range x.([]any) {
				if err := v.checkSchema(o, fmt.Sprintf("%s/%s[%d]", at, k, i)); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func TestRegistryMatchesPlanners(t *testing.T) {
	reg := loadRegistry(t)
	single, multi := Planners()
	have := map[string]bool{}
	for _, n := range append(single, multi...) {
		have[n] = true
	}
	seen := map[string]bool{}
	for _, o := range reg["ops"].([]any) {
		op := o.(map[string]any)
		name := op["name"].(string)
		if seen[name] {
			t.Errorf("duplicate op %s", name)
		}
		seen[name] = true
		mcp := op["aliases"].(map[string]any)["mcp"]
		if mcp != nil && seen["mcp:"+mcp.(string)] {
			t.Errorf("duplicate MCP alias %s", mcp)
		}
		if mcp != nil {
			seen["mcp:"+mcp.(string)] = true
		}
		switch op["executor"] {
		case "planner":
			if !have[name] {
				t.Errorf("registry op %s has no Go planner", name)
			}
			// vault-scope planners (agenda.read) run as multi-note planners over the book
			if (op["scope"] == "multi" || op["scope"] == "vault") != IsMulti(name) {
				t.Errorf("op %s: scope %v but IsMulti=%v", name, op["scope"], IsMulti(name))
			}
		case "server":
			if have[name] {
				t.Errorf("op %s is server-executed but has a planner", name)
			}
		}
		if op["read"] == true && op["destructive"] == true {
			t.Errorf("op %s: a read cannot be destructive", name)
		}
	}
	for n := range have {
		if !seen[n] {
			t.Errorf("planner %s is not in the registry", n)
		}
	}
}
