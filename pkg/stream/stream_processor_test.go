package stream

import (
	"testing"
	"time"
)

func TestProcessBatchSuccess(t *testing.T) {
	sp := NewStreamProcessor(100)
	records := []StreamRecord{
		{ID: "rec-1", Stream: "telemetry", Timestamp: time.Now()},
		{ID: "rec-2", Stream: "telemetry", Timestamp: time.Now()},
	}

	count, err := sp.ProcessBatch(records)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if count != 2 {
		t.Errorf("expected count 2, got %d", count)
	}
}

func TestProcessBatchEmpty(t *testing.T) {
	sp := NewStreamProcessor(100)
	_, err := sp.ProcessBatch(nil)
	if err == nil {
		t.Error("expected error for empty batch, got nil")
	}
}
