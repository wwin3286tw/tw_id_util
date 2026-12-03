package identity

import (
	"math/rand"
	"testing"
)

func TestCountKnownTotals(t *testing.T) {
	for _, tc := range []struct {
		pattern string
		want    uint64
	}{
		{"**********", 520000000},
		{"******6789", 52000},
		{"*1****6789", 26000},
		{"A1****6789", 1000},
		{"A12345****", 1000},
		{"A1234*****", 10000},
		{"A123456789", 1},
		{"A123456788", 0},
		{"A*00000000", 0},
		{"A100*00001", 5},
	} {
		n, err := Count(tc.pattern)
		if err != nil || n != tc.want {
			t.Errorf("%s: %d want %d: %v", tc.pattern, n, tc.want, err)
		}
	}
	for _, pattern := range []string{"", "***********", "a123456789", "A323456789", "A1X3456789", "A１２３４５６７８９"} {
		if _, err := Count(pattern); err == nil {
			t.Fatal("accepted malformed pattern")
		}
	}
}

func TestCountAgainstIndependentBruteForce(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	for sample := 0; sample < 100; sample++ {
		pattern := []byte("A123456789")
		pattern[0] = 'A' + byte(rng.Intn(26))
		pattern[1] = '1' + byte(rng.Intn(2))
		for i := 2; i < 10; i++ {
			pattern[i] = '0' + byte(rng.Intn(10))
		}
		for _, i := range rng.Perm(10)[:4] {
			pattern[i] = '*'
		}
		id := append([]byte(nil), pattern...)
		var want uint64
		var walk func(int)
		walk = func(i int) {
			if i == 10 {
				if reference(string(id)) {
					want++
				}
				return
			}
			if pattern[i] != '*' {
				walk(i + 1)
				return
			}
			choices := "0123456789"
			if i == 0 {
				choices = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
			} else if i == 1 {
				choices = "12"
			}
			for j := 0; j < len(choices); j++ {
				id[i] = choices[j]
				walk(i + 1)
			}
		}
		walk(0)
		got, err := Count(string(pattern))
		if err != nil || got != want {
			t.Fatalf("%s: %d want %d: %v", pattern, got, want, err)
		}
	}
}
