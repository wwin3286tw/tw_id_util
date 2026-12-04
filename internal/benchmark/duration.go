package benchmark

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type durationWork struct {
	start, end int
	expected   Counts
}

// Partition in whole batches, so generation always starts at the same prefix
// boundary. This plan and its expected results are built outside timing.
func durationPlan(c Config, cs Case) []durationWork {
	batches := (c.Records + batchSize - 1) / batchSize
	result := make([]durationWork, cs.EffectiveWorkers)
	for w := range result {
		start := batches * w / len(result) * batchSize
		end := min(batches*(w+1)/len(result)*batchSize, c.Records)
		expected := Counts{Processed: end - start}
		switch cs.Mode {
		case "verify":
			for i := start; i < end; i++ {
				valid := c.VerifyCase == "valid" || (c.VerifyCase == "mixed" && i%20 > 1)
				if valid {
					expected.Valid++
				} else {
					expected.Invalid++
				}
			}
		case "count":
			for i := start; i < end; i++ {
				expected.Value += patternCounts[i%len(patternCounts)]
			}
		case "mask":
			expected.Value = uint64(end-start) * 10
		}
		result[w] = durationWork{start, end, expected}
	}
	return result
}

func checkedAdd(dst *Counts, src Counts) error {
	maxInt := int(^uint(0) >> 1)
	if dst.Processed > maxInt-src.Processed || dst.Valid > maxInt-src.Valid || dst.Invalid > maxInt-src.Invalid || dst.Value > ^uint64(0)-src.Value {
		return fmt.Errorf("測試計數溢位，請縮短 min_duration")
	}
	dst.add(src)
	return nil
}
func multiplied(c Counts, n uint64) (Counts, error) {
	maxInt := uint64(^uint(0) >> 1)
	for _, v := range []int{c.Processed, c.Valid, c.Invalid} {
		if v != 0 && n > maxInt/uint64(v) {
			return Counts{}, fmt.Errorf("測試計數溢位")
		}
	}
	if c.Value != 0 && n > ^uint64(0)/c.Value {
		return Counts{}, fmt.Errorf("測試計數溢位")
	}
	return Counts{Processed: int(uint64(c.Processed) * n), Valid: int(uint64(c.Valid) * n), Invalid: int(uint64(c.Invalid) * n), Value: c.Value * n}, nil
}

// computeDuration starts workers once, waits until all are ready, then gives
// them a common deadline. Workers repeat their fixed partition without a
// between-pass barrier or a shared per-operation counter.
func computeDuration(ctx context.Context, c Config, cs Case, f fixture, plan []durationWork) (Counts, []uint64, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var ready, finished sync.WaitGroup
	var once sync.Once
	var first error
	start := make(chan struct{})
	var deadline time.Time
	results := make([]Counts, len(plan))
	passes := make([]uint64, len(plan))
	for w, work := range plan {
		ready.Add(1)
		finished.Add(1)
		go func(w int, work durationWork) {
			var local Counts
			var cycles uint64
			defer func() { results[w] = local; passes[w] = cycles; finished.Done() }()
			ready.Done()
			select {
			case <-ctx.Done():
				return
			case <-start:
			}
			fail := func(err error) { once.Do(func() { first = err; cancel() }) }
			for {
				for offset := work.start; offset < work.end; offset += batchSize {
					v, err := computeRange(ctx, cs, f, offset, min(offset+batchSize, work.end))
					if err == nil {
						err = checkedAdd(&local, v)
					}
					if err != nil {
						fail(err)
						return
					}
				}
				cycles++
				if !time.Now().Before(deadline) {
					return
				}
			}
		}(w, work)
	}
	ready.Wait()
	deadline = time.Now().Add(c.MinDuration)
	close(start)
	finished.Wait()
	if first != nil {
		return Counts{}, nil, first
	}
	if err := ctx.Err(); err != nil {
		return Counts{}, nil, err
	}
	var result Counts
	for _, v := range results {
		if err := checkedAdd(&result, v); err != nil {
			return Counts{}, nil, err
		}
	}
	return result, passes, nil
}
func checkDuration(plan []durationWork, passes []uint64, got Counts) error {
	if len(plan) != len(passes) {
		return fmt.Errorf("worker 計數不完整")
	}
	var expected Counts
	for i, work := range plan {
		if passes[i] == 0 {
			return fmt.Errorf("worker 未完成工作")
		}
		v, err := multiplied(work.expected, passes[i])
		if err != nil {
			return err
		}
		if err = checkedAdd(&expected, v); err != nil {
			return err
		}
	}
	if got != expected {
		return fmt.Errorf("duration 工作量或正確性計數不符")
	}
	return nil
}
