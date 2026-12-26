package lootkit

type allEntry[T any] struct{ es []Entry[T] }

// All rolls every entry, in order, and consumes what each consumes in
// that order. It pairs a guaranteed drop with chances on top:
// All(Item(dust), Chance(0.175, Item(dust))). It panics on a nil entry.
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

// Repeat draws a count from n, then rolls e that many times; a count of
// zero or less rolls nothing. It consumes what n consumes, then each roll
// of e in turn. Drops are not merged: Repeat(Fixed(3), Item(x)) drops x
// three times, and Tally sums them. It panics on a nil n or e.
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
