package main

import (
	"testing"
	"time"
	"github.com/Devopstrio/event-stream-hub/pkg/filter"
	"github.com/Devopstrio/event-stream-hub/pkg/sink"
	"github.com/Devopstrio/event-stream-hub/pkg/stream"
)

func TestMainStreamHubPipeline(t *testing.T) {
	sp := stream.NewStreamProcessor(50)
	sf := filter.NewStreamFilter()
	exporter := sink.NewMultiSinkExporter("kafka-sink")

	batch := []stream.StreamRecord{
		{ID: "rec-test-1", Stream: "logs", Timestamp: time.Now()},
	}

	_, err := sp.ProcessBatch(batch)
	if err != nil {
		t.Fatalf("ingestion error: %v", err)
	}

	clean := sf.FilterRecords(batch)
	res, err := exporter.ExportBatch(clean)
	if err != nil {
		t.Fatalf("export error: %v", err)
	}

	if res == "" {
		t.Error("expected non-empty export result")
	}
}
