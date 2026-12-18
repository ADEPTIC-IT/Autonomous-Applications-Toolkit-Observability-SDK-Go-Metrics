// SPDX-FileCopyrightText: Reply S.p.A. (https://www.reply.com/contents/Reply_Company_Information_it.pdf)
//
// SPDX-License-Identifier: Apache-2.0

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

	// Initialize logger
	log.Println("Starting OTEL SDK example...")

	// Create SDK with new API
	err := metrics.New(ctx,
		metrics.WithServiceInfo("ran-metrics-service", "1.0.0"),
		metrics.WithEndpoint("localhost:4318"),
		metrics.WithInsecure(true),
		metrics.WithMeterName("ran-metrics"),
		metrics.WithInterval(15*time.Second),
		metrics.WithSource("5g-core"),
		metrics.WithSite("site-123"),
		metrics.WithCloudProvider("aws"),
		metrics.WithApplication("ran-monitoring"),
		metrics.WithPriority("high"),
		metrics.WithType("5g"),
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

	// Example 1: Simple metric recording with new options pattern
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

	// Example 2: Counter with attributes
	err = metrics.RecordCounter(
		metrics.WithMetricKey("ran.connection_attempts"),
		metrics.WithMetricValue(1),
		metrics.WithAttributes(map[string]any{
			"connectivity_type": "5g",
			"node_id":           "dep-bandwidth-reporter-vxlan-1-689989796d-7gfnw",
			"slice_id":          "vxlan-1",
		}),
		metrics.WithDescription("Number of connection attempts"),
	)
	if err != nil {
		log.Printf("Failed to record counter: %v", err)
	}

	err = metrics.RecordCounter(
		metrics.WithMetricKey("ran.connection_attempts"),
		metrics.WithMetricValue(1),
		metrics.WithAttributes(map[string]any{
			"connectivity_type": "5g",
			"node_id":           "dep-bandwidth-reporter-vxlan-1-689989796d-7gfnw",
			"slice_id":          "vxlan-1",
		}),
		metrics.WithDescription("Number of connection attempts"),
	)
	if err != nil {
		log.Printf("Failed to record counter: %v", err)
	}

	err = metrics.RecordCounter(
		metrics.WithMetricKey("ran.connection_attempts"),
		metrics.WithMetricValue(1),
		metrics.WithAttributes(map[string]any{
			"connectivity_type": "5g",
			"node_id":           "dep-bandwidth-reporter-vxlan-1-689989796d-7gfnw",
			"slice_id":          "vxlan-1",
		}),
		metrics.WithDescription("Number of connection attempts"),
	)
	if err != nil {
		log.Printf("Failed to record counter: %v", err)
	}

	// Example 3: Batch recording using helper functions
	records := []metrics.Record{
		metrics.NewGaugeRecord(
			metrics.WithMetricKey("ran.bandwidth"),
			metrics.WithMetricValue(1000.2),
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

	err = metrics.RecordBatch(records...)
	if err != nil {
		log.Printf("Failed to record batch metrics: %v", err)
	}

	// // Start Runtime Metrics (Go process metrics)
	// // Note: SDK must be initialized first, provider is retrieved internally
	// log.Println("Starting runtime metrics collection...")
	// if err := metrics.StartRuntimeMetrics(); err != nil {
	// 	log.Fatalf("Failed to start runtime metrics: %v", err)
	// }
	// log.Println("Runtime metrics collection started")

	// // Start Host Metrics (System-level metrics)
	// log.Println("Starting host metrics collection...")
	// if err := metrics.StartHostMetrics(); err != nil {
	// 	log.Fatalf("Failed to start host metrics: %v", err)
	// }
	// log.Println("Host metrics collection started")

	// log.Println("OTEL SDK example completed successfully")

	// select {}
}
