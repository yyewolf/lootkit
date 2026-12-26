package lootkit

import (
	"math"
	"reflect"
	"testing"
)

// only reports the single item a roll dropped, or fails.
func only[T any](t *testing.T, drops []Drop[T]) T {
	t.Helper()
	if len(drops) != 1 {
		t.Fatalf("dropped %v, want exactly one drop", drops)
	}
	return drops[0].Item
}

func TestChance(t *testing.T) {
	half := Chance(0.5, Item("a"))
	if drops := Roll(fixed(0), half); len(drops) != 1 {
		t.Errorf("Chance(0.5) at 0 dropped %v, want a hit", drops)
	}
	if drops := Roll(fixed(math.MaxUint64), half); drops != nil {
		t.Errorf("Chance(0.5) at max dropped %v, want a miss", drops)
	}
	if drops := Roll(fixed(math.MaxUint64), Chance(1, Item("a"))); len(drops) != 1 {
		t.Errorf("Chance(1) at max dropped %v, want a hit", drops)
	}
	if drops := Roll(fixed(0), Chance(0, Item("a"))); drops != nil {
		t.Errorf("Chance(0) at 0 dropped %v, want a miss", drops)
	}

	// A miss consumes its one value; a hit adds the child's.
	child := Chance(0.5, Amount("a", Uniform(1, 2)))
	miss := &countingSource{Src: fixed(math.MaxUint64)}
	Roll(miss, child)
	hit := &countingSource{Src: fixed(0)}
	Roll(hit, child)
	if miss.N != 1 || hit.N != 2 {
		t.Errorf("consumed %d on a miss and %d on a hit, want 1 and 2", miss.N, hit.N)
	}
}

func TestChancePanics(t *testing.T) {
	cases := map[string]func(){
		"negative": func() { Chance(-0.1, Item("a")) },
		"above 1":  func() { Chance(1.1, Item("a")) },
		"nan":      func() { Chance(math.NaN(), Item("a")) },
		"nil":      func() { Chance[string](0.5, nil) },
	}
	for name, f := range cases {
		mustPanic(t, name, f)
	}
}

func TestOneOf(t *testing.T) {
	table := OneOf(Weight(1, Item("a")), Weight(0, Item("b")), Weight(3, Item("c")))
	if got := only(t, Roll(fixed(0), table)); got != "a" {
		t.Errorf("at 0 picked %q, want a", got)
	}
	if got := only(t, Roll(fixed(1<<63), table)); got != "c" {
		t.Errorf("at 0.5 picked %q, want c", got)
	}
	r := pcg()
	for range 10_000 {
		if only(t, Roll(r, table)) == "b" {
			t.Fatal("picked the zero weight choice")
		}
	}
	nested := OneOf(Weight(1, Amount("a", Uniform(1, 2))))
	if _, n := rollCounted(nested); n != 2 {
		t.Errorf("consumed %d, want 1 plus the child's 1", n)
	}
}

func TestOneOfRounding(t *testing.T) {
	var cs []Choice[int]
	for i := range 10 {
		cs = append(cs, Weight(0.1, Item(i)))
	}
	cs = append(cs, Weight(0, Item(10)))
	if got := only(t, Roll(fixed(math.MaxUint64), OneOf(cs...))); got != 9 {
		t.Errorf("picked %d, want the last nonzero choice 9", got)
	}
}

func TestOneOfEmpty(t *testing.T) {
	for name, e := range map[string]Entry[string]{
		"no choices": OneOf[string](),
		"all zero":   OneOf(Weight(0, Item("a")), Weight(0, Item("b"))),
	} {
		drops, n := rollCounted(e)
		if drops != nil || n != 1 {
			t.Errorf("%s rolled %v consuming %d, want nil and 1", name, drops, n)
		}
	}
}

func TestWeightPanics(t *testing.T) {
	cases := map[string]func(){
		"negative": func() { Weight(-1, Item("a")) },
		"nan":      func() { Weight(math.NaN(), Item("a")) },
		"inf":      func() { Weight(math.Inf(1), Item("a")) },
		"nil":      func() { Weight[string](1, nil) },
	}
	for name, f := range cases {
		mustPanic(t, name, f)
	}
}

func TestOneOfBy(t *testing.T) {
	weights := map[string]float64{"x": 1, "y": 3}
	by := OneOfBy([]string{"x", "y"}, func(s string) float64 { return weights[s] }, Item[string])
	plain := OneOf(Weight(1, Item("x")), Weight(3, Item("y")))
	for _, u := range []uint64{0, 1 << 62, 1 << 63, math.MaxUint64} {
		if a, b := Roll(fixed(u), by), Roll(fixed(u), plain); !reflect.DeepEqual(a, b) {
			t.Errorf("at %#x OneOfBy dropped %v, OneOf %v", u, a, b)
		}
	}
	mustPanic(t, "nil weight", func() { OneOfBy[string, string]([]string{"x"}, nil, Item[string]) })
	mustPanic(t, "nil entry", func() {
		OneOfBy[string, string]([]string{"x"}, func(string) float64 { return 1 }, nil)
	})
}

func TestExplainChoice(t *testing.T) {
	got := Explain(Chance(0.015, OneOf(Weight(95, Item("classic")), Weight(5, Item("rare")))))
	want := "chance 1.5%\n  one of\n    95% classic\n    5% rare\n"
	if got != want {
		t.Errorf("Explain = %q, want %q", got, want)
	}
}

// TestOneOfRejectsZeroChoice: a Choice literal skips Weight's checks, so
// OneOf refuses it rather than rolling a nil entry later.
func TestOneOfRejectsZeroChoice(t *testing.T) {
	mustPanic(t, "OneOf(Choice{})", func() { OneOf(Choice[string]{}) })
}

// TestOneOfRoundingFallback: if float rounding ever left the cumulative
// walk short of the drawn value, the pick falls to the last choice with a
// nonzero weight, not to a zero weight one after it.
func TestOneOfRoundingFallback(t *testing.T) {
	o := oneOfEntry[string]{
		cs:    []Choice[string]{Weight(1, Item("a")), Weight(1, Item("b")), Weight(0, Item("c"))},
		total: 4, // larger than the weights sum to, as rounding could make it
		last:  1,
	}
	if got := Roll(fixed(^uint64(0)), Entry[string](o)); len(got) != 1 || got[0].Item != "b" {
		t.Fatalf("rolled %v, want [{b 1}]", got)
	}
}
