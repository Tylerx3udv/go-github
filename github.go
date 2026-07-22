package github

import (
	"fmt"
	"net/http"
	"strconv"
	"time"
)

// AbuseRateLimitError represents an error triggered by GitHub's secondary rate limiting.
// It includes the Retry-After duration parsed from the response header, which may
// be expressed as either an integer number of seconds or an HTTP-date (RFC 7231).
type AbuseRateLimitError struct {
	Response          *http.Response
	Message           string `json:"message"`
	DocumentationURL  string `json:"documentation_url"`
	// RetryAfter is the parsed duration from the Retry-After header.
	// It is nil when the header is missing or cannot be parsed.
	RetryAfter *time.Duration
}

// Error implements the error interface.
func (r *AbuseRateLimitError) Error() string {
	return fmt.Sprintf("%v %v: %d %v %v",
		r.Response.Request.Method, r.Response.Request.URL,
		r.Response.StatusCode, http.StatusText(r.Response.StatusCode), r.Message)
}

// parseRetryAfter parses the Retry-After header value and returns a duration.
// The header can be either:
//   - A non-negative integer representing seconds (e.g., "120")
//   - An HTTP-date in RFC 1123 format (e.g., "Wed, 21 Oct 2015 07:28:00 GMT")
//
// Returns nil if the header is missing, empty, or cannot be parsed.
func parseRetryAfter(header string) *time.Duration {
	if header == "" {
		return nil
	}

	// First, try parsing as an integer (seconds).
	if seconds, err := strconv.Atoi(header); err == nil {
		if seconds < 0 {
			return nil
		}
		d := time.Duration(seconds) * time.Second
		return &d
	}

	// If integer parsing fails, try parsing as an HTTP-date.
	// time.ParseTime handles RFC1123, RFC1123Z, and several other common formats.
	if t, err := time.Parse(time.RFC1123, header); err == nil {
		d := time.Until(t)
		if d < 0 {
			// The date is in the past; return zero duration.
			zero := time.Duration(0)
			return &zero
		}
		return &d
	}

	// Try the variant with numeric timezone offset (RFC1123Z).
	if t, err := time.Parse(time.RFC1123Z, header); err == nil {
		d := time.Until(t)
		if d < 0 {
			zero := time.Duration(0)
			return &zero
		}
		return &d
	}

	// Fallback: try http.ParseTime which is more lenient.
	if t, err := http.ParseTime(header); err == nil {
		d := time.Until(t)
		if d < 0 {
			zero := time.Duration(0)
			return &zero
		}
		return &d
	}

	// Could not parse the header at all.
	return nil
}

// CheckResponse inspects the HTTP response and returns an error if the response
// indicates a rate limit or other error condition.
//
// For 403 Forbidden responses with a Retry-After header (secondary rate limiting),
// it returns an AbuseRateLimitError with the parsed retry duration. The Retry-After
// header is parsed as both an integer (seconds) and an HTTP-date (RFC 7231).
func CheckResponse(r *http.Response) error {
	if r.StatusCode != http.StatusForbidden {
		return nil
	}

	// Check for secondary rate limit: 403 with Retry-After header.
	retryAfter := r.Header.Get("Retry-After")
	if retryAfter == "" {
		return nil
	}

	duration := parseRetryAfter(retryAfter)

	return &AbuseRateLimitError{
		Response:         r,
		Message:          "secondary rate limit exceeded",
		DocumentationURL: "https://docs.github.com/en/rest/overview/rate-limits-for-the-rest-api",
		RetryAfter:       duration,
	}
}