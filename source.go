package lootkit

// Source is the randomness a roll consumes, one Uint64 per value, like the
// tape of dice results a board game is played from. *math/rand/v2.Rand,
// *math/rand.Rand, rand.PCG and rand.ChaCha8 all satisfy it:
//
//	src := rand.NewPCG(seed, 0)        // replayable from seed
//	safe := lootkit.Locked(src)        // shared by many goroutines
//	key := rand.NewChaCha8(secretSeed) // unpredictable to players
//
// Most sources are not safe for concurrent use; wrap a shared one in
// [Locked] or give each goroutine its own.
type Source interface {
	Uint64() uint64
}

// float turns one value into a float64 in [0, 1) from its top 53 bits,
// the precision of a float64 mantissa.
func float(r Source) float64 {
	return float64(r.Uint64()>>11) / (1 << 53)
}

// Percent converts a percentage into the fraction [Chance] takes, so odds
// read the way a design document states them:
//
//	lootkit.Chance(lootkit.Percent(12.5), rareDrop) // "12.5% drop rate"
//
// It does not validate; Chance does.
func Percent(p float64) float64 {
	return p / 100
}
