# Developer & Integration Guide: Event Stream Hub

This guide outlines installation, Golang compilation, stream batch execution, and testing.

## 1. Installation

```bash
git clone https://github.com/Devopstrio/event-stream-hub.git
cd event-stream-hub

# Build Go binary
go build -o stream-hub main.go
```

## 2. Running Stream Hub CLI

```bash
./stream-hub
```

## 3. Running Go Unit Test Suite

```bash
go test -v ./...
```
