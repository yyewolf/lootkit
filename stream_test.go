package lootkit

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite testdata/stream.golden")

// streamTable uses every entry and distribution, so the stream golden
// pins the consumption of all of them at once.
func streamTable() Entry[string] {
	return All(
		Chance(0.3, Item("a")),
		OneOf(
			Weight(2, Amount("b", Uniform(1, 9))),
			Weight(1, Repeat(Uniform(0, 3), Amount("c", Normal(10, 4)))),
		),
		Amount("d", Clamp(Exponential(0.2), 0, 20)),
		Amount("e", Add(Scale(Uniform(10, 20), 1.5), 1)),
		Nothing[string](),
		Map(Item(7)).To(strconv.Itoa),
	)
}

// TestStreamGolden pins the drops a seeded stream yields. A diff here
// changes what existing tables roll: a breaking change from v1.
func TestStreamGolden(t *testing.T) {
	r := counted()
	table := streamTable()
	var b strings.Builder
	for range 50 {
		fmt.Fprintln(&b, Roll(r, table))
	}
	fmt.Fprintf(&b, "uint64 calls: %d\n", r.N)

	const path = "testdata/stream.golden"
	if *update {
		if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if b.String() != string(want) {
		t.Errorf("stream changed; got:\n%s", b.String())
	}
}

// TestFloatStreamGolden pins the float distributions and bridges the same
// way, in a golden of its own so the v0.1 stream golden stays byte for
// byte. The source goes through Locked, rolled from one goroutine.
func TestFloatStreamGolden(t *testing.T) {
	counter := counted()
	r := Locked(counter)
	dists := []FloatDist{
		UniformFloat(-2, 3),
		NormalFloat(50, 15),
		ExponentialFloat(0.1),
		ClampFloat(NormalFloat(50, 40), 0, 100),
		Reflect(NormalFloat(50, 40), 0, 100),
	}
	ints := []Dist{Round(Reflect(NormalFloat(62, 15), 0, 100)), Floor(ExponentialFloat(0.08))}
	var b strings.Builder
	for range 50 {
		for _, d := range dists {
			fmt.Fprintf(&b, "%.6f ", d.Float(r))
		}
		for _, d := range ints {
			fmt.Fprintf(&b, "%d ", d.Int(r))
		}
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "uint64 calls: %d\n", counter.N)

	const path = "testdata/stream_float.golden"
	if *update {
		if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if b.String() != string(want) {
		t.Errorf("float stream changed; got:\n%s", b.String())
	}
}
