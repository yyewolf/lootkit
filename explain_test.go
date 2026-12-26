package lootkit

import "testing"

func TestExplainLeaves(t *testing.T) {
	cases := []struct {
		got, want string
	}{
		{Explain(Item("classic")), "classic\n"},
		{Explain(Amount("liens", Uniform(1, 3))), "liens × uniform(1, 3)\n"},
		{Explain(Nothing[string]()), "nothing\n"},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("Explain = %q, want %q", c.got, c.want)
		}
	}
}

// named is a custom entry with a String method.
type named struct{}

func (named) Roll(_ Source, out []Drop[string]) []Drop[string] { return out }
func (named) String() string                                   { return "custom" }

// anonymous is a custom entry without one.
type anonymous struct{}

func (anonymous) Roll(_ Source, out []Drop[string]) []Drop[string] { return out }

func TestExplainCustom(t *testing.T) {
	if got := Explain[string](named{}); got != "custom\n" {
		t.Errorf("Explain(named) = %q, want %q", got, "custom\n")
	}
	if got, want := Explain[string](anonymous{}), "lootkit.anonymous\n"; got != want {
		t.Errorf("Explain(anonymous) = %q, want %q", got, want)
	}
}

func TestFormatPercent(t *testing.T) {
	cases := []struct {
		f    float64
		want string
	}{
		{0.015, "1.5%"},
		{0.95, "95%"},
		{1.0 / 3, "33.33%"},
		{0, "0%"},
	}
	for _, c := range cases {
		if got := formatPercent(c.f); got != c.want {
			t.Errorf("formatPercent(%v) = %q, want %q", c.f, got, c.want)
		}
	}
}
