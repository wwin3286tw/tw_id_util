package cli

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wwin3286tw/tw_id_util/internal/idfile"
)

func TestCheckRun(t *testing.T) {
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
		if err := RunCheck(tc.args, &out, &stderr); err != nil {
			t.Fatal(err)
		}
		if out.String() != tc.want {
			t.Fatalf("got %q want %q", out.String(), tc.want)
		}
	}
	var out bytes.Buffer
	if err := RunCheck([]string{"-id", "*12345678*", "-show_status=false"}, &out, &out); err != nil {
		t.Fatal(err)
	}
	if len(strings.Fields(out.String())) != 26 {
		t.Fatal(out.String())
	}
}

func TestCheckSummaryAndOutputFilters(t *testing.T) {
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
		if err := RunCheck(args, &plain, &plainErr); err != nil {
			t.Fatal(err)
		}
		if plainErr.Len() != 0 {
			t.Fatal(plainErr.String())
		}
		if err := RunCheck(append(args, "-progress", "-summary"), &out, &stderr); err != nil {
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

func TestCheckEmptyAndFailedSummary(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty.txt")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	if err := RunCheck([]string{"-id_file", path, "-summary"}, &out, &stderr); err != nil {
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
	err := RunCheck([]string{"-id_file", path, "-summary"}, &out, &stderr)
	if err == nil || !strings.Contains(err.Error(), "第 2 行") || !strings.Contains(stderr.String(), "[摘要] 未完成") || !strings.Contains(stderr.String(), "輸入 2 筆") {
		t.Fatal(err, stderr.String())
	}
}

func TestCheckCountOnly(t *testing.T) {
	for _, tc := range []struct{ pattern, want string }{
		{"*1****6789", "26000\n"}, {"**********", "520000000\n"}, {"A123456789", "1\n"}, {"A123456788", "0\n"},
	} {
		var out, stderr bytes.Buffer
		if err := RunCheck([]string{"-id", tc.pattern, "-count_only", "-summary"}, &out, &stderr); err != nil {
			t.Fatal(err)
		}
		if out.String() != tc.want {
			t.Fatal(out.String(), tc.want)
		}
		if !strings.Contains(stderr.String(), "已檢查候選 0 筆") {
			t.Fatal(stderr.String())
		}
	}
	for _, filter := range []string{"-only_success", "-only_fail"} {
		var out, stderr bytes.Buffer
		if err := RunCheck([]string{"-id", "**********", "-count_only", filter}, &out, &stderr); err == nil {
			t.Fatal("accepted incompatible filter")
		}
		if out.Len() != 0 {
			t.Fatal("printed before argument validation")
		}
	}
	path := filepath.Join(t.TempDir(), "patterns.zip")
	if err := idfile.Write(path, nil, func(w io.Writer) error { _, e := io.WriteString(w, "*1****6789\nA123456788\n*1****6789\n"); return e }); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	if err := RunCheck([]string{"-id_file", path, "-count_only", "-show_status=false"}, &out, &stderr); err != nil {
		t.Fatal(err)
	}
	if out.String() != "26000\n0\n26000\n" || stderr.Len() != 0 {
		t.Fatal(out.String(), stderr.String())
	}
}
