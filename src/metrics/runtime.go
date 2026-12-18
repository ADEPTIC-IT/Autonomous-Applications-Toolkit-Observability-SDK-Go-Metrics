// SPDX-FileCopyrightText: Reply S.p.A. (https://www.reply.com/contents/Reply_Company_Information_it.pdf)
//
// SPDX-License-Identifier: Apache-2.0

package metrics

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"

	"go.opentelemetry.io/otel/metric"
)

// RuntimeMetrics collects Go runtime metrics using Observable instruments
// The metrics are collected automatically by the SDK when exporting
type RuntimeMetrics struct {
	sdk                     *metricsSDK
	minReadMemStatsInterval time.Duration
	lastMemStatsRead        time.Time
	memStatsMu              sync.Mutex
	cachedMemStats          runtime.MemStats
}

// StartRuntimeMetrics initializes and registers Observable runtime metrics
// Metrics are collected automatically by the SDK at export time.
//
// Exported metrics:
//
// - process.runtime.memory.usage
//
// Returns an error if registration fails or SDK is not initialized.
func StartRuntimeMetrics() error {
	// Ensure SDK is initialized
	sdk, err := getSingleton()
	if err != nil {
		return fmt.Errorf("SDK must be initialized before starting runtime metrics: %w", err)
	}

	rm := &RuntimeMetrics{
		sdk:                     sdk,
		minReadMemStatsInterval: sdk.interval,
	}

	// Register Observable gauge for heap memory
	// The callback will be invoked by the SDK when collecting metrics for export
	err = sdk.RegisterInt64ObservableGauge(
		"process.runtime.memory.usage",
		"Memory usage by the process (heap)",
		"By",
		rm.observeHeapMemory,
	)
	if err != nil {
		return fmt.Errorf("failed to register heap memory observable: %w", err)
	}

	return nil
}

// observeHeapMemory is the callback for heap memory observation
// Called by the SDK when collecting metrics for export
func (rm *RuntimeMetrics) observeHeapMemory(ctx context.Context, observer metric.Int64Observer) error {
	rm.memStatsMu.Lock()
	defer rm.memStatsMu.Unlock()

	now := time.Now()
	// Only call ReadMemStats if enough time has passed
	if now.Sub(rm.lastMemStatsRead) >= rm.minReadMemStatsInterval {
		runtime.ReadMemStats(&rm.cachedMemStats)
		rm.lastMemStatsRead = now
	}

	// Observe the heap allocation with type attribute
	otelAttrs, err := rm.sdk.convertAttributes(map[string]any{"type": "heap"})
	if err != nil {
		return fmt.Errorf("failed to convert attributes: %w", err)
	}

	observer.Observe(
		int64(rm.cachedMemStats.HeapAlloc),
		metric.WithAttributes(otelAttrs...),
	)

	return nil
}
