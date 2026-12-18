// SPDX-FileCopyrightText: Reply S.p.A. (https://www.reply.com/contents/Reply_Company_Information_it.pdf)
//
// SPDX-License-Identifier: Apache-2.0

package metrics

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"sync"
	"time"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/metric"
	sdk "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.4.0"
)

// metricsSDK implements the Manager interface
type metricsSDK struct {
	meter    metric.Meter
	provider *sdk.MeterProvider
	interval time.Duration // Store the configured interval

	// Instrument caches for better performance - protected by mu
	mu sync.RWMutex

	// Float64 instrument caches
	float64Gauges     map[string]metric.Float64Gauge
	float64Counters   map[string]metric.Float64Counter
	float64Histograms map[string]metric.Float64Histogram

	// Int64 instrument caches
	int64Gauges     map[string]metric.Int64Gauge
	int64Counters   map[string]metric.Int64Counter
	int64Histograms map[string]metric.Int64Histogram

	// Observable instruments - these ARE the registrations and can be unregistered
	observableInt64Gauges     []metric.Int64ObservableGauge
	observableFloat64Gauges   []metric.Float64ObservableGauge
	observableInt64Counters   []metric.Int64ObservableCounter
	observableFloat64Counters []metric.Float64ObservableCounter
}

// newMetricsSDK creates a new metrics SDK instance
func newMetricsSDK(ctx context.Context, config Config) (*metricsSDK, error) {
	// Check mandatory fields
	switch {
	case config.Endpoint == "":
		return nil, fmt.Errorf("endpoint is required")
	case config.ServiceName == "":
		return nil, fmt.Errorf("service name is required")
	case config.ServiceVersion == "":
		return nil, fmt.Errorf("service version is required")
	case config.MeterName == "":
		return nil, fmt.Errorf("meter name is required")
	case config.Interval == 0:
		return nil, fmt.Errorf("interval is required")
	case config.Site == "":
		return nil, fmt.Errorf("site is required")
	case config.CloudProvider == "":
		return nil, fmt.Errorf("cloud provider is required")
	case config.Application == "":
		return nil, fmt.Errorf("application is required")
	case config.Priority == "":
		return nil, fmt.Errorf("priority is required")
	}

	// Create resource with service information
	var res *resource.Resource
	var err error

	// Set defaults
	if config.Source == "" {
		config.Source, err = os.Hostname()
		if err != nil {
			return nil, fmt.Errorf("failed to get hostname for source: %w", err)
		}
	}

	if config.Type == "" {
		config.Type = "metric"
	}

	// Build base attributes
	attrs := []attribute.KeyValue{
		semconv.ServiceNameKey.String(config.ServiceName),
		semconv.ServiceVersionKey.String(config.ServiceVersion),
		attribute.String("source", config.Source),
		attribute.String("site", config.Site),
		attribute.String("application", config.Application),
		attribute.String("priority", config.Priority),
		attribute.String("type", config.Type),
		attribute.String("cloud_provider", config.CloudProvider),
	}

	// Add standard_ref if present
	if config.StandardRef != nil {
		standardRefAttrs := flattenMapToAttributes(config.StandardRef, "standard_ref")
		attrs = append(attrs, standardRefAttrs...)
	}

	labels, err := getMetadata()
	if err != nil {
		return nil, fmt.Errorf("failed to get metadata: %w", err)
	}
	// Add Kubernetes metadata labels
	attrs = append(attrs,
		attribute.String("k8s.namespace", labels.Namespace),
		attribute.String("k8s.pod_name", labels.PodName),
		attribute.String("k8s.node_name", labels.NodeName),
	)
	// Append flattened label attributes
	if config.Labels != nil {
		labelAttrs := flattenMapToAttributes(config.Labels, "labels")
		attrs = append(attrs, labelAttrs...)
	}

	res, err = resource.New(ctx,
		resource.WithAttributes(attrs...),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create resource for metrics SDK: %w", err)
	}

	var provider *sdk.MeterProvider

	// Parse endpoint - remove protocol if present
	endpoint, err := url.Parse(config.Endpoint)
	if err != nil || endpoint.Host == "" {
		endpoint.Host = config.Endpoint // Assume it's just host:port without protocol
	}

	// Create OTLP HTTPS or HTTP exporter with delta temporality and endpoint
	opts := []otlpmetrichttp.Option{
		otlpmetrichttp.WithEndpoint(endpoint.Host),
		otlpmetrichttp.WithTemporalitySelector(func(ik sdk.InstrumentKind) metricdata.Temporality {
			return metricdata.DeltaTemporality
		}),
	}

	if config.Insecure {
		opts = append(opts, otlpmetrichttp.WithInsecure())
	}

	exporter, err := otlpmetrichttp.New(ctx,
		opts...,
	)
	if err != nil {
		// Create meter provider without exporter
		provider = sdk.NewMeterProvider(
			sdk.WithResource(res),
		)
	} else {
		// Determine export interval - use config value or default to 15 seconds
		interval := 15 * time.Second
		if config.Interval > 0 {
			interval = config.Interval
		}

		// Create meter provider with periodic reader
		provider = sdk.NewMeterProvider(
			sdk.WithResource(res),
			sdk.WithReader(
				sdk.NewPeriodicReader(exporter,
					sdk.WithInterval(interval),
				),
			),
		)
	}

	otel.SetMeterProvider(provider)

	// Create meter
	meter := provider.Meter(config.MeterName)

	// Store interval for access by other components
	finalInterval := 15 * time.Second
	if config.Interval > 0 {
		finalInterval = config.Interval
	}

	return &metricsSDK{
		meter:                     meter,
		provider:                  provider,
		interval:                  finalInterval,
		float64Gauges:             make(map[string]metric.Float64Gauge),
		float64Counters:           make(map[string]metric.Float64Counter),
		float64Histograms:         make(map[string]metric.Float64Histogram),
		int64Gauges:               make(map[string]metric.Int64Gauge),
		int64Counters:             make(map[string]metric.Int64Counter),
		int64Histograms:           make(map[string]metric.Int64Histogram),
		observableInt64Gauges:     make([]metric.Int64ObservableGauge, 0),
		observableFloat64Gauges:   make([]metric.Float64ObservableGauge, 0),
		observableInt64Counters:   make([]metric.Int64ObservableCounter, 0),
		observableFloat64Counters: make([]metric.Float64ObservableCounter, 0),
	}, nil
}

// RecordGauge records a gauge metric
func (s *metricsSDK) RecordGauge(ctx context.Context, opts ...RecordOption) error {
	config := &RecordConfig{
		Attributes: make(map[string]any),
	}
	for _, opt := range opts {
		opt(config)
	}

	// UUID generation
	id, err := uuid.NewUUID()
	if err != nil {
		return fmt.Errorf("failed to generate UUID for gauge %s: %w", config.MetricKey, err)
	}
	config.Attributes["uuid"] = id.String()

	// Timestamp attribute
	config.Attributes["timestamp"] = time.Now().Format(time.RFC3339)

	// Adapt the value using the adapter pattern
	adapter, err := AdaptValue(config.MetricValue)
	if err != nil {
		return fmt.Errorf("failed to adapt value for gauge %s: %w", config.MetricKey, err)
	}

	otelAttrs, err := s.convertAttributes(config.Attributes)
	if err != nil {
		return fmt.Errorf("failed to convert attributes for gauge %s: %w", config.MetricKey, err)
	}

	// Determine the appropriate gauge type based on the input value type
	metricType := DetermineMetricType(config.MetricValue)

	switch metricType {
	case "int64":
		gauge, err := s.getOrCreateInt64Gauge(config.MetricKey, config.Description, config.Unit)
		if err != nil {
			return err
		}
		value, err := adapter.ToInt64()
		if err != nil {
			return fmt.Errorf("failed to convert value to int64 for gauge %s: %w", config.MetricKey, err)
		}
		gauge.Record(ctx, value, metric.WithAttributes(otelAttrs...))
	case "float64":
		gauge, err := s.getOrCreateFloat64Gauge(config.MetricKey, config.Description, config.Unit)
		if err != nil {
			return err
		}
		value, err := adapter.ToFloat64()
		if err != nil {
			return fmt.Errorf("failed to convert value to float64 for gauge %s: %w", config.MetricKey, err)
		}
		gauge.Record(ctx, value, metric.WithAttributes(otelAttrs...))
	default:
		return fmt.Errorf("unsupported metric type: %s", metricType)
	}

	return nil
}

// RecordCounter records a counter metric
func (s *metricsSDK) RecordCounter(ctx context.Context, opts ...RecordOption) error {
	config := &RecordConfig{
		Attributes: make(map[string]any),
	}
	for _, opt := range opts {
		opt(config)
	}

	// Note: UUID and timestamp are NOT added to counter attributes
	// because counters need consistent attributes to accumulate properly.
	// Adding unique attributes would create separate time series for each recording.

	// // UUID generation
	// id, err := uuid.NewUUID()
	// if err != nil {
	// 	return fmt.Errorf("failed to generate UUID for counter %s: %w", config.MetricKey, err)
	// }
	// config.Attributes["uuid"] = id.String()

	// // Timestamp attribute
	// config.Attributes["timestamp"] = time.Now().Format(time.RFC3339)

	// Adapt the value using the adapter pattern
	adapter, err := AdaptValue(config.MetricValue)
	if err != nil {
		return fmt.Errorf("failed to adapt value for counter %s: %w", config.MetricKey, err)
	}

	otelAttrs, err := s.convertAttributes(config.Attributes)
	if err != nil {
		return fmt.Errorf("failed to convert attributes for counter %s: %w", config.MetricKey, err)
	}

	// Determine the appropriate counter type based on the input value type
	metricType := DetermineMetricType(config.MetricValue)

	switch metricType {
	case "int64":
		counter, err := s.getOrCreateInt64Counter(config.MetricKey, config.Description, config.Unit)
		if err != nil {
			return err
		}
		value, err := adapter.ToInt64()
		if err != nil {
			return fmt.Errorf("failed to convert value to int64 for counter %s: %w", config.MetricKey, err)
		}
		counter.Add(ctx, value, metric.WithAttributes(otelAttrs...))
	case "float64":
		counter, err := s.getOrCreateFloat64Counter(config.MetricKey, config.Description, config.Unit)
		if err != nil {
			return err
		}
		value, err := adapter.ToFloat64()
		if err != nil {
			return fmt.Errorf("failed to convert value to float64 for counter %s: %w", config.MetricKey, err)
		}
		counter.Add(ctx, value, metric.WithAttributes(otelAttrs...))
	default:
		return fmt.Errorf("unsupported metric type: %s", metricType)
	}

	return nil
}

// RecordHistogram records a histogram metric
func (s *metricsSDK) RecordHistogram(ctx context.Context, opts ...RecordOption) error {
	config := &RecordConfig{
		Attributes: make(map[string]any),
	}
	for _, opt := range opts {
		opt(config)
	}

	// Note: UUID and timestamp are NOT added to histogram attributes
	// because histograms need consistent attributes to aggregate properly.
	// Adding unique attributes would create separate time series for each recording.

	// // UUID generation
	// id, err := uuid.NewUUID()
	// if err != nil {
	// 	return fmt.Errorf("failed to generate UUID for histogram %s: %w", config.MetricKey, err)
	// }
	// config.Attributes["uuid"] = id.String()

	// // Timestamp attribute
	// config.Attributes["timestamp"] = time.Now().Format(time.RFC3339)

	// Adapt the value using the adapter pattern
	adapter, err := AdaptValue(config.MetricValue)
	if err != nil {
		return fmt.Errorf("failed to adapt value for histogram %s: %w", config.MetricKey, err)
	}

	otelAttrs, err := s.convertAttributes(config.Attributes)
	if err != nil {
		return fmt.Errorf("failed to convert attributes for histogram %s: %w", config.MetricKey, err)
	}

	// Determine the appropriate histogram type based on the input value type
	metricType := DetermineMetricType(config.MetricValue)

	switch metricType {
	case "int64":
		histogram, err := s.getOrCreateInt64Histogram(config.MetricKey, config.Description, config.Unit)
		if err != nil {
			return err
		}
		value, err := adapter.ToInt64()
		if err != nil {
			return fmt.Errorf("failed to convert value to int64 for histogram %s: %w", config.MetricKey, err)
		}
		histogram.Record(ctx, value, metric.WithAttributes(otelAttrs...))
	case "float64":
		histogram, err := s.getOrCreateFloat64Histogram(config.MetricKey, config.Description, config.Unit)
		if err != nil {
			return err
		}
		value, err := adapter.ToFloat64()
		if err != nil {
			return fmt.Errorf("failed to convert value to float64 for histogram %s: %w", config.MetricKey, err)
		}
		histogram.Record(ctx, value, metric.WithAttributes(otelAttrs...))
	default:
		return fmt.Errorf("unsupported metric type: %s", metricType)
	}

	return nil
}

// RecordBatch records multiple metrics in a batch
func (s *metricsSDK) RecordBatch(ctx context.Context, records ...Record) error {
	for _, record := range records {
		switch record.Type {
		case RecordTypeGauge:
			err := s.RecordGauge(ctx,
				WithMetricKey(record.Name),
				WithMetricValue(record.Value),
				WithAttributes(record.Attributes),
				WithDescription(record.Description),
				WithUnit(record.Unit),
			)
			if err != nil {
				return err
			}
		case RecordTypeCounter:
			err := s.RecordCounter(ctx,
				WithMetricKey(record.Name),
				WithMetricValue(record.Value),
				WithAttributes(record.Attributes),
				WithDescription(record.Description),
				WithUnit(record.Unit),
			)
			if err != nil {
				return err
			}
		case RecordTypeHistogram:
			err := s.RecordHistogram(ctx,
				WithMetricKey(record.Name),
				WithMetricValue(record.Value),
				WithAttributes(record.Attributes),
				WithDescription(record.Description),
				WithUnit(record.Unit),
			)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *metricsSDK) RetrieveProvider() *sdk.MeterProvider {
	return s.provider
}

// Close gracefully shuts down the metrics SDK
func (s *metricsSDK) Close(ctx context.Context) error {
	// Observable instruments are automatically cleaned up when the MeterProvider shuts down
	// Just clear our references
	s.mu.Lock()
	s.observableInt64Gauges = nil
	s.observableFloat64Gauges = nil
	s.observableInt64Counters = nil
	s.observableFloat64Counters = nil
	s.mu.Unlock()

	if s.provider != nil {
		if err := s.provider.Shutdown(ctx); err != nil {
			return fmt.Errorf("failed to shutdown meter provider: %w", err)
		}
	}

	return nil
}

// RegisterInt64ObservableGauge registers an observable int64 gauge with a callback
// The callback will be invoked by the SDK when metrics are being collected for export
func (s *metricsSDK) RegisterInt64ObservableGauge(name, description, unit string, callback metric.Int64Callback) error {
	gauge, err := s.meter.Int64ObservableGauge(
		name,
		metric.WithDescription(description),
		metric.WithUnit(unit),
		metric.WithInt64Callback(callback),
	)
	if err != nil {
		return fmt.Errorf("failed to register int64 observable gauge %s: %w", name, err)
	}

	s.mu.Lock()
	s.observableInt64Gauges = append(s.observableInt64Gauges, gauge)
	s.mu.Unlock()

	return nil
}

// RegisterFloat64ObservableGauge registers an observable float64 gauge with a callback
// The callback will be invoked by the SDK when metrics are being collected for export
func (s *metricsSDK) RegisterFloat64ObservableGauge(name, description, unit string, callback metric.Float64Callback) error {
	gauge, err := s.meter.Float64ObservableGauge(
		name,
		metric.WithDescription(description),
		metric.WithUnit(unit),
		metric.WithFloat64Callback(callback),
	)
	if err != nil {
		return fmt.Errorf("failed to register float64 observable gauge %s: %w", name, err)
	}

	s.mu.Lock()
	s.observableFloat64Gauges = append(s.observableFloat64Gauges, gauge)
	s.mu.Unlock()

	return nil
}

// RegisterInt64ObservableCounter registers an observable int64 counter with a callback
// The callback will be invoked by the SDK when metrics are being collected for export
func (s *metricsSDK) RegisterInt64ObservableCounter(name, description, unit string, callback metric.Int64Callback) error {
	counter, err := s.meter.Int64ObservableCounter(
		name,
		metric.WithDescription(description),
		metric.WithUnit(unit),
		metric.WithInt64Callback(callback),
	)
	if err != nil {
		return fmt.Errorf("failed to register int64 observable counter %s: %w", name, err)
	}

	s.mu.Lock()
	s.observableInt64Counters = append(s.observableInt64Counters, counter)
	s.mu.Unlock()

	return nil
}

// RegisterFloat64ObservableCounter registers an observable float64 counter with a callback
// The callback will be invoked by the SDK when metrics are being collected for export
func (s *metricsSDK) RegisterFloat64ObservableCounter(name, description, unit string, callback metric.Float64Callback) error {
	counter, err := s.meter.Float64ObservableCounter(
		name,
		metric.WithDescription(description),
		metric.WithUnit(unit),
		metric.WithFloat64Callback(callback),
	)
	if err != nil {
		return fmt.Errorf("failed to register float64 observable counter %s: %w", name, err)
	}

	s.mu.Lock()
	s.observableFloat64Counters = append(s.observableFloat64Counters, counter)
	s.mu.Unlock()

	return nil
}
