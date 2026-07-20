package main

import (
	"bytes"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestParseArgsInterspersed(t *testing.T) {
	opts, err := parseArgs([]string{"100", "--limit", "50"})
	if err != nil {
		t.Fatalf("parseArgs returned error: %v", err)
	}
	if opts.count != 100 {
		t.Fatalf("count = %d, want 100", opts.count)
	}
	if opts.limit == nil || opts.limit.Cmp(big.NewInt(50)) != 0 {
		t.Fatalf("limit = %v, want 50", opts.limit)
	}
}

func TestFibonacciRangeStopsAtLimit(t *testing.T) {
	values := fibonacciRange(100, big.NewInt(50))
	want := []string{"0", "1", "1", "2", "3", "5", "8", "13", "21", "34"}
	if len(values) != len(want) {
		t.Fatalf("got %d values, want %d", len(values), len(want))
	}
	for i, v := range values {
		if v.String() != want[i] {
			t.Fatalf("value %d = %s, want %s", i, v, want[i])
		}
	}
}

func TestFibonacciRangeBigInt(t *testing.T) {
	values := fibonacciRange(101, nil)
	if len(values) != 101 {
		t.Fatalf("got %d values, want 101", len(values))
	}
	if got := values[100].String(); got != "354224848179261915075" {
		t.Fatalf("F(100) = %s", got)
	}
}

func TestFibHandlerJSON(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/fib?n=10&limit=8", nil)
	rr := httptest.NewRecorder()
	newMux().ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	var got fibResponse
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Count != 7 {
		t.Fatalf("count = %d, want 7", got.Count)
	}
	if len(got.Values) != 7 || got.Values[6] != "8" {
		t.Fatalf("values = %v", got.Values)
	}
}

func TestRunPrintsValues(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"8", "--limit", "8"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run exit = %d, stderr = %s", code, stderr.String())
	}
	want := "0\n1\n1\n2\n3\n5\n8\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
}
