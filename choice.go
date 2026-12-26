package lootkit

import "fmt"

type chanceEntry[T any] struct {
	p float64
	e Entry[T]
}

// Chance rolls e with probability p, else drops nothing: a 5% critical
// hit, a 1 in 100 shiny, a monster that carries a potion one time in
// four.
//
//	lootkit.Chance(lootkit.Percent(25), lootkit.Item("potion"))
//
// It consumes one value whether it hits or not, then what e consumes on a
// hit, and hits when that value's float is below p: Chance(1, e) always
// hits, Chance(0, e) never does. Use [Percent] to write p as a percentage.
// It panics if p is outside [0, 1] or NaN, or e is nil.
func Chance[T any](p float64, e Entry[T]) Entry[T] {
	if !(p >= 0 && p <= 1) {
		panic(fmt.Sprintf("lootkit: Chance(%v): p must be in [0, 1]", p))
	}
	if e == nil {
		panic("lootkit: Chance: nil entry")
	}
	return chanceEntry[T]{p, e}
}

func (c chanceEntry[T]) Roll(r Source, out []Drop[T]) []Drop[T] {
	if float(r) < c.p {
		out = c.e.Roll(r, out)
	}
	return out
}

func (c chanceEntry[T]) explain() node {
	return node{label: "chance " + formatPercent(c.p), children: []node{explainEntry(c.e)}}
}

// Choice is one weighted branch of a [OneOf], made by [Weight]: one slice
// of a prize wheel.
type Choice[T any] struct {
	w float64
	e Entry[T]
}

// Weight makes a [OneOf] choice of weight w rolling e. Weights are
// relative, like the sizes of slices on a prize wheel: 95 and 5 behave
// like 0.95 and 0.05, or 19 and 1. A zero weight choice is never picked,
// which turns a prize off without shifting the stream. It panics on a
// negative, NaN or infinite w, or a nil e.
func Weight[T any](w float64, e Entry[T]) Choice[T] {
	if !finite(w) || w < 0 {
		panic(fmt.Sprintf("lootkit: Weight(%v): need a finite weight >= 0", w))
	}
	if e == nil {
		panic("lootkit: Weight: nil entry")
	}
	return Choice[T]{w, e}
}

type oneOfEntry[T any] struct {
	cs    []Choice[T]
	total float64
	// last is the index of the last choice with a nonzero weight, the
	// pick when float rounding leaves the walk without one; -1 if none.
	last int
}

// OneOf rolls exactly one of its choices, picked by weight, like a gacha
// pull that lands on one star rarity:
//
//	lootkit.OneOf(
//		lootkit.Weight(94, lootkit.Item("3 star")),
//		lootkit.Weight(5, lootkit.Item("4 star")),
//		lootkit.Weight(1, lootkit.Item("5 star")),
//	)
//
// It consumes one value, then what the picked choice consumes. The value's float,
// times the total weight, lands in the first choice whose cumulative
// weight exceeds it. With no choices, or only zero weights, it drops
// nothing but still consumes its value, so tuning a branch down to zero
// does not shift the stream for the entries after it.
func OneOf[T any](cs ...Choice[T]) Entry[T] {
	o := oneOfEntry[T]{cs: append([]Choice[T](nil), cs...), last: -1}
	for i, c := range o.cs {
		if c.e == nil {
			panic("lootkit: OneOf: a choice not made by Weight")
		}
		o.total += c.w
		if c.w > 0 {
			o.last = i
		}
	}
	return o
}

func (o oneOfEntry[T]) Roll(r Source, out []Drop[T]) []Drop[T] {
	x := float(r) * o.total
	if o.last < 0 {
		return out
	}
	sum := 0.0
	for _, c := range o.cs {
		sum += c.w
		if sum > x {
			return c.e.Roll(r, out)
		}
	}
	return o.cs[o.last].e.Roll(r, out)
}

func (o oneOfEntry[T]) explain() node {
	n := node{label: "one of"}
	for _, c := range o.cs {
		share := 0.0
		if o.total > 0 {
			share = c.w / o.total
		}
		child := explainEntry(c.e)
		child.label = formatPercent(share) + " " + child.label
		n.children = append(n.children, child)
	}
	return n
}

// OneOfBy builds a [OneOf] from data: one choice per item, weighted by
// weight and rolling entry. It suits pools loaded from a file or a
// database, such as every card in a set with its own drop weight:
//
//	pick := lootkit.OneOfBy(cards,
//		func(c Card) float64 { return c.Weight },
//		lootkit.Item[Card],
//	)
//
// Weights are read once, here. Items keep their slice order, which decides
// the picks; sort items built from a map first. It is a function rather
// than a method because it introduces the item type E. It panics on a nil
// weight or entry, and on any weight [Weight] rejects.
func OneOfBy[E, T any](items []E, weight func(E) float64, entry func(E) Entry[T]) Entry[T] {
	if weight == nil || entry == nil {
		panic("lootkit: OneOfBy: nil weight or entry func")
	}
	cs := make([]Choice[T], 0, len(items))
	for _, it := range items {
		cs = append(cs, Weight(weight(it), entry(it)))
	}
	return OneOf(cs...)
}
