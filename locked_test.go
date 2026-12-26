package lootkit

import (
	"sync"
	"testing"
)

// TestLockedSharesOneSource rolls one locked source from many goroutines
// under -race, and checks one goroutine through Locked sees the bare
// source's values.
func TestLockedSharesOneSource(t *testing.T) {
	shared := Locked(pcg())
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 1000 {
				Roll(shared, Chance(0.5, Amount("a", Uniform(1, 3))))
			}
		})
	}
	wg.Wait()

	bare, locked := pcg(), Locked(pcg())
	for i := range 1000 {
		if a, b := bare.Uint64(), locked.Uint64(); a != b {
			t.Fatalf("value %d: bare %d, locked %d", i, a, b)
		}
	}
	mustPanic(t, "nil source", func() { Locked(nil) })
}
