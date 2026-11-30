package main

import "testing"

func TestSummarizeUsesNearestRankP95AndKeepsColdRunDistinct(t *testing.T) {
	values := make([]sample, 20)
	for i := range values {
		memory := int64(i + 1)
		values[i] = sample{WallMS: float64(i + 1), CPUMS: float64(i + 1), PeakRSSBytes: &memory}
	}
	got := summarize("warm", values)
	if got.MedianWallMS != 10.5 || got.P95WallMS == nil || *got.P95WallMS != 19 ||
		got.MedianCPUMS != 10.5 || got.PeakRSSBytes == nil || *got.PeakRSSBytes != 20 {
		t.Fatalf("unexpected summary: %+v", got)
	}
	if cold := summarize("cold", values[:1]); cold.P95WallMS != nil {
		t.Fatalf("single cold sample has p95: %+v", cold)
	}
}
