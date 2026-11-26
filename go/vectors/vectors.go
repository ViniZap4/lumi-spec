// Package vectors validates the lumi-spec conformance vectors: every vector
// file against its family's JSON Schema, plus the cross-file checks a schema
// cannot express (unique ids, declared peers, fixture files that exist,
// reference text diffs that reproduce, strict-JSON claims that hold).
//
// It has no dependencies outside the standard library and no cgo, so
// lumi-server and lumi-tui can import it from the spec/ submodule.
package vectors

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// Family is the manifest (vectors/<family>/family.json) that maps a vector
// family's files to schemas. A family directory without a manifest is not
// validated by this package (it is reported as unmanaged).
type Family struct {
	Family      string `json:"family"`
	Description string `json:"description"`
	Rules       []Rule `json:"rules"`
	// Assets are globs of non-vector files (fixtures) that cases reference.
	Assets []string `json:"assets,omitempty"`
}

// Rule binds files matching Glob (relative to the family dir, path.Match
// syntax per segment) to Schema (a file in the family dir).
type Rule struct {
	Glob   string `json:"glob"`
	Schema string `json:"schema"`
}

// Report is the result of validating a vectors tree.
type Report struct {
	Families  []string // families with a manifest, sorted
	Unmanaged []string // family dirs without a manifest
	Files     int      // vector files validated
	Problems  []string // "<file>: <problem>"
}

// Check validates the vectors tree rooted at root (the lumi-spec vectors/
// directory).
func Check(root string) (*Report, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	r := &Report{}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(root, e.Name())
		mf := filepath.Join(dir, "family.json")
		data, err := os.ReadFile(mf)
		if os.IsNotExist(err) {
			r.Unmanaged = append(r.Unmanaged, e.Name())
			continue
		}
		if err != nil {
			return nil, err
		}
		r.Families = append(r.Families, e.Name())
		checkFamily(r, root, e.Name(), data)
	}
	sort.Strings(r.Families)
	sort.Strings(r.Unmanaged)
	return r, nil
}

func (r *Report) addf(file, f string, a ...any) {
	r.Problems = append(r.Problems, file+": "+fmt.Sprintf(f, a...))
}

func checkFamily(r *Report, root, name string, manifest []byte) {
	dir := filepath.Join(root, name)
	mfName := name + "/family.json"
	var fam Family
	dec := json.NewDecoder(bytes.NewReader(manifest))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&fam); err != nil {
		r.addf(mfName, "%v", err)
		return
	}
	if fam.Family != name {
		r.addf(mfName, "family %q does not match its directory %q", fam.Family, name)
	}
	if len(fam.Rules) == 0 {
		r.addf(mfName, "no rules")
	}
	schemas := map[string]*Schema{}
	for _, rule := range fam.Rules {
		if _, ok := schemas[rule.Schema]; ok {
			continue
		}
		s, err := LoadSchema(filepath.Join(dir, filepath.FromSlash(rule.Schema)))
		if err != nil {
			r.addf(name+"/"+rule.Schema, "%v", err)
			continue
		}
		schemas[rule.Schema] = s
	}
	var files []string
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	sort.Strings(files)
	fc := &familyCtx{r: r, root: root, name: name, dir: dir}
	matched := map[string]bool{}
	for _, f := range files {
		switch {
		case f == "family.json", f == "README.md", strings.HasSuffix(f, ".schema.json"):
			continue
		}
		var rule *Rule
		for i := range fam.Rules {
			if ok, _ := path.Match(fam.Rules[i].Glob, f); ok {
				rule = &fam.Rules[i]
				break
			}
		}
		if rule == nil {
			asset := false
			for _, g := range fam.Assets {
				if ok, _ := path.Match(g, f); ok {
					asset = true
					break
				}
			}
			if !asset {
				r.addf(name+"/"+f, "not covered by any rule or asset glob in family.json")
			}
			continue
		}
		matched[rule.Glob] = true
		s := schemas[rule.Schema]
		if s == nil {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(f)))
		if err != nil {
			r.addf(name+"/"+f, "%v", err)
			continue
		}
		r.Files++
		v, err := decodeJSON(data)
		if err != nil {
			r.addf(name+"/"+f, "invalid JSON: %v", err)
			continue
		}
		for _, p := range s.Validate(v) {
			r.addf(name+"/"+f, "schema %s: %s", rule.Schema, p)
		}
		fc.semantic(f, data)
	}
	for _, rule := range fam.Rules {
		if !matched[rule.Glob] {
			r.addf(mfName, "rule %q matches no file", rule.Glob)
		}
	}
}

type familyCtx struct {
	r    *Report
	root string
	name string
	dir  string
	ids  map[string]string // vector id -> file (crdt)
}

func (c *familyCtx) problem(file, f string, a ...any) { c.r.addf(c.name+"/"+file, f, a...) }

// semantic runs the per-family checks that JSON Schema cannot express. It
// assumes the file already passed (or reported) schema validation and is
// defensive about shapes.
func (c *familyCtx) semantic(file string, data []byte) {
	switch c.name {
	case "crdt":
		if strings.HasPrefix(file, "v") {
			c.crdtVector(file, data)
		} else if file == "textdiff.cases.json" {
			c.textdiffCases(file, data)
		}
	case "bookstatus":
		c.bookstatus(file, data)
	case "kanban":
		c.kanban(file, data)
	case "canvas":
		if file == "read.cases.json" {
			c.canvasRead(file, data)
		}
	}
}

// readFixture reads a fixture path relative to the family dir, refusing
// paths that escape it.
func (c *familyCtx) readFixture(file, rel string) ([]byte, bool) {
	clean := path.Clean(rel)
	if strings.HasPrefix(clean, "../") || path.IsAbs(clean) {
		c.problem(file, "fixture %q escapes the family directory", rel)
		return nil, false
	}
	b, err := os.ReadFile(filepath.Join(c.dir, filepath.FromSlash(clean)))
	if err != nil {
		c.problem(file, "fixture %q: %v", rel, err)
		return nil, false
	}
	return b, true
}
