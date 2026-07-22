package github

import (
	"net/http"
	"net/url"
	"testing"
	"time"
)

func TestCheckResponse_IntegerRetryAfter(t *testing.T) {
	resp := &http.Response{
		StatusCode: http.StatusForbidden,
		Header:     http.Header{"Retry-After": {"60"}},
		Request: &http.Request{
			Method: "GET",
			URL:    mustParseURL("https://api.github.com/repos/foo/bar"),
		},
	}

	err := CheckResponse(resp)
	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	abuseErr, ok := err.(*AbuseRateLimitError)
	if !ok {
		t.Fatalf("expected *AbuseRateLimitError, got %T", err)
	}

	if abuseErr.RetryAfter == nil {
		t.Fatal("expected non-nil RetryAfter")
	}

	if *abuseErr.RetryAfter != 60*time.Second {
		t.Errorf("expected 60s, got %v", *abuseErr.RetryAfter)
	}
}

func TestCheckResponse_HTTPDateRetryAfter(t *testing.T) {
	// Use a date 5 minutes in the future.
	future := time.Now().Add(5 * time.Minute)
	dateStr := future.Format(time.RFC1123)

	resp := &http.Response{
		StatusCode: http.StatusForbidden,
		Header:     http.Header{"Retry-After": {dateStr}},
		Request: &http.Request{
			Method: "GET",
			URL:    mustParseURL("https://api.github.com/repos/foo/bar"),
		},
	}

	err := CheckResponse(resp)
	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	abuseErr, ok := err.(*AbuseRateLimitError)
	if !ok {
		t.Fatalf("expected *AbuseRateLimitError, got %T", err)
	}

	if abuseErr.RetryAfter == nil {
		t.Fatal("expected non-nil RetryAfter")
	}

	// Should be approximately 5 minutes, within a 10-second tolerance.
	expected := 5 * time.Minute
	actual := *abuseErr.RetryAfter
	diff := actual - expected
	if diff < -10*time.Second || diff > 10*time.Second {
		t.Errorf("expected ~5m, got %v (diff %v)", actual, diff)
	}
}

func TestCheckResponse_HTTPDateRetryAfterPastDate(t *testing.T) {
	// Use a date in the past — should return zero duration.
	past := time.Now().Add(-10 * time.Minute)
	dateStr := past.Format(time.RFC1123)

	resp := &http.Response{
		StatusCode: http.StatusForbidden,
		Header:     http.Header{"Retry-After": {dateStr}},
		Request: &http.Request{
			Method: "GET",
			URL:    mustParseURL("https://api.github.com/repos/foo/bar"),
		},
	}

	err := CheckResponse(resp)
	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	abuseErr, ok := err.(*AbuseRateLimitError)
	if !ok {
		t.Fatalf("expected *AbuseRateLimitError, got %T", err)
	}

	if abuseErr.RetryAfter == nil {
		t.Fatal("expected non-nil RetryAfter")
	}

	if *abuseErr.RetryAfter != 0 {
		t.Errorf("expected 0 duration for past date, got %v", *abuseErr.RetryAfter)
	}
}

func TestCheckResponse_InvalidRetryAfter(t *testing.T) {
	resp := &http.Response{
		StatusCode: http.StatusForbidden,
		Header:     http.Header{"Retry-After": {"not-a-valid-value"}},
		Request: &http.Request{
			Method: "GET",
			URL:    mustParseURL("https://api.github.com/repos/foo/bar"),
		},
	}

	err := CheckResponse(resp)
	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	abuseErr, ok := err.(*AbuseRateLimitError)
	if !ok {
		t.Fatalf("expected *AbuseRateLimitError, got %T", err)
	}

	// RetryAfter should be nil — graceful degradation.
	if abuseErr.RetryAfter != nil {
		t.Errorf("expected nil RetryAfter for invalid header, got %v", *abuseErr.RetryAfter)
	}
}

func TestCheckResponse_MissingRetryAfter(t *testing.T) {
	resp := &http.Response{
		StatusCode: http.StatusForbidden,
		Header:     http.Header{},
		Request: &http.Request{
			Method: "GET",
			URL:    mustParseURL("https://api.github.com/repos/foo/bar"),
		},
	}

	// No Retry-After header — should return nil (not an abuse rate limit).
	err := CheckResponse(resp)
	if err != nil {
		t.Fatalf("expected nil for missing Retry-After, got %v", err)
	}
}

func TestCheckResponse_NonForbiddenStatus(t *testing.T) {
	resp := &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Retry-After": {"60"}},
		Request: &http.Request{
			Method: "GET",
			URL:    mustParseURL("https://api.github.com/repos/foo/bar"),
		},
	}

	err := CheckResponse(resp)
	if err != nil {
		t.Fatalf("expected nil for 200 status, got %v", err)
	}
}

func TestCheckResponse_ZeroSeconds(t *testing.T) {
	resp := &http.Response{
		StatusCode: http.StatusForbidden,
		Header:     http.Header{"Retry-After": {"0"}},
		Request: &http.Request{
			Method: "GET",
			URL:    mustParseURL("https://api.github.com/repos/foo/bar"),
		},
	}

	err := CheckResponse(resp)
	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	abuseErr, ok := err.(*AbuseRateLimitError)
	if !ok {
		t.Fatalf("expected *AbuseRateLimitError, got %T", err)
	}

	if abuseErr.RetryAfter == nil {
		t.Fatal("expected non-nil RetryAfter")
	}

	if *abuseErr.RetryAfter != 0 {
		t.Errorf("expected 0s, got %v", *abuseErr.RetryAfter)
	}
}

func TestParseRetryAfter_Integer(t *testing.T) {
	d := parseRetryAfter("120")
	if d == nil {
		t.Fatal("expected non-nil")
	}
	if *d != 120*time.Second {
		t.Errorf("expected 120s, got %v", *d)
	}
}

func TestParseRetryAfter_Empty(t *testing.T) {
	d := parseRetryAfter("")
	if d != nil {
		t.Errorf("expected nil, got %v", *d)
	}
}

func TestParseRetryAfter_Invalid(t *testing.T) {
	d := parseRetryAfter("garbage")
	if d != nil {
		t.Errorf("expected nil, got %v", *d)
	}
}

func TestParseRetryAfter_NegativeInteger(t *testing.T) {
	d := parseRetryAfter("-5")
	if d != nil {
		t.Errorf("expected nil for negative, got %v", *d)
	}
}

func TestParseRetryAfter_HTTPDate(t *testing.T) {
	future := time.Now().Add(2 * time.Minute)
	dateStr := future.Format(time.RFC1123)

	d := parseRetryAfter(dateStr)
	if d == nil {
		t.Fatal("expected non-nil")
	}

	// Should be approximately 2 minutes.
	expected := 2 * time.Minute
	diff := *d - expected
	if diff < -10*time.Second || diff > 10*time.Second {
		t.Errorf("expected ~2m, got %v (diff %v)", *d, diff)
	}
}

func TestParseRetryAfter_HTTPDateWithOffset(t *testing.T) {
	// RFC1123Z format: "Wed, 21 Oct 2015 07:28:00 +0000"
	future := time.Now().Add(3 * time.Minute)
	dateStr := future.Format(time.RFC1123Z)

	d := parseRetryAfter(dateStr)
	if d == nil {
		t.Fatal("expected non-nil")
	}

	expected := 3 * time.Minute
	diff := *d - expected
	if diff < -10*time.Second || diff > 10*time.Second {
		t.Errorf("expected ~3m, got %v (diff %v)", *d, diff)
	}
}

func mustParseURL(raw string) *url.URL {
	u, err := url.Parse(raw)
	if err != nil {
		panic(err)
	}
	return u
}