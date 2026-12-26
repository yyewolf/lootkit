package lootkit

import (
	"reflect"
	"testing"
)

// rollCounted rolls e once from a fresh counted source and returns the
// drops and the values consumed.
func rollCounted[T any](e Entry[T]) ([]Drop[T], int) {
	r := counted()
	return Roll(r, e), r.N
}

func TestItem(t *testing.T) {
	drops, n := rollCounted(Item("liens"))
	if want := []Drop[string]{{"liens", 1}}; !reflect.DeepEqual(drops, want) {
		t.Errorf("drops = %v, want %v", drops, want)
	}
	if n != 0 {
		t.Errorf("consumed %d, want 0", n)
	}
}

func TestAmount(t *testing.T) {
	drops, _ := rollCounted(Amount("liens", Fixed(5)))
	if want := []Drop[string]{{"liens", 5}}; !reflect.DeepEqual(drops, want) {
		t.Errorf("drops = %v, want %v", drops, want)
	}
	for _, n := range []int{0, -3} {
		if drops, _ := rollCounted(Amount("x", Fixed(n))); drops != nil {
			t.Errorf("Amount of %d dropped %v, want nothing", n, drops)
		}
	}
	if _, n := rollCounted(Amount("x", Uniform(1, 3))); n != 1 {
		t.Errorf("Amount over Uniform consumed %d, want 1", n)
	}
	mustPanic(t, "nil dist", func() { Amount("x", nil) })
}

func TestNothing(t *testing.T) {
	drops, n := rollCounted(Nothing[string]())
	if drops != nil || n != 0 {
		t.Errorf("Nothing rolled %v consuming %d, want nil and 0", drops, n)
	}
}

func TestRollAppends(t *testing.T) {
	got := Item("a").Roll(pcg(), []Drop[string]{{"z", 1}})
	if want := []Drop[string]{{"z", 1}, {"a", 1}}; !reflect.DeepEqual(got, want) {
		t.Errorf("Roll = %v, want %v", got, want)
	}
}
