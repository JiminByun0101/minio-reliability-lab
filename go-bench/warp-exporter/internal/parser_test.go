package internal

import (
	"os"
	"testing"
)

func TestParseWarpPutSummary_GoldenSample(t *testing.T) {
	b, err := os.ReadFile("testdata/warp_put_sample.txt")
	if err != nil {
		t.Fatalf("read sample: %v", err)
	}

	s, err := ParseWarpPutSummary(string(b))
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	// Minimal sanity checks
	if s.AvgThroughputMiB <= 0 {
		t.Fatalf("expected throughput > 0, got %v", s.AvgThroughputMiB)
	}
	if s.AvgOpsPerSec <= 0 {
		t.Fatalf("expected ops/s > 0, got %v", s.AvgOpsPerSec)
	}
	if s.LatencyMs["p99"] <= 0 {
		t.Fatalf("expected p99 > 0, got %v", s.LatencyMs["p99"])
	}
}