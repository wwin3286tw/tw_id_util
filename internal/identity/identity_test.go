package identity

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestValid(t *testing.T) {
	for _, id := range []string{"A123456789", "B120863514"} {
		if !Valid(id) {
			t.Errorf("rejected %s", id)
		}
	}
	for _, id := range []string{"A123456788", "A923456785", "a123456789", "A12345678", "A12345678X", "0123456789"} {
		if Valid(id) {
			t.Errorf("accepted %s", id)
		}
	}
}

func TestRandom(t *testing.T) {
	for i := 0; i < 10000; i++ {
		if id := Random(0, 0); !Valid(id) {
			t.Fatal(id)
		}
	}
	if id := Random('Z', 2); !Valid(id) || id[:2] != "Z2" {
		t.Fatal(id)
	}
}

// Independently expand the letter and apply published checksum weights.
func reference(id string) bool {
	codes := []int{10, 11, 12, 13, 14, 15, 16, 17, 34, 18, 19, 20, 21, 22, 35, 23, 24, 25, 26, 27, 28, 29, 32, 30, 31, 33}
	digits := fmt.Sprintf("%02d%s", codes[id[0]-'A'], id[1:])
	weights := []int{1, 9, 8, 7, 6, 5, 4, 3, 2, 1, 1}
	sum := 0
	for i, w := range weights {
		sum += int(digits[i]-'0') * w
	}
	return sum%10 == 0
}

func TestMatchAgainstBruteForce(t *testing.T) {
	for _, last := range []string{"*", "0", "9"} {
		pattern := "**00000**" + last
		want := map[string]bool{}
		for l := 'A'; l <= 'Z'; l++ {
			for g := 1; g <= 2; g++ {
				for n := 0; n < 1000; n++ {
					id := fmt.Sprintf("%c%d00000%03d", l, g, n)
					if (last == "*" || strings.HasSuffix(id, last)) && reference(id) {
						want[id] = true
					}
				}
			}
		}
		seen := map[string]bool{}
		err := Match(pattern, func(id string) error {
			if !want[id] || seen[id] {
				t.Fatalf("unexpected or duplicate %s", id)
			}
			seen[id] = true
			return nil
		})
		if err != nil || len(seen) != len(want) {
			t.Fatalf("%s: got %d want %d, %v", pattern, len(seen), len(want), err)
		}
	}
}

func TestMatchStopsAndRejectsInvalidPattern(t *testing.T) {
	stop := errors.New("stop")
	calls := 0
	err := Match("**********", func(string) error { calls++; return stop })
	if !errors.Is(err, stop) || calls != 1 {
		t.Fatal(err, calls)
	}
	for _, p := range []string{"*", "A30000000*", "a10000000*", "A1x000000*"} {
		if Match(p, func(string) error { return nil }) == nil {
			t.Fatal(p)
		}
	}
}

func TestCandidateProgress(t *testing.T) {
	candidates, matches := 0, 0
	err := MatchWithProgress("A*00000000", func(string) error { matches++; return nil }, func() { candidates++ })
	if err != nil || candidates != 2 || matches != 0 {
		t.Fatal(candidates, matches, err)
	}
}
