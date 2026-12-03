package idfile

import (
	"archive/zip"
	"bufio"
	"bytes"
	"fmt"
	"io"
	"path/filepath"
	"testing"

	"github.com/wwin3286tw/tw_id_util/internal/identity"
)

func benchFixture(b *testing.B, n int) []byte {
	b.Helper()
	var data bytes.Buffer
	for i := 0; i < n; i++ {
		prefix := fmt.Sprintf("A1%07d", i)
		d, err := identity.CheckDigit(prefix)
		if err != nil {
			b.Fatal(err)
		}
		fmt.Fprintf(&data, "%s%c\n", prefix, d)
	}
	return data.Bytes()
}
func BenchmarkTextOutput(b *testing.B) {
	for _, n := range []int{1000, 100000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			data := benchFixture(b, n)
			ids := bytes.Split(bytes.TrimSuffix(data, []byte{'\n'}), []byte{'\n'})
			b.SetBytes(int64(len(data)))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				w := bufio.NewWriter(io.Discard)
				for _, id := range ids {
					if _, err := fmt.Fprintf(w, "%s\n", id); err != nil {
						b.Fatal(err)
					}
				}
				if err := w.Flush(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
func BenchmarkZIPEncode(b *testing.B) {
	for _, n := range []int{1000, 100000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			data := benchFixture(b, n)
			b.SetBytes(int64(len(data)))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				z := zip.NewWriter(io.Discard)
				w, err := z.Create("ids.txt")
				if err != nil {
					b.Fatal(err)
				}
				if _, err = w.Write(data); err != nil {
					b.Fatal(err)
				}
				if err = z.Close(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
func BenchmarkWrite(b *testing.B) {
	for _, format := range []string{"txt", "zip"} {
		for _, n := range []int{1000, 100000} {
			b.Run(fmt.Sprintf("%s/%d", format, n), func(b *testing.B) {
				data := benchFixture(b, n)
				path := filepath.Join(b.TempDir(), "ids."+format)
				b.SetBytes(int64(len(data)))
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					if err := Write(path, nil, func(w io.Writer) error { _, e := w.Write(data); return e }); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
func BenchmarkRead(b *testing.B) {
	for _, format := range []string{"txt", "zip"} {
		for _, n := range []int{1000, 100000} {
			b.Run(fmt.Sprintf("%s/%d", format, n), func(b *testing.B) {
				data := benchFixture(b, n)
				path := filepath.Join(b.TempDir(), "ids."+format)
				if err := Write(path, nil, func(w io.Writer) error { _, e := w.Write(data); return e }); err != nil {
					b.Fatal(err)
				}
				b.SetBytes(int64(len(data)))
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					count := 0
					err := Read(path, func(id string) error {
						if !identity.Valid(id) {
							return fmt.Errorf("invalid fixture")
						}
						count++
						return nil
					})
					if err != nil || count != n {
						b.Fatal(count, err)
					}
				}
			})
		}
	}
}
