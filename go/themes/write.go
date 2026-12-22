package themes

import "strings"

var writeOrder = []string{"background", "overlay", "selected", "text", "text-dim", "muted", "border", "separator",
	"primary", "secondary", "accent", "success", "warning", "error", "info"}

// Write is the canonical text of a theme file (§3.4): Parse(Write(f)) is f.
func Write(f *File) string {
	var b strings.Builder
	quoted := func(s string) string { return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"` }
	line := func(k, v string) {
		if v != "" {
			b.WriteString(k + ": " + v + "\n")
		}
	}
	b.WriteString("lumi-theme: 1\n")
	line("id", f.ID)
	line("name", quoted(f.Name))
	if f.Author != "" {
		line("author", quoted(f.Author))
	}
	line("appearance", f.Appearance)
	line("extends", f.Extends)
	line("pair", f.Pair)
	if len(f.Slots)+len(f.Logo) > 0 {
		b.WriteString("colors:\n")
		for _, k := range writeOrder {
			if f.Slots[k] != "" {
				line("  "+k, quoted(f.Slots[k]))
			}
		}
		if len(f.Logo) > 0 {
			line("  logo", `["`+strings.Join(f.Logo, `", "`)+`"]`)
		}
	}
	if len(f.Strong) > 0 {
		b.WriteString("tones:\n")
		for _, t := range toneOrder {
			if f.Strong[t] != "" {
				line("  "+t+"-strong", quoted(f.Strong[t]))
			}
		}
	}
	if f.Fill {
		b.WriteString("options:\n  fill-background: true\n")
	}
	return b.String()
}
