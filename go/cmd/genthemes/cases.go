package main

import (
	"fmt"
	"strings"

	"github.com/ViniZap4/lumi-spec/go/themes"
)

const (
	three = "lumi-theme: 1\nname: Pitanga\ncolors:\n  background: \"#1b1416\"\n  text: \"#f0e4e1\"\n  primary: \"#ff7a6b\"\n"
	head  = "lumi-theme: 1\nname: T\n"
)

func colours(bg, text, primary, more string) string {
	return fmt.Sprintf("%scolors:\n  background: %q\n  text: %q\n  primary: %q\n%s", head, bg, text, primary, more)
}

var parseCases = []textCase{
	{Name: "smallest", Stem: "pitanga", Text: three},
	{Name: "every key", Text: "# All of it\nlumi-theme: 1\nid: serra-noite\nname: Serra à noite\nauthor: Ana\nappearance: dark\npair: serra-dia\ncolors:\n" +
		"  background: \"#16201d\"\n  overlay: \"#101816\"\n  selected: \"#25352f\"\n  text: \"#dfe8e2\"\n  text-dim: \"#93a59c\"\n  muted: \"#93a59c\"\n  border: \"#3a4c45\"\n  separator: \"#25352f\"\n" +
		"  primary: \"#7fc8a9\"\n  secondary: \"#c3a6e0\"\n  accent: \"#8fc7e8\"\n  success: \"#9bd27f\"\n  warning: \"#e6bf72\"\n  error: \"#f08a86\"\n  info: \"#7fb4ea\"\n  logo: [\"#7fc8a9\", \"#8fc7e8\", \"#c3a6e0\"]\n" +
		"tones:\n  danger-strong: \"#d94a44\"\noptions:\n  fill-background: true\n"},
	{Name: "extends needs no colours", Text: "lumi-theme: 1\nname: Só o nome\nextends: dracula\n"},
	{Name: "BOM, CRLF, document start, trailing spaces", Text: "\ufeff---\r\n" + strings.ReplaceAll(three, "\n", "  \r\n")},
	{Name: "bare colours are colours, not comments", Text: head + "colors:\n  background: #1B1416\n  text: #f0e4e1   # the ink\n  primary: '#ff7a6b' # single quotes\n"},
	{Name: "logo as a list", Text: three + "  logo:\n    - \"#ff7a6b\"\n    - #f0e4e1\n    - '#aabbcc'\n"},
	{Name: "a key after the logo list", Text: head + "colors:\n  logo:\n    - \"#ff7a6b\"\n  background: \"#1b1416\"\n  text: \"#f0e4e1\"\n  primary: \"#ff7a6b\"\n"},
	{Name: "quotes in a name", Text: strings.Replace(three, "Pitanga", `"Um \"tema\" \\ só"`, 1)},
	{Name: "single quotes in a name", Text: strings.Replace(three, "Pitanga", `'D''água # não é comentário'`, 1)},
	{Name: "a comment after a plain name", Text: strings.Replace(three, "Pitanga", "Pitanga # vermelha", 1)},
	{Name: "flag emoji in a name", Text: strings.Replace(three, "Pitanga", "Bandeira 🏳️‍🌈", 1)},
	{Name: "id from the file name", Stem: "Meu Tema (cópia 2)", Text: three},
	{Name: "long file name", Stem: strings.Repeat("ab-", 20), Text: three},
	{Name: "file name without a letter", Stem: "日本", Text: three, want: "!bad_id:id"},
	{Name: "8192 bytes", Text: three, Pad: 8192},
	{Name: "8193 bytes", Text: three, Pad: 8193, want: "!too_large"},
	{Name: "NUL", Text: three + "\x00", want: "!not_text"},
	{Name: "unknown keys are skipped", Text: "lumi-theme: 1\nname: V\nhomepage: https://example.com\ncolors:\n  background: \"#1b1416\"\n  text: \"#f0e4e1\"\n  primary: \"#ff7a6b\"\n  cursor: \"#ffffff\"\nkinds:\n  bug: \"#ff0000\"\n  - x\ntones:\n  danger: \"#ff0000\"\n  hot: \"#ff0000\"\noptions:\n  hr: gradient\n",
		want: "unknown_key:3:homepage unknown_key:8:colors.cursor unknown_key:9:kinds unknown_key:13:tones.danger unknown_key:14:tones.hot unknown_key:16:options.hr"},
	{Name: "newer version, one message", Text: "lumi-theme: 2\nname: F\npalette:\n  - \"#1b1416\"\n", want: "!version:1:lumi-theme"},
	{Name: "missing text and primary", Text: head + "colors:\n  background: \"#1b1416\"\n", want: "!missing_key:colors.text !missing_key:colors.primary"},
	{Name: "missing name", Text: strings.Replace(three, "name: Pitanga\n", "", 1), want: "!missing_key:name"},
	{Name: "not colours", Text: head + "colors:\n  background: \"#1b1416\"\n  text: tomato\n  primary: \"#f76\"\n  accent: \"url(https://example.com/x.png)\"\n  info: \"#11223344\"\n  error: \"var(--x)\"\n  border:\n",
		want: "!bad_color:5:text !bad_color:6:primary !bad_color:7:accent !bad_color:8:info !bad_color:9:error !bad_color:10:border"},
	{Name: "closing a style", Text: colours("#1b1416;}body{display:none", "#f0e4e1", "</style><script>", ""), want: "!bad_color:4:background !bad_color:6:primary"},
	{Name: "bad logo items", Text: three + "  logo: [\"#ff7a6b\", red]\n", want: "!bad_color:7:logo"},
	{Name: "seven logo colours", Text: three + "  logo: [\"#111111\", \"#222222\", \"#333333\", \"#444444\", \"#555555\", \"#666666\", \"#777777\"]\n", want: "!bad_value:logo"},
	{Name: "anchors, merge and duplicates", Text: head + "base: &a {x: 1}\ncolors:\n  <<: *a\n  background: &bg \"#1b1416\"\n  background: \"#000000\"\n  text: \"#f0e4e1\"\n  primary: \"#ff7a6b\"\n",
		want: "!syntax:3 !syntax:5 !syntax:6 !duplicate_key:7:colors.background"},
	{Name: "tags and block scalars", Text: "lumi-theme: 1\nname: !!js/function x\nauthor: |\n  linha\ncolors:\n  background: \"#1b1416\"\n  text: \"#f0e4e1\"\n  primary: \"#ff7a6b\"\n", want: "!syntax:2 !syntax:3 !syntax:4"},
	{Name: "tab indentation", Text: strings.Replace(three, "  text", "\ttext", 1), want: "!syntax:5 !missing_key:colors.text"},
	{Name: "uneven indentation", Text: strings.Replace(three, "  text", "    text", 1), want: "!syntax:5 !missing_key:colors.text"},
	{Name: "unclosed quote", Text: strings.Replace(three, "\"#f0e4e1\"", "\"#f0e4e1", 1), want: "!syntax:5"},
	{Name: "path as id, reversed name", Text: "lumi-theme: 1\nid: ../../fora\nname: \"Nome \u202eodarig\"\nextends: nord\n", want: "!bad_id:2:id !bad_name:3:name"},
	{Name: "escape code in a name", Text: "lumi-theme: 1\nname: \"a\x1b[31mb\"\nextends: nord\n", want: "!bad_name:2:name"},
	{Name: "41 characters in a name", Text: "lumi-theme: 1\nname: " + strings.Repeat("é", 41) + "\nextends: nord\n", want: "!bad_name:2:name"},
	{Name: "40 characters in a name", Text: "lumi-theme: 1\nname: " + strings.Repeat("é", 40) + "\nextends: nord\n"},
	{Name: "a name nobody can see: word joiner", Text: "lumi-theme: 1\nname: \"\u2060\"\nextends: nord\n", want: "!bad_name:2:name"},
	{Name: "a name nobody can see: soft hyphen, fillers, blank Braille", Text: "lumi-theme: 1\nname: \"\u00ad\u115f\u3164\uffa0\u2800\"\nextends: nord\n", want: "!bad_name:2:name"},
	{Name: "a name nobody can see: tags", Text: "lumi-theme: 1\nname: \"\U000e0061\U000e007f\"\nextends: nord\n", want: "!bad_name:2:name"},
	{Name: "a name nobody can see: joiner and variation selectors", Text: "lumi-theme: 1\nname: \"\u200d\ufe0f\U000e0100\"\nextends: nord\n", want: "!bad_name:2:name"},
	{Name: "a name nobody can see: spaces", Text: "lumi-theme: 1\nname: \"\u00a0 \u3000\"\nextends: nord\n", want: "!bad_name:2:name"},
	{Name: "one visible character is enough", Text: "lumi-theme: 1\nname: \"\u2060x\"\nextends: nord\n"},
	{Name: "a flag made of tags is visible", Text: "lumi-theme: 1\nname: \"🏴\U000e0067\U000e0062\U000e0065\U000e006e\U000e0067\U000e007f\"\nextends: nord\n"},
	{Name: "an author nobody can see is skipped", Text: "lumi-theme: 1\nname: X\nauthor: \"\u2060\"\nextends: nord\n", want: "bad_value:3:author"},
	{Name: "extends a theme lumi does not have", Text: "lumi-theme: 1\nname: X\nextends: minha-base\n", want: "!extends_unknown:3:extends"},
	{Name: "bad appearance", Text: "lumi-theme: 1\nname: X\nappearance: escuro\nextends: nord\n", want: "!bad_value:3:appearance"},
	{Name: "small mistakes are skipped", Text: "lumi-theme: 1\nname: X\nauthor: \"\u200b\"\npair: Outro Tema\nextends: nord\noptions:\n  fill-background: sim\n", want: "bad_value:3:author bad_value:4:pair bad_value:7:fill-background"},
}

var resolveCases = []textCase{
	{Name: "three colours, dark", Text: three},
	{Name: "three colours, light", Text: colours("#f7f1e6", "#3b3026", "#9a5a16", "")},
	{Name: "black page, blue primary", Text: colours("#000000", "#e5e5e5", "#5c5cff", "")},
	{Name: "white page, black primary", Text: colours("#ffffff", "#111111", "#000000", "")},
	{Name: "grey primary turns no hue", Text: colours("#1e1e1e", "#dddddd", "#aaaaaa", "")},
	{Name: "faint primary is pulled", Text: colours("#fdf6e3", "#3b3026", "#ffe08a", ""), want: "contrast:primary"},
	{Name: "text at 4.13:1 is corrected", Text: colours("#fdf6e3", "#657b83", "#268bd2", "  text-dim: \"#b8c0bd\"\n  accent: \"#eee8b5\"\n"), want: "contrast:text contrast:text-dim contrast:accent"},
	{Name: "text below 2:1 is refused", Text: colours("#808080", "#8a8a8a", "#ff7a6b", ""), want: "!text_unreadable:text"},
	{Name: "text that cannot reach 4.5:1 is refused", Text: colours("#8a8a8a", "#e8e8e8", "#ffffff", ""), want: "!text_unreadable:text"},
	{Name: "surfaces give way before colours", Text: colours("#282828", "#ebdbb2", "#458588", "  selected: \"#665c54\"\n  overlay: \"#a89984\"\n"), want: "surface:overlay surface:selected"},
	{Name: "faint border", Text: colours("#1f1f1f", "#cccccc", "#4daafc", "  border: \"#2b2b2b\"\n"), want: "contrast:border"},
	{Name: "appearance changes no colour", Text: strings.Replace(three, "colors:", "appearance: light\ncolors:", 1)},
	{Name: "one colour over a built-in", Text: "lumi-theme: 1\nname: Dracula laranja\nextends: dracula\ncolors:\n  primary: \"#ffb86c\"\n"},
	{Name: "strong by hand is kept as written", Text: three + "tones:\n  danger-strong: \"#8a1020\"\n  info-strong: \"#203040\"\n"},
	{Name: "logo of two repeats", Text: three + "  logo: [\"#ff7a6b\", \"#ffffff\"]\n"},
	{Name: "muted follows text-dim", Text: three + "  text-dim: \"#c0b0b0\"\n"},
}

var legacyCases = []textCase{
	{Name: "as documented", Text: "name: Meu Tema\nis_dark: true\nfill_background: true\nprimary: \"#ff9e64\"\nsecondary: \"#bb9af7\"\naccent: \"#7dcfff\"\nmuted: \"#8a8a9a\"\nbackground: \"#101014\"\nselected_bg: \"#24242c\"\noverlay_bg: \"#0c0c10\"\ntext: \"#d8d8e0\"\ntext_dim: \"#8a8a9a\"\nborder: \"#444450\"\nseparator: \"#24242c\"\nerror: \"#f7768e\"\nsuccess: \"#9ece6a\"\nwarning: \"#e0af68\"\ninfo: \"#7dcfff\"\nlogo_colors:\n  - \"#ff9e64\"\n  - \"#bb9af7\"\n", want: "legacy_format"},
	{Name: "bare, short and ANSI colours", Text: "name: antigo\nis_dark: true\nprimary: #ff9e64\naccent: 81\nmuted: \"#999\"\nbackground: 233\ntext: 252\nerror: 9\n", want: "legacy_format"},
	{Name: "one colour is a light theme", Text: "name: curto\nprimary: \"#c1121f\"\n", want: "legacy_format"},
	{Name: "no is_dark, dark background", Text: "name: escuro\nbackground: \"#101014\"\ntext: \"#eeeeee\"\nprimary: \"#ff9e64\"\n", want: "legacy_format"},
	{Name: "not a colour counts as absent", Text: "name: erros\nis_dark: true\nprimary: orange\naccent: 256\ninfo: \"#7dcfff\" # céu\n", want: "legacy_format bad_color:3:primary bad_color:4:accent"},
	{Name: "unreadable text is not refused", Text: "name: cinza\nis_dark: true\nbackground: \"#303030\"\ntext: \"#3a3a3a\"\nprimary: \"#ff9e64\"\n", want: "legacy_format contrast:text"},
	{Name: "white text on a white page turns dark", Text: "name: branco\nbackground: \"#fefefe\"\ntext: \"#ffffff\"\nprimary: \"#ff9e64\"\n", want: "legacy_format contrast:text contrast:primary"},
	{Name: "black text on a black page turns light", Text: "name: preto\nis_dark: true\nbackground: \"#010101\"\ntext: \"#000000\"\nprimary: \"#ff9e64\"\n", want: "legacy_format contrast:text"},
	{Name: "text the same as the page", Text: "name: igual\nis_dark: true\nbackground: \"#101014\"\ntext: \"#101014\"\nprimary: \"#ff9e64\"\n", want: "legacy_format contrast:text"},
	{Name: "a mid-grey page only black can be read on", Text: "name: meio\nbackground: \"#8a8a8a\"\ntext: \"#e8e8e8\"\nprimary: \"#102040\"\n", want: "legacy_format contrast:text"},
	{Name: "no name", Text: "primary: \"#ff9e64\"\n", want: "!missing_key:name"},
	{Name: "empty file", Text: "", want: "!missing_key:name"},
	{Name: "escape code in the name", Text: "is_dark: true\nname: a\x1b[31mb\n", want: "!bad_name:2:name"},
	{Name: "carriage return in the name", Text: "name: a\rappearance.theme-mode: dark\n", want: "!bad_name:1:name"},
	{Name: "line separator in the name", Text: "name: a\u2028b\n", want: "!bad_name:1:name"},
	{Name: "reversed name", Text: "name: \"Nome \u202eodarig\"\n", want: "!bad_name:1:name"},
	{Name: "zero-width space in the name", Text: "name: nord\u200b\n", want: "!bad_name:1:name"},
	{Name: "a name nobody can see", Text: "name: \u2060\u3164\n", want: "!bad_name:1:name"},
	{Name: "a long name whose visible part is cut off", Text: "name: " + strings.Repeat("\u2060", 41) + "x\n", want: "!bad_name:1:name"},
	{Name: "a long name is still an id", Text: "name: " + strings.Repeat("Tema ", 12) + "longo\n", want: "legacy_format"},
	{Name: "flag emoji in the name", Text: "name: Bandeira 🏳️\u200d🌈\n", want: "legacy_format"},
}

type chooseCase struct {
	Name   string          `json:"name"`
	Files  []themes.Source `json:"files"`
	Slot   string          `json:"slot"`
	ID     string          `json:"id"`
	want   string
	Expect struct {
		Choice  themes.Choice  `json:"choice"`
		Entries []themes.Entry `json:"entries"`
	} `json:"expect"`
}

func src(name, id string) themes.Source {
	return themes.Source{Name: name, Text: "lumi-theme: 1\nid: " + id + "\nname: X\nextends: nord\n"}
}

var broken = themes.Source{Name: "nord.yaml", Text: "lumi-theme: 1\nname: X\ncolors:\n  text: red\n"}

// want: "<from> <id>" then each file: ! invalid, ~ not used, = stands in for a built-in.
var chooseCases = []chooseCase{
	{Name: "never chose, dark", Slot: "dark", want: "builtin lumi-noite"},
	{Name: "never chose, light", Slot: "light", want: "builtin lumi-dia"},
	{Name: "a stored choice stays", Slot: "dark", ID: "tokyo-night", want: "builtin tokyo-night"},
	{Name: "a file", Slot: "dark", ID: "serra", Files: []themes.Source{src("a.yaml", "serra")}, want: "file serra a.yaml"},
	{Name: "a terminal theme by its name", Slot: "dark", ID: "Meu Tema", Files: []themes.Source{{Name: "x.yml", Text: "name: Meu Tema\nis_dark: true\n"}}, want: "file Meu Tema x.yml"},
	{Name: "a terminal theme with a control character is no theme", Slot: "dark", ID: "a\x1bb", Files: []themes.Source{{Name: "x.yml", Text: "name: a\x1bb\n"}}, want: "fallback lumi-noite x.yml!"},
	{Name: "a file wins over the built-in", Slot: "dark", ID: "nord", Files: []themes.Source{src("nord.yaml", "nord")}, want: "file nord nord.yaml="},
	{Name: "a broken file leaves the built-in", Slot: "dark", ID: "nord", Files: []themes.Source{broken}, want: "builtin nord nord.yaml!"},
	{Name: "the last file of an id is used", Slot: "dark", ID: "serra", Files: []themes.Source{src("b.yaml", "serra"), src("a.yaml", "serra"), src("c.yml", "outro")}, want: "file serra a.yaml~ b.yaml c.yml"},
	{Name: "missing, dark", Slot: "dark", ID: "sumiu", want: "fallback lumi-noite"},
	{Name: "missing in light mode never goes dark", Slot: "light", ID: "sumiu", want: "fallback lumi-dia"},
	{Name: "a light theme named for dark is used", Slot: "dark", ID: "github-light", want: "builtin github-light"},
	{Name: "other files are not themes", Slot: "dark", ID: "serra", Files: []themes.Source{src(".a.yaml", "serra"), src("a.yaml~", "serra"), src("a.txt", "serra"), src(".yaml", "serra")}, want: "fallback lumi-noite"},
}

type importExpect struct {
	Format string            `json:"format"`
	Error  *themes.Diag      `json:"error,omitempty"`
	Themes []themes.Imported `json:"themes,omitempty"`
}

type importCase struct {
	Name   string `json:"name"`
	File   string `json:"file"`
	Text   string `json:"text"`
	want   string
	Expect importExpect `json:"expect"`
}

// A palette of lumi's own (Lumi Noite), in the shape each tool writes.
var night = [16]string{"#2c2c2d", "#ec8583", "#8fc79a", "#e0bd7a", "#8fb2e8", "#b9a7dd", "#86c5cf", "#d0cec9",
	"#8d8c8a", "#f49b99", "#a5d8af", "#efd08f", "#a9c6f3", "#cbbcea", "#9fd8e1", "#ffffff"}

func plistColour(name, hex, more string) string {
	var r, g, b int
	_, _ = fmt.Sscanf(hex, "#%02x%02x%02x", &r, &g, &b)
	return fmt.Sprintf("\t<key>%s</key>\n\t<dict>\n%s\t\t<key>Blue Component</key>\n\t\t<real>%.6f</real>\n\t\t<key>Green Component</key>\n\t\t<real>%.6f</real>\n\t\t<key>Red Component</key>\n\t\t<real>%.6f</real>\n\t</dict>\n",
		name, more, float64(b)/255, float64(g)/255, float64(r)/255)
}

const (
	doctype = `<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">`
	space   = "\t\t<key>Color Space</key>\n\t\t<string>%s</string>\n\t\t<key>Alpha Component</key>\n\t\t<real>%s</real>\n"
)

func plist(dt, body string) string {
	return "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n" + dt + "\n<plist version=\"1.0\">\n<dict>\n" + body + "</dict>\n</plist>\n"
}

func iterm(suffix, bg, fg string) string {
	b := ""
	for i, c := range night {
		b += plistColour(fmt.Sprintf("Ansi %d Color%s", i, suffix), c, "")
	}
	return b + plistColour("Background Color"+suffix, bg, "") + plistColour("Foreground Color"+suffix, fg, "") + plistColour("Cursor Color"+suffix, fg, "")
}

func toml(q string, prefix string) string {
	s := "# Lumi Noite\n[colors.primary]\nbackground = " + q + prefix + "131315" + q + "\nforeground = " + q + prefix + "e6e4df" + q + "\n\n[colors.cursor]\ntext = \"CellBackground\"\n"
	for row, table := range []string{"normal", "bright"} {
		s += "\n[colors." + table + "]\n"
		for i, n := range []string{"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white"} {
			s += fmt.Sprintf("%-8s= %s%s%s%s # %s\n", n, q, prefix, night[row*8+i][1:], q, n)
		}
	}
	return s
}

func base(n int, head, pre, hash string) string {
	c := []string{"131315", "2c2c2d", "272c37", "8d8c8a", "9e9d9a", "e6e4df", "f0eee9", "ffffff", "ec8583", "e39a6b", "e0bd7a", "8fc79a", "86c5cf", "8fb2e8", "b9a7dd", "a5795a",
		"101012", "0c0c0e", "f49b99", "efd08f", "a5d8af", "9fd8e1", "a9c6f3", "cbbcea"}
	s := head
	for i := range n {
		s += fmt.Sprintf("%sbase%02X: \"%s%s\" # %d\n", pre, i, hash, c[i], i)
	}
	return s
}

const vscode = `{
	// A theme for the example
	"$schema": "vscode://schemas/color-theme",
	"name": "Noite // de teste",
	"type": "dark",
	"colors": {
		"editor.background": "#131315FF",
		"editor.foreground": "#E6E4DF",
		"focusBorder": "#596F99",
		"textLink.foreground": "#8fb2e8", /* the lamp */
		"list.activeSelectionBackground": "#8FB2E833",
		"editorWidget.background": "#101012",
		"panel.border": "#444",
		"terminal.ansiCyan": "#86c5cf",
		"terminal.ansiBrightBlue": "#839496",
		"terminal.ansiRed": null,
		"errorForeground": "#ec8583",
	},
	"tokenColors": [{"scope": "comment", "settings": {"foreground": "#ff0000",},},],
}
`

var importCases = []importCase{
	{Name: "iTerm", File: "Lumi Noite.itermcolors", Text: plist(doctype, iterm("", "#131315", "#e6e4df")), want: "itermcolors lumi-noite"},
	{Name: "iTerm, light and dark in one file", File: "Dupla.itermcolors", Text: plist(doctype, iterm(" (Dark)", "#131315", "#e6e4df")+iterm(" (Light)", "#faf9f5", "#1d1d1f")), want: "itermcolors dupla-dark dupla-light"},
	{Name: "iTerm, Display P3 and alpha", File: "p3.itermcolors", Text: plist(doctype, plistColour("Background Color", "#131315", fmt.Sprintf(space, "P3", "0.5"))+plistColour("Foreground Color", "#e6e4df", "")+
		plistColour("Ansi 1 Color", "#ff0000", fmt.Sprintf(space, "P3", "1"))+plistColour("Selection Color", "#8fb2e8", fmt.Sprintf(space, "sRGB", "0.2"))), want: "itermcolors p3"},
	{Name: "iTerm, no foreground", File: "x.itermcolors", Text: plist(doctype, plistColour("Background Color", "#131315", "")), want: "itermcolors!import_unsupported"},
	{Name: "XML entities", File: "x.itermcolors", Text: plist(`<!DOCTYPE plist [<!ENTITY a "aaaa"><!ENTITY b "&a;&a;">]>`, "<key>&b;</key>"), want: "itermcolors!import_invalid"},
	{Name: "external entity", File: "x.itermcolors", Text: plist(`<!DOCTYPE plist [<!ENTITY a SYSTEM "file:///etc/passwd">]>`, "<key>&a;</key>"), want: "itermcolors!import_invalid"},
	{Name: "XML nested 40 deep", File: "x.itermcolors", Text: plist(doctype, strings.Repeat("<dict>", 40)+strings.Repeat("</dict>", 40)), want: "itermcolors!import_invalid"},
	{Name: "iTerm cut short", File: "x.itermcolors", Text: plist(doctype, iterm("", "#131315", "#e6e4df"))[:900], want: "itermcolors!import_invalid"},
	{Name: "DOCTYPE, > and [ inside quotes", File: "aspas.itermcolors", Text: plist(`<!DOCTYPE plist PUBLIC "a > b [c]" 'd > e [f]'>`, iterm("", "#131315", "#e6e4df")), want: "itermcolors aspas"},
	{Name: "DOCTYPE, an internal subset after a quoted >", File: "x.itermcolors", Text: plist(`<!DOCTYPE plist PUBLIC "a > b" "c" [<!ELEMENT plist ANY>]>`, iterm("", "#131315", "#e6e4df")), want: "itermcolors!import_invalid"},
	{Name: "a web page", File: "x.html", Text: "<html><body>404</body></html>", want: "itermcolors!import_unsupported"},
	{Name: "Alacritty", File: "lumi_noite.toml", Text: toml("'", "#"), want: "alacritty lumi-noite"},
	{Name: "Alacritty, 0x and dotted keys", File: "a.toml", Text: "import = [\"~/outro.toml\", '''x''']\ncolors.primary = { background = \"0x131315\", foreground = \"0xE6E4DF\" }\ncolors.normal.blue = \"0x8fb2e8\"\n[window]\nopacity = 0.9\npadding = { x = 1, y = 2 }\n", want: "alacritty a"},
	{Name: "Alacritty, older YAML", File: "a.yml", Text: "colors:\n  # base\n  primary:\n    background: '0x131315'\n    foreground: '0xe6e4df'\n  normal:\n    blue:    '0x8fb2e8'\n    red:     '#ec8583'\n", want: "alacritty a"},
	{Name: "Alacritty, YAML anchors", File: "a.yml", Text: "schemes:\n  a: &a\n    primary:\n      background: '0x131315'\ncolors: *a\n", want: "alacritty!import_invalid"},
	{Name: "Alacritty, not a colour", File: "a.toml", Text: "[colors.primary]\nbackground = \"black\"\nforeground = \"#e6e4df\"\n", want: "alacritty!import_invalid"},
	{Name: "Alacritty, settings without colours", File: "a.toml", Text: "[colors.cursor]\ntext = \"#131315\"\n", want: "alacritty!import_unsupported"},
	{Name: "base16, flat", File: "b.yaml", Text: base(16, "scheme: \"Noite Dezesseis\"\nauthor: \"lumi (https://example.com)\"\n", "", ""), want: "base16 noite-dezesseis"},
	{Name: "base16, palette", File: "b.yaml", Text: base(16, "system: \"base16\"\nname: \"Noite, dezesseis\"\nvariant: \"dark\"\npalette:\n", "  ", "#"), want: "base16 noite-dezesseis"},
	{Name: "base24", File: "b.yaml", Text: base(24, "system: base24\nname: Noite 24\nvariant: dark\npalette:\n", "  ", "#"), want: "base24 noite-24"},
	{Name: "base16 with one colour missing", File: "b.yaml", Text: base(15, "scheme: X\n", "", ""), want: "base16!import_invalid"},
	{Name: "name with control characters and too long", File: "b.yaml", Text: base(16, "scheme: \"a\x1b[31m\u202e"+strings.Repeat("b", 60)+"\"\n", "", ""), want: "base16 a-31m" + strings.Repeat("b", 35)},
	{Name: "a name nobody can see counts as missing", File: "Noite clara.yaml", Text: base(16, "scheme: \"\u2060\u3164\"\nauthor: \"\u2800\"\n", "", ""), want: "base16 noite-clara"},
	{Name: "a name whose visible part is cut off", File: "b.yaml", Text: base(16, "scheme: \""+strings.Repeat("\u2060", 40)+"x\"\n", "", ""), want: "base16 b"},
	{Name: "neither the name nor the file name can be seen", File: "\u2800.yaml", Text: base(16, "scheme: \"\u2060\"\n", "", ""), want: "base16 theme"},
	{Name: "TOML, a path of 256 bytes", File: "a.toml", Text: toml("'", "#") + "\n[window]\n" + strings.Repeat("k", 249) + " = 'x'\n", want: "alacritty a"},
	{Name: "TOML, a path of 257 bytes", File: "a.toml", Text: toml("'", "#") + "\n[window]\n" + strings.Repeat("k", 250) + " = 'x'\n", want: "alacritty!import_invalid"},
	{Name: "TOML, a path of 257 bytes in fewer characters", File: "a.toml", Text: toml("'", "#") + "\n[window]\n\"" + strings.Repeat("é", 125) + "\" = 'x'\n", want: "alacritty!import_invalid"},
	{Name: "TOML, the same setting in two entries of a list", File: "a.toml", Text: toml("'", "#") + "\n[[keyboard.bindings]]\nkey = 'N'\n\n[[keyboard.bindings]]\nkey = 'T'\n", want: "alacritty a"},
	{Name: "YAML, a path of 256 bytes", File: "b.yaml", Text: base(16, "scheme: X\nextra:\n  "+strings.Repeat("k", 250)+": \"x\"\n", "", ""), want: "base16 x"},
	{Name: "YAML, a path of 257 bytes", File: "b.yaml", Text: base(16, "scheme: X\nextra:\n  "+strings.Repeat("k", 251)+": \"x\"\n", "", ""), want: "base16!import_invalid"},
	{Name: "YAML, a key of 257 bytes with nothing in it", File: "b.yaml", Text: base(16, "scheme: X\n"+strings.Repeat("k", 257)+":\n", "", ""), want: "base16!import_invalid"},
	{Name: "VS Code", File: "noite-color-theme.json", Text: vscode, want: "vscode noite-de-teste"},
	{Name: "VS Code, colours in another file", File: "x.json", Text: "{\"name\": \"Dark+\", \"include\": \"./dark_vs.json\", \"tokenColors\": []}", want: "vscode!import_include"},
	{Name: "VS Code, no colours", File: "x.json", Text: "{\"name\": \"x\"}", want: "vscode!import_unsupported"},
	{Name: "JSON nested 40 deep", File: "x.json", Text: "{\"a\":" + strings.Repeat("[", 40) + strings.Repeat("]", 40) + "}", want: "vscode!import_invalid"},
	{Name: "JSON cut short", File: "x.json", Text: vscode[:200], want: "vscode!import_invalid"},
	{Name: "path in the file name", File: "../../.config/nada.toml", Text: toml("\"", "#"), want: "alacritty nada"},
	{Name: "file name without a letter", File: "日本.toml", Text: toml("\"", "#"), want: "alacritty theme"},
	{Name: "a note", File: "nota.md", Text: "# Oi\n\nTexto.\n", want: "!import_unsupported"},
}

type detectCase struct {
	Name   string `json:"name"`
	Text   string `json:"text"`
	want   string
	Expect string `json:"expect"`
}

// Which reader a file goes to. The `lumi-theme:` line wins over everything else.
var detectCases = []detectCase{
	{Name: "a lumi theme with a colors block", Text: three, want: "lumi-theme"},
	{Name: "a comment, a BOM and CRLF before it", Text: "\ufeff# Alacritty colors\r\n---\r\n" + strings.ReplaceAll(three, "\n", "\r\n"), want: "lumi-theme"},
	{Name: "the line comes after the colors block", Text: "colors:\n  background: \"#1b1416\"\n  text: \"#f0e4e1\"\n  primary: \"#ff7a6b\"\nname: X\nlumi-theme: 1\n", want: "lumi-theme"},
	{Name: "a lumi theme with a base16 key", Text: three + "base00: \"1b1416\"\n", want: "lumi-theme"},
	{Name: "a newer lumi theme", Text: strings.Replace(three, ": 1", ": 2", 1), want: "lumi-theme"},
	{Name: "a broken lumi theme", Text: "lumi-theme: 1\n[colors.primary]\n", want: "lumi-theme"},
	{Name: "named only in a comment", Text: "# lumi-theme: 1\ncolors:\n  primary:\n    background: '0x131315'\n    foreground: '0xe6e4df'\n", want: "alacritty"},
	{Name: "Alacritty, TOML", Text: "[colors.primary]\nbackground = '#131315'\n", want: "alacritty"},
	{Name: "Alacritty, older YAML", Text: "colors:\n  primary:\n    background: '0x131315'\n", want: "alacritty"},
	{Name: "base16 or base24", Text: "scheme: X\nbase00: \"131315\"\n", want: "base16"},
	{Name: "iTerm", Text: plist(doctype, ""), want: "itermcolors"},
	{Name: "VS Code, comment first", Text: "// x\n{\"colors\": {}}\n", want: "vscode"},
	{Name: "an older terminal theme", Text: "name: Meu Tema\nis_dark: true\nprimary: \"#ff9e64\"\n", want: ""},
	{Name: "a note", Text: "# Oi\n\nTexto.\n", want: ""},
}
