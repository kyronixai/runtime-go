package runtime

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestRetry_429And503ReuseTurnID(t *testing.T) {
	var attempts atomic.Int32
	var seenKeys []string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := attempts.Add(1)
		seenKeys = append(seenKeys, r.Header.Get("Idempotency-Key"))
		if n == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "rate_limited"})
			return
		}
		if n == 2 {
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "server_busy"})
			return
		}
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{"response": "OK"})
	}))
	defer srv.Close()

	client, err := NewClient(Config{
		APIKey:          "kyr_test",
		BaseURL:         srv.URL,
		MaxRetries:      3,
		MaxRetryBackoff: 500 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}

	res, err := client.Run(context.Background(), RunOptions{Input: "hello"})
	if err != nil {
		t.Fatalf("expected retry success, got %v", err)
	}
	if res.Response != "OK" {
		t.Fatalf("expected OK, got %q", res.Response)
	}
	if attempts.Load() != 3 {
		t.Fatalf("expected 3 attempts, got %d", attempts.Load())
	}
	if seenKeys[0] == "" || seenKeys[0] != seenKeys[1] || seenKeys[1] != seenKeys[2] {
		t.Fatalf("expected identical turnId/Idempotency-Key across retries, got %v", seenKeys)
	}
}

func TestRetry_DoesNotRetryNon429_4xx(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "bad_request"})
	}))
	defer srv.Close()

	client, _ := NewClient(Config{APIKey: "kyr_test", BaseURL: srv.URL, MaxRetries: 3})
	_, err := client.Run(context.Background(), RunOptions{Input: "bad"})
	if err == nil {
		t.Fatal("expected error for 400")
	}
	if attempts.Load() != 1 {
		t.Fatalf("expected 1 attempt for 400, got %d", attempts.Load())
	}
}
