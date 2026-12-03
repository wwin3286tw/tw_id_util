package identity

import (
	"fmt"
	"testing"
)

var benchmarkString string
var benchmarkBool bool
var benchmarkNumber uint64

func BenchmarkCheckDigit(b *testing.B) {
	for i := 0; i < b.N; i++ {
		d, err := CheckDigit("A12345678")
		if err != nil {
			b.Fatal(err)
		}
		benchmarkNumber = uint64(d)
	}
}
func BenchmarkValid(b *testing.B) {
	for _, tc := range []struct{ name, id string }{{"Valid", "A123456789"}, {"Checksum", "A123456788"}, {"Format", "A323456789"}} {
		b.Run(tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				benchmarkBool = Valid(tc.id)
			}
		})
	}
}
func BenchmarkRandom(b *testing.B) {
	for _, fixed := range []bool{false, true} {
		b.Run(fmt.Sprint(fixed), func(b *testing.B) {
			var l byte
			var g int
			if fixed {
				l = 'A'
				g = 1
			}
			for i := 0; i < b.N; i++ {
				benchmarkString = Random(l, g)
			}
		})
	}
}
func BenchmarkCount(b *testing.B) {
	for _, tc := range []struct {
		name, pattern string
		want          uint64
	}{{"AllUnknown", "**********", 520000000}, {"KnownSuffix", "*1****6789", 26000}, {"Complete", "A123456789", 1}, {"NoMatch", "A*00000000", 0}} {
		b.Run(tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				n, err := Count(tc.pattern)
				if err != nil || n != tc.want {
					b.Fatal(n, err)
				}
				benchmarkNumber = n
			}
		})
	}
}
func BenchmarkMask(b *testing.B) {
	for _, keep := range []int{0, 2, 4} {
		b.Run(fmt.Sprint(keep), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				s, err := Mask("A123456789", keep)
				if err != nil {
					b.Fatal(err)
				}
				benchmarkString = s
			}
		})
	}
}
func BenchmarkMatch(b *testing.B) {
	for _, tc := range []struct {
		pattern string
		n       int
	}{{"A12345****", 1000}, {"A123******", 100000}} {
		b.Run(fmt.Sprint(tc.n), func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				n := 0
				err := Match(tc.pattern, func(string) error { n++; return nil })
				if err != nil || n != tc.n {
					b.Fatal(n, err)
				}
				benchmarkNumber = uint64(n)
			}
			b.ReportMetric(float64(tc.n)*float64(b.N)/b.Elapsed().Seconds(), "IDs/s")
		})
	}
}
