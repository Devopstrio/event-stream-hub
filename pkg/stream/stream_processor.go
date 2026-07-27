package stream

import (
	"fmt"
	"time"
)

// StreamRecord represents a single high-frequency event stream payload
type StreamRecord struct {
	ID        string                 `json:"id"`
	Stream    string                 `json:"stream"`
	Payload   map[string]interface{} `json:"payload"`
	Timestamp time.Time              `json:"timestamp"`
}

// StreamProcessor manages batch ingestion and windowing
type StreamProcessor struct {
	batchSize int
}

// NewStreamProcessor creates a new StreamProcessor instance
func NewStreamProcessor(batchSize int) *StreamProcessor {
	return &StreamProcessor{batchSize: batchSize}
}

// ProcessBatch processes a batch of event stream records
func (sp *StreamProcessor) ProcessBatch(records []StreamRecord) (int, error) {
	if len(records) == 0 {
		return 0, fmt.Errorf("cannot process empty stream batch")
	}

	return len(records), nil
}
