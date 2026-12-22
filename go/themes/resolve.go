package themes

import (
	"math"
)

// Tone is what a client needs to draw one tone (§6).
type Tone struct {
	Icon     string `json:"icon"`
	Text     string `json:"text"`
	Soft     string `json:"soft"`
	Strong   string `json:"strong"`
	OnStrong string `json:"on-strong"`
	On       string `json:"on"`
}

type Theme struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	Appearance string            `json:"appearance"`
	Slots      map[string]string `json:"slots"`
	Logo       []string          `json:"logo"`
	Ink4       string            `json:"ink-4"`
	Tones      map[string]Tone   `json:"tones"`
	Fill       bool              `json:"fill_background,omitempty"`
}

// worst is the lowest contrast of c on the surfaces it was checked on.
func worst(c string, on []string) float64 {
	r := 21.0
	for _, s := range on {
		r = math.Min(r, Contrast(c, s))
	}
	return round2(r)
}

func round2(x float64) float64 { return math.Round(x*100) / 100 }

// Resolve turns a file into every colour a client draws (§4, §5, §6).
func Resolve(f *File) (*Theme, []Diag, []Diag) {
	s := map[string]string{}
	logo := f.Logo
	if f.Extends != "" {
		b := baseOf(f.Extends)
		for k, v := range b.Slots {
			s[k] = v
		}
		if logo == nil {
			logo = b.Logo
		}
	}
	for k, v := range f.Slots {
		s[k] = v
	}
	var warns []Diag
	fixed := func(k, to string, min float64, on ...string) {
		if to == s[k] {
			return
		}
		if from := f.Slots[k]; from != "" {
			warns = append(warns, Diag{Code: "contrast", Key: k, Value: from, To: to, Ratio: worst(from, on), Floor: min})
		}
		s[k] = to
	}
	// 1. polarity and text
	bg := s["background"]
	dark := lum(s["text"]) > lum(bg)
	pole := map[bool]string{true: "#ffffff", false: "#000000"}[dark]
	text := pull(s["text"], pole, 4.5, bg)
	if !f.Legacy && (Contrast(s["text"], bg) < 2 || Contrast(text, bg) < 4.5) {
		return nil, []Diag{{Code: "text_unreadable", Key: "text", Ratio: round2(Contrast(s["text"], bg)), Floor: 4.5}}, nil
	}
	if Contrast(text, bg) < 4.5 {
		// An older file is never refused for this. Black or white always reaches the
		// floor, so the theme takes the other polarity (§7).
		dark = !dark
		text = pull(s["text"], map[bool]string{true: "#ffffff", false: "#000000"}[dark], 4.5, bg)
	}
	fixed("text", text, 4.5, bg)
	// 2. derive what is missing
	p := s["primary"]
	def := func(k, v string) {
		if s[k] == "" {
			s[k] = v
		}
	}
	L, C, H := toLCH(p)
	turn := func(d float64) string {
		if C < 0.03 {
			return p
		}
		return fromLCH(L, C, H+d)
	}
	def("secondary", turn(45))
	def("accent", turn(-60))
	sl, sc := 0.52, math.Max(0.10, math.Min(0.15, C))
	if dark {
		sl = 0.76
	}
	def("error", fromLCH(sl, sc, 20))
	def("warning", fromLCH(sl, sc, 80))
	def("success", fromLCH(sl, sc, 145))
	def("info", fromLCH(sl, sc, 235))
	def("text-dim", Mix(text, bg, 0.62))
	def("muted", s["text-dim"])
	def("border", Mix(text, bg, 0.22))
	def("separator", Mix(text, bg, 0.12))
	def("selected", Mix(p, bg, 0.16))
	if dark {
		def("overlay", Mix(bg, "#000000", 0.84))
	} else {
		def("overlay", Mix(bg, "#ffffff", 0.50))
	}
	if len(logo) == 0 {
		if logo = []string{s["primary"], s["accent"], s["secondary"], s["success"], s["warning"], s["error"]}; f.Legacy {
			logo = []string{s["primary"], s["secondary"], s["accent"]}
		}
	}
	// 3. floors
	// The surfaces give way before the colours: text 4.5:1 on them, and every tone
	// that reads on the page reads there too, while the selected row stays visible.
	for _, k := range []string{"overlay", "selected"} {
		c := s[k]
		for i := 1; i <= 25 && !surfaceHolds(s, text, c); i++ {
			next := Mix(s[k], bg, 1-float64(i)*0.04)
			if k == "selected" && Contrast(text, c) >= 4.5 && Contrast(next, bg) < 1.12 {
				break
			}
			c = next
		}
		if c != s[k] {
			if from := f.Slots[k]; from != "" {
				warns = append(warns, Diag{Code: "surface", Key: k, Value: from, To: c})
			}
			s[k] = c
		}
	}
	ink := text
	if !dark {
		ink = Mix(text, "#000000", 0.45)
	}
	for _, k := range []string{"text-dim", "muted"} {
		fixed(k, pull(s[k], ink, 4.5, bg, s["overlay"]), 4.5, bg, s["overlay"])
	}
	fixed("border", pull(s["border"], ink, 1.3, bg), 1.3, bg)
	surfaces := []string{bg, s["overlay"], s["selected"]}
	for _, t := range toneOrder {
		fixed(toneSlot[t], pull(s[toneSlot[t]], ink, 3, surfaces...), 3, surfaces...)
	}
	// 4. ink-4 and tones
	th := &Theme{ID: f.ID, Name: f.Name, Appearance: f.Appearance, Slots: s, Ink4: pull(Mix(text, bg, 0.36), ink, 2.2, bg), Tones: map[string]Tone{}, Fill: f.Fill}
	if th.Appearance == "" {
		th.Appearance = map[bool]string{true: "dark", false: "light"}[dark]
	}
	for i := range 6 {
		th.Logo = append(th.Logo, logo[i%len(logo)])
	}
	on := func(c string) string {
		best := bg
		for _, x := range []string{bg, text, "#000000", "#ffffff"} {
			if Contrast(x, c) >= 4.5 {
				return x
			}
			if Contrast(x, c) > Contrast(best, c) {
				best = x
			}
		}
		return best
	}
	for _, t := range toneOrder {
		base := s[toneSlot[t]]
		strong := strongOf(base)
		if o := f.Strong[t]; o != "" {
			strong = o
		}
		th.Tones[t] = Tone{Icon: base, Text: pull(base, ink, 4.5, bg, s["overlay"]), Soft: Mix(base, bg, 0.16), Strong: strong, OnStrong: on(strong), On: on(base)}
	}
	return th, nil, warns
}

func surfaceHolds(s map[string]string, text, surface string) bool {
	if Contrast(text, surface) < 4.5 {
		return false
	}
	for _, t := range toneOrder {
		if c := s[toneSlot[t]]; Contrast(c, s["background"]) >= 3 && Contrast(c, surface) < 3 {
			return false
		}
	}
	return true
}

// strongOf: same hue, chroma +25 %, one clear step deeper; lighter only when
// there is no room to go deeper (§6.2). It is a fill: its label carries the
// contrast, so it has no floor of its own.
func strongOf(base string) string {
	l, c, h := toLCH(base)
	for _, d := range []float64{-0.10, 0.10} {
		if x := fromLCH(l+d, c*1.25, h); DeltaE(x, base) >= 0.08 {
			return x
		}
	}
	return base
}

// Load is Parse then Resolve.
func Load(data []byte, stem string) (*Theme, []Diag, []Diag) {
	f, errs, warns := Parse(data, stem)
	if errs != nil {
		return nil, errs, warns
	}
	t, e, w := Resolve(f)
	return t, e, append(warns, w...)
}
