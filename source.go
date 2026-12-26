// Package lootkit declares loot: what can drop, how likely, and how many.
//
// A table is a value built once from small entries (Item, Amount, Chance,
// OneOf, All, Repeat) and rolled against a caller supplied Source. Explain
// renders a table's odds as text, so they can be pinned in tests and shown
// in docs.
//
// Rolls are a pure function of the table and the source's stream. The
// package draws every random number itself from Source.Uint64, never
// through math/rand's derived methods, and each entry and distribution
// consumes a fixed, documented number of values. From v1, a table and a
// stream give the same drops in every v1 release.
package lootkit

// Source is the randomness a roll consumes, one Uint64 per value.
// *math/rand/v2.Rand, *math/rand.Rand, rand.PCG and rand.ChaCha8 all
// satisfy it. A Source is not shared between goroutines; give each
// concurrent roll its own.
type Source interface {
	Uint64() uint64
}

// float turns one value into a float64 in [0, 1) from its top 53 bits,
// the precision of a float64 mantissa.
func float(r Source) float64 {
	return float64(r.Uint64()>>11) / (1 << 53)
}

// Percent converts a percentage into the fraction Chance takes, for odds
// written the way designers state them: Chance(Percent(12.5), e). It does
// not validate; Chance does.
func Percent(p float64) float64 {
	return p / 100
}
