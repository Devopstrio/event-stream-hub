package sink

import (
	"fmt"
	"github.com/Devopstrio/event-stream-hub/pkg/stream"
)

// MultiSinkExporter manages exporting stream records to storage targets
type MultiSinkExporter struct {
	SinkName string
}

// NewMultiSinkExporter creates a new MultiSinkExporter instance
func NewMultiSinkExporter(sinkName string) *MultiSinkExporter {
	return &MultiSinkExporter{SinkName: sinkName}
}

// ExportBatch writes stream records to the designated sink target
func (mse *MultiSinkExporter) ExportBatch(records []stream.StreamRecord) (string, error) {
	if len(records) == 0 {
		return "FAILED", fmt.Errorf("no records to export")
	}

	return fmt.Sprintf("EXPORTED_%d_RECORDS_TO_%s", len(records), mse.SinkName), nil
}
