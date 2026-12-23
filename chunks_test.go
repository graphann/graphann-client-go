package graphann

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const testChunkUUID = "0190f5fe-7c1a-7c3e-9a55-3f1d2b4c5d6e"

func TestGetChunkByUUID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if want := "/v1/tenants/t_1/indexes/i_1/chunks/" + testChunkUUID; r.URL.Path != want {
			t.Errorf("path = %q, want %q", r.URL.Path, want)
		}
		writeJSON(t, w, 200, map[string]any{"chunk_id": 42, "text": "hello"})
	}))
	defer srv.Close()

	got, err := newTestClient(t, srv).GetChunkByUUID(context.Background(), "t_1", "i_1", testChunkUUID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ChunkID != 42 || got.Text != "hello" {
		t.Errorf("chunk = %+v", got)
	}
}

func TestGetChunkByUUID_CompactedIsNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(t, w, 404, errBody("not_found", "Chunk not found"))
	}))
	defer srv.Close()

	_, err := newTestClient(t, srv).GetChunkByUUID(context.Background(), "t_1", "i_1", testChunkUUID)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestDeleteChunkByUUID_SendsNoBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("method = %s, want DELETE", r.Method)
		}
		if want := "/v1/tenants/t_1/indexes/i_1/chunks/" + testChunkUUID; r.URL.Path != want {
			t.Errorf("path = %q, want %q", r.URL.Path, want)
		}
		if r.ContentLength != 0 {
			t.Errorf("ContentLength = %d, want 0: the server reads a body as a delete by integer ID", r.ContentLength)
		}
		writeJSON(t, w, 200, map[string]any{"deleted": 1, "index_id": "i_1"})
	}))
	defer srv.Close()

	got, err := newTestClient(t, srv).DeleteChunkByUUID(context.Background(), "t_1", "i_1", testChunkUUID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Deleted != 1 || got.IndexID != "i_1" {
		t.Errorf("response = %+v", got)
	}
}

func TestDeleteChunkByUUID_UnknownUUID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(t, w, 404, errBody("chunk_uuid_unknown", "no chunk has this UUID"))
	}))
	defer srv.Close()

	_, err := newTestClient(t, srv).DeleteChunkByUUID(context.Background(), "t_1", "i_1", testChunkUUID)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Code != ErrorCodeChunkUUIDUnknown {
		t.Errorf("err = %v, want code %q", err, ErrorCodeChunkUUIDUnknown)
	}
}

func TestDeleteChunkByUUID_RetriesBusyIndex(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			w.Header().Set("Retry-After", "1")
			writeJSON(t, w, 503, errBody("service_unavailable", "the index is busy"))
			return
		}
		writeJSON(t, w, 200, map[string]any{"deleted": 1, "index_id": "i_1"})
	}))
	defer srv.Close()

	c := newTestClient(t, srv, WithRetryPolicy(RetryPolicy{MaxAttempts: 2, InitialBackoff: time.Millisecond, MaxBackoff: 2 * time.Second}))
	got, err := c.DeleteChunkByUUID(context.Background(), "t_1", "i_1", testChunkUUID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Deleted != 1 || calls.Load() != 2 {
		t.Errorf("deleted = %d, calls = %d, want 1 and 2", got.Deleted, calls.Load())
	}
}

func TestDeleteChunkByUUID_RefusesPathTraversal(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request %s", r.URL.Path)
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	for _, id := range []string{"", ".", ".."} {
		if _, err := c.DeleteChunkByUUID(context.Background(), "t_1", "i_1", id); !errors.Is(err, ErrInvalidID) {
			t.Errorf("DeleteChunkByUUID(%q) err = %v, want ErrInvalidID", id, err)
		}
	}
}

func TestDeleteChunks_IsRefusedWithoutARequest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request %s", r.URL.Path)
	}))
	defer srv.Close()

	//nolint:staticcheck // the deprecated method is under test
	_, err := newTestClient(t, srv).DeleteChunks(context.Background(), "t_1", "i_1", DeleteChunksRequest{ChunkIDs: []int{4}})
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v, want ErrConflict", err)
	}
	for _, want := range []string{"DeleteChunkByUUID", "BulkDeleteByExternalIDs"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("err %q does not name %s", err, want)
		}
	}
}

func TestGetChunkByUUID_DecodesExternalID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(t, w, 200, map[string]any{"chunk_id": 3, "text": "hello", "external_id": "doc-1"})
	}))
	defer srv.Close()

	got, err := newTestClient(t, srv).GetChunkByUUID(context.Background(), "t_1", "i_1", testChunkUUID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ExternalID != "doc-1" {
		t.Errorf("ExternalID = %q, want doc-1", got.ExternalID)
	}
}

func TestImportDocuments_DecodesExternalIDs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(t, w, 201, map[string]any{
			"index_id": "i_1", "imported": 2, "document_ids": []int{0, 1},
			"external_ids": []string{"a", "doc_7f3c"}, "pending_total": 2, "status": "processing",
		})
	}))
	defer srv.Close()

	got, err := newTestClient(t, srv).ImportDocuments(context.Background(), "t_1", "i_1", ImportDocumentsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.ExternalIDs) != 2 || got.ExternalIDs[0] != "a" || got.ExternalIDs[1] != "doc_7f3c" {
		t.Errorf("ExternalIDs = %v", got.ExternalIDs)
	}
}
