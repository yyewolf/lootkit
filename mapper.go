package lootkit

// Mapper holds an entry whose items [Mapper.To] converts. [Map] makes one.
type Mapper[T any] struct{ e Entry[T] }

// Map starts converting e's items into another type, like a cashier who
// swaps prize tickets for the prizes themselves: a table written with
// plain card ids rolls the game's reward values.
//
//	rewards := lootkit.Map(cardIDs).To(func(id string) Reward {
//		return Reward{Card: id}
//	})
//
// It panics on a nil e.
func Map[T any](e Entry[T]) Mapper[T] {
	if e == nil {
		panic("lootkit: Map: nil entry")
	}
	return Mapper[T]{e}
}

// To returns an entry that rolls the mapped entry and converts each
// drop's item with f, keeping its N. It consumes what the mapped entry
// consumes. To is a generic method so the target type U is the only type
// argument a call site might name. It panics on a nil f, or on a Mapper
// not made by Map.
func (m Mapper[T]) To[U any](f func(T) U) Entry[U] {
	if m.e == nil {
		panic("lootkit: Map.To: nil entry, make the Mapper with Map")
	}
	if f == nil {
		panic("lootkit: Map.To: nil func")
	}
	return mappedEntry[T, U]{m.e, f}
}

type mappedEntry[T, U any] struct {
	e Entry[T]
	f func(T) U
}

func (m mappedEntry[T, U]) Roll(r Source, out []Drop[U]) []Drop[U] {
	for _, d := range m.e.Roll(r, nil) {
		out = append(out, Drop[U]{m.f(d.Item), d.N})
	}
	return out
}

func (m mappedEntry[T, U]) explain() node {
	return node{label: "map", children: []node{explainEntry(m.e)}}
}
