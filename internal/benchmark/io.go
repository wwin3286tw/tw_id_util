package benchmark

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"

	"github.com/wwin3286tw/tw_id_util/internal/identity"
	"github.com/wwin3286tw/tw_id_util/internal/idfile"
)

type filePart struct {
	path       string
	start, end int
}

func parts(dir string, c Config, cs Case) []filePart {
	n := 1
	if cs.Layout == "sharded" {
		n = cs.EffectiveWorkers
	}
	result := make([]filePart, n)
	for i := range result {
		result[i] = filePart{filepath.Join(dir, fmt.Sprintf("part-%03d.%s", i, cs.Format)), c.Records * i / n, c.Records * (i + 1) / n}
	}
	return result
}
func writePart(ctx context.Context, p filePart, f fixture, syncFile bool) error {
	return idfile.WriteWithSync(p.path, nil, func(w io.Writer) error {
		for start := p.start; start < p.end; start += batchSize {
			if err := ctx.Err(); err != nil {
				return err
			}
			end := min(start+batchSize, p.end)
			if _, err := w.Write(f.raw[start*11 : end*11]); err != nil {
				return err
			}
		}
		return nil
	}, syncFile)
}
func ioWork(ctx context.Context, c Config, cs Case, f fixture, files []filePart) (Counts, error) {
	if cs.Mode == "pipeline" {
		var result Counts
		err := idfile.WriteWithSync(files[0].path, nil, func(w io.Writer) error {
			return pipeline(ctx, c.Records, cs.EffectiveWorkers, func(data []byte) error {
				if _, err := w.Write(data); err != nil {
					return err
				}
				result.Processed += len(data) / 11
				return nil
			})
		}, cs.Sync == "end")
		return result, err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var wg sync.WaitGroup
	var first error
	var once sync.Once
	counts := make([]Counts, len(files))
	for i, p := range files {
		wg.Add(1)
		go func(i int, p filePart) {
			var local Counts
			defer func() { counts[i] = local; wg.Done() }()
			var err error
			if cs.Mode == "disk" {
				err = writePart(ctx, p, f, cs.Sync == "end")
				if err == nil {
					local.Processed = p.end - p.start
				}
			} else {
				err = idfile.Read(p.path, func(id string) error {
					if local.Processed%batchSize == 0 {
						if err := ctx.Err(); err != nil {
							return err
						}
					}
					local.Processed++
					if identity.Valid(id) {
						local.Valid++
					} else {
						local.Invalid++
					}
					return nil
				})
			}
			if err != nil {
				once.Do(func() { first = err; cancel() })
			}
		}(i, p)
	}
	wg.Wait()
	if first != nil {
		return Counts{}, first
	}
	if err := ctx.Err(); err != nil {
		return Counts{}, err
	}
	var result Counts
	for _, v := range counts {
		result.add(v)
	}
	return result, nil
}

// pipeline bounds all scheduled but unconsumed batches, including out-of-order
// results. A slow first batch cannot cause unbounded accumulation.
func pipeline(ctx context.Context, n, workers int, consume func([]byte) error) error {
	parent := ctx
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	type job struct{ seq, start, end int }
	type batch struct {
		seq  int
		data []byte
	}
	jobs := make(chan job, workers)
	out := make(chan batch, workers)
	window := make(chan struct{}, 2*workers)
	var wg sync.WaitGroup
	var once sync.Once
	var first error
	fail := func(err error) { once.Do(func() { first = err; cancel() }) }
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(jobs)
		for start := 0; start < n; start += batchSize {
			select {
			case window <- struct{}{}:
			case <-ctx.Done():
				return
			}
			select {
			case jobs <- job{start / batchSize, start, min(start+batchSize, n)}:
			case <-ctx.Done():
				return
			}
		}
	}()
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case j, ok := <-jobs:
					if !ok {
						return
					}
					data := make([]byte, 0, (j.end-j.start)*11)
					err := generateBatch(ctx, j.start, j.end, func(id string) error { data = append(data, id...); data = append(data, '\n'); return nil })
					if err != nil {
						fail(err)
						return
					}
					select {
					case out <- batch{j.seq, data}:
					case <-ctx.Done():
						return
					}
				}
			}
		}()
	}
	pending := make(map[int][]byte)
	next := 0
loop:
	for next < (n+batchSize-1)/batchSize {
		select {
		case <-ctx.Done():
			break loop
		case b := <-out:
			pending[b.seq] = b.data
			for {
				data, ok := pending[next]
				if !ok {
					break
				}
				if err := consume(data); err != nil {
					fail(err)
					break loop
				}
				delete(pending, next)
				next++
				<-window
			}
		}
	}
	cancel()
	wg.Wait()
	if first != nil {
		return first
	}
	// Our own final cancel is not an error; completion is checked explicitly.
	if next != (n+batchSize-1)/batchSize {
		if err := parent.Err(); err != nil {
			return err
		}
		return context.Canceled
	}
	return nil
}

func verifyFiles(ctx context.Context, files []filePart, f fixture) (int64, string, error) {
	var size int64
	digest := sha256.New()
	for _, p := range files {
		info, err := os.Stat(p.path)
		if err != nil {
			return 0, "", err
		}
		size += info.Size()
		i := p.start
		err = idfile.Read(p.path, func(id string) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			if i >= p.end || id != f.ids[i] || !identity.Valid(id) {
				return fmt.Errorf("寫入內容、排序或字號驗證錯誤")
			}
			digest.Write([]byte(id))
			digest.Write([]byte{'\n'})
			i++
			return nil
		})
		if err != nil {
			return 0, "", err
		}
		if i != p.end {
			return 0, "", fmt.Errorf("檔案筆數錯誤")
		}
	}
	expected := sha256.Sum256(f.raw)
	got := digest.Sum(nil)
	if hex.EncodeToString(got) != hex.EncodeToString(expected[:]) {
		return 0, "", fmt.Errorf("檔案摘要錯誤")
	}
	return size, hex.EncodeToString(got), nil
}
