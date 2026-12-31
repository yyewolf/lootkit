//go:build ignore

// This program draws docs/reflect.svg, the histogram the README shows for
// Reflect. It rolls the real distributions a million times each, so the
// picture is measured, never derived from a formula. Regenerate it with:
//
//	go run docs/reflect/main.go > docs/reflect.svg
//
// The seed is fixed, so a given toolchain and platform draws the same
// picture every time.
package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strings"

	"github.com/yyewolf/lootkit"
)

const (
	rolls = 1_000_000
	bins  = 100 // one bin per whole point of the stat
)

// histogram rolls d and counts how many land in each whole point of
// [0, 100], plus how many land exactly on 100.
func histogram(d lootkit.FloatDist) (counts [bins]int, perfect int) {
	src := rand.NewPCG(1, 1)
	for range rolls {
		v := d.Float(src)
		if v == 100 {
			perfect++
		}
		counts[min(int(v), bins-1)]++
	}
	return counts, perfect
}

func main() {
	bell := lootkit.NormalFloat(62, 15)
	clamped, clampedPerfect := histogram(lootkit.ClampFloat(bell, 0, 100))
	reflected, reflectedPerfect := histogram(lootkit.Reflect(bell, 0, 100))

	const (
		w, h             = 760, 360
		left, right      = 64, 16
		top, bottom      = 56, 48
		clampColor       = "#e5534b"
		reflectColor     = "#2f81f7"
		ink, grid        = "#8b949e", "#8b949e33"
		plotW, plotH     = w - left - right, h - top - bottom
		yMax             = 3.0 // percent of rolls per bin
		ticks            = 3
		legendX, legendY = left + 12, top + 6
	)
	x := func(i int) float64 { return left + float64(i)/bins*plotW }
	y := func(pct float64) float64 { return top + plotH - pct/yMax*plotH }
	path := func(c [bins]int) string {
		var b strings.Builder
		for i, n := range c {
			pct := float64(n) / rolls * 100
			cmd := "L"
			if i == 0 {
				cmd = "M"
			}
			// A step per bin: the edges of the bin sit at whole points.
			fmt.Fprintf(&b, "%s%.1f %.1fL%.1f %.1f", cmd, x(i), y(pct), x(i+1), y(pct))
		}
		return b.String()
	}

	var s strings.Builder
	fmt.Fprintf(&s, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" font-family="system-ui, sans-serif" font-size="12" role="img" aria-label="Histogram of a bell curve stat folded into 0 to 100 by clamping and by reflecting">`+"\n", w, h)
	fmt.Fprintf(&s, `<text x="%d" y="24" font-size="15" font-weight="600" fill="%s">NormalFloat(62, 15) in [0, 100], %s rolls each</text>`+"\n", left, ink, commas(rolls))
	for t := 0; t <= ticks; t++ {
		pct := yMax * float64(t) / ticks
		fmt.Fprintf(&s, `<line x1="%d" x2="%d" y1="%.1f" y2="%.1f" stroke="%s"/><text x="%d" y="%.1f" fill="%s" text-anchor="end">%.0f%%</text>`+"\n", left, w-right, y(pct), y(pct), grid, left-8, y(pct)+4, ink, pct)
	}
	for v := 0; v <= 100; v += 20 {
		fmt.Fprintf(&s, `<text x="%.1f" y="%d" fill="%s" text-anchor="middle">%d</text>`+"\n", x(v), h-bottom+18, ink, v)
	}
	fmt.Fprintf(&s, `<text x="%d" y="%d" fill="%s" text-anchor="middle">stat value, one bar per point</text>`+"\n", left+plotW/2, h-10, ink)
	fmt.Fprintf(&s, `<text transform="translate(16 %d) rotate(-90)" fill="%s" text-anchor="middle">share of rolls</text>`+"\n", top+plotH/2, ink)
	fmt.Fprintf(&s, `<path d="%s" fill="none" stroke="%s" stroke-width="4" stroke-opacity="0.55"/>`+"\n", path(clamped), clampColor)
	fmt.Fprintf(&s, `<path d="%s" fill="none" stroke="%s" stroke-width="2"/>`+"\n", path(reflected), reflectColor)
	fmt.Fprintf(&s, `<rect x="%d" y="%d" width="14" height="4" fill="%s"/><text x="%d" y="%d" fill="%s">ClampFloat: %s rolls are exactly 100</text>`+"\n", legendX, legendY+4, clampColor, legendX+22, legendY+10, ink, commas(clampedPerfect))
	fmt.Fprintf(&s, `<rect x="%d" y="%d" width="14" height="4" fill="%s"/><text x="%d" y="%d" fill="%s">Reflect: %s rolls are exactly 100</text>`+"\n", legendX, legendY+26, reflectColor, legendX+22, legendY+32, ink, commas(reflectedPerfect))
	s.WriteString("</svg>\n")

	if _, err := os.Stdout.WriteString(s.String()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "clamp: %d perfect, reflect: %d perfect, clamp bin 99: %d, reflect bin 99: %d\n", clampedPerfect, reflectedPerfect, clamped[99], reflected[99])
}

func commas(n int) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
