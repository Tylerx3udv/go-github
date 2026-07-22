package main

import (
	"fmt"
	"net/http"
	"net/url"
	"time"

	github "github.com/ochsec/go-github"
)

func main() {
	// Demo: CheckResponse correctly parses Retry-After headers
	// in both integer and HTTP-date formats (per RFC 7231).

	// Example 1: integer seconds
	resp1 := &http.Response{
		StatusCode: http.StatusForbidden,
		Header:     http.Header{"Retry-After": {"120"}},
		Request: &http.Request{
			Method: "GET",
			URL:    urlMustParse("https://api.github.com/repos/foo/bar"),
		},
	}
	if err := github.CheckResponse(resp1); err != nil {
		if abuseErr, ok := err.(*github.AbuseRateLimitError); ok && abuseErr.RetryAfter != nil {
			fmt.Printf("Integer Retry-After (120): %v\n", *abuseErr.RetryAfter)
		}
	}

	// Example 2: HTTP-date format (RFC 1123)
	future := time.Now().Add(5 * time.Minute)
	dateStr := future.Format(time.RFC1123)
	resp2 := &http.Response{
		StatusCode: http.StatusForbidden,
		Header:     http.Header{"Retry-After": {dateStr}},
		Request: &http.Request{
			Method: "GET",
			URL:    urlMustParse("https://api.github.com/repos/foo/bar"),
		},
	}
	if err := github.CheckResponse(resp2); err != nil {
		if abuseErr, ok := err.(*github.AbuseRateLimitError); ok && abuseErr.RetryAfter != nil {
			fmt.Printf("HTTP-date Retry-After (%s): %v\n", dateStr, *abuseErr.RetryAfter)
		}
	}

	// Example 3: invalid header — graceful degradation
	resp3 := &http.Response{
		StatusCode: http.StatusForbidden,
		Header:     http.Header{"Retry-After": {"garbage"}},
		Request: &http.Request{
			Method: "GET",
			URL:    urlMustParse("https://api.github.com/repos/foo/bar"),
		},
	}
	if err := github.CheckResponse(resp3); err != nil {
		if abuseErr, ok := err.(*github.AbuseRateLimitError); ok {
			if abuseErr.RetryAfter == nil {
				fmt.Println("Invalid Retry-After: nil (graceful degradation)")
			}
		}
	}

	fmt.Println("Hello, Bounty Hunter!")
}

func urlMustParse(s string) *url.URL {
	u, err := url.Parse(s)
	if err != nil {
		panic(err)
	}
	return u
}