// SPDX-FileCopyrightText: Reply S.p.A. (https://www.reply.com/contents/Reply_Company_Information_it.pdf)
//
// SPDX-License-Identifier: Apache-2.0

package metrics

import (
	"fmt"
	"strconv"
)

// ValueAdapter defines the interface for converting various types to metric values
type ValueAdapter interface {
	ToFloat64() (float64, error)
	ToInt64() (int64, error)
}

// Float64Adapter adapts float64 values
type Float64Adapter struct {
	value float64
}

// NewFloat64Adapter creates a new Float64Adapter
func NewFloat64Adapter(value float64) *Float64Adapter {
	return &Float64Adapter{value: value}
}

// ToFloat64 returns the value as float64
func (a *Float64Adapter) ToFloat64() (float64, error) {
	return a.value, nil
}

// ToInt64 converts the value to int64
func (a *Float64Adapter) ToInt64() (int64, error) {
	return int64(a.value), nil
}

// Int64Adapter adapts int64 values
type Int64Adapter struct {
	value int64
}

// NewInt64Adapter creates a new Int64Adapter
func NewInt64Adapter(value int64) *Int64Adapter {
	return &Int64Adapter{value: value}
}

// ToFloat64 converts the value to float64
func (a *Int64Adapter) ToFloat64() (float64, error) {
	return float64(a.value), nil
}

// ToInt64 returns the value as int64
func (a *Int64Adapter) ToInt64() (int64, error) {
	return a.value, nil
}

// IntAdapter adapts int values
type IntAdapter struct {
	value int
}

// NewIntAdapter creates a new IntAdapter
func NewIntAdapter(value int) *IntAdapter {
	return &IntAdapter{value: value}
}

// ToFloat64 converts the value to float64
func (a *IntAdapter) ToFloat64() (float64, error) {
	return float64(a.value), nil
}

// ToInt64 converts the value to int64
func (a *IntAdapter) ToInt64() (int64, error) {
	return int64(a.value), nil
}

// Float32Adapter adapts float32 values
type Float32Adapter struct {
	value float32
}

// NewFloat32Adapter creates a new Float32Adapter
func NewFloat32Adapter(value float32) *Float32Adapter {
	return &Float32Adapter{value: value}
}

// ToFloat64 converts the value to float64
func (a *Float32Adapter) ToFloat64() (float64, error) {
	return float64(a.value), nil
}

// ToInt64 converts the value to int64
func (a *Float32Adapter) ToInt64() (int64, error) {
	return int64(a.value), nil
}

// StringAdapter adapts string values (attempts to parse as numeric)
type StringAdapter struct {
	value string
}

// NewStringAdapter creates a new StringAdapter
func NewStringAdapter(value string) *StringAdapter {
	return &StringAdapter{value: value}
}

// ToFloat64 parses the string as float64
func (a *StringAdapter) ToFloat64() (float64, error) {
	val, err := strconv.ParseFloat(a.value, 64)
	if err != nil {
		return 0, fmt.Errorf("failed to parse string '%s' as float64: %w", a.value, err)
	}
	return val, nil
}

// ToInt64 parses the string as int64
func (a *StringAdapter) ToInt64() (int64, error) {
	val, err := strconv.ParseInt(a.value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("failed to parse string '%s' as int64: %w", a.value, err)
	}
	return val, nil
}

// AdaptValue creates an appropriate ValueAdapter based on the input type
func AdaptValue(value any) (ValueAdapter, error) {
	switch v := value.(type) {
	case float64:
		return NewFloat64Adapter(v), nil
	case float32:
		return NewFloat32Adapter(v), nil
	case int:
		return NewIntAdapter(v), nil
	case int64:
		return NewInt64Adapter(v), nil
	case int32:
		return NewInt64Adapter(int64(v)), nil
	case int16:
		return NewInt64Adapter(int64(v)), nil
	case int8:
		return NewInt64Adapter(int64(v)), nil
	case uint:
		return NewInt64Adapter(int64(v)), nil
	case uint64:
		return NewInt64Adapter(int64(v)), nil
	case uint32:
		return NewInt64Adapter(int64(v)), nil
	case uint16:
		return NewInt64Adapter(int64(v)), nil
	case uint8:
		return NewInt64Adapter(int64(v)), nil
	case string:
		return NewStringAdapter(v), nil
	default:
		return nil, fmt.Errorf("unsupported value type: %T", value)
	}
}

// DetermineMetricType determines whether to use float64 or int64 based on the input type
func DetermineMetricType(value any) string {
	switch value := value.(type) {
	case float64, float32:
		return "float64"
	case int, int64, int32, int16, int8, uint, uint64, uint32, uint16, uint8:
		return "int64"
	case string:
		// For strings, we'll try to determine by parsing
		// first as int64, then as float64
		if _, err := strconv.ParseInt(value, 10, 64); err == nil {
			return "int64"
		}
		return "float64"
	default:
		return "float64"
	}
}
