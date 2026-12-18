// SPDX-FileCopyrightText: Reply S.p.A. (https://www.reply.com/contents/Reply_Company_Information_it.pdf)
//
// SPDX-License-Identifier: Apache-2.0

package metrics

import (
	"context"
	"fmt"
	"os"
	"sync"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/process"
	"go.opentelemetry.io/otel/metric"
)

// HostMetrics collects system-level metrics using Observable instruments
// The metrics are collected automatically by the SDK when exporting
type HostMetrics struct {
	sdk *metricsSDK

	// State for delta calculations (protected by mutex)
	mu sync.Mutex

	// Network tracking for delta calculation
	lastNetStats []net.IOCountersStat

	// Process CPU tracking for delta calculation
	lastProcCPUTotal float64
}

// StartHostMetrics initializes and registers Observable host metrics
// Metrics are collected automatically by the SDK at export time.
//
// Exported metrics:
//
// - system.cpu.utilization
//
// - system.memory.usage
//
// - system.network.io
//
// - process.runtime.cpu.time
//
// - process.runtime.memory.usage
//
// Returns an error if registration fails or SDK is not initialized.
func StartHostMetrics() error {
	// Ensure SDK is initialized
	sdk, err := getSingleton()
	if err != nil {
		return fmt.Errorf("SDK must be initialized before starting host metrics: %w", err)
	}

	hm := &HostMetrics{
		sdk: sdk,
	}

	// Register Observable gauges and counters
	// 1. system.cpu.utilization - Observable Gauge
	if err := sdk.RegisterFloat64ObservableGauge(
		"system.cpu.utilization",
		"CPU utilization of the host/container",
		"1",
		hm.observeCPUUtilization,
	); err != nil {
		return fmt.Errorf("failed to register CPU utilization observable: %w", err)
	}

	// 2. system.memory.usage - Observable Gauge
	if err := sdk.RegisterInt64ObservableGauge(
		"system.memory.usage",
		"System-level memory usage",
		"By",
		hm.observeMemoryUsage,
	); err != nil {
		return fmt.Errorf("failed to register memory usage observable: %w", err)
	}

	// 3. system.network.io - Observable Counter (2 observations: transmit + receive)
	if err := sdk.RegisterInt64ObservableCounter(
		"system.network.io",
		"Bytes transmitted and received across all network interfaces",
		"By",
		hm.observeNetworkIO,
	); err != nil {
		return fmt.Errorf("failed to register network IO observable: %w", err)
	}

	// 4. process.runtime.cpu.time - Observable Counter
	if err := sdk.RegisterFloat64ObservableCounter(
		"process.runtime.cpu.time",
		"CPU time consumed by the process (delta since last collection)",
		"s",
		hm.observeProcessCPUTime,
	); err != nil {
		return fmt.Errorf("failed to register process CPU time observable: %w", err)
	}

	// 5. process.runtime.memory.usage (RSS) - Observable Gauge
	if err := sdk.RegisterInt64ObservableGauge(
		"process.runtime.memory.usage",
		"Memory usage by the process (RSS)",
		"By",
		hm.observeProcessMemory,
	); err != nil {
		return fmt.Errorf("failed to register process memory observable: %w", err)
	}

	return nil
}

// observeCPUUtilization callback for system CPU utilization
func (hm *HostMetrics) observeCPUUtilization(ctx context.Context, observer metric.Float64Observer) error {
	cpuPercent, err := cpu.Percent(0, false)
	if err != nil {
		return nil // Don't fail export on error, just skip this metric
	}

	if len(cpuPercent) > 0 {
		observer.Observe(cpuPercent[0] / 100.0) // Convert to ratio (0-1)
	}

	return nil
}

// observeMemoryUsage callback for system memory usage
func (hm *HostMetrics) observeMemoryUsage(ctx context.Context, observer metric.Int64Observer) error {
	vmStat, err := mem.VirtualMemory()
	if err != nil {
		return nil // Don't fail export on error
	}

	observer.Observe(int64(vmStat.Used))
	return nil
}

// observeNetworkIO callback for network I/O (aggregated across all interfaces)
func (hm *HostMetrics) observeNetworkIO(ctx context.Context, observer metric.Int64Observer) error {
	ioCounters, err := net.IOCounters(true)
	if err != nil {
		return nil // Don't fail export on error
	}

	hm.mu.Lock()
	defer hm.mu.Unlock()

	// If this is the first collection, just store the baseline
	if hm.lastNetStats == nil {
		hm.lastNetStats = ioCounters
		// Observe zero for baseline
		otelAttrs, _ := hm.sdk.convertAttributes(map[string]any{"direction": "transmit"})
		observer.Observe(0, metric.WithAttributes(otelAttrs...))
		otelAttrs, _ = hm.sdk.convertAttributes(map[string]any{"direction": "receive"})
		observer.Observe(0, metric.WithAttributes(otelAttrs...))
		return nil
	}

	// Aggregate network traffic across all interfaces
	var totalBytesSent uint64
	var totalBytesRecv uint64

	for _, current := range ioCounters {
		// Find the previous stats for this interface
		var previous *net.IOCountersStat
		for i := range hm.lastNetStats {
			if hm.lastNetStats[i].Name == current.Name {
				previous = &hm.lastNetStats[i]
				break
			}
		}

		if previous == nil {
			continue
		}

		// Accumulate bytes since last collection
		if current.BytesSent >= previous.BytesSent {
			totalBytesSent += current.BytesSent - previous.BytesSent
		}
		if current.BytesRecv >= previous.BytesRecv {
			totalBytesRecv += current.BytesRecv - previous.BytesRecv
		}
	}

	// Observe aggregated network I/O with direction attributes
	otelAttrs, err := hm.sdk.convertAttributes(map[string]any{"direction": "transmit"})
	if err == nil {
		observer.Observe(int64(totalBytesSent), metric.WithAttributes(otelAttrs...))
	}

	otelAttrs, err = hm.sdk.convertAttributes(map[string]any{"direction": "receive"})
	if err == nil {
		observer.Observe(int64(totalBytesRecv), metric.WithAttributes(otelAttrs...))
	}

	// Update last stats
	hm.lastNetStats = ioCounters
	return nil
}

// observeProcessCPUTime callback for process CPU time (delta)
func (hm *HostMetrics) observeProcessCPUTime(ctx context.Context, observer metric.Float64Observer) error {
	proc, err := process.NewProcess(int32(os.Getpid()))
	if err != nil {
		return nil // Don't fail export on error
	}

	cpuTimes, err := proc.Times()
	if err != nil {
		return nil
	}

	totalCPU := cpuTimes.User + cpuTimes.System

	hm.mu.Lock()
	defer hm.mu.Unlock()

	// Calculate delta
	delta := totalCPU - hm.lastProcCPUTotal

	// Observe the delta (even if zero on first call)
	observer.Observe(delta)

	// Update last seen total
	hm.lastProcCPUTotal = totalCPU

	return nil
}

// observeProcessMemory callback for process RSS memory
func (hm *HostMetrics) observeProcessMemory(ctx context.Context, observer metric.Int64Observer) error {
	proc, err := process.NewProcess(int32(os.Getpid()))
	if err != nil {
		return nil // Don't fail export on error
	}

	memInfo, err := proc.MemoryInfo()
	if err != nil {
		return nil
	}

	otelAttrs, err := hm.sdk.convertAttributes(map[string]any{"type": "rss"})
	if err == nil {
		observer.Observe(int64(memInfo.RSS), metric.WithAttributes(otelAttrs...))
	}

	return nil
}

// Stop is a no-op for Observable instruments (they're cleaned up with the SDK)
func (hm *HostMetrics) Stop() {
	// Observable instruments are automatically unregistered when SDK closes
	// Nothing to do here - no goroutines to stop
}
