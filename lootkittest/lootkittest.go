// Package lootkittest scripts lootkit rolls for tests, like loaded dice: each
// value a table consumes is chosen by the float it reads as, so a test
// says "the chance roll lands at 0.05" instead of probing for a seed that
// happens to.
//
// A float f picks the same outcome everywhere in lootkit: a Chance(p)
// hits when f < p, a Uniform(lo, hi) draws lo plus floor(f * (hi - lo + 1)),
// and a OneOf lands in the choice covering f of its total weight. Values
// are read in the order entries consume them, as documented on each
// entry.
package lootkittest

import "github.com/yyewolf/lootkit"

// Top is the largest float a lootkit source can yield, a die that always
// shows its highest face. A value at Top reaches the top of every Uniform,
// picks the last weighted choice of every OneOf and misses every Chance
// below 1.
const Top = 1 - 1.0/(1<<53)

type script struct {
	vals []uint64
	i    int
}

func (s *script) Uint64() uint64 {
	v := s.vals[s.i%len(s.vals)]
	s.i++
	return v
}

// At returns a source whose values read as fs, in turn, cycling:
// At(0.01, 0.99) makes a hunt's chance roll hit and its amount roll land
// near the top. Each f must be in [0, 1). A value reads back as floor(f * 2^53) / 2^53, a hair
// below f when f is not a multiple of 2^-53, so place boundary cases just
// past a threshold (0.0151, not 0.015).
func At(fs ...float64) lootkit.Source {
	if len(fs) == 0 {
		panic("lootkittest: At: no values")
	}
	s := &script{vals: make([]uint64, len(fs))}
	for i, f := range fs {
		if !(f >= 0 && f < 1) {
			panic("lootkittest: At: values must be in [0, 1)")
		}
		s.vals[i] = uint64(f*(1<<53)) << 11
	}
	return s
}

// Counter wraps a source and counts the values rolls take from it, like a
// tally of how many times the dice were thrown, for asserting what an
// entry consumes.
type Counter struct {
	Src lootkit.Source
	N   int
}

// Counting wraps r in a Counter starting at zero.
func Counting(r lootkit.Source) *Counter { return &Counter{Src: r} }

func (c *Counter) Uint64() uint64 {
	c.N++
	return c.Src.Uint64()
}
