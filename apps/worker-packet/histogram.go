package main

import (
	"fmt"
	"io"
	"strconv"
	"sync"
	"time"
)

// Same bounds as requestDurationBuckets in apps/api.
var renderDurationBuckets = [...]float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10}

type durationHistogram struct {
	mu      sync.Mutex
	buckets [len(renderDurationBuckets)]uint64
	count   uint64
	sum     float64
}

func (h *durationHistogram) observe(d time.Duration) {
	secs := d.Seconds()
	h.mu.Lock()
	defer h.mu.Unlock()
	h.count++
	h.sum += secs
	for i, bound := range renderDurationBuckets {
		if secs <= bound {
			h.buckets[i]++
		}
	}
}

func (h *durationHistogram) write(w io.Writer) {
	const name = "kenri_worker_render_duration_seconds"
	h.mu.Lock()
	defer h.mu.Unlock()
	fmt.Fprintf(w, "# HELP %s Render request duration in seconds.\n# TYPE %s histogram\n", name, name)
	for i, bound := range renderDurationBuckets {
		fmt.Fprintf(w, "%s_bucket{le=%q} %d\n", name, strconv.FormatFloat(bound, 'f', -1, 64), h.buckets[i])
	}
	fmt.Fprintf(w, "%s_bucket{le=\"+Inf\"} %d\n", name, h.count)
	fmt.Fprintf(w, "%s_sum %s\n", name, strconv.FormatFloat(h.sum, 'g', -1, 64))
	fmt.Fprintf(w, "%s_count %d\n", name, h.count)
}