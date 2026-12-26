package lootkit

import (
	"math"
	"testing"
)

func TestFloatDistConsumption(t *testing.T) {
	cases := []struct {
		d    FloatDist
		want int
	}{
		{UniformFloat(0, 1), 1},
		{NormalFloat(50, 15), 2},
		{ExponentialFloat(0.1), 1},
		{ClampFloat(NormalFloat(50, 15), 0, 100), 2},
		{Reflect(ExponentialFloat(0.1), 0, 100), 1},
	}
	for _, c := range cases {
		r := counted()
		c.d.Float(r)
		if r.N != c.want {
			t.Errorf("%s consumed %d values, want %d", c.d, r.N, c.want)
		}
	}
	for _, d := range []Dist{Round(NormalFloat(50, 15)), Floor(ExponentialFloat(0.1))} {
		r := counted()
		d.Int(r)
		if want := map[string]int{"round(normalf(50, 15))": 2, "floor(exponentialf(0.1))": 1}[d.String()]; r.N != want {
			t.Errorf("%s consumed %d values, want %d", d, r.N, want)
		}
	}
}

func TestFloatDistString(t *testing.T) {
	cases := []struct {
		got, want string
	}{
		{UniformFloat(0, 1).String(), "uniformf(0, 1)"},
		{NormalFloat(50, 15).String(), "normalf(50, 15)"},
		{ExponentialFloat(0.1).String(), "exponentialf(0.1)"},
		{ClampFloat(NormalFloat(50, 15), 0, 100).String(), "clampf(normalf(50, 15), 0, 100)"},
		{Reflect(NormalFloat(50, 15), 0, 100).String(), "reflect(normalf(50, 15), 0, 100)"},
		{Round(NormalFloat(50, 15)).String(), "round(normalf(50, 15))"},
		{Floor(ExponentialFloat(0.1)).String(), "floor(exponentialf(0.1))"},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("String() = %q, want %q", c.got, c.want)
		}
	}
}

func TestFloatDistPanics(t *testing.T) {
	nan, inf := math.NaN(), math.Inf(1)
	cases := map[string]func(){
		"uniform lo > hi":    func() { UniformFloat(2, 1) },
		"uniform nan":        func() { UniformFloat(nan, 1) },
		"uniform inf":        func() { UniformFloat(0, inf) },
		"normal negative sd": func() { NormalFloat(0, -1) },
		"normal nan":         func() { NormalFloat(nan, 1) },
		"exponential zero":   func() { ExponentialFloat(0) },
		"exponential inf":    func() { ExponentialFloat(inf) },
		"clamp nil":          func() { ClampFloat(nil, 0, 1) },
		"clamp lo > hi":      func() { ClampFloat(UniformFloat(0, 1), 2, 1) },
		"clamp nan":          func() { ClampFloat(UniformFloat(0, 1), nan, 1) },
		"reflect nil":        func() { Reflect(nil, 0, 1) },
		"reflect lo > hi":    func() { Reflect(UniformFloat(0, 1), 2, 1) },
		"reflect inf":        func() { Reflect(UniformFloat(0, 1), 0, inf) },
		"round nil":          func() { Round(nil) },
		"floor nil":          func() { Floor(nil) },
	}
	for name, f := range cases {
		mustPanic(t, name, f)
	}
}

// fixedFloat always draws v, so Reflect and the bridges can be checked at
// exact points.
type fixedFloat float64

func (f fixedFloat) Float(Source) float64 { return float64(f) }
func (f fixedFloat) String() string       { return "fixed" }

func TestReflect(t *testing.T) {
	cases := []struct {
		x, want float64
	}{
		{50, 50},
		{0, 0},
		{100, 100},
		{-10, 10},
		{110, 90},
		{-110, 90},
		{210, 10},
		{300, 100},
		{-200, 0},
	}
	for _, c := range cases {
		if got := Reflect(fixedFloat(c.x), 0, 100).Float(pcg()); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("Reflect(%v) = %v, want %v", c.x, got, c.want)
		}
	}
	if got := Reflect(fixedFloat(42), 7, 7).Float(pcg()); got != 7 {
		t.Errorf("Reflect into [7, 7] = %v, want 7", got)
	}
	r, d := pcg(), Reflect(NormalFloat(50, 40), 0, 100)
	for range 1_000_000 {
		if x := d.Float(r); x < 0 || x > 100 {
			t.Fatalf("Reflect drew %v outside [0, 100]", x)
		}
	}
}

func TestClampFloatAndUniformBounds(t *testing.T) {
	if got := ClampFloat(fixedFloat(120), 0, 100).Float(pcg()); got != 100 {
		t.Errorf("ClampFloat(120) = %v, want 100", got)
	}
	if got := UniformFloat(2, 4).Float(fixed(0)); got != 2 {
		t.Errorf("UniformFloat at 0 = %v, want 2", got)
	}
	if got := UniformFloat(2, 4).Float(fixed(math.MaxUint64)); got >= 4 {
		t.Errorf("UniformFloat at max = %v, want below 4", got)
	}
	if got := ExponentialFloat(1).Float(fixed(math.MaxUint64)); math.IsInf(got, 0) || math.IsNaN(got) {
		t.Errorf("ExponentialFloat at max = %v, want finite", got)
	}
}

func TestRoundAndFloor(t *testing.T) {
	cases := []struct {
		got, want int
	}{
		{Round(fixedFloat(2.5)).Int(pcg()), 3},
		{Round(fixedFloat(-2.5)).Int(pcg()), -3},
		{Round(fixedFloat(2.4)).Int(pcg()), 2},
		{Floor(fixedFloat(2.9)).Int(pcg()), 2},
		{Floor(fixedFloat(-0.1)).Int(pcg()), -1},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("got %d, want %d", c.got, c.want)
		}
	}
}

// TestIntDistsAreBridgedFloats pins Normal and Exponential as Round and
// Floor of their float forms, value for value on one stream.
func TestIntDistsAreBridgedFloats(t *testing.T) {
	pairs := []struct{ a, b Dist }{
		{Normal(840, 50), Round(NormalFloat(840, 50))},
		{Exponential(0.1), Floor(ExponentialFloat(0.1))},
	}
	for _, p := range pairs {
		ra, rb := pcg(), pcg()
		for i := range 100_000 {
			if a, b := p.a.Int(ra), p.b.Int(rb); a != b {
				t.Fatalf("%s and %s differ at draw %d: %d vs %d", p.a, p.b, i, a, b)
			}
		}
	}
}

func TestFloatDistMeans(t *testing.T) {
	cases := []struct {
		d         FloatDist
		mean, tol float64
	}{
		{UniformFloat(0, 1), 0.5, 0.002},
		{NormalFloat(50, 15), 50, 0.05},
		{ExponentialFloat(0.1), 10, 0.05},
	}
	for _, c := range cases {
		r, sum := pcg(), 0.0
		for range trials {
			sum += c.d.Float(r)
		}
		if got := sum / trials; math.Abs(got-c.mean) > c.tol {
			t.Errorf("%s mean %v, want %v ± %v", c.d, got, c.mean, c.tol)
		}
	}
}
