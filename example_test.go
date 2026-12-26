package lootkit_test

import (
	"fmt"
	"math/rand/v2"

	"github.com/yyewolf/lootkit"
)

// A chat message has a 1.5% chance to drop a box, and one dropped box in
// twenty is rare.
func Example_chatDrop() {
	drop := lootkit.Chance(lootkit.Percent(1.5), lootkit.OneOf(
		lootkit.Weight(95, lootkit.Item("classic")),
		lootkit.Weight(5, lootkit.Item("rare")),
	))
	fmt.Print(lootkit.Explain(drop))
	// Output:
	// chance 1.5%
	//   one of
	//     95% classic
	//     5% rare
}

// A hunt fails one time in ten and pays only a little XP; otherwise it
// pays Liens, tripled, and maybe a box or two.
func Example_hunt() {
	hunt := lootkit.OneOf(
		lootkit.Weight(10, lootkit.Amount("xp", lootkit.Fixed(50))),
		lootkit.Weight(90, lootkit.All(
			lootkit.Amount("liens", lootkit.Scale(lootkit.Add(lootkit.Uniform(80, 200), 100), 3)),
			lootkit.Chance(lootkit.Percent(25), lootkit.Item("classic")),
			lootkit.Chance(lootkit.Percent(5), lootkit.Item("rare")),
		)),
	)
	fmt.Print(lootkit.Explain(hunt))
	fmt.Println(lootkit.Tally(lootkit.Roll(rand.NewPCG(1, 2), hunt)))
	// Output:
	// one of
	//   10% xp × 50
	//   90% all
	//     liens × scale(add(uniform(80, 200), 100), 3)
	//     chance 25%
	//       classic
	//     chance 5%
	//       rare
	// [{liens 762}]
}

// A chest holds one to three boxes, each a coin flip between two kinds.
func Example_chest() {
	chest := lootkit.Repeat(lootkit.Uniform(1, 3), lootkit.OneOf(
		lootkit.Weight(1, lootkit.Item("classic")),
		lootkit.Weight(1, lootkit.Item("grimm")),
	))
	fmt.Print(lootkit.Explain(chest))
	fmt.Println(lootkit.Tally(lootkit.Roll(rand.NewPCG(1, 2), chest)))
	// Output:
	// repeat uniform(1, 3)
	//   one of
	//     50% classic
	//     50% grimm
	// [{grimm 3}]
}

type card struct {
	id     string
	weight float64
}

func (c card) String() string { return c.id }

// Cards are picked in two steps: a family by its weight, then a member of
// that family by the member's own.
func ExampleOneOfBy() {
	families := [][]card{
		{{"ruby", 3}, {"ruby-summer", 1}},
		{{"weiss", 2}},
	}
	weight := func(c card) float64 { return c.weight }
	pick := lootkit.OneOfBy(families,
		func(f []card) float64 { return f[0].weight },
		func(f []card) lootkit.Entry[card] { return lootkit.OneOfBy(f, weight, lootkit.Item[card]) },
	)
	fmt.Print(lootkit.Explain(pick))
	// Output:
	// one of
	//   60% one of
	//     75% ruby
	//     25% ruby-summer
	//   40% one of
	//     100% weiss
}

type reward struct{ kind string }

func (r reward) String() string { return "reward " + r.kind }

// Map turns one item type into another: here card ids into the game's
// reward type.
func ExampleMapper_To() {
	ids := lootkit.OneOf(
		lootkit.Weight(1, lootkit.Item("ruby")),
		lootkit.Weight(1, lootkit.Item("weiss")),
	)
	rewards := lootkit.Map(ids).To(func(id string) reward { return reward{"card " + id} })
	fmt.Println(lootkit.Roll(rand.NewPCG(1, 2), rewards))
	// Output:
	// [{reward card weiss 1}]
}
