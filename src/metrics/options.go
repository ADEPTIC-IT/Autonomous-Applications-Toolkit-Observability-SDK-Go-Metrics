// SPDX-FileCopyrightText: Reply S.p.A. (https://www.reply.com/contents/Reply_Company_Information_it.pdf)
//
// SPDX-License-Identifier: Apache-2.0

package metrics

import (
	"context"
	"maps"
	"time"
)

// SDK options

// Option represents a configuration option for the SDK
type Option func(*Config) error

// WithServiceInfo sets the service name and version
func WithServiceInfo(name, version string) Option {
	return func(c *Config) error {
		c.ServiceName = name
		c.ServiceVersion = version
		return nil
	}
}

// WithServiceName sets the service name
func WithServiceName(name string) Option {
	return func(c *Config) error {
		c.ServiceName = name
		return nil
	}
}

// WithServiceVersion sets the service version
func WithServiceVersion(version string) Option {
	return func(c *Config) error {
		c.ServiceVersion = version
		return nil
	}
}

// WithInterval sets the metrics export interval
func WithInterval(interval time.Duration) Option {
	return func(c *Config) error {
		c.Interval = interval
		return nil
	}
}

// WithMeterName sets the meter name for metrics
func WithMeterName(name string) Option {
	return func(c *Config) error {
		c.MeterName = name
		return nil
	}
}

// WithEndpoint sets the OTLP endpoint for all telemetry signals
func WithEndpoint(endpoint string) Option {
	return func(c *Config) error {
		c.Endpoint = endpoint
		return nil
	}
}

// WithInsecure sets the insecure flag for the OTLP exporter (use with http:// endpoints)
func WithInsecure(insecure bool) Option {
	return func(c *Config) error {
		c.Insecure = insecure
		return nil
	}
}

// WithSource sets the source attribute for all metrics
func WithSource(source string) Option {
	return func(c *Config) error {
		c.Source = source
		return nil
	}
}

// WithSite sets the site attribute for all metrics
func WithSite(site string) Option {
	return func(c *Config) error {
		c.Site = site
		return nil
	}
}

// WithCloudProvider sets the cloud provider attribute for all metrics
func WithCloudProvider(cloudProvider string) Option {
	return func(c *Config) error {
		c.CloudProvider = cloudProvider
		return nil
	}
}

// WithApplication sets the application attribute for all metrics
func WithApplication(application string) Option {
	return func(c *Config) error {
		c.Application = application
		return nil
	}
}

// WithPriority sets the priority attribute for all metrics
func WithPriority(priority string) Option {
	return func(c *Config) error {
		c.Priority = priority
		return nil
	}
}

// WithType sets the type attribute for all metrics
func WithType(typeStr string) Option {
	return func(c *Config) error {
		c.Type = typeStr
		return nil
	}
}

// WithStandardRef sets the standard reference attribute for all metrics
func WithStandardRef(standardRef map[string]string) Option {
	return func(c *Config) error {
		if c.StandardRef == nil {
			c.StandardRef = make(map[string]string)
		}
		maps.Copy(c.StandardRef, standardRef)
		return nil
	}
}

// Metric recording options

// RecordOption represents an option for recording metrics
type RecordOption func(*RecordConfig)

// RecordConfig contains configuration for recording a metric
type RecordConfig struct {
	ctx         context.Context
	Attributes  map[string]any
	Description string
	Unit        string
	MetricKey   string
	MetricValue any // Supports int, int64, float32, float64, string, etc.
}

// WithContext sets the context for the metric
func WithContext(ctx context.Context) RecordOption {
	return func(c *RecordConfig) {
		c.ctx = ctx
	}
}

// WithAttributes sets the attributes for the metric
func WithAttributes(attrs map[string]any) RecordOption {
	return func(c *RecordConfig) {
		if c.Attributes == nil {
			c.Attributes = make(map[string]any)
		}
		maps.Copy(c.Attributes, attrs)
	}
}

// WithDescription sets the description for the metric
func WithDescription(description string) RecordOption {
	return func(c *RecordConfig) {
		c.Description = description
	}
}

// WithUnit sets the unit for the metric
func WithUnit(unit string) RecordOption {
	return func(c *RecordConfig) {
		c.Unit = unit
	}
}

// WithMetricKey sets the key for the metric
func WithMetricKey(key string) RecordOption {
	return func(c *RecordConfig) {
		c.MetricKey = key
	}
}

// WithMetricValue sets the value for the metric
// Accepts int, int64, float32, float64, string, or any numeric type
func WithMetricValue(value any) RecordOption {
	return func(c *RecordConfig) {
		c.MetricValue = value
	}
}

// Record represents a single metric record for batch operations
type Record struct {
	Name        string
	Type        RecordType
	Value       any // Supports int, int64, float32, float64, string, etc.
	Attributes  map[string]any
	Description string
	Unit        string
}

// RecordType represents the type of metric record
type RecordType string

const (
	RecordTypeGauge     RecordType = "gauge"
	RecordTypeCounter   RecordType = "counter"
	RecordTypeHistogram RecordType = "histogram"
)

// NewGaugeRecord creates a new gauge record
func NewGaugeRecord(opts ...RecordOption) Record {
	config := &RecordConfig{}
	for _, opt := range opts {
		opt(config)
	}

	return Record{
		Name:        config.MetricKey,
		Type:        RecordTypeGauge,
		Value:       config.MetricValue,
		Attributes:  config.Attributes,
		Description: config.Description,
		Unit:        config.Unit,
	}
}

// NewCounterRecord creates a new counter record
func NewCounterRecord(opts ...RecordOption) Record {
	config := &RecordConfig{}
	for _, opt := range opts {
		opt(config)
	}

	return Record{
		Name:        config.MetricKey,
		Type:        RecordTypeCounter,
		Value:       config.MetricValue,
		Attributes:  config.Attributes,
		Description: config.Description,
		Unit:        config.Unit,
	}
}

// NewHistogramRecord creates a new histogram record
func NewHistogramRecord(opts ...RecordOption) Record {
	config := &RecordConfig{}
	for _, opt := range opts {
		opt(config)
	}

	return Record{
		Name:        config.MetricKey,
		Type:        RecordTypeHistogram,
		Value:       config.MetricValue,
		Attributes:  config.Attributes,
		Description: config.Description,
		Unit:        config.Unit,
	}
}
