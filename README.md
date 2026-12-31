<h1 align="center">lootkit</h1>

<p align="center">
  <b>Declarative, deterministic loot tables for Go.</b><br>
  Say what can drop, how likely and how many. Roll it, replay it, print its odds.
</p>

<p align="center">
  <a href="https://pkg.go.dev/github.com/yyewolf/lootkit"><img src="https://pkg.go.dev/badge/github.com/yyewolf/lootkit.svg" alt="Go Reference"></a>
  <a href="https://github.com/yyewolf/lootkit/actions/workflows/ci.yaml"><img src="https://github.com/yyewolf/lootkit/actions/workflows/ci.yaml/badge.svg?branch=main" alt="CI"></a>
  <a href="https://github.com/yyewolf/lootkit/actions/workflows/ci.yaml"><img src="https://img.shields.io/endpoint?url=https%3A%2F%2Fraw.githubusercontent.com%2Fyyewolf%2Flootkit%2Fbadges%2Fcoverage.json" alt="Coverage"></a>
  <a href="https://github.com/yyewolf/lootkit/tags"><img src="https://img.shields.io/github/v/tag/yyewolf/lootkit?sort=semver&label=version" alt="Version"></a>
  <img src="https://img.shields.io/github/go-mod/go-version/yyewolf/lootkit" alt="Go version">
  <img src="https://img.shields.io/badge/dependencies-none-brightgreen" alt="No dependencies">
  <a href="LICENSE"><img src="https://img.shields.io/github/license/yyewolf/lootkit" alt="License"></a>
</p>

```go
goblin := lootkit.All(
	lootkit.Amount("copper", lootkit.Uniform(2, 6)),
	lootkit.Chance(lootkit.Percent(10),
		lootkit.Item("rusty dagger"),
	),
)

drops := lootkit.Roll(src, goblin) // for example [{copper 4}]
fmt.Print(lootkit.Explain(goblin))
```

```text
all
  copper × uniform(2, 6)
  chance 10%
    rusty dagger
```

## Why lootkit

- **Tables are values.** You build a table once, in code laid out like the loot it describes, and pass it around, test it and reuse it.
- **Deterministic.** A roll is a pure function of the table and the random stream. The same seed replays the same kills, chests and pulls, so a bug report can be replayed exactly.
- **Explainable.** `Explain` prints any table as the odds a game would publish on its drop rate page. Commit that output as a golden file and every change to the odds shows up in code review.
- **Testable.** `lootkittest.At` works like loaded dice. A test says "the chance roll lands at 0.01, the gold at the top" instead of searching for a seed that happens to do that.
- **Fast.** No allocations on the roll path, and a whole treasure chest rolls in about 50 ns.
- **Small and dependable.** Standard library only, 100% test coverage, a fuzzed table decoder, and a golden stream that pins every roll from v1 on.

## Install

```sh
go get github.com/yyewolf/lootkit
```

Requires Go 1.27.

## Recipes

Each recipe pairs something from a real game, or from real life, with the table that models it. The full runnable versions live in the [examples on pkg.go.dev](https://pkg.go.dev/github.com/yyewolf/lootkit#pkg-examples).

<table>
<tr><th>What you are modelling</th><th>Table</th></tr>
<tr><td>

**A gacha pull.** Each pull lands on exactly one star rarity, and a ten pull is ten independent pulls.

</td><td>

```go
tenPull := lootkit.Repeat(lootkit.Fixed(10),
	lootkit.OneOf(
		lootkit.Weight(94, lootkit.Item("3 star")),
		lootkit.Weight(5, lootkit.Item("4 star")),
		lootkit.Weight(1, lootkit.Item("5 star")),
	),
)
```

</td></tr>
<tr><td>

**A treasure chest.** Gold for sure, a gem one time in five, and zero to two potions.

</td><td>

```go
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
```

</td></tr>
<tr><td>

**A fishing cast.** Most casts catch only water.

</td><td>

```go
cast := lootkit.OneOf(
	lootkit.Weight(70, lootkit.Nothing[string]()),
	lootkit.Weight(29, lootkit.Item("trout")),
	lootkit.Weight(1, lootkit.Item("golden carp")),
)
```

</td></tr>
<tr><td>

**A card pool from a file.** Every card in a set has its own drop weight.

</td><td>

```go
pick := lootkit.OneOfBy(cards,
	func(c Card) float64 { return c.Weight },
	lootkit.Item[Card],
)
```

</td></tr>
<tr><td>

**A 1d6+3 damage roll.**

</td><td>

```go
damage := lootkit.Add(lootkit.Uniform(1, 6), 3)
```

</td></tr>
<tr><td>

**A hidden quality stat.** It follows a bell curve in [0, 100], and a perfect 100 stays as rare as a 99.

</td><td>

```go
quality := lootkit.Reflect(
	lootkit.NormalFloat(62, 15),
	0, 100,
)
```

</td></tr>
</table>

## Entries

An entry rolls to zero or more drops. Each drop is an item and a count. Entries nest, so a whole loot system is one value.

| Entry | Rolls to | In real life |
| --- | --- | --- |
| `Item(v)` | `v`, once | a boss that always drops its key |
| `Amount(v, n)` | `v`, n at once, as one drop | a pile of 2 to 6 coins |
| `Nothing[T]()` | nothing | an empty fishing cast |
| `Chance(p, e)` | `e`, with probability p | a monster that carries a potion one time in four |
| `OneOf(Weight(w, e), ...)` | exactly one choice, picked by weight | a prize wheel, a gacha rarity |
| `OneOfBy(items, weight, entry)` | a `OneOf` built from a slice | a card set loaded from a file |
| `All(e, ...)` | every entry, in order | everything in a treasure chest |
| `Repeat(n, e)` | `e`, rolled n times | a booster pack of five cards |
| `Map(e).To(f)` | `e`'s drops, items converted by `f` | prize tickets swapped for prizes |

`Tally` sums drops per item, like counting the pouch after a dungeon. `Count` totals one item. Any type with a `Roll(r Source, out []Drop[T]) []Drop[T]` method is an entry too, so game-specific rules, such as an item that drops only during an event, nest with the built-in ones.

## Distributions

Counts and amounts come from a `Dist`, which draws an int.

| Dist | Draws | In real life |
| --- | --- | --- |
| `Fixed(3)` | always 3 | a quest that pays 3 gems |
| `Uniform(1, 6)` | 1 to 6, all equally likely | a six-sided die |
| `Normal(100, 10)` | a bell curve around 100 | sword damage that is usually close to 100 |
| `Exponential(0.693)` | mostly 0, rarely large | the heads before a coin first lands tails |
| `Clamp(d, 1, 7)` | `d`, kept in [1, 7] | a hand never holds more than 7 cards |
| `Scale(d, 1.5)` | `d` × 1.5, truncated | a hard mode that pays half again |
| `Add(d, 3)` | `d` + 3 | the +3 of 1d6+3 |

### Float stats

A `FloatDist` draws a `float64`, for stats a game stores as floats.

| FloatDist | Draws | In real life |
| --- | --- | --- |
| `UniformFloat(0.9, 1.1)` | anywhere in [0.9, 1.1) | a damage roll within 10% of the base |
| `NormalFloat(5, 0.5)` | a bell curve around 5 | a monster's exact speed |
| `ExponentialFloat(0.25)` | waits averaging 4 | the minutes until a rare spawn |
| `ClampFloat(d, 15, 25)` | `d`; past a bound, the bound | a thermostat cutting the heat at its limit |
| `Reflect(d, 0, 100)` | `d`, mirrored back inside | a ball bouncing off a wall |

`Round` and `Floor` turn a float distribution into an integer one. Like a scale showing whole kilograms, `Normal` is exactly `Round(NormalFloat(...))`. Like an age counting only full years, `Exponential` is exactly `Floor(ExponentialFloat(...))`.

`Reflect` matters for stats whose top value should stay rare. Over 100,000 rolls of `NormalFloat(62, 15)` folded into [0, 100], clamping makes 554 perfect 100s. Reflecting makes none ([ExampleReflect](https://pkg.go.dev/github.com/yyewolf/lootkit#example-Reflect)).

```go
bell := lootkit.NormalFloat(62, 15)

clamped := lootkit.ClampFloat(bell, 0, 100)   // a roll past 100 becomes exactly 100
reflected := lootkit.Reflect(bell, 0, 100)    // a roll past 100 bounces back inside
```

<p align="center">
  <img src="docs/reflect.svg" alt="Histogram of one million rolls each of ClampFloat and Reflect over NormalFloat(62, 15). ClampFloat has a spike at 100, Reflect has none." width="720">
</p>

The picture is measured, not derived: [docs/reflect/main.go](docs/reflect/main.go) rolls both distributions a million times from a fixed seed and draws what came out. Clamping stacks every overshoot on 100 itself, so the last bar is several times taller than its neighbours. Reflecting spreads the same overshoot over the values just below 100, so the top stays rare. Regenerate it with `go run docs/reflect/main.go > docs/reflect.svg`.

## Printing the odds

`Explain` renders any table as an indented tree, one line per entry, with each branch's local odds. The format is stable, so a test can pin it as a golden file:

```go
func TestRaidOdds(t *testing.T) {
	got := lootkit.Explain(raidTable())
	want, _ := os.ReadFile("testdata/raid.golden")
	if got != string(want) {
		t.Errorf("raid odds changed:\n%s", got)
	}
}
```

```text
all
  gold × scale(uniform(100, 200), 1.5)
  one of
    75% helmet
    25% legendary sword
  repeat clamp(exponential(0.7), 0, 3)
    raid token
```

## Sharing a source

A `Source` is anything with `Uint64() uint64`: `rand.PCG`, `rand.ChaCha8` and both `math/rand` `Rand` types qualify. Tables are immutable and safe to roll concurrently, but most sources are not. `Locked` wraps one in a mutex, like a single deck shared by several dealers who take turns drawing. A server builds one where it starts and hands it to every handler:

```go
src := lootkit.Locked(rand.NewPCG(uint64(time.Now().UnixNano()), 0))
```

When players must not be able to predict rolls, seed a `rand.ChaCha8` from `crypto/rand` instead.

## Testing code that rolls

`lootkittest.At` returns a source whose values read as the floats you give it, in order. A `Chance(p)` hits when its value is below p. A `Uniform(lo, hi)` draws `lo + floor(f × (hi − lo + 1))`. A `OneOf` picks the choice covering that fraction of its total weight.

```go
hunt := lootkit.Chance(lootkit.Percent(5),
	lootkit.Amount("gold", lootkit.Uniform(10, 20)),
)

lootkit.Roll(lootkittest.At(0.01, lootkittest.Top), hunt) // [{gold 20}]: hit, top of the range
lootkit.Roll(lootkittest.At(0.0501), hunt)                 // []: just past the threshold
```

`lootkittest.Top` acts like a die that always shows its highest face. `lootkittest.Counting` counts the values a roll consumes, which is handy for checking that a table reads the stream the way you expect.

## Determinism and stability

lootkit derives every number from `Uint64` itself, never through `math/rand`'s helpers, and each entry and distribution consumes a fixed, documented number of values:

| | Values consumed |
| --- | --- |
| `Chance`, `OneOf` | 1, plus what the picked branch consumes |
| `Uniform`, `Exponential`, `UniformFloat`, `ExponentialFloat` | 1 |
| `Normal`, `NormalFloat` | 2 |
| `Item`, `Fixed`, `Nothing` | 0 |
| `All` | what each entry consumes, in order |
| `Repeat` | what the count consumes, then each roll in turn |
| `Clamp`, `Scale`, `Add`, `ClampFloat`, `Reflect`, `Round`, `Floor`, `Map` | what they wrap |

So tuning is local: setting a weight to zero does not shift the stream for the entries after it, and a seeded replay still lines up.

From v1.0.0, a given table and stream produce the same drops in every v1 release. `testdata/stream.golden` pins this, and any change to it is a major version. Every release so far has kept that stream unchanged. `Normal` and `Exponential` call `math.Log` and `math.Cos`, whose last bits Go does not pin across releases or architectures. Tables that use them are reproducible on one platform and toolchain.

### Rounding

- `Normal` rounds to the nearest int, halves away from zero, so draws center on the mean.
- `Exponential` rounds down, which makes it the geometric distribution: a draw is k with probability `(1 − q) qᵏ`, `q = e^−rate`, with mean `1 / (e^rate − 1)`.
- `Scale` truncates toward zero, since amounts are counts.
- `Clamp` applies after rounding, so a clamped draw never leaves its range.

## Performance

Measured on an AMD Ryzen 5 5600G with `go test -bench . -benchmem`:

| Benchmark | Time | Allocations |
| --- | --- | --- |
| one `Chance` (a chat drop check) | 5.9 ns | 0 |
| one gacha pull (`OneOf` of 3) | 8.8 ns | 0 |
| a treasure chest, reusing the drop slice | 49 ns | 0 |
| a treasure chest with `Roll` | 98 ns | 2 |
| a treasure chest on one `Locked` source, 12 goroutines | 275 ns | 0 |
| one `Reflect(NormalFloat)` stat | 45 ns | 0 |
| `Explain` of a treasure chest | 1.3 µs | 30 |

## License

BSD 3-Clause. See [LICENSE](LICENSE).
