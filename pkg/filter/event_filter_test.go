package filter

import (
	"testing"
	"github.com/Devopstrio/event-stream-hub/pkg/stream"
)

func TestFilterRecords(t *testing.T) {
	sf := NewStreamFilter()
	records := []stream.StreamRecord{
		{ID: "valid-1"},
		{ID: ""},
		{ID: "valid-2"},
	}

	filtered := sf.FilterRecords(records)
	if len(filtered) != 2 {
		t.Errorf("expected 2 valid records, got %d", len(filtered))
	}
}
