// Package themes is the reference implementation of docs/SPEC-THEMES.md: the
// lumi-theme/1 reader, the resolver (derived slots, contrast, tones), the
// built-in catalogue and the importers. Pure functions, no file or network
// access. Held to spec/vectors/themes.
package themes

import (
	"fmt"
	"math"
	"strconv"
)

type rgb [3]float64 // 0..255

func hexRGB(h string) rgb {
	v, _ := strconv.ParseUint(h[1:], 16, 32)
	return rgb{float64(v >> 16 & 255), float64(v >> 8 & 255), float64(v & 255)}
}

func (c rgb) hex() string {
	b := func(x float64) int { return int(math.Floor(math.Max(0, math.Min(255, x)) + 0.5)) }
	return fmt.Sprintf("#%02x%02x%02x", b(c[0]), b(c[1]), b(c[2]))
}

// Mix is p of a over b, per sRGB channel (SPEC-THEMES §5.1).
func Mix(a, b string, p float64) string {
	x, y := hexRGB(a), hexRGB(b)
	return rgb{x[0]*p + y[0]*(1-p), x[1]*p + y[1]*(1-p), x[2]*p + y[2]*(1-p)}.hex()
}

func lin(u float64) float64 {
	if u <= 0.04045 {
		return u / 12.92
	}
	return math.Pow((u+0.055)/1.055, 2.4)
}

func gam(v float64) float64 {
	if v <= 0.0031308 {
		return 12.92 * v
	}
	return 1.055*math.Pow(v, 1/2.4) - 0.055
}

func lum(h string) float64 {
	c := hexRGB(h)
	return 0.2126*lin(c[0]/255) + 0.7152*lin(c[1]/255) + 0.0722*lin(c[2]/255)
}

// Contrast is the WCAG 2 ratio.
func Contrast(a, b string) float64 {
	x, y := lum(a), lum(b)
	return (math.Max(x, y) + 0.05) / (math.Min(x, y) + 0.05)
}

func lab(h string) (l, a, b float64) {
	c := hexRGB(h)
	r, g, bl := lin(c[0]/255), lin(c[1]/255), lin(c[2]/255)
	x := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*bl)
	y := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*bl)
	z := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*bl)
	return 0.2104542553*x + 0.7936177850*y - 0.0040720468*z,
		1.9779984951*x - 2.4285922050*y + 0.4505937099*z,
		0.0259040371*x + 0.7827717662*y - 0.8086757660*z
}

func toLCH(h string) (l, c, hue float64) {
	l, a, b := lab(h)
	return l, math.Hypot(a, b), math.Atan2(b, a) * 180 / math.Pi
}

// fromLCH keeps L and hue and lowers chroma until the colour is in sRGB (24 halvings).
func fromLCH(l, c, hue float64) string {
	l = math.Max(0, math.Min(1, l))
	s, co := math.Sincos(hue * math.Pi / 180)
	at := func(c float64) (rgb, bool) {
		a, b := c*co, c*s
		x := math.Pow(l+0.3963377774*a+0.2158037573*b, 3)
		y := math.Pow(l-0.1055613458*a-0.0638541728*b, 3)
		z := math.Pow(l-0.0894841775*a-1.2914855480*b, 3)
		v := [3]float64{4.0767416621*x - 3.3077115913*y + 0.2309699292*z, -1.2684380046*x + 2.6097574011*y - 0.3413193965*z, -0.0041960863*x - 0.7034186147*y + 1.7076147010*z}
		ok := true
		var out rgb
		for i, u := range v {
			if u < -0.0001 || u > 1.0001 {
				ok = false
			}
			out[i] = 255 * gam(math.Max(0, math.Min(1, u)))
		}
		return out, ok
	}
	if out, ok := at(c); ok {
		return out.hex()
	}
	lo, hi := 0.0, c
	for range 24 {
		m := (lo + hi) / 2
		if _, ok := at(m); ok {
			lo = m
		} else {
			hi = m
		}
	}
	out, _ := at(lo)
	return out.hex()
}

// DeltaE is the OKLab distance (0..1 scale).
func DeltaE(x, y string) float64 {
	a, b, c := lab(x)
	d, e, f := lab(y)
	return math.Sqrt((a-d)*(a-d) + (b-e)*(b-e) + (c-f)*(c-f))
}

// pull moves c toward t in 4 % steps until it holds min on every surface.
func pull(c, t string, min float64, on ...string) string {
	for k := 0; k <= 25; k++ {
		m := Mix(c, t, 1-float64(k)*0.04)
		if holds(m, min, on...) {
			return m
		}
	}
	return t
}

func holds(c string, min float64, on ...string) bool {
	for _, s := range on {
		if Contrast(c, s) < min {
			return false
		}
	}
	return true
}
