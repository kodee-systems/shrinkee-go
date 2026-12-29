package shrinkee

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// isTransient is true when another attempt may succeed.
func isTransient(err error) bool {
	var api *APIError
	if !errors.As(err, &api) {
		return false
	}
	switch api.Code {
	case "NETWORK_ERROR":
		return true
	case "DAILY_CAP_REACHED":
		// The daily cap lifts at the next UTC day: waiting for it inside a call is pointless.
		return false
	}
	return api.Status == http.StatusTooManyRequests || api.Status == http.StatusServiceUnavailable
}

// delay is the wait before the attempt that follows number attempt, counted from 0.
func delay(err error, attempt int) time.Duration {
	var api *APIError
	if errors.As(err, &api) && api.RetryAfter != nil {
		return time.Duration(*api.RetryAfter * float64(time.Second))
	}
	return 200 * time.Millisecond << min(attempt, 16)
}

// retryAfter reads a Retry-After header, which holds a number of seconds or an HTTP date.
func retryAfter(header string) *float64 {
	header = strings.TrimSpace(header)
	if number, err := strconv.ParseUint(header, 10, 32); err == nil {
		seconds := float64(number)
		return &seconds
	}
	date, err := http.ParseTime(header)
	if err != nil {
		return nil
	}
	seconds := max(time.Until(date).Seconds(), 0)
	return &seconds
}

// sleep waits, and returns the error of the context when it ends first.
func sleep(ctx context.Context, wait time.Duration) error {
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
