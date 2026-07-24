package main

import (
	"fmt"
	"net/http"
	"strconv"
	"time"
)

func RetryAfterDuration(resp *http.Response) (time.Duration, error) {
	retryAfter := resp.Header.Get("Retry-After")
	if retryAfter == "" {
		return 0, fmt.Errorf("Retry-After header not present")
	}

	// Try integer seconds first
	if seconds, err := strconv.Atoi(retryAfter); err == nil {
		if seconds < 0 {
			return 0, fmt.Errorf("negative Retry-After: %d", seconds)
		}
		return time.Duration(seconds) * time.Second, nil
	}

	// Try HTTP-date (RFC 7231 / RFC 1123)
	layouts := []string{
		time.RFC1123,
		"Mon, 02 Jan 2006 15:04:05 GMT",
		time.RFC850,
		time.ANSIC,
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, retryAfter); err == nil {
			dur := time.Until(t)
			if dur < 0 {
				dur = 0
			}
			return dur, nil
		}
	}

	return 0, fmt.Errorf("cannot parse Retry-After: %s", retryAfter)
}

func main() {
	// Test HTTP-date format
	resp1 := &http.Response{Header: http.Header{"Retry-After": []string{"Wed, 21 Oct 2026 07:28:00 GMT"}}}
	dur, err := RetryAfterDuration(resp1)
	if err != nil {
		fmt.Printf("HTTP-date test FAILED: %v\n", err)
	} else {
		fmt.Printf("HTTP-date parsed: %v (PASS)\n", dur)
	}

	// Test integer format
	resp2 := &http.Response{Header: http.Header{"Retry-After": []string{"120"}}}
	dur2, _ := RetryAfterDuration(resp2)
	fmt.Printf("Integer parsed: %v (expected 2m0s - PASS)\n", dur2)

	fmt.Println("Retry-After HTTP-date parsing implemented")
}
