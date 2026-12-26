package lootkit

type allEntry[T any] struct{ es []Entry[T] }

// All rolls every entry, in order, and consumes what each consumes in
// that order: everything in a treasure chest, or a guaranteed drop with
// chances on top.
//
//	lootkit.All(
//		lootkit.Amount("gold", lootkit.Uniform(50, 100)),
//		lootkit.Chance(lootkit.Percent(20), lootkit.Item("gem")),
//	)
//
// It panics on a nil entry.
func All[T any](es ...Entry[T]) Entry[T] {
	for _, e := range es {
		if e == nil {
			panic("lootkit: All: nil entry")
		}
	}
	return allEntry[T]{append([]Entry[T](nil), es...)}
}

func (a allEntry[T]) Roll(r Source, out []Drop[T]) []Drop[T] {
	for _, e := range a.es {
		out = e.Roll(r, out)
	}
	return out
}

func (a allEntry[T]) explain() node {
	n := node{label: "all"}
	for _, e := range a.es {
		n.children = append(n.children, explainEntry(e))
	}
	return n
}

type repeatEntry[T any] struct {
	n Dist
	e Entry[T]
}

// Repeat draws a count from n, then rolls e that many times, like a
// booster pack that holds five cards, each one rolled on its own:
//
//	lootkit.Repeat(lootkit.Fixed(5), cardPick)
//
// A count of zero or less rolls nothing. It consumes what n consumes, then
// each roll of e in turn. Drops are not merged: Repeat(Fixed(3), Item(x))
// drops x three times, and [Tally] sums them. It panics on a nil n or e.
func Repeat[T any](n Dist, e Entry[T]) Entry[T] {
	if n == nil {
		panic("lootkit: Repeat: nil dist")
	}
	if e == nil {
		panic("lootkit: Repeat: nil entry")
	}
	return repeatEntry[T]{n, e}
}

func (rp repeatEntry[T]) Roll(r Source, out []Drop[T]) []Drop[T] {
	for range rp.n.Int(r) {
		out = rp.e.Roll(r, out)
	}
	return out
}

func (rp repeatEntry[T]) explain() node {
	return node{label: "repeat " + rp.n.String(), children: []node{explainEntry(rp.e)}}
}
