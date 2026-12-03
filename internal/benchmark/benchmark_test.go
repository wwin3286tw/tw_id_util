package benchmark

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wwin3286tw/tw_id_util/internal/identity"
)

func tiny() Config {
	c := DefaultConfig()
	c.Records = 2003
	c.Repeat = 2
	c.Warmup = 1
	c.Workers = []int{1, 2, 4}
	return c
}
func TestModesAndCounts(t *testing.T) {
	c := tiny()
	c.Mode = "all"
	c.Layout = "sharded"
	c.Format = "both"
	c.Sync = "end"
	c.Dir = t.TempDir()
	report, err := Run(context.Background(), c, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Results) != 30 {
		t.Fatal("missing case", len(report.Results))
	}
	for _, r := range report.Results {
		if len(r.Samples) != 2 || r.MedianSeconds <= 0 || r.EffectiveWorkers > r.RequestedWorkers {
			t.Fatal(r)
		}
		for _, s := range r.Samples {
			if s.Counts.Processed != 2003 {
				t.Fatal(s)
			}
			if r.Mode == "verify" && (s.Counts.Valid != 1801 || s.Counts.Invalid != 202) {
				t.Fatal(s.Counts)
			}
			if r.Format != "" && (s.Checksum == "" || s.OutputBytes <= 0) {
				t.Fatal(s)
			}
		}
	}
	entries, err := os.ReadDir(c.Dir)
	if err != nil || len(entries) != 0 {
		t.Fatal("leaked files", entries, err)
	}
	for _, format := range []string{"json", "text"} {
		var b bytes.Buffer
		if err := report.Write(&b, format); err != nil {
			t.Fatal(err)
		}
		if format == "json" {
			var got Report
			if err := json.Unmarshal(b.Bytes(), &got); err != nil || len(got.Results) != len(report.Results) {
				t.Fatal(err)
			}
		}
	}
}
func TestSingleIOAndRetainedFiles(t *testing.T) {
	c := tiny()
	c.Mode = "all"
	c.Layout = "single"
	c.Format = "zip"
	c.Repeat = 1
	c.Warmup = 0
	c.Dir = t.TempDir()
	c.KeepFiles = true
	r, err := Run(context.Background(), c, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Retained {
		t.Fatal("did not retain")
	}
	defer os.RemoveAll(r.WorkDir)
	for _, cs := range r.Results {
		if (cs.Mode == "disk" || cs.Mode == "read") && cs.RequestedWorkers != 1 {
			t.Fatal(cs)
		}
	}
	files := 0
	err = filepath.WalkDir(r.WorkDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			files++
		}
		return nil
	})
	if err != nil || files != 5 {
		t.Fatal("wrong retained files", files, err)
	}
}
func TestCPUDoesNotCreateDirectory(t *testing.T) {
	c := tiny()
	c.Mode = "quick"
	c.Dir = filepath.Join(t.TempDir(), "unused")
	c.Warmup = 0
	c.Repeat = 1
	if _, err := Run(context.Background(), c, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(c.Dir); !os.IsNotExist(err) {
		t.Fatal("CPU created I/O directory", err)
	}
}
func TestConfig(t *testing.T) {
	for _, mutate := range []func(*Config){
		func(c *Config) { c.Mode = "bad" }, func(c *Config) { c.Records = 0 }, func(c *Config) { c.Records = 1000001 }, func(c *Config) { c.Repeat = 21 }, func(c *Config) { c.Warmup = -1 }, func(c *Config) { c.Workers = []int{257} }, func(c *Config) { c.Format = "bad" }, func(c *Config) { c.Sync = "bad" }, func(c *Config) { c.Mode = "disk"; c.Workers = []int{2} },
	} {
		c := DefaultConfig()
		mutate(&c)
		if c.Validate() == nil {
			t.Fatal(c)
		}
	}
	c := DefaultConfig()
	c.Workers = []int{4, 2, 4}
	if err := c.Validate(); err != nil || len(c.Workers) != 3 || c.Workers[0] != 1 {
		t.Fatal(c, err)
	}
	for _, value := range []string{"", "0", "-1", "abc", "1,,2", "257"} {
		if _, err := ParseWorkers(value); err == nil {
			t.Fatal(value)
		}
	}
	if _, err := ParseWorkers("1,2"); err != nil {
		t.Fatal(err)
	}
	c = tiny()
	c.Records = 1
	c.Workers = []int{1}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}
func TestOrderedPipelineAndErrors(t *testing.T) {
	var ids []string
	err := pipeline(context.Background(), 2003, 4, func(b []byte) error { ids = append(ids, strings.Fields(string(b))...); return nil })
	if err != nil || len(ids) != 2003 {
		t.Fatal(err, len(ids))
	}
	seen := map[string]bool{}
	for _, id := range ids {
		if !identity.Valid(id) || seen[id] {
			t.Fatal("invalid/duplicate", id)
		}
		seen[id] = true
	}
	c := tiny()
	f, err := makeFixture(context.Background(), c)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(ids, "\n") != strings.Join(f.ids, "\n") {
		t.Fatal("reordered output")
	}
	stop := errors.New("writer failed")
	if err := pipeline(context.Background(), 100000, 4, func([]byte) error { return stop }); !errors.Is(err, stop) {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := pipeline(ctx, 10000, 4, func([]byte) error { return nil }); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	ctx, cancel = context.WithCancel(context.Background())
	defer cancel()
	if err := pipeline(ctx, 100000, 4, func([]byte) error { cancel(); return nil }); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
func TestCancellationAndFailureCleanup(t *testing.T) {
	c := tiny()
	c.Mode = "pipeline"
	c.Dir = t.TempDir()
	c.KeepFiles = true
	ctx, cancel := context.WithCancel(context.Background())
	progress := &cancelWriter{cancel: cancel}
	if _, err := Run(ctx, c, progress); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(c.Dir)
	if len(entries) != 0 {
		t.Fatal("cancellation leaked files")
	}
	if _, err := Run(context.Background(), c, brokenWriter{}); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	entries, _ = os.ReadDir(c.Dir)
	if len(entries) != 0 {
		t.Fatal("failure leaked files")
	}
	path := filepath.Join(c.Dir, "file")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	c.Dir = path
	if _, err := Run(context.Background(), c, nil); err == nil {
		t.Fatal("invalid directory accepted")
	}
}

type cancelWriter struct{ cancel context.CancelFunc }

func (w *cancelWriter) Write(p []byte) (int, error) { w.cancel(); return len(p), nil }

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestSummaryBaseline(t *testing.T) {
	r := Report{Config: Config{Records: 1000}, Results: []Result{
		{Case: Case{Mode: "verify", Case: "valid", RequestedWorkers: 1, EffectiveWorkers: 1}, Samples: []Sample{{Seconds: 0.02}, {Seconds: 0.04}}},
		{Case: Case{Mode: "verify", Case: "valid", RequestedWorkers: 2, EffectiveWorkers: 2}, Samples: []Sample{{Seconds: 0.01}, {Seconds: 0.02}}},
		{Case: Case{Mode: "verify", Case: "valid", RequestedWorkers: 4, EffectiveWorkers: 4}, Samples: []Sample{{Seconds: 0.00001}}},
	}}
	r.summarize()
	if *r.Results[1].Speedup != 2 || *r.Results[1].Efficiency != 1 || r.Results[2].Speedup != nil {
		t.Fatal(r.Results)
	}
	var b bytes.Buffer
	if err := r.Write(&b, "text"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "樣本過短") {
		t.Fatal(b.String())
	}
	if err := r.Write(brokenWriter{}, "text"); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if err := r.Write(io.Discard, "bad"); err == nil {
		t.Fatal("invalid format")
	}
}
