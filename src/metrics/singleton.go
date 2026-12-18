// SPDX-FileCopyrightText: Reply S.p.A. (https://www.reply.com/contents/Reply_Company_Information_it.pdf)
//
// SPDX-License-Identifier: Apache-2.0

package metrics

import (
	"context"
	"fmt"
	"sync"

	sdk "go.opentelemetry.io/otel/sdk/metric"
)

// Singleton instance and lock
var (
	singletonLock     sync.Mutex
	singletonInstance *metricsSDK
	singletonContext  context.Context
)

// getInstance returns the singleton instance of metricsSDK
// If the instance doesn't exist, it will be created with the provided config
func getInstance(ctx context.Context, config Config) error {
	if singletonInstance == nil {
		singletonLock.Lock()
		defer singletonLock.Unlock()
		// Double-check after acquiring lock
		if singletonInstance == nil {
			instance, err := newMetricsSDK(ctx, config)
			if err != nil {
				return err
			}
			singletonInstance = instance
			singletonContext = ctx
		}
	}
	return nil
}

// getSingleton returns the singleton instance if it exists, otherwise returns an error
func getSingleton() (*metricsSDK, error) {
	singletonLock.Lock()
	defer singletonLock.Unlock()
	if singletonInstance == nil {
		return nil, fmt.Errorf("metrics SDK not initialized: call metrics.New() first")
	}
	return singletonInstance, nil
}

// RecordGauge is a package-level convenience function that records a gauge metric
// using the singleton instance. You must call metrics.New() first to initialize the SDK.
// Uses the context from initialization.
func RecordGauge(opts ...RecordOption) error {
	sdk, err := getSingleton()
	if err != nil {
		return err
	}
	return sdk.RecordGauge(singletonContext, opts...)
}

// RecordCounter is a package-level convenience function that records a counter metric
// using the singleton instance. You must call metrics.New() first to initialize the SDK.
// Uses the context from initialization.
func RecordCounter(opts ...RecordOption) error {
	sdk, err := getSingleton()
	if err != nil {
		return err
	}
	return sdk.RecordCounter(singletonContext, opts...)
}

// RecordHistogram is a package-level convenience function that records a histogram metric
// using the singleton instance. You must call metrics.New() first to initialize the SDK.
// Uses the context from initialization.
func RecordHistogram(opts ...RecordOption) error {
	sdk, err := getSingleton()
	if err != nil {
		return err
	}
	return sdk.RecordHistogram(singletonContext, opts...)
}

// RecordBatch is a package-level convenience function that records multiple metrics in a batch
// using the singleton instance. You must call metrics.New() first to initialize the SDK.
// Uses the context from initialization.
func RecordBatch(records ...Record) error {
	sdk, err := getSingleton()
	if err != nil {
		return err
	}
	return sdk.RecordBatch(singletonContext, records...)
}

// RetrieveProvider is a package-level convenience function that retrieves the underlying MeterProvider
// using the singleton instance. You must call metrics.New() first to initialize the SDK.
func RetrieveProvider() (*sdk.MeterProvider, error) {
	sdk, err := getSingleton()
	if err != nil {
		return nil, err
	}
	return sdk.RetrieveProvider(), nil
}

// Close is a package-level convenience function that gracefully shuts down the metrics SDK
// using the singleton instance.
func Close() error {
	sdk, err := getSingleton()
	if err != nil {
		return err
	}
	return sdk.Close(singletonContext)
}
