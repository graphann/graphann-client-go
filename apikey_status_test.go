package graphann

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func apiKeyStatusClient(t *testing.T, route string, status int, code string, retryAfter string) *Client {
	t.Helper()
	srv := httptest.NewServer(newMockHandler(map[string]http.HandlerFunc{
		route: func(w http.ResponseWriter, r *http.Request) {
			if retryAfter != "" {
				w.Header().Set("Retry-After", retryAfter)
			}
			writeJSON(t, w, status, map[string]any{
				"error": map[string]any{"code": code, "message": "refused"},
			})
		},
	}))
	t.Cleanup(srv.Close)
	return newTestClient(t, srv, WithRetryPolicy(RetryPolicy{MaxAttempts: 1}))
}

func TestCreateAPIKey_ConflictMapsToErrConflict(t *testing.T) {
	c := apiKeyStatusClient(t, "POST /v1/tenants/t/api-keys", 409, "conflict", "")
	_, err := c.CreateAPIKey(context.Background(), "t", CreateAPIKeyRequest{UserID: "u_1", Name: "ci"})
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("want ErrConflict, got %v", err)
	}
}

func TestCreateAPIKey_UnavailableKeepsRetryAfter(t *testing.T) {
	c := apiKeyStatusClient(t, "POST /v1/tenants/t/api-keys", 503, "service_unavailable", "3")
	_, err := c.CreateAPIKey(context.Background(), "t", CreateAPIKeyRequest{UserID: "u_1", Name: "ci"})
	var ae *APIError
	if !errors.As(err, &ae) {
		t.Fatalf("want APIError, got %v", err)
	}
	if !errors.Is(err, ErrServer) || ae.RetryAfter != 3*time.Second {
		t.Fatalf("want ErrServer with 3s retry-after, got %v retry=%v", err, ae.RetryAfter)
	}
}

func TestRevokeAPIKey_UnavailableKeepsRetryAfter(t *testing.T) {
	c := apiKeyStatusClient(t, "DELETE /v1/tenants/t/api-keys/k1", 503, "service_unavailable", "3")
	err := c.RevokeAPIKey(context.Background(), "t", "k1")
	var ae *APIError
	if !errors.As(err, &ae) {
		t.Fatalf("want APIError, got %v", err)
	}
	if !errors.Is(err, ErrServer) || ae.RetryAfter != 3*time.Second {
		t.Fatalf("want ErrServer with 3s retry-after, got %v retry=%v", err, ae.RetryAfter)
	}
}
