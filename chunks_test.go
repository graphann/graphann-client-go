package graphann

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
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
