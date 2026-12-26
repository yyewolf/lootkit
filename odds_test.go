package lootkit

import (
	"math"
	"math/rand/v2"
	"reflect"
	"sync"
	"testing"
)

const trials = 1_000_000

func TestChanceRate(t *testing.T) {
	r, hits := pcg(), 0
	e := Chance(0.125, Item("a"))
	for range trials {
		hits += len(Roll(r, e))
	}
	if got := float64(hits) / trials; math.Abs(got-0.125) > 0.003 {
		t.Errorf("hit rate %v, want 0.125 ± 0.003", got)
	}
}

func TestOneOfShares(t *testing.T) {
	r, rare := pcg(), 0
	e := OneOf(Weight(95, Item("classic")), Weight(5, Item("rare")))
	for range trials {
		if Roll(r, e)[0].Item == "rare" {
			rare++
		}
	}
	if got := float64(rare) / trials; math.Abs(got-0.05) > 0.003 {
		t.Errorf("rare share %v, want 0.05 ± 0.003", got)
	}
}

// TestDistMeans checks each distribution against its documented mean; a
// truncating Normal would sit half a unit low and fail.
func TestDistMeans(t *testing.T) {
	cases := []struct {
		d         Dist
		mean, tol float64
	}{
		{Uniform(1, 3), 2, 0.01},
		{Normal(840, 50), 840, 0.2},
		{Exponential(0.1), 1 / (math.Exp(0.1) - 1), 0.05},
	}
	for _, c := range cases {
		r, sum := pcg(), 0
		for range trials {
			sum += c.d.Int(r)
		}
		if got := float64(sum) / trials; math.Abs(got-c.mean) > c.tol {
			t.Errorf("%s mean %v, want %v ± %v", c.d, got, c.mean, c.tol)
		}
	}
}

// TestConcurrentRoll rolls one table from many goroutines, each with its
// own source: no data race, and each matches a sequential roll.
func TestConcurrentRoll(t *testing.T) {
	table := streamTable()
	rolls := func(seed uint64) [][]Drop[string] {
		r := rand.NewPCG(seed, 0)
		out := make([][]Drop[string], 1000)
		for i := range out {
			out[i] = Roll(r, table)
		}
		return out
	}
	got := make([][][]Drop[string], 8)
	var wg sync.WaitGroup
	for g := range got {
		wg.Go(func() { got[g] = rolls(uint64(g)) })
	}
	wg.Wait()
	for g := range got {
		if !reflect.DeepEqual(got[g], rolls(uint64(g))) {
			t.Errorf("goroutine %d differs from a sequential roll", g)
		}
	}
}
