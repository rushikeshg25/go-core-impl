package bloomfilter

import "testing"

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
