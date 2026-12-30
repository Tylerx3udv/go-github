package github

import (
	"fmt"
	"net/http"
	"strconv"
	"time"
)

// AbuseRateLimitError occurs when a secondary rate limit is triggered.
type AbuseRateLimitError struct {
	Message    string
	RetryAfter time.Duration
}

func (e *AbuseRateLimitError) Error() string {
	return fmt.Sprintf("%v (retry after %v)", e.Message, e.RetryAfter)
}

// parseRetryAfter parses the Retry-After header value.
func parseRetryAfter(header string) time.Duration {
	if header == "" {
		return 0
	}

	// 1. Try parsing as integer seconds
	if seconds, err := strconv.Atoi(header); err == nil {
		return time.Duration(seconds) * time.Second
	}

	// 2. Try parsing as HTTP-date
	if t, err := http.ParseTime(header); err == nil {
		return time.Until(t)
	}

	return 0
}

// CheckResponse checks the API response for errors.
func CheckResponse(r *http.Response) error {
	if r.StatusCode == http.StatusForbidden {
		retryAfter := parseRetryAfter(r.Header.Get("Retry-After"))
		if retryAfter > 0 {
			return &AbuseRateLimitError{
				Message:    "secondary rate limit triggered",
				RetryAfter: retryAfter,
			}
		}
	}
	return nil
}
