package lootkit

// Tally sums N per item, keeping the order items first dropped in, which
// stays deterministic where a map would not. It is a function because it
// needs comparable items, a constraint Drop does not carry.
func Tally[T comparable](drops []Drop[T]) []Drop[T] {
	var out []Drop[T]
	at := make(map[T]int, len(drops))
	for _, d := range drops {
		if i, ok := at[d.Item]; ok {
			out[i].N += d.N
			continue
		}
		at[d.Item] = len(out)
		out = append(out, d)
	}
	return out
}

// Count returns the total N dropped of item.
func Count[T comparable](drops []Drop[T], item T) int {
	n := 0
	for _, d := range drops {
		if d.Item == item {
			n += d.N
		}
	}
	return n
}
