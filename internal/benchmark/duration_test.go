package benchmark

import (
	"bytes"
	"context"
	"errors"
	"math"
	"strings"
	"testing"
	"time"
)

func TestMinimumDurationModes(t *testing.T) {
	for _, mode := range []string{"generate", "verify", "count", "mask"} {
		t.Run(mode, func(t *testing.T) {
			c := tiny()
			c.Mode = mode
			c.Workers = []int{2}
			c.Baseline = false
			c.Warmup = 0
			c.MinDuration = 15 * time.Millisecond
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			r, err := Run(ctx, c, nil)
			if err != nil {
				t.Fatal(err)
			}
			if r.Measurement != "minimum-duration" || r.SchemaVersion != 2 || len(r.Results) != 1 {
				t.Fatal(r)
			}
			cs := r.Results[0]
			if cs.RequestedWorkers != 2 || cs.EffectiveWorkers != 2 || cs.Speedup != nil || cs.Efficiency != nil {
				t.Fatal(cs)
			}
			plan := durationPlan(c, cs.Case)
			for _, s := range cs.Samples {
				if s.Seconds < c.MinDuration.Seconds() || s.Counts.Processed < c.Records || len(s.WorkerPasses) != 2 {
					t.Fatal(s)
				}
				if err := checkDuration(plan, s.WorkerPasses, s.Counts); err != nil {
					t.Fatal(err)
				}
				if math.Abs(s.Rate-float64(s.Counts.Processed)/s.Seconds) > 1e-6 {
					t.Fatal("rate uses fixture size")
				}
			}
			var text bytes.Buffer
			if err := r.Write(&text, "text"); err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"min_duration=15ms", "baseline=false", "各輪實際工作量", "processed"} {
				if !strings.Contains(text.String(), want) {
					t.Fatal(text.String())
				}
			}
		})
	}
}
func TestDurationCancellation(t *testing.T) {
	c := tiny()
	c.Mode = "count"
	c.MinDuration = 2 * time.Second
	c.Warmup = 0
	c.Workers = []int{2}
	c.Baseline = false
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Millisecond)
	defer cancel()
	started := time.Now()
	if _, err := Run(ctx, c, nil); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	if time.Since(started) > time.Second {
		t.Fatal("duration workers ignored cancellation")
	}
}
func TestDurationConfigAndBaseline(t *testing.T) {
	for _, d := range []time.Duration{-1, 10*time.Minute + 1} {
		c := DefaultConfig()
		c.MinDuration = d
		if c.Validate() == nil {
			t.Fatal(d)
		}
	}
	for _, mode := range []string{"all", "disk", "read", "pipeline"} {
		c := DefaultConfig()
		c.Mode = mode
		c.MinDuration = time.Second
		if c.Validate() == nil {
			t.Fatal("accepted duration I/O", mode)
		}
	}
	c := DefaultConfig()
	c.Workers = []int{8, 8}
	c.Baseline = false
	if err := c.Validate(); err != nil || len(c.Workers) != 1 || c.Workers[0] != 8 {
		t.Fatal(c, err)
	}
	c = DefaultConfig()
	c.Workers = []int{1, 8}
	c.Baseline = false
	if err := c.Validate(); err != nil || len(c.Workers) != 2 {
		t.Fatal(c, err)
	}
	c.Mode = "all"
	seenDisk, seenRead := false, false
	for _, cs := range c.Cases() {
		if cs.Mode == "disk" {
			seenDisk = true
			if cs.RequestedWorkers != 1 {
				t.Fatal(cs)
			}
		}
		if cs.Mode == "read" {
			seenRead = true
		}
	}
	if !seenDisk || !seenRead {
		t.Fatal("single I/O omitted")
	}
	c.Workers = []int{8}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, cs := range c.Cases() {
		if cs.Format == "" && cs.RequestedWorkers == 1 {
			t.Fatal("baseline unexpectedly reintroduced")
		}
	}
}
func TestDurationCountsAndOverflow(t *testing.T) {
	c := tiny()
	c.Mode = "verify"
	cs := Case{Mode: "verify", EffectiveWorkers: 2}
	plan := durationPlan(c, cs)
	passes := []uint64{3, 7}
	var expected Counts
	for i, p := range plan {
		v, err := multiplied(p.expected, passes[i])
		if err != nil {
			t.Fatal(err)
		}
		if err = checkedAdd(&expected, v); err != nil {
			t.Fatal(err)
		}
	}
	if err := checkDuration(plan, passes, expected); err != nil {
		t.Fatal(err)
	}
	expected.Processed++
	if checkDuration(plan, passes, expected) == nil {
		t.Fatal("wrong count accepted")
	}
	if checkDuration(plan, []uint64{0, 1}, Counts{}) == nil || checkDuration(plan, nil, Counts{}) == nil {
		t.Fatal("invalid coverage accepted")
	}
	v := Counts{Value: ^uint64(0)}
	if checkedAdd(&v, Counts{Value: 1}) == nil {
		t.Fatal("uint64 overflow")
	}
	v = Counts{Processed: int(^uint(0) >> 1)}
	if checkedAdd(&v, Counts{Processed: 1}) == nil {
		t.Fatal("int overflow")
	}
	if _, err := multiplied(Counts{Value: ^uint64(0)}, 2); err == nil {
		t.Fatal("multiply overflow")
	}
	if _, err := multiplied(Counts{Processed: 2}, uint64(^uint(0)>>1)); err == nil {
		t.Fatal("multiply int overflow")
	}
}
func TestDurationSummaryUsesThroughput(t *testing.T) {
	r := Report{Config: Config{Records: 100, MinDuration: time.Second}, Results: []Result{
		{Case: Case{Mode: "count", RequestedWorkers: 1, EffectiveWorkers: 1}, Samples: []Sample{{Seconds: 1, Counts: Counts{Processed: 100}}, {Seconds: 1, Counts: Counts{Processed: 100}}}},
		{Case: Case{Mode: "count", RequestedWorkers: 2, EffectiveWorkers: 2}, Samples: []Sample{{Seconds: 1.2, Counts: Counts{Processed: 200}}, {Seconds: 2, Counts: Counts{Processed: 400}}}},
	}}
	r.summarize()
	got := r.Results[1]
	if math.Abs(got.Rate-183.33333333333334) > 1e-9 || math.Abs(*got.Speedup-1.8333333333333333) > 1e-9 {
		t.Fatal(got)
	}
}
