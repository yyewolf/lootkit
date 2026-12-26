package lootkit

import (
	"fmt"
	"math"
	"strconv"
)

// Dist draws an int: an amount for [Amount], a count for [Repeat]. It is
// the die a table throws to decide how many. String describes it for
// [Explain] and goldens.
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

// Fixed always draws n and consumes nothing, like a quest whose reward is
// printed on the board: Amount("gem", Fixed(3)) always pays 3 gems.
func Fixed(n int) Dist { return fixedDist(n) }

func (d fixedDist) Int(Source) int { return int(d) }
func (d fixedDist) String() string { return strconv.Itoa(int(d)) }

type uniformDist struct{ lo, hi int }

// Uniform draws evenly from lo to hi inclusive, consuming one value, like
// a fair die: Uniform(1, 6) is a six sided die, Uniform(1, 20) a d20.
//
// The value scales a float in [0, 1) over the range, so for a range of n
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
	// The min guards float rounding at the very top of huge ranges.
	off := uint64(float(r) * (float64(d.hi) - float64(d.lo) + 1))
	return int(uint64(d.lo) + min(off, uint64(d.hi)-uint64(d.lo)))
}

func (d uniformDist) String() string { return fmt.Sprintf("uniform(%d, %d)", d.lo, d.hi) }

type normalDist struct{ mean, sd float64 }

// Normal draws from a normal distribution of the given mean and standard
// deviation, the bell curve of heights in a crowd: most draws sit near the
// mean, about two in three within one sd of it. Normal(100, 10) suits a
// sword whose damage is usually close to 100. It consumes two values (Box Muller; the second normal of the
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
	return int(math.Round(d.mean + d.sd*normalZ(r)))
}

func (d normalDist) String() string {
	return fmt.Sprintf("normal(%s, %s)", formatFloat(d.mean), formatFloat(d.sd))
}

type exponentialDist struct{ rate float64 }

// Exponential draws from an exponential distribution of the given rate,
// rounded down, consuming one value. Rounding down makes it the geometric
// distribution: a draw is k with probability (1 - q) q^k where
// q = e^-rate, so most draws are small and each next value is rarer by
// the same factor, like counting the heads before a coin first lands
// tails (rate ln 2, about 0.693). It suits bonus items: usually none, now
// and then one, rarely a handful. Its mean is 1 / (e^rate - 1), about 1/rate - 0.5 for
// small rates. It panics unless rate is finite and > 0.
func Exponential(rate float64) Dist {
	if !finite(rate) || rate <= 0 {
		panic(fmt.Sprintf("lootkit: Exponential(%v): need a finite rate > 0", rate))
	}
	return exponentialDist{rate}
}

func (d exponentialDist) Int(r Source) int {
	return int(math.Floor(expDraw(r) / d.rate))
}

func (d exponentialDist) String() string {
	return fmt.Sprintf("exponential(%s)", formatFloat(d.rate))
}

type clampDist struct {
	d      Dist
	lo, hi int
}

// Clamp limits d's draws to [lo, hi], after d's own rounding, so a draw
// never leaves the range, like a hand that never holds more than 7 cards:
// Clamp(Normal(5, 2), 1, 7). It consumes what d consumes and panics on a nil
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
// amounts are counts: a scaled 1.75 pays 1. It models multipliers such as
// a hard mode that pays half again: Scale(Uniform(10, 20), 1.5). It consumes what d consumes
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

// Add shifts d's draws by k, like the +3 of a 1d6+3 damage roll:
// Add(Uniform(1, 6), 3) draws 4 to 9. It consumes what d consumes and
// panics on a nil d.
func Add(d Dist, k int) Dist {
	if d == nil {
		panic("lootkit: Add: nil dist")
	}
	return addDist{d, k}
}

func (a addDist) Int(r Source) int { return a.d.Int(r) + a.k }

func (a addDist) String() string { return fmt.Sprintf("add(%s, %d)", a.d, a.k) }
