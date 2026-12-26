package lootkit

import (
	"reflect"
	"strconv"
	"testing"
)

func TestMap(t *testing.T) {
	e := Map(Amount(3, Fixed(2))).To(strconv.Itoa)
	if got, want := Roll(pcg(), e), []Drop[string]{{"3", 2}}; !reflect.DeepEqual(got, want) {
		t.Errorf("drops = %v, want %v", got, want)
	}
	if _, n := rollCounted(Map(Amount(3, Normal(5, 1))).To(strconv.Itoa)); n != 2 {
		t.Errorf("consumed %d, want the inner entry's 2", n)
	}
	if got, want := Explain(e), "map\n  3 × 2\n"; got != want {
		t.Errorf("Explain = %q, want %q", got, want)
	}
	mustPanic(t, "nil entry", func() { Map[int](nil) })
	mustPanic(t, "nil func", func() { Map(Item(1)).To((func(int) string)(nil)) })
	// A Mapper not made by Map must fail when built, never when rolled.
	mustPanic(t, "zero mapper", func() { Mapper[int]{}.To(strconv.Itoa) })
}
