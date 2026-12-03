// Package report writes optional progress and summary diagnostics to stderr.
package report

import (
	"errors"
	"fmt"
	"io"
	"sync"
	"time"
)

// Stats separates input records, wildcard candidates, matches, and output rows.
// Output counts accepted writes, including rows still buffered by the caller.
type Stats struct {
	Generated, Inputs, Valid, Invalid uint64
	Patterns, Matched, Unmatched      uint64
	Candidates, Matches, Output       uint64
}

type Reporter struct {
	mu                           sync.Mutex
	stats                        Stats
	writer                       io.Writer
	generator, progress, summary bool
	total                        uint64
	started                      time.Time
	stop, done                   chan struct{}
	writeErr                     error
}

func New(w io.Writer, generator, progress, summary bool, total uint64) *Reporter {
	return newReporter(w, generator, progress, summary, total, time.Second)
}

func newReporter(w io.Writer, generator, progress, summary bool, total uint64, interval time.Duration) *Reporter {
	r := &Reporter{writer: w, generator: generator, progress: progress, summary: summary, total: total, started: time.Now()}
	if progress {
		r.stop = make(chan struct{})
		r.done = make(chan struct{})
		go func() {
			defer close(r.done)
			ticker := time.NewTicker(interval)
			defer ticker.Stop()
			for {
				select {
				case <-ticker.C:
					r.render("進度", "處理中")
				case <-r.stop:
					return
				}
			}
		}()
	}
	return r
}

func (r *Reporter) Add(d Stats) {
	if !r.progress && !r.summary {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stats.Generated += d.Generated
	r.stats.Inputs += d.Inputs
	r.stats.Valid += d.Valid
	r.stats.Invalid += d.Invalid
	r.stats.Patterns += d.Patterns
	r.stats.Matched += d.Matched
	r.stats.Unmatched += d.Unmatched
	r.stats.Candidates += d.Candidates
	r.stats.Matches += d.Matches
	r.stats.Output += d.Output
}

func (r *Reporter) render(kind, status string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.writeErr != nil {
		return
	}
	s := r.stats
	seconds := time.Since(r.started).Seconds()
	if seconds <= 0 {
		seconds = 1e-9
	}
	var err error
	if r.generator {
		percent := 100.0
		if r.total != 0 {
			percent = float64(s.Generated) / float64(r.total) * 100
		}
		_, err = fmt.Fprintf(r.writer, "[%s] %s：已產生 %d / %d 筆（%.2f%%），輸出 %d 筆，耗時 %.3f 秒，平均 %.0f 筆／秒\n", kind, status, s.Generated, r.total, percent, s.Output, seconds, float64(s.Generated)/seconds)
	} else {
		_, err = fmt.Fprintf(r.writer, "[%s] %s：輸入 %d 筆，一般字號成功 %d／失敗 %d，樣式 %d 筆（有符合 %d／無符合 %d），已檢查候選 %d 筆，符合字號 %d 筆，輸出 %d 筆，耗時 %.3f 秒，平均輸入 %.0f 筆／秒、候選 %.0f 筆／秒\n", kind, status, s.Inputs, s.Valid, s.Invalid, s.Patterns, s.Matched, s.Unmatched, s.Candidates, s.Matches, s.Output, seconds, float64(s.Inputs)/seconds, float64(s.Candidates)/seconds)
	}
	r.writeErr = err
}

// Finish must be called once after data writers have flushed and closed.
// It joins processing and diagnostic errors and stops the progress goroutine.
func (r *Reporter) Finish(workErr error) error {
	if r.progress {
		close(r.stop)
		<-r.done
	}
	status := "完成"
	if workErr != nil {
		status = "未完成"
	}
	if r.summary {
		r.render("摘要", status)
	} else if r.progress {
		r.render("進度", status)
	}
	return errors.Join(workErr, r.writeErr)
}
