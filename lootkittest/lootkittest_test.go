package lootkittest_test

import (
	"math"
	"testing"

	"github.com/yyewolf/lootkit"
	"github.com/yyewolf/lootkit/lootkittest"
)

func TestAt(t *testing.T) {
	half := lootkit.Chance(0.5, lootkit.Item(1))
	if got := lootkit.Roll(lootkittest.At(0.49), half); len(got) != 1 {
		t.Errorf("Chance(0.5) at 0.49 dropped %v, want a hit", got)
	}
	if got := lootkit.Roll(lootkittest.At(0.5), half); got != nil {
		t.Errorf("Chance(0.5) at 0.5 dropped %v, want a miss", got)
	}

	src := lootkittest.At(0.25, 0.75)
	u := lootkit.Uniform(0, 99)
	if a, b, c := u.Int(src), u.Int(src), u.Int(src); a != 25 || b != 75 || c != 25 {
		t.Errorf("At(0.25, 0.75) drew %d %d %d, want 25 75 25", a, b, c)
	}
	if got := lootkit.Uniform(54, 1412).Int(lootkittest.At(lootkittest.Top)); got != 1412 {
		t.Errorf("Uniform(54, 1412) at Top = %d, want 1412", got)
	}
}

func TestCounting(t *testing.T) {
	c := lootkittest.Counting(lootkittest.At(0.1))
	lootkit.Roll(c, lootkit.All(lootkit.Chance(0.5, lootkit.Item(1)), lootkit.Amount(2, lootkit.Normal(5, 1))))
	// One value for the chance (a hit), none for the item, two for the
	// normal amount.
	if c.N != 3 {
		t.Errorf("consumed %d values, want 3", c.N)
	}
}

// TestAtPanics: a script needs values, each a float a source can yield.
func TestAtPanics(t *testing.T) {
	for name, fs := range map[string][]float64{
		"no values": nil,
		"negative":  {-0.1},
		"one":       {1},
		"NaN":       {math.NaN()},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("At(%s) did not panic", name)
				}
			}()
			lootkittest.At(fs...)
		}()
	}
}
