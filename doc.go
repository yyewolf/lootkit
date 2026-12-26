// Package lootkit builds loot tables: what can drop, how likely, and how
// many.
//
// A table is an ordinary Go value. You build it once from small entries,
// roll it against a random source you own, and print its odds as text for
// tests, docs and players. The same table and the same stream always give
// the same drops.
//
// # A first table
//
// A slain goblin always drops 2 to 6 copper coins, and one goblin in ten
// also carries a rusty dagger. Written as a table, the code is laid out
// like the loot it describes:
//
//	goblin := lootkit.All(
//		lootkit.Amount("copper", lootkit.Uniform(2, 6)),
//		lootkit.Chance(lootkit.Percent(10),
//			lootkit.Item("rusty dagger"),
//		),
//	)
//
//	src := rand.NewPCG(seed, 0)        // any math/rand/v2 source
//	drops := lootkit.Roll(src, goblin) // for example [{copper 4}]
//
// [Explain] prints the same table as an indented tree, one line per entry,
// with the local odds of every branch:
//
//	all
//	  copper × uniform(2, 6)
//	  chance 10%
//	    rusty dagger
//
// # Entries
//
// An [Entry] rolls to zero or more [Drop] values, an item and a count.
// Entries nest, so a whole loot system is one value:
//
//	Item(v)                   v, once               a key that always drops
//	Amount(v, n)              v, n at once          a pile of 2 to 6 coins
//	Nothing[T]()              nothing               an empty fishing cast
//	Chance(p, e)              e, with chance p      a 10% rare drop
//	OneOf(Weight(w, e), ...)  one choice by weight  a gacha pull's star rarity
//	OneOfBy(items, w, e)      OneOf over a slice    a card from a card pool
//	All(e, ...)               every entry           a chest's full contents
//	Repeat(n, e)              e, n times            a booster pack of 5 cards
//	Map(e).To(f)              e's items, converted  card ids into game structs
//
// Any type with a Roll(r Source, out []Drop[T]) []Drop[T] method is an
// entry too, so custom entries nest with the built in ones. [Tally] sums
// the drops per item and [Count] totals one item.
//
// # Distributions
//
// Counts and amounts come from a [Dist], which draws an int. Each has a
// familiar counterpart:
//
//	Fixed(3)             always 3             a quest that pays 3 gems
//	Uniform(1, 6)        1 to 6, all equal    a six sided die
//	Normal(50, 15)       a bell around 50     the height of a crowd
//	Exponential(0.5)     small, rarely large  flipping until tails comes up
//	Clamp(d, lo, hi)     d kept in [lo, hi]   a hand never holds more than 7
//	Scale(d, 1.5)        d times 1.5          a hard mode reward bonus
//	Add(d, 3)            d plus 3             a 1d6+3 damage roll
//
// # Float stats
//
// A [FloatDist] draws a float64, for stats a game stores as floats such as
// a monster's speed or a card's hidden quality. [UniformFloat],
// [NormalFloat] and [ExponentialFloat] draw them; [ClampFloat] and
// [Reflect] keep them in range; [Round] and [Floor] turn one into a [Dist].
// Reflect mirrors out of range draws back inside instead of piling them
// on the bound, the way a ball bounces off a wall instead of sticking to
// it:
//
//	quality := lootkit.Reflect(lootkit.NormalFloat(50, 15), 0, 100)
//	q := quality.Float(src) // in [0, 100], no pile of exact 100s
//
// # Sources and determinism
//
// A [Source] is anything with a Uint64() uint64 method: rand.PCG,
// rand.ChaCha8 and both math/rand Rand types qualify. lootkit derives every
// number from Uint64 itself, never through math/rand's helpers, and every
// entry and distribution consumes a fixed, documented number of values. A
// roll is therefore a pure function of the table and the stream, like a
// board game replayed from a written list of dice results.
//
// Fixed consumption also means tuning is local: setting a weight to zero
// does not shift the stream for the entries after it, so a seeded replay
// still lines up.
//
// Normal and Exponential call math.Log and math.Cos, whose last bits Go
// does not pin across releases or architectures. Tables using them are
// reproducible on one platform and toolchain.
//
// # Concurrency
//
// Built in entries and distributions are immutable after construction and
// safe to roll from many goroutines at once. A Source usually is not: [Locked] wraps one in a
// mutex, so a server builds one shared source where it starts and hands it
// to every handler that rolls, like one deck dealt by several dealers in
// turn.
//
// # Testing
//
// Package [github.com/yyewolf/lootkit/lootkittest] scripts rolls. Its At
// source yields chosen floats in order, so a test reads "the chance roll
// lands at 0.05, the pick at 0.9" instead of searching for a seed that
// happens to do that, the way a teacher would use loaded dice to show
// every outcome of a game.
//
// # Stability
//
// From v1.0.0, a given table and stream produce the same drops in every v1
// release; testdata/stream.golden pins this, and any change to it is a
// major version. Every release so far has kept that stream unchanged.
package lootkit
