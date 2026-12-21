package graphann

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRetry_429ByErrorCode(t *testing.T) {
	tests := []struct {
		code      string
		wantCalls int64
	}{
		{ErrorCodeQuotaExceeded, 1},
		{ErrorCodeRateLimited, 3},
		{"", 3},
	}
	for _, tt := range tests {
		t.Run("code="+tt.code, func(t *testing.T) {
			h := newMockHandler(map[string]http.HandlerFunc{
				"GET /v1/tenants": func(w http.ResponseWriter, _ *http.Request) {
					writeJSON(t, w, http.StatusTooManyRequests, map[string]any{
						"error": map[string]any{"code": tt.code, "message": "refused"},
					})
				},
			})
			srv := httptest.NewServer(h)
			defer srv.Close()
			c := newTestClient(t, srv, WithRetryPolicy(RetryPolicy{MaxAttempts: 3, InitialBackoff: time.Millisecond}))

			_, err := c.ListTenants(context.Background())
			if !errors.Is(err, ErrRateLimited) {
				t.Fatalf("err = %v, want ErrRateLimited", err)
			}
			if got := h.Calls(); got != tt.wantCalls {
				t.Errorf("requests = %d, want %d", got, tt.wantCalls)
			}
		})
	}
}
