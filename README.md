<!--
SPDX-FileCopyrightText: Reply S.p.A. (https://www.reply.com/contents/Reply_Company_Information_it.pdf)

SPDX-License-Identifier: Apache-2.0
-->

# Observability SDK - Go (Metrics)

An OpenTelemetry SDK wrapper for metrics collection with OTLP export.

## Features

- **OTLP Integration**: Automatically exports metrics to an OpenTelemetry Collector
- **Instrument Kinds**: Gauge, Counter and Histogram recording
- **Batch Recording**: Build multiple records and flush them in a single call
- **Runtime Metrics**: Go process metrics (heap memory, CPU, goroutines)
- **Host Metrics**: System-level metrics (CPU utilization, memory, network IO, processes)
- **Flexible Configuration**: Service metadata, endpoint, interval, and custom attribute fields
- **Robust Implementation**: Graceful shutdown and data flushing
- **Full Compatibility**: 100% OTEL-compliant data model

## Metrics Manager - API Reference

### Basic methods

- `New(ctx, options...)` - Initialize the SDK (singleton) and exporter
- `RecordGauge(opts...)` - Record a gauge metric
- `RecordCounter(opts...)` - Record a counter metric
- `RecordHistogram(opts...)` - Record a histogram metric
- `RecordBatch(records...)` - Record multiple metrics in a batch
- `StartRuntimeMetrics()` - Start collecting Go runtime metrics
- `StartHostMetrics()` - Start collecting host/system metrics
- `Close()` - Gracefully shutdown the metrics manager, flushing any pending data

### Batch record builders

- `NewGaugeRecord(opts...)` - Build a Gauge record for a batch
- `NewCounterRecord(opts...)` - Build a Counter record for a batch
- `NewHistogramRecord(opts...)` - Build a Histogram record for a batch

> [!NOTE]
>
> Context and SDK instances are managed at package level.
> On initialization the context MUST be passed, and will be re-used internally.

## Installation

```bash
go get github.com/ADEPTIC-IT/Autonomous-Applications-Toolkit-Observability-SDK-Go-Metrics@latest
```

## Quick Start

### Usage

```go
package main

import (
	"context"
	"log"
	"time"

	"github.com/ADEPTIC-IT/Autonomous-Applications-Toolkit-Observability-SDK-Go-Metrics/src/metrics"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Create the SDK
	err := metrics.New(ctx,
		metrics.WithServiceInfo("ran-metrics-service", "1.0.0"),
		metrics.WithEndpoint("http://localhost:4318"),
		metrics.WithMeterName("ran-metrics"),
		metrics.WithInterval(15*time.Second),
		metrics.WithSource("5g-core"),
		metrics.WithSite("site-123"),
		metrics.WithCloudProvider("aws"),
		metrics.WithApplication("ran-monitoring"),
		metrics.WithPriority("high"),
		metrics.WithType("metric"),
		metrics.WithStandardRef(map[string]string{
			"spec": "OpenTelemetry",
		}),
	)
	if err != nil {
		log.Fatalf("Failed to create SDK: %v", err)
	}
	defer func() {
		if err := metrics.Close(); err != nil {
			log.Printf("Failed to close SDK: %v", err)
		}
	}()

	// Simple metric recording
	err = metrics.RecordGauge(
		metrics.WithMetricKey("ran.rsrp"),
		metrics.WithMetricValue(-41.4),
		metrics.WithAttributes(map[string]any{
			"connectivity_type": "5g",
			"node_id":           "dep-bandwidth-reporter-vxlan-1-689989796d-7gfnw",
			"slice_id":          "vxlan-1",
		}),
		metrics.WithDescription("Radio Signal Received Power"),
		metrics.WithUnit("dBm"),
	)
	if err != nil {
		log.Printf("Failed to record RSRP gauge: %v", err)
	}

	// Start Go runtime metrics collection
	if err := metrics.StartRuntimeMetrics(); err != nil {
		log.Printf("Failed to start runtime metrics: %v", err)
	}

	// Start host/system metrics collection
	if err := metrics.StartHostMetrics(); err != nil {
		log.Printf("Failed to start host metrics: %v", err)
	}
}
```

## Advanced Usage

### Batch Metrics Recording

```go
// Create multiple metric records
records := []metrics.Record{
	metrics.NewGaugeRecord(
		metrics.WithMetricKey("ran.bandwidth"),
		metrics.WithMetricValue(1000.0),
		metrics.WithAttributes(map[string]any{
			"connectivity_type": "5g",
			"node_id":           "dep-bandwidth-reporter-vxlan-1-689989796d-7gfnw",
			"slice_id":          "vxlan-1",
		}),
		metrics.WithDescription("Available bandwidth"),
		metrics.WithUnit("Mbps"),
	),
	metrics.NewHistogramRecord(
		metrics.WithMetricKey("ran.latency"),
		metrics.WithMetricValue(15.5),
		metrics.WithAttributes(map[string]any{
			"connectivity_type": "5g",
			"node_id":           "dep-bandwidth-reporter-vxlan-1-689989796d-7gfnw",
			"slice_id":          "vxlan-1",
		}),
		metrics.WithDescription("Network latency"),
		metrics.WithUnit("ms"),
	),
	metrics.NewGaugeRecord(
		metrics.WithMetricKey("ran.prb_usage"),
		metrics.WithMetricValue(75.2),
		metrics.WithAttributes(map[string]any{
			"connectivity_type": "5g",
			"node_id":           "dep-bandwidth-reporter-vxlan-1-689989796d-7gfnw",
			"slice_id":          "vxlan-1",
		}),
		metrics.WithDescription("Physical Resource Block usage"),
		metrics.WithUnit("%"),
	),
}

// Record all metrics in a batch
err = metrics.RecordBatch(records...)
if err != nil {
	log.Printf("Failed to record batch metrics: %v", err)
}
```

### Configuration Options

```go
err := metrics.New(ctx,
	// Service identification
	metrics.WithServiceInfo("ran-metrics-collector", "2.1.0"),

	// Endpoint configuration
	metrics.WithEndpoint("http://otel-collector:4318"),

	// Metrics configuration
	metrics.WithMeterName("ran-metrics"),
	metrics.WithInterval(10*time.Second),

	// Custom attribute fields

	// Identifier of source system/component
	metrics.WithSource("5g-core"),

	// Physical/logical location or cluster name
	metrics.WithSite("site-123"),

	// Cloud provider name or on_premise
	metrics.WithCloudProvider("aws"),

	// Application or workload name
	metrics.WithApplication("ran-monitoring"),

	// Optional priority for filtering/routing
	metrics.WithPriority("high"),

	// Message type (log, metric, alarm, etc.)
	metrics.WithType("metric"),

	// (Optional) Reference to applicable standard
	metrics.WithStandardRef(map[string]string{
		"spec": "OpenTelemetry",
	}),
)
```

### Metric Options

```go
err = metrics.RecordGauge(
	// Set metric key name
	metrics.WithMetricKey("ran.rsrp"),

	// Set metric value
	metrics.WithMetricValue(-41.4),

	// Set metric attributes
	metrics.WithAttributes(map[string]any{
		"connectivity_type": "5g",
		"node_id":           "dep-bandwidth-reporter-vxlan-1-689989796d-7gfnw",
		"slice_id":          "vxlan-1",
	}),

	// Set metric description
	metrics.WithDescription("Radio Signal Received Power"),

	// Set metric unit
	metrics.WithUnit("dBm"),
)
```

## Examples

The [examples/](examples/) directory contains a runnable demo application and a `docker-compose.yaml` stack (Kafka + OTel collector) to test the SDK locally.

## OpenTelemetry Collector Config

Here's a basic OpenTelemetry Collector config, which uses filters for processors to split messages into different topics, based on metric names.

```yaml
extensions:
  health_check:
    endpoint: 0.0.0.0:13133
    path: "/metrics"

receivers:
  otlp:
    protocols:
      http:
        endpoint: 0.0.0.0:4318

processors:
  batch:
    timeout: 100ms
    send_batch_size: 1
    send_batch_max_size: 1

  filter/bandwidth:
    metrics:
      include:
        match_type: strict
        metric_names:
          - "ran.bandwidth"

  filter/latency:
    metrics:
      include:
        match_type: strict
        metric_names:
          - "ran.latency"

exporters:
  debug:
    verbosity: detailed
    sampling_initial: 5  # Log first 5 requests
    sampling_thereafter: 1  # Then log every request

  kafka/bandwidth:
    brokers: ["${KAFKA_BROKERS}"]
    topic: "observability.metrics.bandwidth"
    encoding: "otlp_json"
    retry_on_failure:
      enabled: true
      initial_interval: 5s
      max_interval: 30s
      max_elapsed_time: 120s

  kafka/latency:
    brokers: ["${KAFKA_BROKERS}"]
    topic: "observability.metrics.latency"
    encoding: "otlp_json"
    retry_on_failure:
      enabled: true
      initial_interval: 5s
      max_interval: 30s
      max_elapsed_time: 120s

service:
  extensions: [health_check]
  pipelines:
    metrics/bandwidth:
      receivers: [otlp]
      processors: [filter/bandwidth, batch]
      exporters: [kafka/bandwidth]

    metrics/latency:
      receivers: [otlp]
      processors: [filter/latency, batch]
      exporters: [kafka/latency]

  telemetry:
    logs:
      level: info  # Reduce from debug to info level
```

## License

This project is licensed under the Apache License, Version 2.0.
See [LICENSE](LICENSE).
