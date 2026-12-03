package identity

import (
	"strings"
	"testing"
)

func TestMask(t *testing.T) {
	for keep := 0; keep <= 4; keep++ {
		got, err := Mask("A123456789", keep)
		want := strings.Repeat("*", 10-keep) + "A123456789"[10-keep:]
		if err != nil || got != want {
			t.Fatal(got, want, err)
		}
	}
	for _, id := range []string{"A123456788", "A123****89", "a123456789", "", "A123456789EXTRA"} {
		got, err := Mask(id, 2)
		if err == nil || got != "" {
			t.Fatal("accepted invalid input")
		}
		if id != "" && strings.Contains(err.Error(), id) {
			t.Fatal("input leaked in error")
		}
	}
	for _, keep := range []int{-1, 5, 10} {
		if _, err := Mask("A123456789", keep); err == nil {
			t.Fatal("accepted invalid keep")
		}
	}
}
