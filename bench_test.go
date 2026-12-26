package lootkit_test

import (
	"math/rand/v2"
	"testing"

	"github.com/yyewolf/lootkit"
)

// chestTable is a mid sized table: an amount, a chance and a repeated
// weighted pick, like one treasure chest.
func chestTable() lootkit.Entry[string] {
	return lootkit.All(
		lootkit.Amount("gold", lootkit.Uniform(50, 100)),
		lootkit.Chance(lootkit.Percent(20), lootkit.Item("gem")),
		lootkit.Repeat(lootkit.Uniform(0, 2), lootkit.OneOf(
			lootkit.Weight(1, lootkit.Item("healing potion")),
			lootkit.Weight(1, lootkit.Item("mana potion")),
		)),
	)
}

// BenchmarkChance rolls a single chance, the cost of a chat drop check.
func BenchmarkChance(b *testing.B) {
	drop := lootkit.Chance(lootkit.Percent(1.5), lootkit.Item("box"))
	src := rand.NewPCG(1, 2)
	var out []lootkit.Drop[string]
	for b.Loop() {
		out = drop.Roll(src, out[:0])
	}
}

// BenchmarkGachaPull rolls one weighted pick among three rarities.
func BenchmarkGachaPull(b *testing.B) {
	pull := lootkit.OneOf(
		lootkit.Weight(94, lootkit.Item("3 star")),
		lootkit.Weight(5, lootkit.Item("4 star")),
		lootkit.Weight(1, lootkit.Item("5 star")),
	)
	src := rand.NewPCG(1, 2)
	var out []lootkit.Drop[string]
	for b.Loop() {
		out = pull.Roll(src, out[:0])
	}
}

// BenchmarkChest rolls a whole chest into a reused slice.
func BenchmarkChest(b *testing.B) {
	chest := chestTable()
	src := rand.NewPCG(1, 2)
	var out []lootkit.Drop[string]
	for b.Loop() {
		out = chest.Roll(src, out[:0])
	}
}

// BenchmarkChestRoll rolls a whole chest with Roll, allocating its result.
func BenchmarkChestRoll(b *testing.B) {
	chest := chestTable()
	src := rand.NewPCG(1, 2)
	for b.Loop() {
		lootkit.Roll(src, chest)
	}
}

// BenchmarkChestLockedParallel rolls chests from every CPU through one
// shared Locked source, the way a game server's handlers do.
func BenchmarkChestLockedParallel(b *testing.B) {
	chest := chestTable()
	src := lootkit.Locked(rand.NewPCG(1, 2))
	b.RunParallel(func(pb *testing.PB) {
		var out []lootkit.Drop[string]
		for pb.Next() {
			out = chest.Roll(src, out[:0])
		}
	})
}

// BenchmarkReflectNormal draws one folded bell curve stat.
func BenchmarkReflectNormal(b *testing.B) {
	quality := lootkit.Reflect(lootkit.NormalFloat(62, 15), 0, 100)
	src := rand.NewPCG(1, 2)
	for b.Loop() {
		quality.Float(src)
	}
}

// BenchmarkExplain renders a chest's odds.
func BenchmarkExplain(b *testing.B) {
	chest := chestTable()
	for b.Loop() {
		lootkit.Explain(chest)
	}
}
