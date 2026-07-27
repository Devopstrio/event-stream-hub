# Event Stream Hub Architecture

The **Event Stream Hub** is a high-performance stream processing and log event router written in **pure Golang (Go)**.

![Event Stream Hub Architecture](images/architecture_diagram.jpg)

## Component Sequence Diagram

```mermaid
flowchart TD
    Source[High-Frequency Telemetry Producer] -->|1. Ingest Event Batch| Processor[Stream Processor Engine]
    Processor -->|2. Apply Deduplication & Rule Filters| Filter[Stream Filter Module]
    Filter --> IsBatchValid{Is Stream Batch Valid?}
    IsBatchValid -- Batch Invalid --> Drop[Drop Corrupted Payload]
    IsBatchValid -- Batch Valid --> Exporter[Multi-Sink Exporter Engine]
    Exporter -->|3. Export Records| Sink["Target Sinks (AWS S3 / Kafka / Elastic)"]
```

## Core Engine Packages

1. **Stream Processor (`pkg/stream/stream_processor.go`)**
   - Manages high-frequency batch ingestion, windowing, and payload parsing.

2. **Stream Filter (`pkg/filter/event_filter.go`)**
   - Applies deduplication rules and record validation checks.

3. **Multi-Sink Exporter (`pkg/sink/stream_sink.go`)**
   - Export connector engine targeting AWS S3 buckets, Kafka topics, and Elasticsearch.

4. **CLI Entrypoint (`main.go`)**
   - Command-line interface (`stream-hub`) for running batch stream processing.
