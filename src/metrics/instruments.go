// SPDX-FileCopyrightText: Reply S.p.A. (https://www.reply.com/contents/Reply_Company_Information_it.pdf)
//
// SPDX-License-Identifier: Apache-2.0

package metrics

import (
	"fmt"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// getOrCreateFloat64Gauge gets an existing gauge or creates a new one with thread-safe caching
func (s *metricsSDK) getOrCreateFloat64Gauge(name, description, unit string) (metric.Float64Gauge, error) {
	// Fast path: check if gauge exists with read lock
	s.mu.RLock()
	if gauge, exists := s.float64Gauges[name]; exists {
		s.mu.RUnlock()
		return gauge, nil
	}
	s.mu.RUnlock()

	// Slow path: create new gauge with write lock
	s.mu.Lock()
	defer s.mu.Unlock()

	// Double-check after acquiring write lock (another goroutine might have created it)
	if gauge, exists := s.float64Gauges[name]; exists {
		return gauge, nil
	}

	gauge, err := s.meter.Float64Gauge(name, metric.WithDescription(description), metric.WithUnit(unit))
	if err != nil {
		return nil, fmt.Errorf("failed to create gauge %s: %w", name, err)
	}

	s.float64Gauges[name] = gauge
	return gauge, nil
}

// getOrCreateFloat64Counter gets an existing float64 counter or creates a new one with thread-safe caching
func (s *metricsSDK) getOrCreateFloat64Counter(name, description, unit string) (metric.Float64Counter, error) {
	// Fast path: check if counter exists with read lock
	s.mu.RLock()
	if counter, exists := s.float64Counters[name]; exists {
		s.mu.RUnlock()
		return counter, nil
	}
	s.mu.RUnlock()

	// Slow path: create new counter with write lock
	s.mu.Lock()
	defer s.mu.Unlock()

	// Double-check after acquiring write lock (another goroutine might have created it)
	if counter, exists := s.float64Counters[name]; exists {
		return counter, nil
	}

	counter, err := s.meter.Float64Counter(name, metric.WithDescription(description), metric.WithUnit(unit))
	if err != nil {
		return nil, fmt.Errorf("failed to create float64 counter %s: %w", name, err)
	}

	s.float64Counters[name] = counter
	return counter, nil
}

// getOrCreateFloat64Histogram gets an existing histogram or creates a new one with thread-safe caching
func (s *metricsSDK) getOrCreateFloat64Histogram(name, description, unit string) (metric.Float64Histogram, error) {
	// Fast path: check if histogram exists with read lock
	s.mu.RLock()
	if histogram, exists := s.float64Histograms[name]; exists {
		s.mu.RUnlock()
		return histogram, nil
	}
	s.mu.RUnlock()

	// Slow path: create new histogram with write lock
	s.mu.Lock()
	defer s.mu.Unlock()

	// Double-check after acquiring write lock (another goroutine might have created it)
	if histogram, exists := s.float64Histograms[name]; exists {
		return histogram, nil
	}

	histogram, err := s.meter.Float64Histogram(name, metric.WithDescription(description), metric.WithUnit(unit))
	if err != nil {
		return nil, fmt.Errorf("failed to create histogram %s: %w", name, err)
	}

	s.float64Histograms[name] = histogram
	return histogram, nil
}

// getOrCreateInt64Gauge gets an existing int64 gauge or creates a new one with thread-safe caching
func (s *metricsSDK) getOrCreateInt64Gauge(name, description, unit string) (metric.Int64Gauge, error) {
	// Fast path: check if gauge exists with read lock
	s.mu.RLock()
	if gauge, exists := s.int64Gauges[name]; exists {
		s.mu.RUnlock()
		return gauge, nil
	}
	s.mu.RUnlock()

	// Slow path: create new gauge with write lock
	s.mu.Lock()
	defer s.mu.Unlock()

	// Double-check after acquiring write lock (another goroutine might have created it)
	if gauge, exists := s.int64Gauges[name]; exists {
		return gauge, nil
	}

	gauge, err := s.meter.Int64Gauge(name, metric.WithDescription(description), metric.WithUnit(unit))
	if err != nil {
		return nil, fmt.Errorf("failed to create int64 gauge %s: %w", name, err)
	}

	s.int64Gauges[name] = gauge
	return gauge, nil
}

// getOrCreateInt64Counter gets an existing counter or creates a new one with thread-safe caching
func (s *metricsSDK) getOrCreateInt64Counter(name, description, unit string) (metric.Int64Counter, error) {
	// Fast path: check if counter exists with read lock
	s.mu.RLock()
	if counter, exists := s.int64Counters[name]; exists {
		s.mu.RUnlock()
		return counter, nil
	}
	s.mu.RUnlock()

	// Slow path: create new counter with write lock
	s.mu.Lock()
	defer s.mu.Unlock()

	// Double-check after acquiring write lock (another goroutine might have created it)
	if counter, exists := s.int64Counters[name]; exists {
		return counter, nil
	}

	counter, err := s.meter.Int64Counter(name, metric.WithDescription(description), metric.WithUnit(unit))
	if err != nil {
		return nil, fmt.Errorf("failed to create counter %s: %w", name, err)
	}

	s.int64Counters[name] = counter
	return counter, nil
}

// getOrCreateInt64Histogram gets an existing int64 histogram or creates a new one with thread-safe caching
func (s *metricsSDK) getOrCreateInt64Histogram(name, description, unit string) (metric.Int64Histogram, error) {
	// Fast path: check if histogram exists with read lock
	s.mu.RLock()
	if histogram, exists := s.int64Histograms[name]; exists {
		s.mu.RUnlock()
		return histogram, nil
	}
	s.mu.RUnlock()

	// Slow path: create new histogram with write lock
	s.mu.Lock()
	defer s.mu.Unlock()

	// Double-check after acquiring write lock (another goroutine might have created it)
	if histogram, exists := s.int64Histograms[name]; exists {
		return histogram, nil
	}

	histogram, err := s.meter.Int64Histogram(name, metric.WithDescription(description), metric.WithUnit(unit))
	if err != nil {
		return nil, fmt.Errorf("failed to create int64 histogram %s: %w", name, err)
	}

	s.int64Histograms[name] = histogram
	return histogram, nil
}

// convertAttributes converts a map of attributes to OTEL attributes
func (s *metricsSDK) convertAttributes(attrs map[string]any) ([]attribute.KeyValue, error) {
	if attrs == nil {
		return nil, nil
	}

	otelAttrs := make([]attribute.KeyValue, 0, len(attrs))
	for k, v := range attrs {
		switch val := v.(type) {
		case string:
			otelAttrs = append(otelAttrs, attribute.String(k, val))
		case int:
			otelAttrs = append(otelAttrs, attribute.Int(k, val))
		case int64:
			otelAttrs = append(otelAttrs, attribute.Int64(k, val))
		case float64:
			otelAttrs = append(otelAttrs, attribute.Float64(k, val))
		case bool:
			otelAttrs = append(otelAttrs, attribute.Bool(k, val))
		default:
			// Log warning for unsupported attribute types
			return nil, fmt.Errorf("unsupported attribute type for key %s", k)
		}
	}
	return otelAttrs, nil
}
