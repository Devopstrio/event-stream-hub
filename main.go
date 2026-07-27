package main

import (
	"fmt"
	"os"
	"time"

	"github.com/Devopstrio/event-stream-hub/pkg/filter"
	"github.com/Devopstrio/event-stream-hub/pkg/sink"
	"github.com/Devopstrio/event-stream-hub/pkg/stream"
)

func main() {
	fmt.Println("==================================================")
	fmt.Println("  Devopstrio Event Stream Hub (stream-hub)")
	fmt.Println("==================================================")

	sp := stream.NewStreamProcessor(100)
	sf := filter.NewStreamFilter()
	exporter := sink.NewMultiSinkExporter("AWS_S3_DATA_LAKE")

	rawBatch := []stream.StreamRecord{
		{ID: "evt-001", Stream: "telemetry-metrics", Timestamp: time.Now()},
		{ID: "evt-002", Stream: "telemetry-metrics", Timestamp: time.Now()},
	}

	fmt.Printf("[1/3] Ingesting Stream Batch (%d records)\n", len(rawBatch))
	count, err := sp.ProcessBatch(rawBatch)
	if err != nil {
		fmt.Printf("Stream ingestion failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("[2/3] Ingested & Windowed: %d records\n", count)
	cleanBatch := sf.FilterRecords(rawBatch)

	exportRes, err := exporter.ExportBatch(cleanBatch)
	if err != nil {
		fmt.Printf("[3/3] Export failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("[3/3] Sink Export Status: %s\n", exportRes)
	fmt.Println("--------------------------------------------------")
	fmt.Println("SUCCESS: High-Throughput Event Stream Processed & Exported!")
}
