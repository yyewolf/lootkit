# lootkit

Declarative, deterministic loot tables for Go. A table says what can drop, how likely and how many. You build it once from small entries, roll it against your own random source, and print its odds as text for tests and docs.

```sh
go get github.com/yyewolf/lootkit
```

Requires Go 1.27. No dependencies outside the standard library.

## Example

A chat message has a 1.5% chance to drop a box, and one box in twenty is rare:

```go
drop := lootkit.Chance(lootkit.Percent(1.5), lootkit.OneOf(
	lootkit.Weight(95, lootkit.Item("classic")),
	lootkit.Weight(5, lootkit.Item("rare")),
))

drops := lootkit.Roll(rand.NewPCG(seed, 0), drop) // []lootkit.Drop[string]
fmt.Print(lootkit.Explain(drop))
```

```
chance 1.5%
  one of
    95% classic
    5% rare
```

## Entries

| Entry | Rolls to |
|---|---|
| `Item(v)` | v, once |
| `Amount(v, n)` | v, as many as `n` draws; nothing if that is 0 or less |
| `Nothing[T]()` | nothing |
| `Chance(p, e)` | `e` with probability p |
| `OneOf(Weight(w, e), ...)` | exactly one choice, picked by weight |
| `OneOfBy(items, weight, entry)` | a `OneOf` built from a slice |
| `All(e, ...)` | every entry, in order |
| `Repeat(n, e)` | `e`, as many times as `n` draws |
| `Map(e).To(f)` | `e`'s drops with their items converted by `f` |

Amounts and counts come from distributions: `Fixed`, `Uniform`, `Normal`, `Exponential`, and the modifiers `Clamp`, `Scale` and `Add`. `Tally` sums drops per item and `Count` totals one item.

Anything with a `Roll(r Source, out []Drop[T]) []Drop[T]` method is an entry, so your own entries nest with the built in ones.

## Float stats

For stats a game stores as floats, such as a card's IV, `FloatDist` draws a `float64`: `UniformFloat`, `NormalFloat`, `ExponentialFloat`, `ClampFloat`, and `Reflect`, which folds draws back into a range by mirroring them at the bounds, so no draws pile up on a rare top value. `Round` and `Floor` turn a float distribution into an integer one; `Normal` and `Exponential` are exactly `Round(NormalFloat(...))` and `Floor(ExponentialFloat(...))`.

```go
iv := lootkit.Reflect(lootkit.NormalFloat(50, 15), 0, 100).Float(src)
```

## Sharing a source

`lootkit.Locked(src)` makes one source safe to roll from many goroutines. Build it once where the program starts and pass it to everything that rolls:

```go
src := lootkit.Locked(rand.NewPCG(seed, 0))
```

## Testing code that rolls

`lootkittest.At(0.5, 0.05)` is a source whose values read as those floats in turn, so a test scripts each roll a table makes in order instead of hunting for a seed. `lootkittest.Top` reaches the top of every `Uniform` and misses every `Chance` below 1; `lootkittest.Counting` counts the values a roll consumes.

## Determinism

A roll is a pure function of the table and the source's stream. A `Source` is anything with `Uint64() uint64`: `rand.PCG`, `rand.ChaCha8` and both `math/rand` `Rand` types all qualify. lootkit derives every number from `Uint64` itself instead of using `math/rand`'s helpers, so results do not depend on how `math/rand` is implemented. `Normal` and `Exponential` also call `math.Log` and `math.Cos`, whose last bits Go does not pin across releases or architectures; tables using them are reproducible on one platform and toolchain, and the stream golden would flag a change.

Each entry and distribution consumes a fixed, documented number of values: `Chance` and `OneOf` take one, plus whatever their picked branch takes; `Uniform` and `Exponential` take one; `Normal` takes two. Tuning a weight down to zero does not shift the stream of the entries after it.

From v1.0.0, a given table and stream produce the same drops in every v1 release. `testdata/stream.golden` pins this, and any change to it is a major version.

## Rounding

- `Normal` rounds to the nearest int, halves away from zero, so draws center on the mean.
- `Exponential` rounds down, which makes it the geometric distribution: a draw is k with probability `(1 - q) q^k`, `q = e^-rate`. Its mean is `1 / (e^rate - 1)`.
- `Scale` truncates toward zero, since amounts are counts.
- `Clamp` applies after rounding, so a clamped draw never leaves its range.

## License

BSD 3-Clause. See [LICENSE](LICENSE).
