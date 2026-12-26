package lootkit

import "fmt"

// Drop is one result of a roll: an item and how many of it. N is always
// above zero.
type Drop[T any] struct {
	Item T
	N    int
}

// Entry is anything that rolls to zero or more drops. Roll appends its
// drops to out and returns the result, so nested entries share one slice.
//
// Callers may implement Entry themselves. A custom entry shows in Explain
// through its String method if it has one, else as its type name.
type Entry[T any] interface {
	Roll(r Source, out []Drop[T]) []Drop[T]
}

// Roll rolls e once and returns its drops.
func Roll[T any](r Source, e Entry[T]) []Drop[T] {
	return e.Roll(r, nil)
}

type itemEntry[T any] struct{ v T }

// Item drops v once and consumes nothing.
func Item[T any](v T) Entry[T] { return itemEntry[T]{v} }

func (e itemEntry[T]) Roll(_ Source, out []Drop[T]) []Drop[T] {
	return append(out, Drop[T]{e.v, 1})
}

func (e itemEntry[T]) explain() node { return node{label: fmt.Sprint(e.v)} }

type amountEntry[T any] struct {
	v T
	n Dist
}

// Amount drops v as many times as n draws, in one drop, and consumes what
// n consumes. A draw of zero or less drops nothing. It panics on a nil n.
func Amount[T any](v T, n Dist) Entry[T] {
	if n == nil {
		panic("lootkit: Amount: nil dist")
	}
	return amountEntry[T]{v, n}
}

func (e amountEntry[T]) Roll(r Source, out []Drop[T]) []Drop[T] {
	if n := e.n.Int(r); n > 0 {
		out = append(out, Drop[T]{e.v, n})
	}
	return out
}

func (e amountEntry[T]) explain() node {
	return node{label: fmt.Sprint(e.v) + " × " + e.n.String()}
}

type nothingEntry[T any] struct{}

// Nothing drops nothing and consumes nothing. It fills a OneOf branch
// where most rolls should find no loot.
func Nothing[T any]() Entry[T] { return nothingEntry[T]{} }

func (nothingEntry[T]) Roll(_ Source, out []Drop[T]) []Drop[T] { return out }

func (nothingEntry[T]) explain() node { return node{label: "nothing"} }
