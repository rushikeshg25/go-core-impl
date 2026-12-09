package main

import "testing"

func TestHashSlotsAreNonnegative(t *testing.T) {
	ring := NewConsistentHash(97)
	for _, key := range []string{"a", "b", "c", "d", "hello", "world"} {
		if slot := ring.Hash_fn(key, 97); slot < 0 || slot >= 97 {
			t.Fatalf("%q mapped to invalid slot %d", key, slot)
		}
	}
}
