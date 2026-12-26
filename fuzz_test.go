package lootkit

import (
	"encoding/binary"
	"math/rand/v2"
	"strconv"
	"testing"
)

// decoder turns fuzz bytes into a valid table, at most four levels deep.
type decoder struct{ data []byte }

func (d *decoder) next() byte {
	if len(d.data) == 0 {
		return 0
	}
	b := d.data[0]
	d.data = d.data[1:]
	return b
}

func (d *decoder) entry(depth int) Entry[string] {
	op, b := d.next(), d.next()
	if depth >= 4 {
		op %= 3 // leaves only
	}
	item := string(rune('a' + b%5))
	switch op % 9 {
	case 0:
		return Item(item)
	case 1:
		return Amount(item, Uniform(0, int(b%10)))
	case 2:
		return Nothing[string]()
	case 3:
		return Chance(float64(b)/255, d.entry(depth+1))
	case 4:
		cs := make([]Choice[string], int(b%3)+1)
		for i := range cs {
			cs[i] = Weight(float64(d.next()), d.entry(depth+1))
		}
		return OneOf(cs...)
	case 5:
		es := make([]Entry[string], int(b%3)+1)
		for i := range es {
			es[i] = d.entry(depth + 1)
		}
		return All(es...)
	case 6:
		return Repeat(Uniform(0, int(b%4)), d.entry(depth+1))
	case 7:
		// A float stat folded into range, then rounded into an amount.
		return Amount(item, Round(Reflect(NormalFloat(float64(b%50), float64(b%20)), 0, 30)))
	default:
		return Map(Amount(int(b), Clamp(Normal(float64(b), 3), 0, 300))).To(strconv.Itoa)
	}
}

func FuzzTable(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{1, 2, 3, 4, 5, 6, 7, 8, 4, 2, 9, 3, 200, 1, 7})
	f.Add([]byte{0, 0, 0, 0, 0, 0, 0, 1, 5, 2, 6, 3, 3, 255, 7, 40, 4, 1, 0, 2})
	f.Fuzz(func(t *testing.T, data []byte) {
		var seed [8]byte
		copy(seed[:], data)
		table := (&decoder{data}).entry(0)
		if Explain(table) == "" {
			t.Fatal("empty Explain")
		}
		r := rand.NewPCG(binary.LittleEndian.Uint64(seed[:]), 0)
		for range 10 {
			for _, d := range Roll(r, table) {
				if d.N <= 0 {
					t.Fatalf("dropped %v from\n%s", d, Explain(table))
				}
			}
		}
	})
}
