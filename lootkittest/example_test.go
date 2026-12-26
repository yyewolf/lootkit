package lootkittest_test

import (
	"fmt"

	"github.com/yyewolf/lootkit"
	"github.com/yyewolf/lootkit/lootkittest"
)

// Loaded dice for a test: a hunt has a 5% chance to find a chest of 10 to
// 20 gold. At scripts both rolls in the order the table consumes them, so
// the test states the case it covers instead of hunting for a seed.
func ExampleAt() {
	hunt := lootkit.Chance(lootkit.Percent(5),
		lootkit.Amount("gold", lootkit.Uniform(10, 20)),
	)

	// The chance roll lands at 0.01, under 5%, and the gold at the top.
	fmt.Println(lootkit.Roll(lootkittest.At(0.01, lootkittest.Top), hunt))
	// Just past the threshold misses, and the gold roll is never read.
	fmt.Println(lootkit.Roll(lootkittest.At(0.0501), hunt))
	// Output:
	// [{gold 20}]
	// []
}

// Counting checks what a table consumes, like keeping a tally of how many
// times the dice were thrown: a chance takes one value, and the gold
// amount one more only when the chance hits.
func ExampleCounting() {
	hunt := lootkit.Chance(lootkit.Percent(5),
		lootkit.Amount("gold", lootkit.Uniform(10, 20)),
	)
	hit := lootkittest.Counting(lootkittest.At(0.01))
	miss := lootkittest.Counting(lootkittest.At(0.5))
	lootkit.Roll(hit, hunt)
	lootkit.Roll(miss, hunt)
	fmt.Println("hit consumed", hit.N, "values, miss consumed", miss.N)
	// Output:
	// hit consumed 2 values, miss consumed 1
}
