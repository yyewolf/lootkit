package lootkit

import (
	"reflect"
	"testing"
)

func TestAll(t *testing.T) {
	drops, n := rollCounted(All(Item("a"), Nothing[string](), Amount("b", Fixed(2))))
	if want := []Drop[string]{{"a", 1}, {"b", 2}}; !reflect.DeepEqual(drops, want) {
		t.Errorf("drops = %v, want %v", drops, want)
	}
	if n != 0 {
		t.Errorf("consumed %d, want 0", n)
	}
	if _, n := rollCounted(All(Amount("a", Uniform(1, 2)), Amount("b", Normal(5, 1)))); n != 3 {
		t.Errorf("consumed %d, want the children's 1 + 2", n)
	}
	if drops, _ := rollCounted(All[string]()); drops != nil {
		t.Errorf("empty All dropped %v", drops)
	}
	mustPanic(t, "nil child", func() { All(Item("a"), nil) })
}

func TestRepeat(t *testing.T) {
	drops, _ := rollCounted(Repeat(Fixed(3), Item("a")))
	if want := []Drop[string]{{"a", 1}, {"a", 1}, {"a", 1}}; !reflect.DeepEqual(drops, want) {
		t.Errorf("drops = %v, want %v", drops, want)
	}

	// The count costs one value, then each roll of a Chance costs one.
	for _, u := range []uint64{0, 1 << 63, 1<<64 - 1} {
		r := &countingSource{Src: fixed(u)}
		n := Uniform(1, 3).Int(fixed(u))
		Roll(r, Repeat(Uniform(1, 3), Chance(0.5, Item("a"))))
		if r.N != 1+n {
			t.Errorf("at %#x consumed %d, want 1 + %d", u, r.N, n)
		}
	}

	for _, n := range []int{0, -2} {
		drops, used := rollCounted(Repeat(Fixed(n), Chance(0.5, Item("a"))))
		if drops != nil || used != 0 {
			t.Errorf("Repeat(%d) rolled %v consuming %d, want nil and 0", n, drops, used)
		}
	}
	mustPanic(t, "nil dist", func() { Repeat(nil, Item("a")) })
	mustPanic(t, "nil entry", func() { Repeat[string](Fixed(1), nil) })
}

func TestRepeatNonPositiveAmounts(t *testing.T) {
	r := pcg()
	for range 100 {
		for _, d := range Roll(r, Repeat(Fixed(50), Amount("a", Normal(0, 5)))) {
			if d.N <= 0 {
				t.Fatalf("dropped %v", d)
			}
		}
	}
}

func TestExplainGroup(t *testing.T) {
	cases := []struct{ got, want string }{
		{Explain(All(Item("dust"), Chance(0.175, Item("dust")))), "all\n  dust\n  chance 17.5%\n    dust\n"},
		{Explain(Repeat(Uniform(1, 3), Item("box"))), "repeat uniform(1, 3)\n  box\n"},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("Explain = %q, want %q", c.got, c.want)
		}
	}
}
