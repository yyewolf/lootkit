# lootkit design

Module `github.com/yyewolf/lootkit`, package `lootkit`, Go 1.27, no dependencies outside the standard library.

## Goal

A generic Go library for declaring loot: what can drop, how likely, how many. A table is a value built once from small composable entries, rolled against a caller supplied random source, and explained as text so its odds can be pinned in tests and printed in docs.

It must cover every loot site in rwbyadv3 today without game specific code (see "Coverage"), so `pkg/loottables` and the hand rolled draws can move onto it.

## Non goals

- Game concepts: inventories, caps, daily limits, persistence. Callers apply those to the drops.
- Dice that are not loot (a card's IV or rarity roll). `Dist` can serve them, but the library does not model them.
- Draws without replacement and per roll "drop once" state. No current site needs them once chances exist (the daily table becomes a plain chance). Revisit when a real case shows up, for example distinct cards in a pack.
- Exact expected value computation. `Explain` gives the local odds at every node, which is what goldens and docs need.

## Concepts

```go
// Source is the randomness a roll consumes. *math/rand/v2.Rand,
// *math/rand.Rand, rand.PCG and rand.ChaCha8 all satisfy it.
type Source interface{ Uint64() uint64 }

// Drop is one result: an item and how many of it.
type Drop[T any] struct {
	Item T
	N    int
}

// Entry is anything that rolls to zero or more drops. Roll appends to
// out and returns it.
type Entry[T any] interface {
	Roll(r Source, out []Drop[T]) []Drop[T]
}

// Roll rolls e once and returns its drops.
func Roll[T any](r Source, e Entry[T]) []Drop[T]
```

`T` is whatever the caller calls an item: a kind enum (`"liens"`, `"box/rare"`), a struct, a `*Card`. Amounts live on `Drop.N`, never on `T`, so no interface is forced on items (the `Amountable` shim goes away).

`Entry` is open: callers may write their own. Built in entries also implement an unexported explain method; a custom entry shows in `Explain` through `fmt.Stringer` if it has one, else as its type name.

## Entries

| Constructor | Rolls to | Consumes |
|---|---|---|
| `Item(v T)` | `{v, 1}` | nothing |
| `Amount(v T, n Dist)` | `{v, n}`; nothing if n <= 0 | what `n` consumes |
| `Nothing[T]()` | no drops | nothing |
| `Chance(p float64, e Entry[T])` | `e` with probability p, else nothing | one value, then `e` on a hit |
| `OneOf(cs ...Choice[T])` | exactly one choice, picked by weight | one value, then the picked choice |
| `Weight(w float64, e Entry[T]) Choice[T]` | a choice for `OneOf` | |
| `OneOfBy(items []E, weight func(E) float64, entry func(E) Entry[T])` | `OneOf` built from data | same as `OneOf` |
| `All(es ...Entry[T])` | every entry, in order | each entry in order |
| `Repeat(n Dist, e Entry[T])` | `e` rolled n times | `n`, then each roll of `e` |

`OneOfBy` is a function, not a method: it introduces a type parameter `E` that a method on an entry type cannot. It snapshots weights at construction. Callers building from a map sort first; the library never iterates a map.

Composition covers the rest:

- Guaranteed plus random: `All(Item(dust), Chance(0.175, Item(dust)))`.
- An outcome that replaces everything else (a failed hunt): `OneOf(Weight(10, failure), Weight(90, success))`.
- Conditions on caller context (every tenth level): the caller builds the table per roll with an `if`. Tables are cheap values, so this stays plain Go rather than a `When` entry.
- Nested chances (a drop, then rare or classic): `Chance(0.015, OneOf(Weight(95, Item(classic)), Weight(5, Item(rare))))`.

`Chance` takes a fraction. `Percent(p float64) float64` returns p / 100 for tables written the way game designers state odds: `Chance(Percent(12.5), e)`. It is a plain conversion, not a second entry, so `Explain` prints the same either way.

Constructors panic on programmer errors, like `regexp.MustCompile`: p outside [0, 1], a negative, NaN or infinite weight, a nil entry or dist, `Uniform` with lo > hi, a negative `sd`, a `rate` <= 0. A `Repeat` whose count draws <= 0 rolls nothing. A `OneOf` whose weights are all zero rolls nothing and still consumes its value, so a tuned down table does not shift the stream of the entries after it.

Entries are immutable after construction and safe to roll from many goroutines, each with its own `Source`.

## Distributions

```go
// Dist draws an int for an amount or a repeat count.
type Dist interface {
	Int(r Source) int
	String() string // used by Explain
}
```

| Constructor | Draws | Consumes |
|---|---|---|
| `Fixed(n)` | n | nothing |
| `Uniform(lo, hi)` | lo..hi inclusive | one value |
| `Normal(mean, sd float64)` | `mean + sd*z`, rounded to nearest | two values |
| `Exponential(rate float64)` | `z / rate`, rounded down | one value |
| `Clamp(d, lo, hi)` | d clamped to [lo, hi] | what d consumes |
| `Scale(d, f float64)` | `int(float64(d) * f)` | what d consumes |
| `Add(d, k int)` | d + k | what d consumes |

`Scale` and `Add` exist because amounts scale with game context: a room's difficulty, a hunt's multiplier, a card's level bonus.

Rounding, stated in each constructor's doc comment:

- `Normal` rounds to the nearest int, halves away from zero (`math.Round`). Draws then center on `mean`: `Normal(840, 50)` averages 840. Truncating toward zero would pull every draw half a unit toward 0 and make negative and positive draws round differently.
- `Exponential` rounds down. That makes it the geometric distribution, the discrete form of the exponential: most draws are 0, and the chance of each next value falls by the same factor. Each draw is k with probability `(1 - q) q^k`, `q = e^-rate`, and the mean is `1 / (e^rate - 1)`, about `1/rate - 0.5` for small rates; the doc comment gives both.
- `Scale` truncates toward zero, like the `int(float64(n) * f)` the game writes today. Amounts are counts, so a scaled 1.75 pays 1, never 2.
- `Clamp` applies after the inner rounding, so `Clamp(Normal(...), lo, hi)` never leaves [lo, hi].

## Determinism

Rolls are a pure function of the table and the source's stream. That is the property the game's goldens and seeded dungeon rooms depend on, so the library defines exactly how it uses the stream instead of delegating to `math/rand`, whose derived methods (`IntN`, `NormFloat64`) differ between v1 and v2 and may change.

- A value is one `Uint64` call.
- `float(u)` is `float64(u>>11) / (1 << 53)`, in [0, 1).
- `Chance(p)` hits when `float(u) < p`.
- `OneOf` takes `x = float(u) * total` and picks the first choice whose cumulative weight exceeds x. Zero weight choices are never picked.
- `Uniform(lo, hi)` is `lo + int(float(u) * float64(hi-lo+1))`. For a range of n values the bias is under n/2^53, which buys a fixed one value cost and no rejection loop.
- `Normal` is Box Muller over two values u1, u2: `z = sqrt(-2 ln(1 - float(u1))) * cos(2π float(u2))`. `1 - float` is in (0, 1], so the log is finite. The sine half is discarded, not cached, so entries keep no state.
- `Exponential` is `-ln(1 - float(u))`.

Every entry and distribution consumes a fixed number of values for a given outcome (the tables above), so callers can reason about what a change shifts.

Stability promise: from v1.0.0, a given table and stream produce the same drops in every v1 release. Any change to consumption is a major version. A golden test in the repo pins a seeded stream through every entry and distribution to enforce it. Before v1, consumption may still change, called out in release notes.

## Results

```go
// Tally sums N per item, in first seen order.
func Tally[T comparable](drops []Drop[T]) []Drop[T]

// Count returns the total N of one item.
func Count[T comparable](drops []Drop[T], item T) int
```

Both are functions because they need `T comparable` and `Drop[T]` is `T any`; a generic method cannot tighten its receiver's constraint. Tally keeps the order items first dropped in, which stays deterministic, unlike a map.

## Explain

```go
// Explain renders a table as an indented tree with the local odds of
// every branch: a chance's p, each choice's share of its OneOf, each
// amount's distribution.
func Explain[T any](e Entry[T]) string
```

```
chance 1.5%
  one of
    95% classic
    5% rare
```

An amount prints as `liens × uniform(1, 3)`, a group as `all` or `repeat uniform(1, 3)` over its children, a mapped entry as `map` over its inner entry.

Items print with `%v` (or `fmt.Stringer`). The format is part of the API from v1, so callers can commit it as a golden. Percentages print with up to four significant digits.

## Go 1.27 generic methods

Generic methods are not part of the core API: entry constructors and the result helpers are functions, which keep call sites short (`lootkit.Item(x)`) and work for interfaces, where Go 1.27 still allows no generic methods. One fits naturally and is in scope:

```go
// Map turns an entry's drops into another item type, for example card
// ids into the game's drop struct.
func (m Mapper[T]) To[U any](f func(T) U) Entry[U]
```

called as `lootkit.Map(e).To(f)`, which reads better than `lootkit.Map[T, U](e, f)` with explicit type arguments. If that indirection reads worse in practice, it becomes a plain function before v1.

## Coverage

Each rwbyadv3 site written with the library, to show the API is enough:

- Chat drops (`internal/drops`): `Chance(0.015, OneOf(Weight(95, Item(classic)), Weight(5, Item(rare))))`.
- Daily reward: `Chance(p, Amount(liens, Clamp(Normal(120*day, 50), 100, 1500)))`, p chosen to keep today's 89%. Amounts move up half a Lien on average, since today's code truncates.
- Level up, per level gained n: `All(Chance(0.125, Amount(box, Uniform(1, isqrt(level)))), Chance(0.065, Amount(rare, Uniform(1, isqrt(level)))), Amount(liens, Uniform(54, 206+6*(n+1))))`, plus an `if` that appends the every tenth level dust and backpack entries and the every twenty fifth level card box.
- Missions: hunts are `OneOf(Weight(10, failure), Weight(90, success))`; success is `All(Amount(liens, Scale(Add(Uniform(80, 200), 10*min(level, 100)), 3)), Chance(0.25, Item(classic)), Chance(0.05, Item(rare)))`. The backpack cap stays in the caller.
- Card boxes (`lootbox.Pick`): `OneOfBy(families, familyWeight, func(f) Entry { return OneOfBy(f.members, memberWeight, Item) })`.
- Dungeon rooms: per marker, `Amount(liens, Scale(Uniform(30, 120), scale))`; the chest is `Repeat(Uniform(1, 3), OneOf(Weight(1, Item(classic)), Weight(1, Item(grimm))))`; an offer is `OneOf(Weight(1, Amount(liens, Uniform(100, 450))), Weight(1, Amount(classic, Uniform(1, 3))))`.

Migration is rwbyadv3 work, not this repo's, and gets its own plan. Moving a site changes which values its stream yields, so each move is a reviewed rulebook golden diff, and dungeon loot moves behind a new floor version so active runs keep their rooms. `internal/dice` exposes its source as a `lootkit.Source`.

## Repository

```
lootkit/
  go.mod            module github.com/yyewolf/lootkit, go 1.27
  source.go         Source, float, the stream rules
  dist.go           Dist and its constructors
  entry.go          Entry, Drop, Roll, Item, Amount, Nothing
  choice.go         Chance, OneOf, Weight, OneOfBy
  group.go          All, Repeat
  mapper.go         Map
  result.go         Tally, Count
  explain.go        Explain
  *_test.go
  example_test.go   the coverage cases as runnable examples
  testdata/stream.golden
  README.md
  LICENSE           BSD 3-Clause, added with this spec
  .github/workflows/ci.yaml   go vet, go test -race, staticcheck
```

## Testing

- Unit tests per entry and distribution, including the panics.
- The stream golden: a seeded `rand.PCG` rolled through a table using every entry and distribution, with output and the count of `Uint64` calls pinned. `-update` rewrites it; a diff there is a breaking change.
- Consumption tests: a counting `Source` asserts every entry uses exactly the values its row in the tables says.
- Odds tests: seeded rolls over 10^6 trials, every observed rate within a fixed tolerance of the declared one, and every distribution's sample mean within tolerance of its documented mean (which catches a rounding regression). The seed makes them deterministic, not flaky.
- A fuzz test building random tables from bytes: no panics past construction, `Explain` never fails.
- Examples double as the README's snippets.


