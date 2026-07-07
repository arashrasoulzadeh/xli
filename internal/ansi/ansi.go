// Package ansi maps color names — and gradients between two of them —
// to ANSI/VT100 escape codes, for any command that wants to colorize
// its plain-text output.
package ansi

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Reset ends a colored span.
const Reset = "\x1b[0m"

// rgb is a color's 24-bit truecolor value, used to compute gradients.
type rgb struct{ r, g, b int }

type color struct {
	code string // classic SGR escape code, for a solid Wrap
	rgb  rgb    // truecolor value, for Gradient interpolation
}

var colors = map[string]color{
	"black":   {"\x1b[30m", rgb{0, 0, 0}},
	"red":     {"\x1b[31m", rgb{205, 49, 49}},
	"green":   {"\x1b[32m", rgb{13, 188, 121}},
	"yellow":  {"\x1b[33m", rgb{229, 229, 16}},
	"blue":    {"\x1b[34m", rgb{36, 114, 200}},
	"magenta": {"\x1b[35m", rgb{188, 63, 188}},
	"cyan":    {"\x1b[36m", rgb{17, 168, 205}},
	"white":   {"\x1b[37m", rgb{229, 229, 229}},
}

// Wrap wraps text in the solid escape code for name, or returns text
// unchanged if name is empty or unrecognized.
func Wrap(name, text string) string {
	c, ok := colors[name]
	if !ok {
		return text
	}
	return c.code + text + Reset
}

// Valid reports whether name is a recognized color, or is empty (no
// color requested).
func Valid(name string) bool {
	if name == "" {
		return true
	}
	_, ok := colors[name]
	return ok
}

// Names returns the recognized color names, sorted.
func Names() []string {
	names := make([]string, 0, len(colors))
	for name := range colors {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// ValidateSpec checks a --color-style value: empty (no color), a
// single recognized name, or "from,to" for a gradient between two
// recognized names.
func ValidateSpec(spec string) error {
	if spec == "" {
		return nil
	}
	if from, to, ok := splitGradient(spec); ok {
		if Valid(from) && from != "" && Valid(to) && to != "" {
			return nil
		}
		return fmt.Errorf("unknown color in gradient %q (want two of %s, comma-separated)", spec, strings.Join(Names(), ", "))
	}
	if !Valid(spec) {
		return fmt.Errorf("unknown color %q (want one of %s, or \"from,to\" for a gradient)", spec, strings.Join(Names(), ", "))
	}
	return nil
}

// Render applies spec to text: empty (returned unchanged), a single
// recognized name (Wrap), or "from,to" for a gradient between two
// names. Callers that want a clear error on an unrecognized spec
// should check ValidateSpec first — Render itself just falls back to
// returning text unchanged, since fmt.Stringer can't return an error.
func Render(spec, text string) string {
	if spec == "" {
		return text
	}
	if from, to, ok := splitGradient(spec); ok {
		if out, err := gradient(from, to, text); err == nil {
			return out
		}
		return text
	}
	return Wrap(spec, text)
}

func splitGradient(spec string) (from, to string, ok bool) {
	parts := strings.SplitN(spec, ",", 2)
	if len(parts) != 2 {
		return "", "", false
	}
	return parts[0], parts[1], true
}

// gradient colors text one rune at a time, linearly interpolating from
// "from"'s RGB value to "to"'s across the string's length, using 24-bit
// truecolor escapes (\x1b[38;2;R;G;Bm) — the classic 8-color palette
// only has fixed, discrete codes, so there's no way to blend between
// two of them; truecolor is the only way to get an actual gradient, and
// is widely supported by modern terminals.
func gradient(from, to string, text string) (string, error) {
	start, ok := colors[from]
	if !ok {
		return "", fmt.Errorf("unknown color %q", from)
	}
	end, ok := colors[to]
	if !ok {
		return "", fmt.Errorf("unknown color %q", to)
	}

	runes := []rune(text)
	if len(runes) == 0 {
		return "", nil
	}

	var b strings.Builder
	for i, r := range runes {
		t := 0.0
		if len(runes) > 1 {
			t = float64(i) / float64(len(runes)-1)
		}
		c := lerp(start.rgb, end.rgb, t)
		fmt.Fprintf(&b, "\x1b[38;2;%d;%d;%dm%c", c.r, c.g, c.b, r)
	}
	b.WriteString(Reset)
	return b.String(), nil
}

func lerp(a, b rgb, t float64) rgb {
	return rgb{
		r: lerpInt(a.r, b.r, t),
		g: lerpInt(a.g, b.g, t),
		b: lerpInt(a.b, b.b, t),
	}
}

func lerpInt(a, b int, t float64) int {
	// math.Round, not "+0.5 then truncate": that trick only rounds
	// correctly for a positive delta. When b < a (as with red->blue's
	// r channel, 205->36), the delta is negative and truncating toward
	// zero rounds the wrong way (off by one at the endpoint).
	return int(math.Round(float64(a) + float64(b-a)*t))
}
