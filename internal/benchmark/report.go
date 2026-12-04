package benchmark

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"text/tabwriter"
)

type Environment struct {
	GoVersion  string `json:"go_version"`
	OS         string `json:"os"`
	Arch       string `json:"arch"`
	CPUs       int    `json:"logical_cpus"`
	GOMAXPROCS int    `json:"gomaxprocs"`
	Commit     string `json:"commit"`
	Modified   bool   `json:"modified"`
	CPUModel   string `json:"cpu_model"`
	Filesystem string `json:"filesystem"`
	Started    string `json:"started"`
}
type Sample struct {
	WorkerPasses   []uint64 `json:"worker_passes,omitempty"`
	Round          int      `json:"round"`
	Sequence       int      `json:"sequence"`
	Seconds        float64  `json:"seconds"`
	Rate           float64  `json:"rate"`
	AllocatedBytes uint64   `json:"allocated_bytes"`
	Allocations    uint64   `json:"allocations"`
	Counts         Counts   `json:"counts"`
	OutputBytes    int64    `json:"output_bytes,omitempty"`
	Checksum       string   `json:"checksum,omitempty"`
}
type Result struct {
	Case
	Unit             string   `json:"unit"`
	Samples          []Sample `json:"samples"`
	MinSeconds       float64  `json:"min_seconds"`
	MedianSeconds    float64  `json:"median_seconds"`
	MaxSeconds       float64  `json:"max_seconds"`
	Rate             float64  `json:"median_rate"`
	RawBytes         int64    `json:"raw_bytes,omitempty"`
	RawMBPerSecond   float64  `json:"raw_mb_per_second,omitempty"`
	CompressionRatio float64  `json:"compression_ratio,omitempty"`
	Speedup          *float64 `json:"speedup"`
	Efficiency       *float64 `json:"efficiency"`
	TooShort         bool     `json:"too_short"`
}
type Report struct {
	Measurement   string      `json:"measurement"`
	SchemaVersion int         `json:"schema_version"`
	Status        string      `json:"status"`
	Environment   Environment `json:"environment"`
	Config        Config      `json:"config"`
	WorkDir       string      `json:"work_dir,omitempty"`
	Retained      bool        `json:"retained_files"`
	SyncScope     string      `json:"sync_scope"`
	Results       []Result    `json:"results"`
	Notes         []string    `json:"notes"`
}

func (r *Report) summarize() {
	r.Measurement = "fixed-records"
	if r.Config.MinDuration > 0 {
		r.Measurement = "minimum-duration"
	}
	for i := range r.Results {
		v := &r.Results[i]
		times := make([]float64, len(v.Samples))
		for j, s := range v.Samples {
			times[j] = s.Seconds
		}
		sort.Float64s(times)
		v.MinSeconds = times[0]
		v.MaxSeconds = times[len(times)-1]
		middle := len(times) / 2
		v.MedianSeconds = times[middle]
		if len(times)%2 == 0 {
			v.MedianSeconds = (times[middle-1] + times[middle]) / 2
		}
		v.TooShort = v.MinSeconds < 0.001
		v.Rate = float64(r.Config.Records) / v.MedianSeconds
		if r.Config.MinDuration > 0 {
			rates := make([]float64, len(v.Samples))
			for j, s := range v.Samples {
				rates[j] = float64(s.Counts.Processed) / s.Seconds
			}
			sort.Float64s(rates)
			v.Rate = rates[middle]
			if len(rates)%2 == 0 {
				v.Rate = (rates[middle-1] + rates[middle]) / 2
			}
		}
		if v.Format != "" {
			v.RawBytes = int64(r.Config.Records) * 11
			v.RawMBPerSecond = float64(v.RawBytes) / 1e6 / v.MedianSeconds
			v.CompressionRatio = float64(v.Samples[0].OutputBytes) / float64(v.RawBytes)
		}
	}
	for i := range r.Results {
		v := &r.Results[i]
		if v.TooShort {
			continue
		}
		for _, base := range r.Results {
			if base.RequestedWorkers == 1 && !base.TooShort && base.Mode == v.Mode && base.Case.Case == v.Case.Case && base.Format == v.Format && base.Layout == v.Layout && base.Sync == v.Sync {
				speed := base.MedianSeconds / v.MedianSeconds
				if r.Config.MinDuration > 0 {
					speed = v.Rate / base.Rate
				}
				eff := speed / float64(v.EffectiveWorkers)
				v.Speedup = &speed
				v.Efficiency = &eff
				break
			}
		}
	}
}
func (r Report) Write(w io.Writer, format string) error {
	if format == "json" {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(r)
	}
	if format != "text" {
		return fmt.Errorf("report 須為 text 或 json")
	}
	var buffer bytes.Buffer
	t := tabwriter.NewWriter(&buffer, 0, 4, 2, ' ', 0)
	fmt.Fprintf(t, "id-utils benchmark（%s）\n%s %s/%s，CPU=%d，GOMAXPROCS=%d，commit=%s modified=%t\nrecords=%d，repeat=%d，warmup=%d，workers=%v\n", r.Status, r.Environment.GoVersion, r.Environment.OS, r.Environment.Arch, r.Environment.CPUs, r.Environment.GOMAXPROCS, r.Environment.Commit, r.Environment.Modified, r.Config.Records, r.Config.Repeat, r.Config.Warmup, r.Config.Workers)
	fmt.Fprintf(t, "measurement=%s，min_duration=%s，baseline=%t\n", r.Measurement, r.Config.MinDuration, r.Config.Baseline)
	if r.Config.MinDuration > 0 {
		fmt.Fprintln(t, "records 為固定資料集大小；每輪會重複處理，實際工作量見下表。")
	}
	if r.WorkDir != "" {
		fmt.Fprintf(t, "測試目錄：%s（保留=%t）\n", r.WorkDir, r.Retained)
	}
	fmt.Fprintln(t, "\nmode/case\tformat/layout/sync\tworkers req/used\tmin/median/max ms\trate\tspeedup\tefficiency")
	for _, v := range r.Results {
		speed, eff := "N/A", "N/A"
		if v.Speedup != nil {
			speed = fmt.Sprintf("%.2fx", *v.Speedup)
			eff = fmt.Sprintf("%.1f%%", *v.Efficiency*100)
		}
		if v.TooShort {
			speed = "樣本過短"
		}
		fmt.Fprintf(t, "%s/%s\t%s/%s/%s\t%d/%d\t%.3f/%.3f/%.3f\t%.0f %s\t%s\t%s\n", v.Mode, v.Case.Case, v.Format, v.Layout, v.Sync, v.RequestedWorkers, v.EffectiveWorkers, v.MinSeconds*1000, v.MedianSeconds*1000, v.MaxSeconds*1000, v.Rate, v.Unit, speed, eff)
	}
	t.Flush()
	fmt.Fprintln(t, "\n配置與正確性（配置量為每輪平均，非每筆；正確性欄位為首輪）\nmode/workers\tallocated bytes\tallocations\tvalid/invalid/value")
	for _, v := range r.Results {
		var allocated, allocations uint64
		for _, s := range v.Samples {
			allocated += s.AllocatedBytes
			allocations += s.Allocations
		}
		count := uint64(len(v.Samples))
		s := v.Samples[0]
		fmt.Fprintf(t, "%s/%s/%s/w%d\t%d\t%d\t%d/%d/%d\n", v.Mode, v.Format, v.Layout, v.RequestedWorkers, allocated/count, allocations/count, s.Counts.Valid, s.Counts.Invalid, s.Counts.Value)
	}
	t.Flush()
	anyIO := false
	for _, v := range r.Results {
		if v.Format != "" {
			anyIO = true
		}
	}
	if anyIO {
		fmt.Fprintln(t, "\nI/O（MB/s 使用未壓縮 bytes，比例=output/raw）\nmode/format/layout/workers\traw MB/s\toutput bytes\toutput/raw")
		for _, v := range r.Results {
			if v.Format != "" {
				fmt.Fprintf(t, "%s/%s/%s/w%d\t%.2f\t%d\t%.3f\n", v.Mode, v.Format, v.Layout, v.RequestedWorkers, v.RawMBPerSecond, v.Samples[0].OutputBytes, v.CompressionRatio)
			}
		}
		t.Flush()
	}
	if r.Config.MinDuration > 0 {
		fmt.Fprintln(t, "\n各輪實際工作量\nmode/workers\tround\tprocessed\tvalid/invalid/value\tworker passes")
		for _, v := range r.Results {
			for _, s := range v.Samples {
				fmt.Fprintf(t, "%s/w%d\t%d\t%d\t%d/%d/%d\t%v\n", v.Mode, v.RequestedWorkers, s.Round, s.Counts.Processed, s.Counts.Valid, s.Counts.Invalid, s.Counts.Value, s.WorkerPasses)
			}
		}
		t.Flush()
	}
	fmt.Fprintln(t, "\n配置量包含管理成本，不是 peak heap 或 RSS；完整每輪資料請使用 --report json。")
	for _, note := range r.Notes {
		fmt.Fprintln(t, note)
	}
	t.Flush()
	_, err := io.Copy(w, &buffer)
	return err
}
