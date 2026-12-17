package kubai

import (
	"encoding/hex"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Theme is an immutable set of Layered colors. Its zero value uses Kubai blue.
type Theme struct {
	accent, badge string
	soft          bool
}

// Accent returns a theme with the given #RRGGBB accent. It panics on invalid
// literals. Use ParseTheme for untrusted input.
func Accent(color string) Theme {
	t, err := ParseTheme(color, "")
	if err != nil {
		panic(err)
	}
	return t
}

// ParseTheme validates a #RRGGBB accent and an optional badge override
// (#RRGGBB or "semantic" for the icon's own tone).
func ParseTheme(accent, badge string) (Theme, error) {
	for _, s := range []string{accent, badge} {
		if s == "" || s == "semantic" {
			continue
		}
		if _, ok := parseRGB(s); !ok {
			return Theme{}, fmt.Errorf("kubai: invalid color %q", s)
		}
	}
	if accent == "" || accent == "semantic" {
		return Theme{}, fmt.Errorf("kubai: invalid accent %q", accent)
	}
	return Theme{accent: accent, badge: badge}, nil
}

// Soft lightens fills and darkens outlines and foreground marks.
func (t Theme) Soft() Theme { t.soft = true; return t }

// BadgeColor overrides badge paint with #RRGGBB or "semantic". An empty
// value resets the override. Invalid literals panic.
func (t Theme) BadgeColor(color string) Theme {
	if color != "" && color != "semantic" {
		if _, ok := parseRGB(color); !ok {
			panic("kubai: invalid badge color")
		}
	}
	t.badge = color
	return t
}

type rgb [3]byte

func parseRGB(s string) (rgb, bool) {
	var c rgb
	if len(s) != 7 || s[0] != '#' {
		return c, false
	}
	_, err := hex.Decode(c[:], []byte(s[1:]))
	return c, err == nil
}
func (c rgb) hex() string    { return "#" + strings.ToUpper(hex.EncodeToString(c[:])) }
func channel(v float64) byte { return byte(math.Max(0, math.Min(255, math.Round(v)))) }
func (c rgb) lift(k float64) rgb {
	for i, x := range c {
		c[i] = channel(float64(x) + float64(255-x)*k)
	}
	return c
}

// Kubai derives blue lightness from red because reference blue is already 255.
func tint(src, base rgb) rgb {
	ref := rgb{83, 147, 255}
	for i, x := range base {
		j := i
		if i == 2 {
			j = 0
		}
		a := (float64(src[j]) - float64(ref[j])) / float64(255-ref[j])
		if a >= 0 {
			base[i] = channel(float64(x) + float64(255-x)*a)
		} else {
			base[i] = channel(float64(x) * (1 + a))
		}
	}
	return base
}

var paintToken = regexp.MustCompile(`__K__|\{(s[rgb]|w|t#[\da-fA-F]{6}([ce]|b#[\da-fA-F]{6}))\}`)

// Resolve once per player, before binding animated elements. Cached programs
// and templates are shared across colors. Reset reuses the resolved SVG.
func (t Theme) paint(name string, g *group) string {
	c := rgb{83, 147, 255}
	if t.accent != "" {
		c, _ = parseRGB(t.accent)
	}
	edge, id, white := c, "ki-"+name, "#FFFFFF"
	if t.soft {
		id += "-soft"
		c = c.lift(.1)
		for i, x := range edge {
			edge[i] = channel(float64(x) * .84)
		}
		white = tint(rgb{47, 111, 224}, edge).hex()
	}
	badge := t.badge
	if badge == "semantic" {
		badge = g.Meta[name].Tone
	}
	shadow := tint(rgb{138, 182, 255}, c)
	svg := paintToken.ReplaceAllStringFunc(g.Data[name], func(k string) string {
		switch k {
		case "__K__":
			return id
		case "{w}":
			return white
		case "{sr}", "{sg}", "{sb}":
			v := float64(shadow[strings.IndexByte("rgb", k[2])]) / 255
			return strings.TrimRight(strings.TrimRight(strconv.FormatFloat(v, 'f', 4, 64), "0"), ".")
		}
		src, _ := parseRGB(k[2:9])
		base := c
		switch k[9] {
		case 'e':
			base = edge
		case 'b':
			if badge != "" {
				base, _ = parseRGB(badge)
			} else {
				base, _ = parseRGB(k[10:17])
			}
		}
		return tint(src, base).hex()
	})
	// Solid gradients wrap a tint token in a second operation.
	return pureTop.ReplaceAllStringFunc(svg, func(k string) string {
		if !t.soft {
			return k[2:9]
		}
		src, _ := parseRGB(k[2:9])
		return src.lift(.72).hex()
	})
}

var pureTop = regexp.MustCompile(`\{p#[\da-fA-F]{6}\}`)
