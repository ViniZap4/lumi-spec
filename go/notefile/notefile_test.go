package notefile

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func load(t *testing.T, name string, v any) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "vectors", filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatal(err)
	}
}

func TestSplitVectors(t *testing.T) {
	var doc struct {
		Cases []struct {
			ID, File, Body string
			BOM            bool
			Header         *string
		}
	}
	load(t, "notefile/split.json", &doc)
	for _, c := range doc.Cases {
		p := Split(c.File)
		if p.Head+p.Body != c.File {
			t.Errorf("%s: %q + %q is not the file", c.ID, p.Head, p.Body)
		}
		if p.BOM != c.BOM || p.Body != c.Body || p.Header != (c.Header != nil) || p.Header && p.YAML != *c.Header {
			t.Errorf("%s: got %+v", c.ID, p)
		}
	}
}

func TestMetaVectors(t *testing.T) {
	var doc struct {
		Cases []struct {
			ID, Path, File string
			Expect         Meta
		}
	}
	load(t, "notefile/meta.json", &doc)
	for _, c := range doc.Cases {
		if got := Read(c.Path, c.File); !reflect.DeepEqual(got, c.Expect) {
			g, _ := json.Marshal(got)
			t.Errorf("%s: got %s", c.ID, g)
		}
	}
}

func TestIDVectors(t *testing.T) {
	var doc struct {
		Cases []struct{ ID, Path, Expect string }
	}
	load(t, "notefile/id.json", &doc)
	for _, c := range doc.Cases {
		if got := PathID(c.Path); got != c.Expect {
			t.Errorf("%s: got %q, want %q", c.ID, got, c.Expect)
		}
	}
}

func TestMatchVectors(t *testing.T) {
	var doc struct {
		Cases []struct {
			ID, Record string
			Files      map[string]string
			Expect     *string
		}
	}
	load(t, "notefile/match.json", &doc)
	for _, c := range doc.Cases {
		got, ok := Match(c.Record, c.Files)
		if ok != (c.Expect != nil) || ok && got != *c.Expect {
			t.Errorf("%s: got %q %v", c.ID, got, ok)
		}
	}
}

func TestWriteVectors(t *testing.T) {
	var doc struct {
		Now   string
		Cases []struct {
			ID     string
			File   *string
			Change struct {
				Body, Text *string
				Set        map[string]any
				Import     *struct{}
			}
			Expect, Reads *string
			Refused       bool
		}
	}
	load(t, "notefile/write.json", &doc)
	for _, c := range doc.Cases {
		key, val := "", ""
		var list []any
		for k, v := range c.Change.Set {
			key = k
			if l, ok := v.([]any); ok {
				list = l
			} else {
				val = v.(string)
			}
		}
		var got string
		var err error
		switch {
		case c.File == nil:
			got = New(key, val, *c.Change.Body)
		case c.Change.Text != nil:
			got = SetText(*c.File, *c.Change.Text, doc.Now)
		case c.Change.Body != nil:
			got = SetBody(*c.File, *c.Change.Body, doc.Now)
		case c.Change.Import != nil:
			got = *c.File // nothing to change, nothing to write
		case list != nil:
			items := make([]string, len(list))
			for i, v := range list {
				items[i] = v.(string)
			}
			got, err = AddList(*c.File, key, items)
		default:
			got, err = SetKey(*c.File, key, val)
		}
		if c.Refused {
			if err == nil {
				t.Errorf("%s: not refused", c.ID)
			}
			continue
		}
		if err != nil || got != *c.Expect {
			t.Errorf("%s: got %q %v, want %q", c.ID, got, err, *c.Expect)
			continue
		}
		reads := c.Reads
		if reads == nil && c.File != nil {
			reads = c.Change.Body
		}
		if p := Split(got); reads != nil && p.Body != *reads {
			t.Errorf("%s: reads back %q, want %q", c.ID, p.Body, *reads)
		}
	}
}

func TestSearchVectors(t *testing.T) {
	var doc struct {
		Cases []struct {
			ID, Query string
			Notes     map[string]string
			Expect    []string
		}
	}
	load(t, "search/cases.json", &doc)
	for _, c := range doc.Cases {
		got := []string{}
		for path, file := range c.Notes {
			if Finds(path, file, c.Query) {
				got = append(got, path)
			}
		}
		sort.Strings(got)
		if strings.Join(got, "\n") != strings.Join(c.Expect, "\n") {
			t.Errorf("%s: got %q, want %q", c.ID, got, c.Expect)
		}
	}
}
