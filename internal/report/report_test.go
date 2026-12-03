package report

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"time"
)

type notifyWriter struct {
	bytes.Buffer
	tick chan struct{}
}

func (w *notifyWriter) Write(p []byte) (int, error) {
	n, e := w.Buffer.Write(p)
	select {
	case w.tick <- struct{}{}:
	default:
	}
	return n, e
}

func TestProgressConcurrencyAndShutdown(t *testing.T) {
	w := &notifyWriter{tick: make(chan struct{}, 1)}
	r := newReporter(w, true, true, true, 10000, time.Millisecond)
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				r.Add(Stats{Generated: 1, Output: 1})
			}
		}()
	}
	wg.Wait()
	select {
	case <-w.tick:
	case <-time.After(3 * time.Second):
		t.Fatal("progress did not update")
	}
	if err := r.Finish(nil); err != nil {
		t.Fatal(err)
	}
	text := w.String()
	for _, want := range []string{"[進度]", "[摘要] 完成", "10000 / 10000", "100.00%"} {
		if !strings.Contains(text, want) {
			t.Fatal(text)
		}
	}
	select {
	case <-r.done:
	default:
		t.Fatal("ticker still running")
	}
}

func TestDisabledAndFailure(t *testing.T) {
	var w bytes.Buffer
	r := New(&w, true, false, false, 0)
	r.Add(Stats{Generated: 1})
	if err := r.Finish(nil); err != nil || w.Len() != 0 {
		t.Fatal(err, w.String())
	}
	stop := errors.New("work failed")
	r = New(&w, true, true, false, 0)
	if err := r.Finish(stop); !errors.Is(err, stop) {
		t.Fatal(err)
	}
	if text := w.String(); !strings.Contains(text, "未完成") || strings.Contains(text, "NaN") || strings.Contains(text, "Inf") {
		t.Fatal(text)
	}
	r = New(failingWriter{}, false, false, true, 0)
	if err := r.Finish(stop); !errors.Is(err, stop) || !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
