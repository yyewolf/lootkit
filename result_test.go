package lootkit

import (
	"reflect"
	"testing"
)

var sample = []Drop[string]{{"a", 1}, {"b", 2}, {"a", 3}}

func TestTally(t *testing.T) {
	if got, want := Tally(sample), []Drop[string]{{"a", 4}, {"b", 2}}; !reflect.DeepEqual(got, want) {
		t.Errorf("Tally = %v, want %v", got, want)
	}
	if got := Tally[string](nil); got != nil {
		t.Errorf("Tally(nil) = %v, want nil", got)
	}
}

func TestCount(t *testing.T) {
	if got := Count(sample, "a"); got != 4 {
		t.Errorf("Count(a) = %d, want 4", got)
	}
	if got := Count(sample, "z"); got != 0 {
		t.Errorf("Count(z) = %d, want 0", got)
	}
}
