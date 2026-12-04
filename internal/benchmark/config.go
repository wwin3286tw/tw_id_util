// Package benchmark runs bounded, correctness-checked application benchmarks.
package benchmark

import (
	"fmt"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

const batchSize = 1000

type Config struct {
	MinDuration time.Duration `json:"min_duration_ns"`
	Baseline    bool          `json:"baseline"`
	Mode        string        `json:"mode"`
	Records     int           `json:"records"`
	Workers     []int         `json:"workers"`
	Repeat      int           `json:"repeat"`
	Warmup      int           `json:"warmup"`
	Format      string        `json:"format"`
	Layout      string        `json:"layout"`
	Sync        string        `json:"sync"`
	Dir         string        `json:"dir,omitempty"`
	VerifyCase  string        `json:"verify_case"`
	KeepFiles   bool          `json:"keep_files"`
	Output      string        `json:"-"`
}

func DefaultConfig() Config {
	return Config{Baseline: true, Mode: "quick", Records: 100000, Workers: []int{1}, Repeat: 3, Warmup: 1, Format: "txt", Layout: "single", Sync: "off", VerifyCase: "mixed"}
}
func oneOf(s string, values ...string) bool {
	for _, v := range values {
		if s == v {
			return true
		}
	}
	return false
}
func ParseWorkers(s string) ([]int, error) {
	var result []int
	for _, v := range strings.Split(s, ",") {
		n := runtime.GOMAXPROCS(0)
		if v != "auto" {
			var err error
			n, err = strconv.Atoi(v)
			if err != nil {
				return nil, fmt.Errorf("workers 須為正整數清單或 auto")
			}
		}
		if n < 1 || n > 256 {
			return nil, fmt.Errorf("workers 須介於 1–256")
		}
		result = append(result, n)
	}
	return result, nil
}
func (c *Config) Validate() error {
	if !oneOf(c.Mode, "quick", "generate", "verify", "count", "mask", "disk", "read", "pipeline", "all") {
		return fmt.Errorf("未知的 benchmark mode")
	}
	if c.MinDuration < 0 || c.MinDuration > 10*time.Minute {
		return fmt.Errorf("min_duration 須介於 0–10m")
	}
	if c.MinDuration > 0 && !oneOf(c.Mode, "quick", "generate", "verify", "count", "mask") {
		return fmt.Errorf("min_duration 目前僅支援 CPU 模式：quick/generate/verify/count/mask")
	}
	if c.Records < 1 || c.Records > 1000000 {
		return fmt.Errorf("records 須介於 1–1000000")
	}
	if c.Repeat < 1 || c.Repeat > 20 || c.Warmup < 0 || c.Warmup > 5 {
		return fmt.Errorf("repeat 須為 1–20，warmup 須為 0–5")
	}
	if !oneOf(c.Format, "txt", "zip", "both") || !oneOf(c.Layout, "single", "sharded") || !oneOf(c.Sync, "off", "end") || !oneOf(c.VerifyCase, "mixed", "valid", "checksum", "format") {
		return fmt.Errorf("format、layout、sync 或 verify_case 無效")
	}
	if len(c.Workers) == 0 {
		return fmt.Errorf("workers 不可為空")
	}
	seen := map[int]bool{}
	if c.Baseline {
		seen[1] = true
	}
	for _, n := range c.Workers {
		if n < 1 || n > 256 || n > c.Records {
			return fmt.Errorf("workers 須為 1–256 且不可超過 records")
		}
		seen[n] = true
	}
	c.Workers = nil
	for n := range seen {
		c.Workers = append(c.Workers, n)
	}
	sort.Ints(c.Workers)
	if oneOf(c.Mode, "disk", "read") && c.Layout == "single" && (len(c.Workers) != 1 || c.Workers[0] != 1) {
		return fmt.Errorf("單檔 I/O 只接受 workers=1；平行 I/O 請使用 --layout sharded")
	}
	return nil
}

type Case struct {
	Mode             string `json:"mode"`
	Case             string `json:"case"`
	Format           string `json:"format,omitempty"`
	Layout           string `json:"layout,omitempty"`
	Sync             string `json:"sync,omitempty"`
	RequestedWorkers int    `json:"requested_workers"`
	EffectiveWorkers int    `json:"effective_workers"`
}

func (c Config) Cases() []Case {
	modes := []string{c.Mode}
	if c.Mode == "quick" || c.Mode == "all" {
		modes = []string{"generate", "verify", "count", "mask"}
		if c.Mode == "all" {
			modes = append(modes, "disk", "read", "pipeline")
		}
	}
	var cases []Case
	for _, mode := range modes {
		formats := []string{""}
		if oneOf(mode, "disk", "read", "pipeline") {
			formats = []string{c.Format}
			if c.Format == "both" {
				formats = []string{"txt", "zip"}
			}
		}
		workers := c.Workers
		if oneOf(mode, "disk", "read") && c.Layout == "single" {
			workers = []int{1}
		}
		for _, format := range formats {
			for _, w := range workers {
				cs := Case{Mode: mode, RequestedWorkers: w, EffectiveWorkers: min(w, (c.Records+batchSize-1)/batchSize)}
				switch mode {
				case "generate", "pipeline":
					cs.Case = "enumerate"
				case "verify":
					cs.Case = c.VerifyCase
				case "count":
					cs.Case = "patterns"
				case "mask":
					cs.Case = "last2"
				default:
					cs.Case = "sequential-ids"
				}
				if format != "" {
					cs.Format = format
					cs.Layout = c.Layout
					cs.Sync = c.Sync
					if mode == "pipeline" {
						cs.Layout = "single"
					}
					if mode == "read" {
						cs.Sync = "off"
					}
					if mode != "pipeline" {
						if c.Layout == "single" && w != 1 {
							continue
						}
						cs.EffectiveWorkers = w
					}
				}
				cases = append(cases, cs)
			}
		}
	}
	return cases
}
