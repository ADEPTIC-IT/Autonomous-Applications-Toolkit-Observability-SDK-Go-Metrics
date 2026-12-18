// SPDX-FileCopyrightText: Reply S.p.A. (https://www.reply.com/contents/Reply_Company_Information_it.pdf)
//
// SPDX-License-Identifier: Apache-2.0

package metrics

import (
	"context"
	"time"

	sdk "go.opentelemetry.io/otel/sdk/metric"
)

// Manager defines the interface for metrics management
type Manager interface {
	// Record a single Gauge metric.
	// RecordGauge records a gauge metric with the given options.
	RecordGauge(opts ...RecordOption) error

	// Record a single Counter metric.
	// RecordCounter records a counter metric with the given options.
	RecordCounter(opts ...RecordOption) error

	// Record a single Histogram metric.
	// RecordHistogram records a histogram metric with the given options.
	RecordHistogram(opts ...RecordOption) error

	// Record multiple metrics in a batch.
	// RecordBatch records multiple metrics with the given options.
	RecordBatch(records ...Record) error

	// Retrieve the underlying MeterProvider.
	// This is useful for advanced use cases where direct access to the provider is needed,
	// e.g., for exporting host/runtime metrics.
	RetrieveProvider() *sdk.MeterProvider

	// Gracefully shut down the metrics manager, flushing any pending data.
	Close() error
}

// Config represents the metrics configuration
type Config struct {
	ServiceName    string
	ServiceVersion string
	Endpoint       string
	Insecure       bool
	MeterName      string
	Interval       time.Duration
	Source         string
	Site           string
	CloudProvider  string
	Application    string
	Priority       string
	Type           string
	StandardRef    map[string]string
	Labels         map[string]string
}

// New creates a new metrics manager with the given configuration.
// This function implements a singleton pattern - calling it multiple times
// will return the same instance (the first configuration is used).
func New(ctx context.Context, opts ...Option) error {
	var config Config
	for _, opt := range opts {
		if err := opt(&config); err != nil {
			return err
		}
	}
	return getInstance(ctx, config)
}
