package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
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

func TestSummaryAndOutputFilters(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input.txt")
	if err := os.WriteFile(path, []byte("A123456789\nA123456788\n*12345678*\nA*00000000\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, filter := range []string{"", "-only_success", "-only_fail"} {
		args := []string{"-id_file", path, "-show_status=false"}
		if filter != "" {
			args = append(args, filter)
		}
		var plain, plainErr, out, stderr bytes.Buffer
		if err := run(args, &plain, &plainErr); err != nil {
			t.Fatal(err)
		}
		if plainErr.Len() != 0 {
			t.Fatal(plainErr.String())
		}
		if err := run(append(args, "-progress", "-summary"), &out, &stderr); err != nil {
			t.Fatal(err)
		}
		if out.String() != plain.String() {
			t.Fatal("diagnostics changed stdout")
		}
		for _, want := range []string{"[摘要] 完成", "輸入 4 筆", "一般字號成功 1／失敗 1", "樣式 2 筆（有符合 1／無符合 1）", "已檢查候選 28 筆", "符合字號 26 筆", fmt.Sprintf("輸出 %d 筆", len(strings.Fields(out.String())))} {
			if !strings.Contains(stderr.String(), want) {
				t.Fatalf("missing %s: %s", want, stderr.String())
			}
		}
	}
}

func TestEmptyAndFailedSummary(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty.txt")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	if err := run([]string{"-id_file", path, "-summary"}, &out, &stderr); err != nil {
		t.Fatal(err)
	}
	if out.Len() != 0 || !strings.Contains(stderr.String(), "輸入 0 筆") {
		t.Fatal(out.String(), stderr.String())
	}
	if err := os.WriteFile(path, []byte("A123456789\nA3********\n"), 0600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	stderr.Reset()
	err := run([]string{"-id_file", path, "-summary"}, &out, &stderr)
	if err == nil || !strings.Contains(err.Error(), "第 2 行") || !strings.Contains(stderr.String(), "[摘要] 未完成") || !strings.Contains(stderr.String(), "輸入 2 筆") {
		t.Fatal(err, stderr.String())
	}
}
