package benchmark

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/wwin3286tw/tw_id_util/internal/identity"
)

var stopBatch = errors.New("batch complete")
var patterns = []string{"**********", "*1****6789", "A123456789", "A*00000000"}
var patternCounts = []uint64{520000000, 26000, 1, 0}

type Counts struct {
	Processed int    `json:"processed"`
	Valid     int    `json:"valid"`
	Invalid   int    `json:"invalid"`
	Value     uint64 `json:"value"`
}

func (c *Counts) add(v Counts) {
	c.Processed += v.Processed
	c.Valid += v.Valid
	c.Invalid += v.Invalid
	c.Value += v.Value
}

type fixture struct {
	ids      []string
	verify   []string
	raw      []byte
	expected Counts
}

func generateBatch(ctx context.Context, start, end int, emit func(string) error) error {
	n := 0
	done := ctx.Done()
	err := identity.Match(fmt.Sprintf("A1%04d****", start/batchSize), func(id string) error {
		if n%64 == 0 {
			select {
			case <-done:
				return ctx.Err()
			default:
			}
		}
		if err := emit(id); err != nil {
			return err
		}
		n++
		if n == end-start {
			return stopBatch
		}
		return nil
	})
	if errors.Is(err, stopBatch) {
		return nil
	}
	return err
}
func makeFixture(ctx context.Context, c Config) (fixture, error) {
	f := fixture{ids: make([]string, 0, c.Records), verify: make([]string, 0, c.Records), raw: make([]byte, 0, c.Records*11)}
	for start := 0; start < c.Records; start += batchSize {
		err := generateBatch(ctx, start, min(start+batchSize, c.Records), func(id string) error {
			if !identity.Valid(id) {
				return fmt.Errorf("fixture 產生無效字號")
			}
			i := len(f.ids)
			f.ids = append(f.ids, id)
			f.raw = append(f.raw, id...)
			f.raw = append(f.raw, '\n')
			kind := c.VerifyCase
			if kind == "mixed" {
				kind = "valid"
				if i%20 == 0 {
					kind = "checksum"
				} else if i%20 == 1 {
					kind = "format"
				}
			}
			altered := id
			if kind == "checksum" {
				b := []byte(id)
				b[9] = '0' + (b[9]-'0'+1)%10
				altered = string(b)
			} else if kind == "format" {
				altered = "!" + id[1:]
			}
			f.verify = append(f.verify, altered)
			f.expected.Processed++
			if kind == "valid" {
				f.expected.Valid++
			} else {
				f.expected.Invalid++
			}
			return nil
		})
		if err != nil {
			return fixture{}, err
		}
	}
	return f, nil
}

func parallel(ctx context.Context, n, workers int, fn func(context.Context, int, int) (Counts, error)) (Counts, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	type task struct{ start, end int }
	jobs := make(chan task, workers)
	results := make([]Counts, workers)
	var wg sync.WaitGroup
	var first error
	var once sync.Once
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			var local Counts
			defer func() { results[w] = local; wg.Done() }()
			for {
				select {
				case <-ctx.Done():
					return
				case job, ok := <-jobs:
					if !ok {
						return
					}
					v, err := fn(ctx, job.start, job.end)
					if err != nil {
						once.Do(func() { first = err; cancel() })
						return
					}
					local.add(v)
				}
			}
		}(w)
	}
send:
	for start := 0; start < n; start += batchSize {
		select {
		case <-ctx.Done():
			break send
		case jobs <- task{start, min(start+batchSize, n)}:
		}
	}
	close(jobs)
	wg.Wait()
	if first != nil {
		return Counts{}, first
	}
	if err := ctx.Err(); err != nil {
		return Counts{}, err
	}
	var result Counts
	for _, v := range results {
		result.add(v)
	}
	return result, nil
}
func compute(ctx context.Context, c Config, cs Case, f fixture) (Counts, error) {
	return parallel(ctx, c.Records, cs.EffectiveWorkers, func(ctx context.Context, start, end int) (Counts, error) { return computeRange(ctx, cs, f, start, end) })
}

func computeRange(ctx context.Context, cs Case, f fixture, start, end int) (Counts, error) {
	var result Counts
	if err := ctx.Err(); err != nil {
		return result, err
	}
	if cs.Mode == "generate" {
		err := generateBatch(ctx, start, end, func(string) error { result.Processed++; return nil })
		return result, err
	}
	for i := start; i < end; i++ {
		result.Processed++
		switch cs.Mode {
		case "verify":
			if identity.Valid(f.verify[i]) {
				result.Valid++
			} else {
				result.Invalid++
			}
		case "count":
			n, err := identity.Count(patterns[i%len(patterns)])
			if err != nil {
				return result, err
			}
			result.Value += n
		case "mask":
			s, err := identity.Mask(f.ids[i], 2)
			if err != nil {
				return result, err
			}
			result.Value += uint64(len(s))
		}
	}
	return result, nil
}
func checkCounts(c Config, cs Case, got Counts, f fixture) error {
	if got.Processed != c.Records {
		return fmt.Errorf("處理筆數錯誤：%d，預期 %d", got.Processed, c.Records)
	}
	switch cs.Mode {
	case "verify":
		if got.Valid != f.expected.Valid || got.Invalid != f.expected.Invalid {
			return fmt.Errorf("驗證計數錯誤")
		}
	case "read":
		if got.Valid != c.Records || got.Invalid != 0 {
			return fmt.Errorf("讀取驗證計數錯誤")
		}
	case "count":
		var expected uint64
		for i := 0; i < c.Records; i++ {
			expected += patternCounts[i%len(patternCounts)]
		}
		if got.Value != expected {
			return fmt.Errorf("組合數計算錯誤")
		}
	case "mask":
		if got.Value != uint64(c.Records)*10 {
			return fmt.Errorf("遮罩結果長度錯誤")
		}
	}
	return nil
}
