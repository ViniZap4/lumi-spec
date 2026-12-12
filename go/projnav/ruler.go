package projnav

import "math"

// LabelShare is the percentage of the track the labelled window takes,
// whatever the number of labels (§6.1).
const LabelShare = 40.0

// LabelsForWidth is the number of labelled cycles for a ruler this wide in
// px / pt: 5 from 520, 3 from 360, else 1 (the compact stepper).
func LabelsForWidth(px float64) int {
	switch {
	case px >= 520:
		return 5
	case px >= 360:
		return 3
	}
	return 1
}

// LabelsForCols is the TUI's: 5 from 60 columns, 3 from 40, else 1.
func LabelsForCols(cols int) int {
	switch {
	case cols >= 60:
		return 5
	case cols >= 40:
		return 3
	}
	return 1
}

// Window is the labelled range for n cycles, the viewed index and an odd
// number of labels: centred on the viewed cycle and clamped at the ends, so
// the viewed cycle moves off centre instead of leaving empty slots. With
// labels ≥ n every cycle is labelled. ok is false with no cycles.
func Window(n, viewed, labels int) (first, last, centre int, ok bool) {
	if n <= 0 {
		return 0, 0, 0, false
	}
	viewed = clampInt(viewed, 0, n-1)
	if labels >= n {
		return 0, n - 1, viewed, true
	}
	h := labels / 2
	centre = clampInt(viewed, h, n-1-h)
	return centre - h, centre + h, centre, true
}

func clampInt(x, lo, hi int) int {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}

// Positions are the x centres, in % of the track, of the n cycles for a
// (possibly fractional) window centre c. A slot is LabelShare/labels wide
// where it lies inside [c - labels/2, c + labels/2] and the rest share the
// remaining width equally; a slot that straddles the window's edge mixes
// both by its overlap, so the layout is continuous in c and a glide is just
// c moving on the spring (labels slide and grow out of ticks). With
// labels ≥ n the slots are equal. c is clamped to the window centres'
// range. O(n).
func Positions(n, labels int, c float64) []float64 {
	xs := make([]float64, n)
	if n <= 0 {
		return xs
	}
	if labels >= n {
		for k := range xs {
			xs[k] = (float64(k) + 0.5) * 100 / float64(n)
		}
		return xs
	}
	h := float64(labels / 2)
	c = math.Max(h, math.Min(float64(n-1)-h, c))
	lab := LabelShare / float64(labels)
	rest := (100 - LabelShare) / float64(n-labels)
	lo, hi := c-float64(labels)/2, c+float64(labels)/2
	acc := 0.0
	for k := range xs {
		kk := float64(k)
		in := math.Max(0, math.Min(kk+0.5, hi)-math.Max(kk-0.5, lo))
		w := in*lab + (1-in)*rest
		xs[k] = acc + w/2
		acc += w
	}
	return xs
}

// MinPitch is the closest two ticks may sit before they merge: 2 px on
// web and Apple, 1 column on the TUI.
const (
	MinPitchPx   = 2.0
	MinPitchCols = 1.0
)

// GroupSize is how many adjacent ticks merge into one mark for n cycles on
// a track this wide (px, or columns with MinPitchCols): 1 while the ticks
// are at least minPitch apart, else the smallest group that makes them so.
func GroupSize(n, labels int, track, minPitch float64) int {
	if n <= labels || track <= 0 {
		return 1
	}
	pitch := track * (100 - LabelShare) / 100 / float64(n-labels)
	if pitch >= minPitch {
		return 1
	}
	return int(math.Ceil(minPitch/pitch - 1e-9))
}

// Bucket is one drawn mark outside the labelled window: the ticks From..To
// (inclusive indices) merged. Height is the tallest member's; Tone is
// primary when it holds the active cycle, else warning when any member is
// under plan, else muted; Style is the members' style when every member
// has that same style, else solid. A hover over a merged bucket lists its
// range. It is drawn centred on the mean of its members' x, as wide as one
// tick.
type Bucket struct {
	From   int     `json:"from"`
	To     int     `json:"to"`
	Height float64 `json:"height"`
	Tone   string  `json:"tone"`
	Style  string  `json:"style"`
}

// Buckets groups the ticks outside [first, last] by m, counting outward
// from the window on each side (the outermost group may be smaller), in
// index order.
func Buckets(ticks []Tick, first, last, m int) []Bucket {
	if m < 1 {
		m = 1
	}
	var left, right []Bucket
	for to := first - 1; to >= 0; to -= m {
		from := max(0, to-m+1)
		left = append([]Bucket{merge(ticks, from, to)}, left...)
	}
	for from := last + 1; from < len(ticks); from += m {
		to := min(len(ticks)-1, from+m-1)
		right = append(right, merge(ticks, from, to))
	}
	return append(left, right...)
}

func merge(ticks []Tick, from, to int) Bucket {
	b := Bucket{From: from, To: to, Tone: "muted", Style: ticks[from].Style}
	for _, t := range ticks[from : to+1] {
		b.Height = math.Max(b.Height, t.Height)
		switch {
		case t.Tone == "primary":
			b.Tone = "primary"
		case t.Tone == "warning" && b.Tone != "primary":
			b.Tone = "warning"
		}
		if t.Style != b.Style {
			b.Style = "solid"
		}
	}
	return b
}

// StepCycle moves the viewed cycle by `by` (±1 for `[c`/`]c`, ±6 for
// `[C`/`]C`, times a count), clamped to the ends. A move that cannot
// change the viewed cycle is refused: edge is "first" or "last" and the
// client shakes and shows the margin notice. With no cycles edge is
// "none".
func StepCycle(n, viewed, by int) (to int, edge string) {
	if n <= 0 {
		return -1, "none"
	}
	viewed = clampInt(viewed, 0, n-1)
	to = clampInt(viewed+by, 0, n-1)
	if to == viewed && by != 0 {
		if by < 0 {
			return to, "first"
		}
		return to, "last"
	}
	return to, ""
}

// Glyph is the TUI's block character for a tick height (eight levels).
func Glyph(height float64) string {
	const blocks = "▁▂▃▄▅▆▇█"
	i := int(math.Ceil(height*8-1e-9)) - 1
	i = clampInt(i, 0, 7)
	return string([]rune(blocks)[i])
}

// Truncate fits a label into width cells (TUI) or characters: a label
// that does not fit keeps width-1 characters and ends in "…"; width 1 is
// "…" alone; width 0 or less is "".
func Truncate(label string, width int) string {
	r := []rune(label)
	switch {
	case width <= 0:
		return ""
	case len(r) <= width:
		return label
	case width == 1:
		return "…"
	}
	return string(r[:width-1]) + "…"
}
