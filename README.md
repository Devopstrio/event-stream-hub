<div align="center">

<img src="https://raw.githubusercontent.com/Devopstrio/.github/main/assets/Browser_logo.png" height="90" alt="Devopstrio Logo" />

# event-stream-hub

### High-Performance Golang Stream Processing Hub & Log Event Router

[![Build Status](https://img.shields.io/badge/Build-Passing-brightgreen?style=flat-square)](https://devopstrio.co.uk)
[![Go Version](https://img.shields.io/badge/Go-1.22%2B-00ADD8.svg?style=flat-square)](https://go.dev)
[![Stream Processing](https://img.shields.io/badge/Stream-High_Throughput-623CE4?style=flat-square)](https://devopstrio.co.uk)

</div>

---

## ⚡ Technical Overview & Hub Scope

The **Event Stream Hub** is a high-performance stream processing and log event router written in **pure Golang (Go)**.

It ingests high-frequency telemetry, applies stream windowing and deduplication filters, and routes clean event records to multi-cloud storage sinks (AWS S3, Kafka, Elasticsearch).

![Event Stream Hub Architecture](docs/images/architecture_diagram.jpg)

---

## 🔄 Stream Processing Sequence Flow

```mermaid
flowchart TD
    Source[High-Frequency Telemetry Producer] -->|1. Ingest Event Batch| Processor[Stream Processor Engine]
    Processor -->|2. Apply Deduplication & Rule Filters| Filter[Stream Filter Module]
    Filter --> IsBatchValid{Is Stream Batch Valid?}
    IsBatchValid -- Batch Invalid --> Drop[Drop Corrupted Payload]
    IsBatchValid -- Batch Valid --> Exporter[Multi-Sink Exporter Engine]
    Exporter -->|3. Export Records| Sink["Target Sinks (AWS S3 / Kafka / Elastic)"]
```

---

## 📂 Repository Directory Layout

```
event-stream-hub/
├── .github/
│   └── workflows/
│       └── stream-ci.yml        # Go CI test pipeline
├── docs/
│   ├── ARCHITECTURE.md          # Architectural specification document
│   ├── deployment-guide.md      # Integration & CLI manual
│   └── images/
│       └── architecture_diagram.jpg # Visual blueprint diagram
├── go.mod                       # Go module manifest
├── go.sum                       # Tracked checksum lockfile
├── main.go                      # Go CLI entrypoint (stream-hub)
├── main_test.go                 # Integration test suite
├── pkg/
│   ├── stream/
│   │   ├── stream_processor.go  # Batch ingestion engine
│   │   └── stream_processor_test.go # Stream processor unit tests
│   ├── filter/
│   │   ├── event_filter.go      # Stream filtering rules
│   │   └── event_filter_test.go # Stream filter unit tests
│   └── sink/
│       ├── stream_sink.go       # Multi-sink export connectors
│       └── stream_sink_test.go  # Stream sink unit tests
├── .gitignore                   # Git ignore file
└── README.md                    # Engine documentation
```

---

## 🚀 Quick Start Guide

### 1. Installation & Binary Compilation

```bash
# Clone repository
git clone https://github.com/Devopstrio/event-stream-hub.git
cd event-stream-hub

# Build Go binary
go build -o stream-hub main.go
```

### 2. Execute Stream Processor

```bash
./stream-hub
```

### 3. Run Native Go Test Suite

```bash
go test -v ./...
```

<div align="center">

<sub>&copy; 2026 Devopstrio &mdash; Engineering Uninterrupted Global Workforce Productivity.</sub>

</div>
