package idfile

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	want := []string{"A123456789", "Z200000007"}
	for _, ext := range []string{".txt", ".zip"} {
		path := filepath.Join(t.TempDir(), "ids"+ext)
		err := Write(path, nil, func(w io.Writer) error { _, e := io.WriteString(w, want[0]+"\n"+want[1]+"\n"); return e })
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		if err = Read(path, func(s string) error { got = append(got, s); return nil }); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatal(got)
		}
	}
}

type brokenWriter struct{}

func (brokenWriter) Write(p []byte) (int, error) { return 0, io.ErrClosedPipe }

func TestWriteFailure(t *testing.T) {
	err := Write("", brokenWriter{}, func(w io.Writer) error { _, e := io.WriteString(w, "data"); return e })
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "ids.zip")
	if err = os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	stop := errors.New("stop")
	if err = Write(path, nil, func(io.Writer) error { return stop }); !errors.Is(err, stop) {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if string(data) != "original" {
		t.Fatal("destination changed on failure")
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Fatal("temporary file leaked")
	}
}

func TestBadZIP(t *testing.T) {
	for _, kind := range []string{"missing", "duplicate", "corrupt"} {
		var b bytes.Buffer
		z := zip.NewWriter(&b)
		name := "ids.txt"
		if kind == "missing" {
			name = "other.txt"
		}
		h := &zip.FileHeader{Name: name, Method: zip.Store}
		w, _ := z.CreateHeader(h)
		w.Write([]byte("A123456789\n"))
		if kind == "duplicate" {
			z.Create("ids.txt")
		}
		if err := z.Close(); err != nil {
			t.Fatal(err)
		}
		data := b.Bytes()
		if kind == "corrupt" {
			i := bytes.Index(data, []byte("A123456789"))
			if i < 0 {
				t.Fatal("payload missing")
			}
			data[i] = 'B'
		}
		path := filepath.Join(t.TempDir(), "bad.zip")
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		if err := Read(path, func(string) error { return nil }); err == nil {
			t.Fatal("accepted", kind)
		}
	}
}

// Opt-in: exercise an actual >4 GiB streamed member without a large text file.
// Run with TW_ID_TEST_ZIP64=1 go test ./internal/idfile -run TestZIP64 -v.
func TestZIP64(t *testing.T) {
	if os.Getenv("TW_ID_TEST_ZIP64") != "1" {
		t.Skip("set TW_ID_TEST_ZIP64=1 for the large streaming check")
	}
	path := filepath.Join(t.TempDir(), "large.zip")
	const size = int64(1<<32) + 11
	if err := Write(path, nil, func(w io.Writer) error { _, err := io.CopyN(w, zeroReader{}, size); return err }); err != nil {
		t.Fatal(err)
	}
	z, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	if len(z.File) != 1 || z.File[0].UncompressedSize64 != uint64(size) {
		t.Fatal("incorrect ZIP64 size")
	}
	r, err := z.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	n, err := io.Copy(io.Discard, r)
	if err != nil || n != size {
		t.Fatal(n, err)
	}
}

type zeroReader struct{}

func (zeroReader) Read(p []byte) (int, error) { clear(p); return len(p), nil }

func TestWriteWithSync(t *testing.T) {
	for _, ext := range []string{".txt", ".zip"} {
		path := filepath.Join(t.TempDir(), "synced"+ext)
		if err := WriteWithSync(path, nil, func(w io.Writer) error { _, e := io.WriteString(w, "A123456789\n"); return e }, true); err != nil {
			t.Fatal(err)
		}
		if err := Read(path, func(s string) error {
			if s != "A123456789" {
				t.Fatal(s)
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := WriteWithSync("", io.Discard, func(io.Writer) error { return nil }, true); err == nil {
		t.Fatal("sync stdout accepted")
	}
}
