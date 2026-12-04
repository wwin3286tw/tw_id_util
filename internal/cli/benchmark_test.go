package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	bench "github.com/wwin3286tw/tw_id_util/internal/benchmark"
)

func TestBenchmarkCLI(t *testing.T) {
	var out, stderr bytes.Buffer
	err := RunAs("./bin/idu", []string{"benchmark", "--mode", "all", "--records", "2003", "--workers", "1,2", "--format", "both", "--repeat", "1", "--warmup", "0", "--report", "json", "--dir", t.TempDir()}, &out, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	var r bench.Report
	if err = json.Unmarshal(out.Bytes(), &r); err != nil || r.Status != "complete" {
		t.Fatal(err, out.String())
	}
	if !strings.Contains(stderr.String(), "測試計畫") {
		t.Fatal("no plan")
	}
	out.Reset()
	stderr.Reset()
	err = RunAs("./bin/idu", []string{"benchmark", "--help"}, &out, &stderr)
	if ExitCode(err, &stderr) != 0 || !strings.Contains(stderr.String(), "用途：") || !strings.Contains(stderr.String(), "./bin/idu benchmark") {
		t.Fatal(err, stderr.String())
	}
}
func TestBenchmarkArgumentErrors(t *testing.T) {
	for _, args := range [][]string{
		{"--mode", "bad"}, {"--records", "0"}, {"--workers", "0"}, {"--report", "bad"}, {"--mode", "verify", "--format", "txt"}, {"--mode", "mask", "--sync", "off"}, {"--mode", "pipeline", "--layout", "sharded"}, {"--mode", "disk", "--workers", "2"}, {"--mode", "read", "--sync", "off"}, {"--mode", "count", "--verify_case", "valid"}, {"extra"},
	} {
		var out, stderr bytes.Buffer
		if err := Run(append([]string{"benchmark"}, args...), &out, &stderr); err == nil || out.Len() != 0 {
			t.Fatal(args, err)
		}
	}
}
func TestBenchmarkReportAtomicity(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "report.json")
	if err := os.WriteFile(path, []byte("old report"), 0600); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	args := []string{"benchmark", "--mode", "count", "--records", "3", "--repeat", "1", "--warmup", "0", "--report", "json", "--output", path}
	if err := Run(args, &out, &stderr); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || !json.Valid(data) || out.Len() != 0 {
		t.Fatal(err, string(data))
	}
	// Publishing over a directory must fail, cleaning kept benchmark data too.
	bad := filepath.Join(dir, "bad.json")
	if err = os.Mkdir(bad, 0700); err != nil {
		t.Fatal(err)
	}
	work := filepath.Join(dir, "work")
	args = []string{"benchmark", "--mode", "disk", "--records", "2", "--repeat", "1", "--warmup", "0", "--keep_files", "--dir", work, "--output", bad}
	if err = Run(args, &out, &stderr); err == nil {
		t.Fatal("publish succeeded over directory")
	}
	entries, err := os.ReadDir(work)
	if err != nil || len(entries) != 0 {
		t.Fatal("kept files leaked on report failure", entries, err)
	}
}

func TestBenchmarkDurationCLI(t *testing.T) {
	var out, stderr bytes.Buffer
	args := []string{"benchmark", "--mode", "count", "--workers", "2", "--baseline=false", "--records", "2003", "--min_duration", "15ms", "--repeat", "1", "--warmup", "0", "--report", "json"}
	if err := Run(args, &out, &stderr); err != nil {
		t.Fatal(err)
	}
	var r bench.Report
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if len(r.Results) != 1 || r.Config.Baseline || r.Measurement != "minimum-duration" || r.Results[0].Samples[0].Seconds < 0.015 {
		t.Fatal(out.String())
	}
	for _, args := range [][]string{
		{"--mode", "disk", "--min_duration", "1s"}, {"--mode", "all", "--min_duration", "1s"}, {"--min_duration", "-1s"}, {"--min_duration", "11m"}, {"--min_duration", "bad"},
	} {
		out.Reset()
		stderr.Reset()
		if err := Run(append([]string{"benchmark"}, args...), &out, &stderr); err == nil || out.Len() != 0 {
			t.Fatal(args, err)
		}
	}
}
