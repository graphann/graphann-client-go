package graphann

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
)

// TestPathIDsStayOneSegment sends IDs that hold URL syntax through every
// operation. A "", "." or ".." ID must fail before a request leaves.
func TestPathIDsStayOneSegment(t *testing.T) {
	var path atomic.Value
	var calls atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		path.Store(strings.SplitN(r.RequestURI, "?", 2)[0])
		writeJSON(t, w, 200, map[string]any{})
	}))
	defer srv.Close()
	c := newTestClient(t, srv)
	ctx := context.Background()

	fields := map[string]func(*specIDs) *string{
		"tenantID":   func(i *specIDs) *string { return &i.tenant },
		"indexID":    func(i *specIDs) *string { return &i.index },
		"orgID":      func(i *specIDs) *string { return &i.org },
		"userID":     func(i *specIDs) *string { return &i.user },
		"resourceID": func(i *specIDs) *string { return &i.resource },
		"backupID":   func(i *specIDs) *string { return &i.backup },
		"keyID":      func(i *specIDs) *string { return &i.key },
		"jobID":      func(i *specIDs) *string { return &i.job },
	}
	for id, op := range specOperations(t) {
		for param, field := range fields {
			if !strings.Contains(op.path, "{"+param+"}") {
				continue
			}
			run := func(value string) error {
				ids := specIDs{tenant: "t1", index: "i1", org: "o1", user: "u1", resource: "r1", backup: "b1", key: "k1", job: "j1"}
				*field(&ids) = value
				calls.Store(0)
				return specCalls(ctx, c, ids)[id]()
			}
			for _, value := range []string{"#", "?", "/", "../", "../../t_2", "%2e%2e"} {
				_ = run(value) // only the request line is asserted
				got, _ := path.Load().(string)
				if calls.Load() == 0 || strings.Count(got, "/") != strings.Count(op.path, "/") ||
					!strings.Contains(got, url.PathEscape(value)) {
					t.Errorf("%s: %s=%q sent %q", id, param, value, got)
				}
			}
			for _, value := range []string{"", ".", ".."} {
				if id == "listTenantJobs" && value == "" {
					continue // an empty TenantID selects the node-wide listing
				}
				err := run(value)
				if calls.Load() != 0 {
					t.Errorf("%s: %s=%q sent a request to %v", id, param, value, path.Load())
				}
				// An iterator keeps its error to itself in specCalls.
				if id != "listDocumentsByPrefix" && id != "listTenantJobs" && !errors.Is(err, ErrInvalidID) {
					t.Errorf("%s: %s=%q err = %v, want ErrInvalidID", id, param, value, err)
				}
			}
		}
	}
}

func TestGetChunkByUUIDEscapesTheID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if want := "/v1/tenants/t_1/indexes/i_1/chunks/..%2Fa%23b"; r.RequestURI != want {
			t.Errorf("path = %q, want %q", r.RequestURI, want)
		}
		writeJSON(t, w, 200, map[string]any{"chunk_id": 1})
	}))
	defer srv.Close()
	c := newTestClient(t, srv)
	if _, err := c.GetChunkByUUID(context.Background(), "t_1", "i_1", "../a#b"); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"", ".", ".."} {
		if _, err := c.GetChunkByUUID(context.Background(), "t_1", "i_1", id); !errors.Is(err, ErrInvalidID) {
			t.Errorf("id %q: err = %v, want ErrInvalidID", id, err)
		}
	}
}
