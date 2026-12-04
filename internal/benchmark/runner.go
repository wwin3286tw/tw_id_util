package benchmark

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"time"
)

// Run executes cases sequentially, interleaving worker groups by rotating each
// round. Fixtures and post-run validation are outside the measured interval.
func Run(ctx context.Context, c Config, progress io.Writer) (report Report, err error) {
	if err = c.Validate(); err != nil {
		return report, err
	}
	if err = ctx.Err(); err != nil {
		return report, err
	}
	commit := "unknown"
	modified := false
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, v := range info.Settings {
			if v.Key == "vcs.revision" {
				commit = v.Value
			}
			if v.Key == "vcs.modified" {
				modified = v.Value == "true"
			}
		}
	}
	report = Report{SchemaVersion: 2, Status: "complete", Config: c, SyncScope: "file-before-close-and-rename; directory not synced", Environment: Environment{GoVersion: runtime.Version(), OS: runtime.GOOS, Arch: runtime.GOARCH, CPUs: runtime.NumCPU(), GOMAXPROCS: runtime.GOMAXPROCS(0), Commit: commit, Modified: modified, CPUModel: "unknown", Filesystem: "unknown", Started: time.Now().UTC().Format(time.RFC3339)}, Notes: []string{
		"generate/pipeline 使用固定列舉範圍，不代表隨機產生速度。",
		"單檔與分片使用不同輸出語意，不共用 speedup 基準；ZIP 單檔壓縮仍為單一 writer。",
		"I/O 可能命中 OS 快取；sync=end 只同步檔案，不是硬體持久性保證。",
		"短於 1 ms 的任一樣本不計算 speedup，請增加 records；配置量不是最高記憶體。",
	}}
	if c.MinDuration > 0 {
		report.Notes = append(report.Notes, "min_duration 為每組每輪的最短工作時間，反覆處理固定資料；處理量可能不同，以吞吐量比較，不保證 CPU 使用率 100%。")
	}
	cases := c.Cases()
	needsIO := false
	for _, cs := range cases {
		if cs.Format != "" {
			needsIO = true
		}
	}
	if needsIO {
		if c.Dir != "" {
			if err = os.MkdirAll(c.Dir, 0755); err != nil {
				return report, err
			}
		}
		report.WorkDir, err = os.MkdirTemp(c.Dir, "idu-benchmark-*")
		if err != nil {
			return report, err
		}
		report.WorkDir, err = filepath.Abs(report.WorkDir)
		if err != nil {
			return report, err
		}
		defer func() {
			if err != nil || !c.KeepFiles {
				err = errors.Join(err, os.RemoveAll(report.WorkDir))
			} else {
				report.Retained = true
			}
		}()
		if c.Output != "" {
			out, e := filepath.Abs(c.Output)
			if e != nil {
				return report, e
			}
			rel, e := filepath.Rel(report.WorkDir, out)
			if e == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				return report, fmt.Errorf("報告不可位於測試清理目錄內")
			}
		}
	}
	if progress != nil {
		if _, err = fmt.Fprintf(progress, "測試計畫：mode=%s records=%d workers=%v repeat=%d warmup=%d min_duration=%s baseline=%t fixture_raw_bytes=%d dir=%s\n", c.Mode, c.Records, c.Workers, c.Repeat, c.Warmup, c.MinDuration, c.Baseline, c.Records*11, report.WorkDir); err != nil {
			return report, err
		}
	}
	f, err := makeFixture(ctx, c)
	if err != nil {
		return report, err
	}
	report.Results = make([]Result, len(cases))
	for i, cs := range cases {
		unit := "IDs/s"
		if cs.Mode == "count" {
			unit = "queries/s"
		}
		report.Results[i] = Result{Case: cs, Unit: unit}
	}
	durationPlans := make([][]durationWork, len(cases))
	if c.MinDuration > 0 {
		for i, cs := range cases {
			durationPlans[i] = durationPlan(c, cs)
		}
	}
	sequence := 0
	for round := -c.Warmup; round < c.Repeat; round++ {
		offset := round + c.Warmup
		for step := 0; step < len(cases); step++ {
			if err = ctx.Err(); err != nil {
				return report, err
			}
			i := (step + offset) % len(cases)
			cs := cases[i]
			if progress != nil {
				stage, number, total := "sample", round+1, c.Repeat
				if round < 0 {
					stage, number, total = "warmup", round+c.Warmup+1, c.Warmup
				}
				if _, err = fmt.Fprintf(progress, "[%s] workers=%d/%d %s/%s/%s %s=%d/%d\n", cs.Mode, cs.RequestedWorkers, cs.EffectiveWorkers, cs.Format, cs.Layout, cs.Sync, stage, number, total); err != nil {
					return report, err
				}
			}
			var files []filePart
			if cs.Format != "" {
				caseDir := filepath.Join(report.WorkDir, fmt.Sprintf("case-%03d", i))
				if err = os.MkdirAll(caseDir, 0700); err != nil {
					return report, err
				}
				files = parts(caseDir, c, cs)
				if cs.Mode == "read" {
					for _, p := range files {
						if err = writePart(ctx, p, f, false); err != nil {
							return report, err
						}
					}
				}
			}
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			started := time.Now()
			var counts Counts
			var passes []uint64
			if c.MinDuration > 0 {
				counts, passes, err = computeDuration(ctx, c, cs, f, durationPlans[i])
			} else if cs.Format == "" {
				counts, err = compute(ctx, c, cs, f)
			} else {
				counts, err = ioWork(ctx, c, cs, f, files)
			}
			elapsed := max(time.Since(started).Seconds(), 1e-9)
			runtime.ReadMemStats(&after)
			if err != nil {
				return report, fmt.Errorf("%s workers=%d：%w", cs.Mode, cs.RequestedWorkers, err)
			}
			if c.MinDuration > 0 {
				err = checkDuration(durationPlans[i], passes, counts)
				if err == nil && elapsed < c.MinDuration.Seconds() {
					err = fmt.Errorf("量測時間短於 min_duration")
				}
			} else {
				err = checkCounts(c, cs, counts, f)
			}
			if err != nil {
				return report, err
			}
			sample := Sample{Round: round + 1, Sequence: sequence, Seconds: elapsed, Rate: float64(counts.Processed) / elapsed, AllocatedBytes: after.TotalAlloc - before.TotalAlloc, Allocations: after.Mallocs - before.Mallocs, Counts: counts, WorkerPasses: passes}
			sequence++
			if cs.Format != "" {
				sample.OutputBytes, sample.Checksum, err = verifyFiles(ctx, files, f)
				if err != nil {
					return report, err
				}
				// Keep only the last successful measured round for each case.
				if !(c.KeepFiles && round == c.Repeat-1) {
					for _, p := range files {
						if err = os.Remove(p.path); err != nil {
							return report, err
						}
					}
				}
			}
			if round >= 0 {
				report.Results[i].Samples = append(report.Results[i].Samples, sample)
			}
		}
	}
	if err = ctx.Err(); err != nil {
		return report, err
	}
	report.summarize()
	return report, nil
}
