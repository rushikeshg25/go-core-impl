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
func TestCollidingNodeCannotRemoveMember(t *testing.T) {
	ring := NewConsistentHash(1)
	if _, err := ring.AddNode(&StorageNode{Host: "member"}); err != nil {
		t.Fatal(err)
	}
	if _, err := ring.RemoveNode(&StorageNode{Host: "stranger"}); err == nil {
		t.Fatal("removed a different node with the same hash")
	}
}
