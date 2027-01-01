package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRenderPacketIgnoresUnrelatedBadTemplate(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"good.json": `{"scheme_id":"s","version":"1","fields":{"DOB":{"from":"dob"}}}`,
		"bad.json":  `{`,
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	req := RenderRequest{Template: "good.json", Data: map[string]any{"dob": "2006-05-01"}}
	if _, err := RenderPacket(root, req); err != nil {
		t.Fatalf("RenderPacket: %v", err)
	}
}

func TestRenderDurationHistogram(t *testing.T) {
	m := &WorkerMetrics{}
	m.renderDuration.observe(20 * time.Millisecond)
	out := m.Render()
	for _, want := range []string{
		`kenri_worker_render_duration_seconds_bucket{le="0.01"} 0`,
		`kenri_worker_render_duration_seconds_bucket{le="0.025"} 1`,
		`kenri_worker_render_duration_seconds_bucket{le="+Inf"} 1`,
		"kenri_worker_render_duration_seconds_count 1",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q", want)
		}
	}
}