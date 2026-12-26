package lootkit

import (
	"fmt"
	"math"
)

// FloatDist draws a float64, for stats a game stores as floats: a
// monster's speed, a weapon's critical multiplier, a card's hidden
// quality. String describes it for [Explain] and goldens.
type FloatDist interface {
	Float(r Source) float64
	String() string
}

// normalZ draws one standard normal from two values by Box Muller; the
// sine half of the pair is discarded so distributions keep no state.
// 1 - float is in (0, 1], so the log is always finite.
func normalZ(r Source) float64 {
	u1, u2 := float(r), float(r)
	return math.Sqrt(-2*math.Log(1-u1)) * math.Cos(2*math.Pi*u2)
}

// expDraw draws one exponential of rate 1 from one value.
func expDraw(r Source) float64 {
	return -math.Log(1 - float(r))
}

type uniformFloat struct{ lo, hi float64 }

// UniformFloat draws evenly from [lo, hi), consuming one value, like a
// spinner that can stop anywhere on its dial: UniformFloat(0.9, 1.1) is a
// damage roll within 10% of the base. Where float
// rounding would land a draw on hi it returns the float just below hi, so
// hi is never drawn unless lo == hi. It panics on a NaN or infinite bound,
// or lo > hi.
func UniformFloat(lo, hi float64) FloatDist {
	if !finite(lo) || !finite(hi) || lo > hi {
		panic(fmt.Sprintf("lootkit: UniformFloat(%v, %v): need finite lo <= hi", lo, hi))
	}
	return uniformFloat{lo, hi}
}

func (d uniformFloat) Float(r Source) float64 {
	x := d.lo + float(r)*(d.hi-d.lo)
	if x >= d.hi && d.hi > d.lo {
		return math.Nextafter(d.hi, d.lo)
	}
	return x
}

func (d uniformFloat) String() string {
	return fmt.Sprintf("uniformf(%s, %s)", formatFloat(d.lo), formatFloat(d.hi))
}

type normalFloat struct{ mean, sd float64 }

// NormalFloat draws from a normal distribution of the given mean and
// standard deviation, consuming two values, unrounded: the exact height of
// someone in a crowd rather than their height in whole centimetres. Normal is Round of
// it. It panics on a negative sd or a NaN or infinite argument.
func NormalFloat(mean, sd float64) FloatDist {
	if !finite(mean) || !finite(sd) || sd < 0 {
		panic(fmt.Sprintf("lootkit: NormalFloat(%v, %v): need a finite mean and a finite sd >= 0", mean, sd))
	}
	return normalFloat{mean, sd}
}

func (d normalFloat) Float(r Source) float64 { return d.mean + d.sd*normalZ(r) }

func (d normalFloat) String() string {
	return fmt.Sprintf("normalf(%s, %s)", formatFloat(d.mean), formatFloat(d.sd))
}

type exponentialFloat struct{ rate float64 }

// ExponentialFloat draws from an exponential distribution of the given
// rate, consuming one value, unrounded: mean 1/rate. It is the wait
// between independent events, like the minutes until the next customer
// walks into a shop, so it suits respawn timers and random event delays. Exponential is Floor
// of it. It panics unless rate is finite and > 0.
func ExponentialFloat(rate float64) FloatDist {
	if !finite(rate) || rate <= 0 {
		panic(fmt.Sprintf("lootkit: ExponentialFloat(%v): need a finite rate > 0", rate))
	}
	return exponentialFloat{rate}
}

func (d exponentialFloat) Float(r Source) float64 { return expDraw(r) / d.rate }

func (d exponentialFloat) String() string {
	return fmt.Sprintf("exponentialf(%s)", formatFloat(d.rate))
}

// checkRange panics unless lo and hi are finite and lo <= hi.
func checkRange(name string, lo, hi float64) {
	if !finite(lo) || !finite(hi) || lo > hi {
		panic(fmt.Sprintf("lootkit: %s(%v, %v): need finite lo <= hi", name, lo, hi))
	}
}

type clampFloat struct {
	d      FloatDist
	lo, hi float64
}

// ClampFloat limits d's draws to [lo, hi], consuming what d consumes, like
// a thermostat that cuts the heat at its limit. Every draw past a bound
// lands on it; use Reflect where that pile of draws on a
// bound would matter. It panics on a nil d or a bad range.
func ClampFloat(d FloatDist, lo, hi float64) FloatDist {
	if d == nil {
		panic("lootkit: ClampFloat: nil dist")
	}
	checkRange("ClampFloat", lo, hi)
	return clampFloat{d, lo, hi}
}

func (c clampFloat) Float(r Source) float64 { return math.Min(math.Max(c.d.Float(r), c.lo), c.hi) }

func (c clampFloat) String() string {
	return fmt.Sprintf("clampf(%s, %s, %s)", c.d, formatFloat(c.lo), formatFloat(c.hi))
}

type reflectFloat struct {
	d      FloatDist
	lo, hi float64
}

// Reflect folds d's draws back into [lo, hi] by mirroring them at the
// bounds, the way a ball bounces off a wall: a draw a little past hi lands
// a little below it.
//
//	quality := lootkit.Reflect(lootkit.NormalFloat(62, 15), 0, 100)
//
// With ClampFloat, every quality roll above 100 would read as a perfect
// 100, making the best value far more common than the roll beside it. A draw far out of range folds as often as it needs, with
// arithmetic only, so Reflect consumes exactly what d consumes. Unlike
// ClampFloat it piles no draws on the bounds, which matters for stats whose
// top value is rare. lo == hi always yields lo. It panics on a nil d or a
// bad range.
func Reflect(d FloatDist, lo, hi float64) FloatDist {
	if d == nil {
		panic("lootkit: Reflect: nil dist")
	}
	checkRange("Reflect", lo, hi)
	return reflectFloat{d, lo, hi}
}

func (f reflectFloat) Float(r Source) float64 {
	x := f.d.Float(r)
	w := f.hi - f.lo
	if w == 0 {
		return f.lo
	}
	t := math.Mod(x-f.lo, 2*w)
	if t < 0 {
		t += 2 * w
	}
	if t <= w {
		return f.lo + t
	}
	return f.lo + 2*w - t
}

func (f reflectFloat) String() string {
	return fmt.Sprintf("reflect(%s, %s, %s)", f.d, formatFloat(f.lo), formatFloat(f.hi))
}

type roundDist struct{ d FloatDist }

// Round turns d into an integer Dist, rounding to the nearest int with
// halves away from zero, like a scale that shows whole kilograms:
// Round(NormalFloat(70, 10)) is a weight in kg. It consumes what d consumes and panics on a nil d.
func Round(d FloatDist) Dist {
	if d == nil {
		panic("lootkit: Round: nil dist")
	}
	return roundDist{d}
}

func (d roundDist) Int(r Source) int { return int(math.Round(d.d.Float(r))) }
func (d roundDist) String() string   { return fmt.Sprintf("round(%s)", d.d) }

type floorDist struct{ d FloatDist }

// Floor turns d into an integer Dist, rounding down, the way a person's
// age counts only full years: Floor(ExponentialFloat(0.5)) counts whole
// minutes waited. It consumes what d
// consumes and panics on a nil d.
func Floor(d FloatDist) Dist {
	if d == nil {
		panic("lootkit: Floor: nil dist")
	}
	return floorDist{d}
}

func (d floorDist) Int(r Source) int { return int(math.Floor(d.d.Float(r))) }
func (d floorDist) String() string   { return fmt.Sprintf("floor(%s)", d.d) }
