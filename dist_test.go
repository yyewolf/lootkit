package lootkit

import (
	"math"
	"strings"
	"testing"
)

func TestDistConsumption(t *testing.T) {
	cases := []struct {
		d    Dist
		want int
	}{
		{Fixed(3), 0},
		{Uniform(1, 3), 1},
		{Normal(10, 2), 2},
		{Exponential(0.5), 1},
		{Clamp(Normal(10, 2), 0, 20), 2},
		{Scale(Uniform(1, 3), 1.5), 1},
		{Add(Exponential(0.5), 1), 1},
	}
	for _, c := range cases {
		r := counted()
		c.d.Int(r)
		if r.N != c.want {
			t.Errorf("%s consumed %d values, want %d", c.d, r.N, c.want)
		}
	}
}

func TestDistString(t *testing.T) {
	cases := []struct {
		d    Dist
		want string
	}{
		{Fixed(3), "3"},
		{Uniform(1, 3), "uniform(1, 3)"},
		{Normal(840, 50), "normal(840, 50)"},
		{Exponential(0.1), "exponential(0.1)"},
		{Clamp(Normal(840, 50), 100, 1500), "clamp(normal(840, 50), 100, 1500)"},
		{Scale(Uniform(30, 120), 1.25), "scale(uniform(30, 120), 1.25)"},
		{Add(Uniform(80, 200), 50), "add(uniform(80, 200), 50)"},
	}
	for _, c := range cases {
		if got := c.d.String(); got != c.want {
			t.Errorf("String() = %q, want %q", got, c.want)
		}
	}
}

// mustPanic fails t unless f panics with a message prefixed "lootkit: ".
func mustPanic(t *testing.T, name string, f func()) {
	t.Helper()
	defer func() {
		t.Helper()
		r := recover()
		if r == nil {
			t.Errorf("%s: did not panic", name)
			return
		}
		msg, ok := r.(string)
		if !ok || !strings.HasPrefix(msg, "lootkit: ") {
			t.Errorf("%s: panic %v, want a string prefixed %q", name, r, "lootkit: ")
		}
	}()
	f()
}

func TestDistPanics(t *testing.T) {
	nan, inf := math.NaN(), math.Inf(1)
	cases := map[string]func(){
		"uniform lo > hi":      func() { Uniform(3, 1) },
		"normal negative sd":   func() { Normal(0, -1) },
		"normal nan mean":      func() { Normal(nan, 1) },
		"normal inf sd":        func() { Normal(0, inf) },
		"exponential zero":     func() { Exponential(0) },
		"exponential negative": func() { Exponential(-1) },
		"exponential nan":      func() { Exponential(nan) },
		"exponential inf":      func() { Exponential(inf) },
		"clamp nil":            func() { Clamp(nil, 0, 1) },
		"clamp lo > hi":        func() { Clamp(Fixed(1), 2, 1) },
		"scale nil":            func() { Scale(nil, 1) },
		"scale nan":            func() { Scale(Fixed(1), nan) },
		"scale inf":            func() { Scale(Fixed(1), inf) },
		"add nil":              func() { Add(nil, 1) },
	}
	for name, f := range cases {
		mustPanic(t, name, f)
	}
}

func TestUniformBounds(t *testing.T) {
	if got := Uniform(1, 3).Int(fixed(0)); got != 1 {
		t.Errorf("Uniform(1, 3) at 0 = %d, want 1", got)
	}
	if got := Uniform(1, 3).Int(fixed(math.MaxUint64)); got != 3 {
		t.Errorf("Uniform(1, 3) at max = %d, want 3", got)
	}
	r := pcg()
	for range 1000 {
		if got := Uniform(5, 5).Int(r); got != 5 {
			t.Fatalf("Uniform(5, 5) = %d, want 5", got)
		}
	}
	// The full int range must not overflow; the top end is the 53 bit
	// float's resolution at 2^64.
	full := Uniform(math.MinInt, math.MaxInt)
	if got := full.Int(fixed(0)); got != math.MinInt {
		t.Errorf("full range at 0 = %d, want MinInt", got)
	}
	if got := full.Int(fixed(math.MaxUint64)); got != math.MaxInt-2047 {
		t.Errorf("full range at max = %d, want MaxInt-2047", got)
	}
}

func TestDistExtremes(t *testing.T) {
	for _, d := range []Dist{Normal(0, 1), Exponential(1)} {
		for _, u := range []uint64{0, math.MaxUint64} {
			got := d.Int(fixed(u))
			if got < -100 || got > 100 {
				t.Errorf("%s at %#x = %d, want a small finite value", d, u, got)
			}
		}
	}
}

func TestNormalRounds(t *testing.T) {
	cases := []struct {
		mean float64
		want int
	}{
		{10.6, 11},
		{-10.5, -11},
		{10.4, 10},
	}
	for _, c := range cases {
		if got := Normal(c.mean, 0).Int(pcg()); got != c.want {
			t.Errorf("Normal(%v, 0) = %d, want %d", c.mean, got, c.want)
		}
	}
}

func TestScaleTruncates(t *testing.T) {
	r := pcg()
	if got := Scale(Fixed(7), 0.25).Int(r); got != 1 {
		t.Errorf("Scale(7, 0.25) = %d, want 1", got)
	}
	if got := Add(Fixed(2), 3).Int(r); got != 5 {
		t.Errorf("Add(2, 3) = %d, want 5", got)
	}
	if got := Clamp(Fixed(9), 1, 5).Int(r); got != 5 {
		t.Errorf("Clamp(9, 1, 5) = %d, want 5", got)
	}
	if got := Clamp(Fixed(-4), 1, 5).Int(r); got != 1 {
		t.Errorf("Clamp(-4, 1, 5) = %d, want 1", got)
	}
}
