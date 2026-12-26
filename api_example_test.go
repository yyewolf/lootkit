package lootkit_test

import (
	"fmt"
	"math/rand/v2"
	"strings"

	"github.com/yyewolf/lootkit"
	"github.com/yyewolf/lootkit/lootkittest"
)

// mean draws d n times from a seeded source and returns the average, to
// show where a distribution centers.
func mean(d lootkit.Dist, n int) float64 {
	src := rand.NewPCG(1, 2)
	sum := 0
	for range n {
		sum += d.Int(src)
	}
	return float64(sum) / float64(n)
}

// meanFloat is mean for float distributions.
func meanFloat(d lootkit.FloatDist, n int) float64 {
	src := rand.NewPCG(1, 2)
	sum := 0.0
	for range n {
		sum += d.Float(src)
	}
	return sum / float64(n)
}

// Rolling a table once is one kill, one chest opened, one pull. The same
// seed always replays the same drops.
func ExampleRoll() {
	boss := lootkit.All(
		lootkit.Item("dungeon key"),
		lootkit.Amount("gold", lootkit.Uniform(100, 200)),
	)
	fmt.Println(lootkit.Roll(rand.NewPCG(42, 0), boss))
	fmt.Println(lootkit.Roll(rand.NewPCG(42, 0), boss))
	// Output:
	// [{dungeon key 1} {gold 186}]
	// [{dungeon key 1} {gold 186}]
}

// The dungeon boss always drops its key: Item drops once and consumes no
// randomness.
func ExampleItem() {
	fmt.Println(lootkit.Roll(rand.NewPCG(1, 2), lootkit.Item("dungeon key")))
	// Output:
	// [{dungeon key 1}]
}

// A pile of coins is one drop of several coins, not several drops of one.
func ExampleAmount() {
	pile := lootkit.Amount("copper", lootkit.Uniform(2, 6))
	fmt.Print(lootkit.Explain(pile))
	fmt.Println(lootkit.Roll(lootkittest.At(0), pile))
	fmt.Println(lootkit.Roll(lootkittest.At(lootkittest.Top), pile))
	// Output:
	// copper × uniform(2, 6)
	// [{copper 2}]
	// [{copper 6}]
}

// Nothing is the empty fishing cast, the losing scratch card: a branch
// that drops no loot at all.
func ExampleNothing() {
	cast := lootkit.OneOf(
		lootkit.Weight(70, lootkit.Nothing[string]()),
		lootkit.Weight(30, lootkit.Item("trout")),
	)
	fmt.Println(lootkit.Roll(lootkittest.At(0.5), cast)) // in the first 70%
	fmt.Println(lootkit.Roll(lootkittest.At(0.9), cast)) // in the last 30%
	// Output:
	// []
	// [{trout 1}]
}

// One monster in four carries a potion. The roll hits when its value
// lands below the chance, so 0.1 hits and 0.3 misses.
func ExampleChance() {
	potion := lootkit.Chance(lootkit.Percent(25),
		lootkit.Item("potion"),
	)
	fmt.Print(lootkit.Explain(potion))
	fmt.Println(lootkit.Roll(lootkittest.At(0.1), potion))
	fmt.Println(lootkit.Roll(lootkittest.At(0.3), potion))
	// Output:
	// chance 25%
	//   potion
	// [{potion 1}]
	// []
}

// Percent reads the way a drop rate page writes odds.
func ExamplePercent() {
	fmt.Println(lootkit.Percent(12.5))
	fmt.Print(lootkit.Explain(lootkit.Chance(lootkit.Percent(0.5), lootkit.Item("shiny"))))
	// Output:
	// 0.125
	// chance 0.5%
	//   shiny
}

// Weights are relative, like slices of a prize wheel: 19 and 1 behave
// exactly like 95 and 5.
func ExampleWeight() {
	wheel := lootkit.OneOf(
		lootkit.Weight(19, lootkit.Item("candy")),
		lootkit.Weight(1, lootkit.Item("bike")),
	)
	fmt.Print(lootkit.Explain(wheel))
	// Output:
	// one of
	//   95% candy
	//   5% bike
}

// A gacha pull lands on exactly one star rarity. The value picks the
// choice whose slice of the total weight covers it: below 0.94 is a 3
// star, 0.94 to 0.99 a 4 star, the top 1% a 5 star.
func ExampleOneOf() {
	pull := lootkit.OneOf(
		lootkit.Weight(94, lootkit.Item("3 star")),
		lootkit.Weight(5, lootkit.Item("4 star")),
		lootkit.Weight(1, lootkit.Item("5 star")),
	)
	fmt.Print(lootkit.Explain(pull))
	for _, f := range []float64{0.5, 0.95, 0.995} {
		fmt.Println(f, lootkit.Roll(lootkittest.At(f), pull))
	}
	// Output:
	// one of
	//   94% 3 star
	//   5% 4 star
	//   1% 5 star
	// 0.5 [{3 star 1}]
	// 0.95 [{4 star 1}]
	// 0.995 [{5 star 1}]
}

type card struct {
	name   string
	weight float64
}

func (c card) String() string { return c.name }

// A card set loaded from a file becomes a OneOf with one choice per card,
// each weighted by its own drop weight.
func ExampleOneOfBy() {
	set := []card{
		{"goblin", 6},
		{"knight", 3},
		{"dragon", 1},
	}
	pick := lootkit.OneOfBy(set,
		func(c card) float64 { return c.weight },
		lootkit.Item[card],
	)
	fmt.Print(lootkit.Explain(pick))
	// Output:
	// one of
	//   60% goblin
	//   30% knight
	//   10% dragon
}

// A chest holds everything listed on it: gold for sure, and a gem one
// time in five.
func ExampleAll() {
	chest := lootkit.All(
		lootkit.Amount("gold", lootkit.Uniform(50, 100)),
		lootkit.Chance(lootkit.Percent(20),
			lootkit.Item("gem"),
		),
	)
	fmt.Print(lootkit.Explain(chest))
	// The first value rolls the gold, the second the gem chance.
	fmt.Println(lootkit.Roll(lootkittest.At(0.5, 0.1), chest))
	// Output:
	// all
	//   gold × uniform(50, 100)
	//   chance 20%
	//     gem
	// [{gold 75} {gem 1}]
}

// A booster pack holds five cards, each rolled on its own.
func ExampleRepeat() {
	card := lootkit.OneOf(
		lootkit.Weight(9, lootkit.Item("common")),
		lootkit.Weight(1, lootkit.Item("rare")),
	)
	pack := lootkit.Repeat(lootkit.Fixed(5), card)
	fmt.Print(lootkit.Explain(pack))
	drops := lootkit.Roll(lootkittest.At(0.2, 0.95, 0.4, 0.1, 0.7), pack)
	fmt.Println(drops)
	fmt.Println(lootkit.Tally(drops))
	// Output:
	// repeat 5
	//   one of
	//     90% common
	//     10% rare
	// [{common 1} {rare 1} {common 1} {common 1} {common 1}]
	// [{common 4} {rare 1}]
}

type reward struct {
	kind, id string
}

func (r reward) String() string { return r.kind + ":" + r.id }

// Map swaps prize tickets for prizes: a table written with plain card ids
// rolls the game's own reward values.
func ExampleMap() {
	ids := lootkit.OneOf(
		lootkit.Weight(1, lootkit.Item("goblin")),
		lootkit.Weight(1, lootkit.Item("dragon")),
	)
	rewards := lootkit.Map(ids).To(func(id string) reward {
		return reward{kind: "card", id: id}
	})
	fmt.Print(lootkit.Explain(rewards))
	fmt.Println(lootkit.Roll(lootkittest.At(0.75), rewards))
	// Output:
	// map
	//   one of
	//     50% goblin
	//     50% dragon
	// [{card:dragon 1}]
}

// After a dungeon, Tally counts the pouch: piles of the same item merge,
// in the order they first dropped.
func ExampleTally() {
	pouch := []lootkit.Drop[string]{
		{Item: "gold", N: 3},
		{Item: "gem", N: 1},
		{Item: "gold", N: 5},
	}
	fmt.Println(lootkit.Tally(pouch))
	// Output:
	// [{gold 8} {gem 1}]
}

// Count answers one question about a pouch: how much gold in all.
func ExampleCount() {
	pouch := []lootkit.Drop[string]{
		{Item: "gold", N: 3},
		{Item: "gem", N: 1},
		{Item: "gold", N: 5},
	}
	fmt.Println(lootkit.Count(pouch, "gold"), "gold")
	// Output:
	// 8 gold
}

// Explain prints the drop rate page of a table: one line per entry, two
// spaces per level, each branch with its local odds. Commit it as a golden
// file and a change to the odds shows up in review.
func ExampleExplain() {
	raid := lootkit.All(
		lootkit.Amount("gold", lootkit.Scale(lootkit.Uniform(100, 200), 1.5)),
		lootkit.OneOf(
			lootkit.Weight(3, lootkit.Item("helmet")),
			lootkit.Weight(1, lootkit.Item("legendary sword")),
		),
		lootkit.Repeat(lootkit.Clamp(lootkit.Exponential(0.7), 0, 3),
			lootkit.Item("raid token"),
		),
	)
	fmt.Print(lootkit.Explain(raid))
	// Output:
	// all
	//   gold × scale(uniform(100, 200), 1.5)
	//   one of
	//     75% helmet
	//     25% legendary sword
	//   repeat clamp(exponential(0.7), 0, 3)
	//     raid token
}

// season is a custom entry: it drops its item only while the event runs.
type season struct {
	open bool
	item string
}

func (s season) Roll(_ lootkit.Source, out []lootkit.Drop[string]) []lootkit.Drop[string] {
	if s.open {
		out = append(out, lootkit.Drop[string]{Item: s.item, N: 1})
	}
	return out
}

func (s season) String() string { return "during the event: " + s.item }

// Any type with a Roll method is an entry, so game specific rules nest
// with the built in ones. Its String method names it in Explain.
func ExampleEntry() {
	chest := lootkit.All[string](
		lootkit.Item("gold"),
		season{open: true, item: "pumpkin"},
	)
	fmt.Print(lootkit.Explain(chest))
	fmt.Println(lootkit.Roll(rand.NewPCG(1, 2), chest))
	// Output:
	// all
	//   gold
	//   during the event: pumpkin
	// [{gold 1} {pumpkin 1}]
}

// A quest board prints its reward: always 3 gems.
func ExampleFixed() {
	quest := lootkit.Amount("gem", lootkit.Fixed(3))
	fmt.Println(lootkit.Roll(rand.NewPCG(1, 2), quest))
	// Output:
	// [{gem 3}]
}

// Uniform(1, 6) is a six sided die. A value of 0 shows the lowest face,
// Top the highest, and every face in between is equally likely.
func ExampleUniform() {
	d6 := lootkit.Uniform(1, 6)
	fmt.Println(d6)
	fmt.Println(d6.Int(lootkittest.At(0)), d6.Int(lootkittest.At(0.5)), d6.Int(lootkittest.At(lootkittest.Top)))
	fmt.Printf("average of 100000 throws: %.2f\n", mean(d6, 100_000))
	// Output:
	// uniform(1, 6)
	// 1 4 6
	// average of 100000 throws: 3.50
}

// A sword whose damage is usually close to 100: a bell curve with a
// standard deviation of 10, so about two hits in three deal 90 to 110.
func ExampleNormal() {
	damage := lootkit.Normal(100, 10)
	fmt.Println(damage)
	fmt.Printf("average of 100000 hits: %.1f\n", mean(damage, 100_000))
	// Output:
	// normal(100, 10)
	// average of 100000 hits: 100.0
}

// Bonus items: usually none, now and then one, rarely a handful. A rate
// of ln 2 is a fair coin, counting heads before the first tails.
func ExampleExponential() {
	bonus := lootkit.Exponential(0.693)
	src := rand.NewPCG(1, 2)
	counts := make([]int, 5)
	for range 10_000 {
		if n := bonus.Int(src); n < len(counts) {
			counts[n]++
		}
	}
	fmt.Println(bonus)
	fmt.Println("0 to 4 bonus items, per 10000 rolls:", counts)
	// Output:
	// exponential(0.693)
	// 0 to 4 bonus items, per 10000 rolls: [5001 2483 1224 654 330]
}

// A hand never holds more than 7 cards, however generous the deal.
func ExampleClamp() {
	hand := lootkit.Clamp(lootkit.Normal(5, 2), 1, 7)
	fmt.Println(hand)
	fmt.Println(hand.Int(lootkittest.At(0.999, 0)))
	// Output:
	// clamp(normal(5, 2), 1, 7)
	// 7
}

// Hard mode pays half again. Scale truncates, since a count of coins is
// whole: 15 times 1.5 is 22.5, which pays 22.
func ExampleScale() {
	hard := lootkit.Scale(lootkit.Uniform(10, 20), 1.5)
	fmt.Println(hard)
	fmt.Println(hard.Int(lootkittest.At(0.5)))
	// Output:
	// scale(uniform(10, 20), 1.5)
	// 22
}

// A 1d6+3 damage roll draws 4 to 9.
func ExampleAdd() {
	damage := lootkit.Add(lootkit.Uniform(1, 6), 3)
	fmt.Println(damage)
	fmt.Println(damage.Int(lootkittest.At(0)), damage.Int(lootkittest.At(lootkittest.Top)))
	// Output:
	// add(uniform(1, 6), 3)
	// 4 9
}

// A damage roll within 10% of the base, anywhere on the dial.
func ExampleUniformFloat() {
	spread := lootkit.UniformFloat(0.9, 1.1)
	fmt.Println(spread)
	fmt.Printf("%.2f %.2f\n", spread.Float(lootkittest.At(0)), spread.Float(lootkittest.At(0.5)))
	// Output:
	// uniformf(0.9, 1.1)
	// 0.90 1.00
}

// A monster's exact speed, centered on 5 metres a second.
func ExampleNormalFloat() {
	speed := lootkit.NormalFloat(5, 0.5)
	fmt.Println(speed)
	fmt.Printf("average of 100000 monsters: %.2f m/s\n", meanFloat(speed, 100_000))
	// Output:
	// normalf(5, 0.5)
	// average of 100000 monsters: 5.00 m/s
}

// The wait until a rare monster next spawns, averaging 1/rate minutes.
func ExampleExponentialFloat() {
	wait := lootkit.ExponentialFloat(0.25)
	fmt.Println(wait)
	fmt.Printf("average wait over 100000 spawns: %.1f minutes\n", meanFloat(wait, 100_000))
	// Output:
	// exponentialf(0.25)
	// average wait over 100000 spawns: 4.0 minutes
}

// A thermostat cuts the heat at its limit: every draw past a bound lands
// exactly on it.
func ExampleClampFloat() {
	heat := lootkit.ClampFloat(lootkit.NormalFloat(20, 5), 15, 25)
	fmt.Println(heat)
	fmt.Println(heat.Float(lootkittest.At(0.9999, 0)))
	// Output:
	// clampf(normalf(20, 5), 15, 25)
	// 25
}

// A card's hidden quality is a bell curve in [0, 100]. Clamping would turn
// every roll above 100 into a perfect 100, so perfect cards would be far
// more common than 99s. Reflect bounces those rolls back below the top
// instead, the way a ball bounces off a wall.
func ExampleReflect() {
	roll := lootkit.NormalFloat(62, 15)
	clamped := lootkit.ClampFloat(roll, 0, 100)
	reflected := lootkit.Reflect(roll, 0, 100)
	fmt.Println(reflected)

	perfect := func(d lootkit.FloatDist) int {
		src := rand.NewPCG(1, 2)
		n := 0
		for range 100_000 {
			if d.Float(src) == 100 {
				n++
			}
		}
		return n
	}
	fmt.Println("perfect 100s when clamped:  ", perfect(clamped))
	fmt.Println("perfect 100s when reflected:", perfect(reflected))
	// Output:
	// reflect(normalf(62, 15), 0, 100)
	// perfect 100s when clamped:   554
	// perfect 100s when reflected: 0
}

// A scale that shows whole kilograms.
func ExampleRound() {
	weight := lootkit.Round(lootkit.NormalFloat(70, 10))
	fmt.Println(weight)
	fmt.Printf("average of 100000 people: %.1f kg\n", mean(weight, 100_000))
	// Output:
	// round(normalf(70, 10))
	// average of 100000 people: 70.0 kg
}

// Age counts only full years; Floor counts whole minutes waited.
func ExampleFloor() {
	minutes := lootkit.Floor(lootkit.ExponentialFloat(0.5))
	fmt.Println(minutes)
	fmt.Printf("average of 100000 waits: %.2f whole minutes\n", mean(minutes, 100_000))
	// Output:
	// floor(exponentialf(0.5))
	// average of 100000 waits: 1.54 whole minutes
}

// One deck, several dealers taking turns: Locked shares a source between
// goroutines. A seeded Locked source still replays a single goroutine's
// rolls exactly.
func ExampleLocked() {
	a := lootkit.Locked(rand.NewPCG(9, 9))
	b := rand.NewPCG(9, 9)
	d20 := lootkit.Uniform(1, 20)
	var sa, sb []string
	for range 5 {
		sa = append(sa, fmt.Sprint(d20.Int(a)))
		sb = append(sb, fmt.Sprint(d20.Int(b)))
	}
	fmt.Println(strings.Join(sa, " "))
	fmt.Println(strings.Join(sb, " "))
	// Output:
	// 18 16 15 5 5
	// 18 16 15 5 5
}
