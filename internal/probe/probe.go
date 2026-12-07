// Package probe performs a single HTTP health check against an RPC endpoint.
package probe

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// ErrUnhealthy means the endpoint answered with a non-2xx status.
var ErrUnhealthy = errors.New("probe: endpoint reported an unhealthy status")

// Healthy issues a GET request and returns nil when the status is 2xx.
func Healthy(ctx context.Context, client *http.Client, url string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("probe: build request: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("probe: request failed: %w", err)
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("%w: %s", ErrUnhealthy, resp.Status)
	}
	return nil
}
