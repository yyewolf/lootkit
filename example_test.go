package lootkit_test

import (
	"fmt"
	"math/rand/v2"
	"sync"

	"github.com/yyewolf/lootkit"
)

// A slain goblin always drops 2 to 6 copper coins, and one goblin in ten
// also carries a rusty dagger. The table reads like the loot it describes,
// Explain prints it as the odds a game would publish, and a seeded source
// replays the same kills every run.
func Example() {
	goblin := lootkit.All(
		lootkit.Amount("copper", lootkit.Uniform(2, 6)),
		lootkit.Chance(lootkit.Percent(10),
			lootkit.Item("rusty dagger"),
		),
	)
	fmt.Print(lootkit.Explain(goblin))

	src := rand.NewPCG(1, 2)
	var bag []lootkit.Drop[string]
	for range 20 {
		bag = append(bag, lootkit.Roll(src, goblin)...)
	}
	fmt.Println("after 20 goblins:", lootkit.Tally(bag))
	// Output:
	// all
	//   copper × uniform(2, 6)
	//   chance 10%
	//     rusty dagger
	// after 20 goblins: [{copper 80} {rusty dagger 3}]
}

// A gacha banner: each pull lands on one star rarity, and a ten pull is
// ten independent pulls. Repeat rolls the pull ten times and Tally counts
// what came out, like the summary screen after the animation.
func Example_gacha() {
	pull := lootkit.OneOf(
		lootkit.Weight(94, lootkit.Item("3 star")),
		lootkit.Weight(5, lootkit.Item("4 star")),
		lootkit.Weight(1, lootkit.Item("5 star")),
	)
	tenPull := lootkit.Repeat(lootkit.Fixed(10), pull)
	fmt.Print(lootkit.Explain(tenPull))

	src := rand.NewPCG(7, 7)
	fmt.Println(lootkit.Tally(lootkit.Roll(src, tenPull)))
	// Output:
	// repeat 10
	//   one of
	//     94% 3 star
	//     5% 4 star
	//     1% 5 star
	// [{4 star 1} {3 star 9}]
}

// A treasure chest always holds gold, sometimes a gem, and zero to two
// potions, each a coin flip between healing and mana. Nesting the entries
// nests the code the same way.
func Example_treasureChest() {
	chest := lootkit.All(
		lootkit.Amount("gold", lootkit.Uniform(50, 100)),
		lootkit.Chance(lootkit.Percent(20),
			lootkit.Item("gem"),
		),
		lootkit.Repeat(lootkit.Uniform(0, 2),
			lootkit.OneOf(
				lootkit.Weight(1, lootkit.Item("healing potion")),
				lootkit.Weight(1, lootkit.Item("mana potion")),
			),
		),
	)
	fmt.Print(lootkit.Explain(chest))
	fmt.Println(lootkit.Roll(rand.NewPCG(3, 4), chest))
	// Output:
	// all
	//   gold × uniform(50, 100)
	//   chance 20%
	//     gem
	//   repeat uniform(0, 2)
	//     one of
	//       50% healing potion
	//       50% mana potion
	// [{gold 94} {mana potion 1}]
}

// A fishing cast usually catches nothing; when it does catch, a trout is
// common and a golden carp is rare. Nothing fills the empty branch so the
// weights read as the odds of every cast.
func Example_fishing() {
	cast := lootkit.OneOf(
		lootkit.Weight(70, lootkit.Nothing[string]()),
		lootkit.Weight(29, lootkit.Item("trout")),
		lootkit.Weight(1, lootkit.Item("golden carp")),
	)
	fmt.Print(lootkit.Explain(cast))

	src := rand.NewPCG(5, 5)
	var caught []lootkit.Drop[string]
	for range 100 {
		caught = append(caught, lootkit.Roll(src, cast)...)
	}
	fmt.Println("100 casts:", lootkit.Tally(caught))
	// Output:
	// one of
	//   70% nothing
	//   29% trout
	//   1% golden carp
	// 100 casts: [{trout 31}]
}

// A web server answers many players at once. Locked lets every handler
// roll one shared source. Each roll of this table consumes exactly one
// value, so 1000 rolls spread over four goroutines read the same 1000
// values as one goroutine would, in some order, and find the same number
// of hits however the goroutines interleave.
func Example_sharedSource() {
	src := lootkit.Locked(rand.NewPCG(1, 2))
	drop := lootkit.Chance(lootkit.Percent(50), lootkit.Item("box"))

	var (
		mu   sync.Mutex
		wg   sync.WaitGroup
		hits int
	)
	for range 4 {
		wg.Go(func() {
			for range 250 {
				n := lootkit.Count(lootkit.Roll(src, drop), "box")
				mu.Lock()
				hits += n
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	fmt.Println(hits, "boxes from 1000 rolls")
	// Output:
	// 487 boxes from 1000 rolls
}
