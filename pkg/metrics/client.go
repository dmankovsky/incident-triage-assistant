// Package metrics provides Prometheus client functionality
package metrics

import (
	"context"
	"fmt"
	"time"

	"github.com/prometheus/client_golang/api"
	v1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"
)

// Client wraps the Prometheus API client
type Client struct {
	api     v1.API
	timeout time.Duration
}

// NewClient creates a new Prometheus client
func NewClient(url string, timeout time.Duration) (*Client, error) {
	client, err := api.NewClient(api.Config{
		Address: url,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create prometheus client: %w", err)
	}

	return &Client{
		api:     v1.NewAPI(client),
		timeout: timeout,
	}, nil
}

// QueryResult represents a Prometheus query result
type QueryResult struct {
	Metric    map[string]string
	Value     float64
	Timestamp time.Time
}

// Query executes an instant query
func (c *Client) Query(ctx context.Context, query string) ([]QueryResult, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	result, warnings, err := c.api.Query(ctx, query, time.Now())
	if err != nil {
		return nil, fmt.Errorf("prometheus query failed: %w", err)
	}

	if len(warnings) > 0 {
		for _, w := range warnings {
			fmt.Printf("Warning: %s\n", w)
		}
	}

	return parseQueryResult(result)
}

// QueryRange executes a range query
func (c *Client) QueryRange(ctx context.Context, query string, start, end time.Time, step time.Duration) ([]RangeResult, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	r := v1.Range{
		Start: start,
		End:   end,
		Step:  step,
	}

	result, warnings, err := c.api.QueryRange(ctx, query, r)
	if err != nil {
		return nil, fmt.Errorf("prometheus range query failed: %w", err)
	}

	if len(warnings) > 0 {
		for _, w := range warnings {
			fmt.Printf("Warning: %s\n", w)
		}
	}

	return parseRangeResult(result)
}

// RangeResult represents a time series result
type RangeResult struct {
	Metric map[string]string
	Values []TimeValue
}

// TimeValue represents a timestamp-value pair
type TimeValue struct {
	Timestamp time.Time
	Value     float64
}

// parseQueryResult converts Prometheus result to QueryResult
func parseQueryResult(value model.Value) ([]QueryResult, error) {
	var results []QueryResult

	switch v := value.(type) {
	case model.Vector:
		for _, sample := range v {
			results = append(results, QueryResult{
				Metric:    metricToMap(sample.Metric),
				Value:     float64(sample.Value),
				Timestamp: sample.Timestamp.Time(),
			})
		}
	case *model.Scalar:
		results = append(results, QueryResult{
			Metric:    make(map[string]string),
			Value:     float64(v.Value),
			Timestamp: v.Timestamp.Time(),
		})
	default:
		return nil, fmt.Errorf("unsupported result type: %T", value)
	}

	return results, nil
}

// parseRangeResult converts Prometheus range result to RangeResult
func parseRangeResult(value model.Value) ([]RangeResult, error) {
	matrix, ok := value.(model.Matrix)
	if !ok {
		return nil, fmt.Errorf("expected matrix result, got %T", value)
	}

	var results []RangeResult
	for _, stream := range matrix {
		var values []TimeValue
		for _, pair := range stream.Values {
			values = append(values, TimeValue{
				Timestamp: pair.Timestamp.Time(),
				Value:     float64(pair.Value),
			})
		}

		results = append(results, RangeResult{
			Metric: metricToMap(stream.Metric),
			Values: values,
		})
	}

	return results, nil
}

// metricToMap converts model.Metric to map
func metricToMap(m model.Metric) map[string]string {
	result := make(map[string]string, len(m))
	for k, v := range m {
		result[string(k)] = string(v)
	}
	return result
}

// HealthCheck checks Prometheus connectivity
func (c *Client) HealthCheck(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	_, err := c.api.Runtimeinfo(ctx)
	if err != nil {
		return fmt.Errorf("prometheus health check failed: %w", err)
	}

	return nil
}
