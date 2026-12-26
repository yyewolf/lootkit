package lootkit

import (
	"math"
	randv1 "math/rand"
	"math/rand/v2"
	"testing"
)

// Every source the standard library offers must plug straight in.
var (
	_ Source = rand.NewPCG(1, 2)
	_ Source = rand.NewChaCha8([32]byte{})
	_ Source = (*rand.Rand)(nil)
	_ Source = (*randv1.Rand)(nil)
)

func TestFloat(t *testing.T) {
	cases := []struct {
		u    uint64
		want float64
	}{
		{0, 0},
		{math.MaxUint64, 1 - 1.0/(1<<53)},
		{1 << 63, 0.5},
	}
	for _, c := range cases {
		if got := float(fixed(c.u)); got != c.want {
			t.Errorf("float(%#x) = %v, want %v", c.u, got, c.want)
		}
	}
}

func TestFloatConsumesOne(t *testing.T) {
	r := counted()
	float(r)
	if r.N != 1 {
		t.Fatalf("float consumed %d values, want 1", r.N)
	}
}

func TestPercent(t *testing.T) {
	if got := Percent(12.5); got != 0.125 {
		t.Errorf("Percent(12.5) = %v, want 0.125", got)
	}
	if got := Percent(100); got != 1 {
		t.Errorf("Percent(100) = %v, want 1", got)
	}
}
