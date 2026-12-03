package cli

import (
	"bytes"
	"errors"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wwin3286tw/tw_id_util/internal/idfile"
)

func TestMaskSingleAndPrivateErrors(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"-id", "A123456789"}, "********89\n"},
		{[]string{"-id", "A123456789", "-keep_last", "0"}, "**********\n"},
		{[]string{"-id", "A123456789", "-keep_last", "4"}, "******6789\n"},
	} {
		var out, stderr bytes.Buffer
		if err := RunMask(tc.args, &out, &stderr); err != nil {
			t.Fatal(err)
		}
		if out.String() != tc.want || stderr.Len() != 0 {
			t.Fatal(out.String(), stderr.String())
		}
	}
	for _, args := range [][]string{
		{"-id", "A123456788"}, {"-id", "A123456789", "-keep_last", "5"}, {"-id", "A123456789", "-keep_last", "A123456789"},
		{"-A123456789"}, {"A123456789"}, {"-id", "A123456789", "-id_file", "x.txt"},
	} {
		var out, stderr bytes.Buffer
		err := RunMask(args, &out, &stderr)
		if err == nil {
			t.Fatal("accepted invalid args")
		}
		for _, text := range []string{out.String(), stderr.String(), err.Error()} {
			if strings.Contains(text, "A12345678") {
				t.Fatal("raw ID leaked")
			}
		}
	}
	var out, stderr bytes.Buffer
	if err := RunMask([]string{"-help"}, &out, &stderr); !errors.Is(err, flag.ErrHelp) || !strings.Contains(stderr.String(), "-keep_last") {
		t.Fatal(err, stderr.String())
	}
}

func TestMaskFilesAndAtomicFailure(t *testing.T) {
	for _, inExt := range []string{".txt", ".zip"} {
		for _, outExt := range []string{".txt", ".zip"} {
			dir := t.TempDir()
			input := filepath.Join(dir, "raw"+inExt)
			output := filepath.Join(dir, "masked"+outExt)
			raw := "A123456789\nB120863514\n"
			if err := idfile.Write(input, nil, func(w io.Writer) error { _, e := io.WriteString(w, raw); return e }); err != nil {
				t.Fatal(err)
			}
			var out, stderr bytes.Buffer
			if err := RunMask([]string{"-id_file", input, "-output", output}, &out, &stderr); err != nil {
				t.Fatal(err)
			}
			var lines []string
			if err := idfile.Read(output, func(s string) error { lines = append(lines, s); return nil }); err != nil {
				t.Fatal(err)
			}
			if strings.Join(lines, "\n") != "********89\n********14" || out.Len() != 0 || stderr.Len() != 0 {
				t.Fatal(lines)
			}
			if err := RunMask([]string{"-id_file", input, "-output", input}, &out, &stderr); err == nil {
				t.Fatal("accepted same path")
			}
			// Invalid input must leave an existing output untouched and omit raw IDs.
			if err := idfile.Write(input, nil, func(w io.Writer) error { _, e := io.WriteString(w, "A123456789\nA123456788\n"); return e }); err != nil {
				t.Fatal(err)
			}
			before, err := os.ReadFile(output)
			if err != nil {
				t.Fatal(err)
			}
			err = RunMask([]string{"-id_file", input, "-output", output}, &out, &stderr)
			if err == nil || !strings.Contains(err.Error(), "第 2 行") || strings.Contains(err.Error(), "A12345678") {
				t.Fatal(err)
			}
			after, err := os.ReadFile(output)
			if err != nil || !bytes.Equal(before, after) {
				t.Fatal("output changed on failure", err)
			}
		}
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestMaskOutputError(t *testing.T) {
	var stderr bytes.Buffer
	if err := RunMask([]string{"-id", "A123456789"}, brokenWriter{}, &stderr); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
}

func TestMaskInputAliasRejected(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input.txt")
	output := filepath.Join(dir, "alias.txt")
	original := []byte("A123456789\n")
	if err := os.WriteFile(input, original, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(input, output); err != nil {
		t.Skip("hard links unavailable")
	}
	var out, stderr bytes.Buffer
	if err := RunMask([]string{"-id_file", input, "-output", output}, &out, &stderr); err == nil {
		t.Fatal("accepted alias")
	}
	after, err := os.ReadFile(input)
	if err != nil || !bytes.Equal(after, original) {
		t.Fatal("input modified", err)
	}
}
