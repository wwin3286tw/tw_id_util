package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"-id", "A12345678*", "-show_status=false"}, "A123456789\n"},
		{[]string{"-id", "A923456785"}, "A923456785 => 驗證失敗\n"},
		{[]string{"-id", "A123456789", "-only_fail"}, ""},
		{[]string{"-id", "A123456788", "-only_success", "-only_fail", "-show_status=false"}, "A123456788\n"},
	} {
		var out, stderr bytes.Buffer
		if err := run(tc.args, &out, &stderr); err != nil {
			t.Fatal(err)
		}
		if out.String() != tc.want {
			t.Fatalf("got %q want %q", out.String(), tc.want)
		}
	}
	var out bytes.Buffer
	if err := run([]string{"-id", "*12345678*", "-show_status=false"}, &out, &out); err != nil {
		t.Fatal(err)
	}
	if len(strings.Fields(out.String())) != 26 {
		t.Fatal(out.String())
	}
}
