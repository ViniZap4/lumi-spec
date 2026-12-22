// Command lumi-theme prints what lumi does with theme files, for authors and for
// checking real files: a lumi theme (or an older terminal one) is resolved, any
// other known format is imported first.
//
//	go run ./cmd/lumi-theme file...
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ViniZap4/lumi-spec/go/themes"
)

type result struct {
	Path     string            `json:"path"`
	Format   string            `json:"format"`
	Errors   []themes.Diag     `json:"errors,omitempty"`
	Warnings []themes.Diag     `json:"warnings,omitempty"`
	From     map[string]string `json:"from,omitempty"`
	Theme    *themes.Theme     `json:"theme,omitempty"`
}

func main() {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	failed := false
	show := func(r result) { failed = failed || r.Errors != nil; _ = enc.Encode(r) }
	for _, p := range os.Args[1:] {
		b, err := os.ReadFile(p)
		if err != nil {
			fmt.Fprintln(os.Stderr, "lumi-theme:", err)
			os.Exit(2)
		}
		stem := strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
		if f := themes.Detect(b); f == "lumi-theme" || f == "" { // "" may be an older terminal file (§7)
			t, e, w := themes.Load(b, stem)
			show(result{Path: p, Format: "lumi-theme", Errors: e, Warnings: w, Theme: t})
			continue
		}
		format, list, fail := themes.Import(b, filepath.Base(p))
		if fail != nil {
			show(result{Path: p, Format: format, Errors: []themes.Diag{*fail}})
			continue
		}
		for _, im := range list {
			t, e, w := themes.Load([]byte(im.Text), stem)
			show(result{Path: p, Format: format, Errors: e, Warnings: w, From: im.From, Theme: t})
		}
	}
	if failed {
		os.Exit(1)
	}
}
