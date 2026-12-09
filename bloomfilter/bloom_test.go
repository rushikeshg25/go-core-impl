package bloomfilter

import (
	"fmt"
	"sync"
	"testing"
)

func TestInvalidDimensionsFailAtConstruction(t *testing.T) {
	for _, dims := range [][2]uint32{{0, 3}, {64, 0}} {
		t.Run("invalid", func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("invalid filter was accepted")
				}
			}()
			New(dims[0], dims[1])
		})
	}
}
func TestMembershipAndClear(t *testing.T) {
	bf := New(1024, 4)
	for _, val := range []string{"alpha", "beta", ""} {
		bf.Add([]byte(val))
	}
	for _, val := range []string{"alpha", "beta", ""} {
		if !bf.Test([]byte(val)) {
			t.Fatalf("false negative for %q", val)
		}
	}
	bf.Clear()
	if bf.Test([]byte("alpha")) {
		t.Fatal("clear retained membership")
	}
}

func TestConcurrentMembership(t *testing.T) {
	bf := New(4096, 4)
	var done sync.WaitGroup
	for i := 0; i < 12; i++ {
		done.Add(1)
		go func(i int) {
			defer done.Done()
			key := []byte(fmt.Sprintf("item-%d", i))
			for j := 0; j < 100; j++ {
				bf.Add(key)
				if !bf.Test(key) {
					t.Errorf("false negative for %s", key)
				}
			}
		}(i)
	}
	done.Wait()
}
