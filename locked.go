package lootkit

import "sync"

type lockedSource struct {
	mu  sync.Mutex
	src Source
}

// Locked makes r safe to roll from many goroutines: each Uint64 call holds
// a mutex. A roll of several values may interleave with another
// goroutine's, so a seeded Locked source replays only single goroutine
// sequences. A game builds one at its composition root and hands it to
// everything that rolls. It panics on a nil r.
func Locked(r Source) Source {
	if r == nil {
		panic("lootkit: Locked: nil source")
	}
	return &lockedSource{src: r}
}

func (l *lockedSource) Uint64() uint64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.src.Uint64()
}
