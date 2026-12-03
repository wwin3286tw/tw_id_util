package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wwin3286tw/tw_id_util/internal/identity"
)

func TestGenerateRun(t *testing.T) {
	var out, stderr bytes.Buffer
	if err := RunGenerate([]string{"-count", "100", "-letter", "A", "-gender", "2"}, &out, &stderr); err != nil {
		t.Fatal(err)
	}
	ids := strings.Fields(out.String())
	if len(ids) != 100 {
		t.Fatal(len(ids))
	}
	for _, id := range ids {
		if !identity.Valid(id) || id[:2] != "A2" {
			t.Fatal(id)
		}
	}
	for _, args := range [][]string{{"-all", "-count", "1"}, {"-count", "-1"}, {"-letter", "a"}, {"-gender", "3"}, {"extra"}} {
		if RunGenerate(args, &out, &stderr) == nil {
			t.Fatal(args)
		}
	}
}

func TestGenerateSummary(t *testing.T) {
	var out, stderr bytes.Buffer
	if err := RunGenerate([]string{"-count", "25", "-progress", "-summary"}, &out, &stderr); err != nil {
		t.Fatal(err)
	}
	ids := strings.Fields(out.String())
	if len(ids) != 25 {
		t.Fatal(out.String())
	}
	for _, id := range ids {
		if !identity.Valid(id) {
			t.Fatal(id)
		}
	}
	if !strings.Contains(stderr.String(), "[摘要] 完成：已產生 25 / 25 筆（100.00%）") {
		t.Fatal(stderr.String())
	}
	out.Reset()
	stderr.Reset()
	if err := RunGenerate([]string{"-count", "0", "-summary"}, &out, &stderr); err != nil {
		t.Fatal(err)
	}
	if out.Len() != 0 || !strings.Contains(stderr.String(), "0 / 0 筆（100.00%）") {
		t.Fatal(stderr.String())
	}
}

func TestGenerateFailureAfterGeneration(t *testing.T) {
	// Rename fails after ZIP closes: this must never be reported as completed.
	path := filepath.Join(t.TempDir(), "out.zip")
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	err := RunGenerate([]string{"-count", "1", "-output", path, "-summary"}, &out, &stderr)
	if err == nil || !strings.Contains(stderr.String(), "[摘要] 未完成") {
		t.Fatal(err, stderr.String())
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 1 {
		t.Fatal(entries, err)
	}
}
