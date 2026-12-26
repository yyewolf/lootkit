package lootkit

import "math/rand/v2"

// countingSource counts the values a roll consumes, so tests can pin
// each entry's documented consumption.
type countingSource struct {
	Src Source
	N   int
}

func (c *countingSource) Uint64() uint64 {
	c.N++
	return c.Src.Uint64()
}

// fixedSource replays chosen values in a loop, so tests can hit exact
// boundaries such as 0 and the largest uint64.
type fixedSource struct {
	vals []uint64
	i    int
}

func fixed(vals ...uint64) *fixedSource { return &fixedSource{vals: vals} }

func (f *fixedSource) Uint64() uint64 {
	v := f.vals[f.i%len(f.vals)]
	f.i++
	return v
}

// pcg is the seeded source every deterministic test rolls from.
func pcg() Source { return rand.NewPCG(1, 2) }

// counted wraps pcg in a countingSource.
func counted() *countingSource { return &countingSource{Src: pcg()} }
