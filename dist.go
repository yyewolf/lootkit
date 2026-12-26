package lootkit

import (
	"fmt"
	"math"
	"strconv"
)

// Dist draws an int: an amount for Amount, a count for Repeat. String
// describes it for Explain.
type Dist interface {
	Int(r Source) int
	String() string
}

// formatFloat prints a float the shortest way that reads back exactly.
func formatFloat(f float64) string {
	return strconv.FormatFloat(f, 'g', -1, 64)
}

// finite reports whether f is neither NaN nor infinite.
func finite(f float64) bool {
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

type fixedDist int

// Fixed always draws n and consumes nothing.
func Fixed(n int) Dist { return fixedDist(n) }

func (d fixedDist) Int(Source) int  { return int(d) }
func (d fixedDist) String() string { return strconv.Itoa(int(d)) }

type uniformDist struct{ lo, hi int }

// Uniform draws evenly from lo to hi inclusive, consuming one value. The
// value scales a float in [0, 1) over the range, so for a range of n
// values the bias is under n/2^53, with no rejection loop and a fixed
// cost. It panics if lo > hi.
func Uniform(lo, hi int) Dist {
	if lo > hi {
		panic(fmt.Sprintf("lootkit: Uniform(%d, %d): lo > hi", lo, hi))
	}
	return uniformDist{lo, hi}
}

func (d uniformDist) Int(r Source) int {
	// The offset is computed in uint64 so the full int range neither
	// overflows nor converts an out of range float to int.
	off := uint64(float(r) * (float64(d.hi) - float64(d.lo) + 1))
	if width := uint64(d.hi) - uint64(d.lo); off > width {
		off = width
	}
	return int(uint64(d.lo) + off)
}

func (d uniformDist) String() string { return fmt.Sprintf("uniform(%d, %d)", d.lo, d.hi) }

type normalDist struct{ mean, sd float64 }

// Normal draws from a normal distribution of the given mean and standard
// deviation, consuming two values (Box Muller; the second normal of the
// pair is discarded so the distribution keeps no state). The draw rounds
// to the nearest int, halves away from zero, so draws center on mean:
// Normal(840, 50) averages 840. Draws beyond the int range are not
// handled; keep mean and sd far inside it. It panics on a negative sd or
// a NaN or infinite argument.
func Normal(mean, sd float64) Dist {
	if !finite(mean) || !finite(sd) || sd < 0 {
		panic(fmt.Sprintf("lootkit: Normal(%v, %v): need a finite mean and a finite sd >= 0", mean, sd))
	}
	return normalDist{mean, sd}
}

func (d normalDist) Int(r Source) int {
	// 1 - float is in (0, 1], so the log is always finite.
	u1, u2 := float(r), float(r)
	z := math.Sqrt(-2*math.Log(1-u1)) * math.Cos(2*math.Pi*u2)
	return int(math.Round(d.mean + d.sd*z))
}

func (d normalDist) String() string {
	return fmt.Sprintf("normal(%s, %s)", formatFloat(d.mean), formatFloat(d.sd))
}

type exponentialDist struct{ rate float64 }

// Exponential draws from an exponential distribution of the given rate,
// rounded down, consuming one value. Rounding down makes it the geometric
// distribution: a draw is k with probability (1 - q) q^k where
// q = e^-rate, so most draws are small and each next value is rarer by
// the same factor. Its mean is 1 / (e^rate - 1), about 1/rate - 0.5 for
// small rates. It panics unless rate is finite and > 0.
func Exponential(rate float64) Dist {
	if !finite(rate) || rate <= 0 {
		panic(fmt.Sprintf("lootkit: Exponential(%v): need a finite rate > 0", rate))
	}
	return exponentialDist{rate}
}

func (d exponentialDist) Int(r Source) int {
	return int(math.Floor(-math.Log(1-float(r)) / d.rate))
}

func (d exponentialDist) String() string {
	return fmt.Sprintf("exponential(%s)", formatFloat(d.rate))
}

type clampDist struct {
	d      Dist
	lo, hi int
}

// Clamp limits d's draws to [lo, hi], after d's own rounding, so a draw
// never leaves the range. It consumes what d consumes and panics on a nil
// d or lo > hi.
func Clamp(d Dist, lo, hi int) Dist {
	if d == nil {
		panic("lootkit: Clamp: nil dist")
	}
	if lo > hi {
		panic(fmt.Sprintf("lootkit: Clamp(%s, %d, %d): lo > hi", d, lo, hi))
	}
	return clampDist{d, lo, hi}
}

func (c clampDist) Int(r Source) int { return min(max(c.d.Int(r), c.lo), c.hi) }

func (c clampDist) String() string { return fmt.Sprintf("clamp(%s, %d, %d)", c.d, c.lo, c.hi) }

type scaleDist struct {
	d Dist
	f float64
}

// Scale multiplies d's draws by f and truncates toward zero, since
// amounts are counts: a scaled 1.75 pays 1. It consumes what d consumes
// and panics on a nil d or a NaN or infinite f.
func Scale(d Dist, f float64) Dist {
	if d == nil {
		panic("lootkit: Scale: nil dist")
	}
	if !finite(f) {
		panic(fmt.Sprintf("lootkit: Scale(%s, %v): need a finite factor", d, f))
	}
	return scaleDist{d, f}
}

func (s scaleDist) Int(r Source) int { return int(float64(s.d.Int(r)) * s.f) }

func (s scaleDist) String() string { return fmt.Sprintf("scale(%s, %s)", s.d, formatFloat(s.f)) }

type addDist struct {
	d Dist
	k int
}

// Add shifts d's draws by k. It consumes what d consumes and panics on a
// nil d.
func Add(d Dist, k int) Dist {
	if d == nil {
		panic("lootkit: Add: nil dist")
	}
	return addDist{d, k}
}

func (a addDist) Int(r Source) int { return a.d.Int(r) + a.k }

func (a addDist) String() string { return fmt.Sprintf("add(%s, %d)", a.d, a.k) }
