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

func TestDeleteUser_HitsUserPathAndReturnsNothingOn204(t *testing.T) {
	var method, path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path = r.Method, r.URL.EscapedPath()
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)
	c := newTestClient(t, srv)
	if err := c.DeleteUser(context.Background(), "t", "u 1"); err != nil {
		t.Fatalf("DeleteUser: %v", err)
	}
	if method != "DELETE" || path != "/v1/tenants/t/users/u%201" {
		t.Fatalf("got %s %s", method, path)
	}
}

func TestDeleteUser_NotFoundMapsToErrNotFound(t *testing.T) {
	c := apiKeyStatusClient(t, "DELETE /v1/tenants/t/users/u_1", 404, "not_found", "")
	if err := c.DeleteUser(context.Background(), "t", "u_1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestDeleteUser_UnavailableKeepsRetryAfter(t *testing.T) {
	c := apiKeyStatusClient(t, "DELETE /v1/tenants/t/users/u_1", 503, "service_unavailable", "3")
	err := c.DeleteUser(context.Background(), "t", "u_1")
	var ae *APIError
	if !errors.As(err, &ae) {
		t.Fatalf("want APIError, got %v", err)
	}
	if !errors.Is(err, ErrServer) || ae.RetryAfter != 3*time.Second {
		t.Fatalf("want ErrServer with 3s retry-after, got %v retry=%v", err, ae.RetryAfter)
	}
}
