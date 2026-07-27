package sink

import (
	"testing"
	"github.com/Devopstrio/event-stream-hub/pkg/stream"
)

func TestExportBatchSuccess(t *testing.T) {
	exporter := NewMultiSinkExporter("aws-s3-analytics")
	records := []stream.StreamRecord{{ID: "rec-1"}}

	res, err := exporter.ExportBatch(records)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if res == "" {
		t.Error("expected non-empty export status")
	}
}

func TestExportBatchEmpty(t *testing.T) {
	exporter := NewMultiSinkExporter("aws-s3")
	_, err := exporter.ExportBatch(nil)
	if err == nil {
		t.Error("expected error for empty records, got nil")
	}
}
