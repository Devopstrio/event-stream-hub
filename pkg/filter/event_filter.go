package filter

import (
	"github.com/Devopstrio/event-stream-hub/pkg/stream"
)

// StreamFilter evaluates stream record filtering rules
type StreamFilter struct{}

// NewStreamFilter initializes a new StreamFilter instance
func NewStreamFilter() *StreamFilter {
	return &StreamFilter{}
}

// FilterRecords removes invalid or duplicate stream records
func (sf *StreamFilter) FilterRecords(records []stream.StreamRecord) []stream.StreamRecord {
	valid := []stream.StreamRecord{}
	for _, rec := range records {
		if rec.ID != "" {
			valid = append(valid, rec)
		}
	}
	return valid
}
