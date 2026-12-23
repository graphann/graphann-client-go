package graphann

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

const listingRoute = "GET /v1/tenants/t/indexes/i/documents"

// shardedPages is a listing that loses shard-1 on its second page. The later
// pages are empty, repeat an ID and are short.
var shardedPages = map[string]string{
	"":   `{"documents":[{"id":"a"},{"id":"b"}],"next_cursor":"c1","partial":false,"shards_total":2,"shards_ok":2}`,
	"c1": `{"documents":[{"id":"c"},{"id":"d"}],"next_cursor":"c2","partial":true,"shards_total":2,"shards_ok":1,"degraded_shards":["shard-1"]}`,
	"c2": `{"documents":[],"next_cursor":"c3","partial":false,"shards_total":2,"shards_ok":2}`,
	"c3": `{"documents":[{"id":"bb"},{"id":"c"}],"next_cursor":"c4","partial":false,"shards_total":2,"shards_ok":2}`,
	"c4": `{"documents":[{"id":"e"}],"partial":false,"shards_total":2,"shards_ok":2}`,
}

// listingServer serves shardedPages. refuse can answer a request instead; n is
// the number of requests so far, from 1.
func listingServer(t *testing.T, refuse func(w http.ResponseWriter, cursor string, n int64) bool) (*httptest.Server, *[]string) {
	t.Helper()
	var n atomic.Int64
	cursors := &[]string{}
	srv := httptest.NewServer(newMockHandler(map[string]http.HandlerFunc{
		listingRoute: func(w http.ResponseWriter, r *http.Request) {
			cursor := r.URL.Query().Get("cursor")
			*cursors = append(*cursors, cursor)
			if refuse != nil && refuse(w, cursor, n.Add(1)) {
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(shardedPages[cursor]))
		},
	}))
	t.Cleanup(srv.Close)
	return srv, cursors
}

func writeRefusal(t *testing.T, w http.ResponseWriter, status int, retryAfter string) {
	t.Helper()

	body := map[string]any{"code": ErrorCodeRateLimited, "message": "refused"}
	if status == http.StatusServiceUnavailable {
		body["code"] = ErrorCodeServiceUnavailable
		body["details"] = map[string]any{
			"partial": true, "shards_total": 2, "shards_ok": 0, "degraded_shards": []string{"shard-0", "shard-1"},
		}
	}
	w.Header().Set("Retry-After", retryAfter)
	writeJSON(t, w, status, map[string]any{"error": body})
}

func documentIDs(docs []ListDocumentEntry) []string {
	ids := make([]string, 0, len(docs))
	for _, d := range docs {
		ids = append(ids, d.ID)
	}
	return ids
}

func TestListDocuments_FollowsCursorPastEmptyPageAndDropsRepeats(t *testing.T) {
	srv, cursors := listingServer(t, nil)
	c := newTestClient(t, srv)

	docs, err := c.ListDocuments(context.Background(), "t", "i", ListDocumentsRequest{}).All(context.Background())
	if err != nil {
		t.Fatalf("All: %v", err)
	}
	if got, want := documentIDs(docs), []string{"a", "b", "c", "d", "bb", "e"}; !slices.Equal(got, want) {
		t.Errorf("IDs = %v, want %v", got, want)
	}
	if want := []string{"", "c1", "c2", "c3", "c4"}; !slices.Equal(*cursors, want) {
		t.Errorf("cursors = %v, want %v", *cursors, want)
	}
}

func TestListDocuments_RepeatsTheCursorAfterRetryAfter(t *testing.T) {
	for _, status := range []int{http.StatusTooManyRequests, http.StatusServiceUnavailable} {
		status := status
		t.Run(http.StatusText(status), func(t *testing.T) {
			t.Parallel()
			srv, cursors := listingServer(t, func(w http.ResponseWriter, _ string, n int64) bool {
				if n != 2 {
					return false
				}
				writeRefusal(t, w, status, "1")
				return true
			})
			c := newTestClient(t, srv, WithRetryPolicy(RetryPolicy{MaxAttempts: 2, InitialBackoff: time.Millisecond}))

			start := time.Now()
			if _, err := c.ListDocuments(context.Background(), "t", "i", ListDocumentsRequest{}).All(context.Background()); err != nil {
				t.Fatalf("All: %v", err)
			}
			if d := time.Since(start); d < time.Second {
				t.Errorf("waited %v, want at least the 1s of Retry-After", d)
			}
			if want := []string{"", "c1", "c1", "c2", "c3", "c4"}; !slices.Equal(*cursors, want) {
				t.Errorf("cursors = %v, want %v", *cursors, want)
			}
		})
	}
}

func TestListDocuments_CancelStopsTheRetryAfterWait(t *testing.T) {
	srv, cursors := listingServer(t, func(w http.ResponseWriter, _ string, _ int64) bool {
		writeRefusal(t, w, http.StatusServiceUnavailable, "30")
		return true
	})
	c := newTestClient(t, srv, WithRetryPolicy(DefaultRetryPolicy()))
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err := c.ListDocuments(ctx, "t", "i", ListDocumentsRequest{}).All(ctx)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want context.DeadlineExceeded", err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("returned after %v, want at once", d)
	}
	if len(*cursors) != 1 {
		t.Errorf("requests = %d, want 1", len(*cursors))
	}
}

func TestListDocuments_ShardsReportsEachPage(t *testing.T) {
	srv, _ := listingServer(t, nil)
	c := newTestClient(t, srv)
	it := c.ListDocuments(context.Background(), "t", "i", ListDocumentsRequest{})
	if it.Shards() != nil {
		t.Errorf("Shards before the first page = %+v, want nil", it.Shards())
	}

	partial := map[string]bool{}
	for it.Next(context.Background()) {
		partial[it.Item().ID] = it.Shards().Partial
		if it.Item().ID == "c" {
			want := ListShardStatus{Partial: true, ShardsTotal: 2, ShardsOK: 1, DegradedShards: []string{"shard-1"}}
			if !reflect.DeepEqual(*it.Shards(), want) {
				t.Errorf("Shards = %+v, want %+v", *it.Shards(), want)
			}
		}
	}
	want := map[string]bool{"a": false, "b": false, "c": true, "d": true, "bb": false, "e": false}
	if it.Err() != nil || !reflect.DeepEqual(partial, want) {
		t.Errorf("partial = %v, err = %v, want %v", partial, it.Err(), want)
	}
}

func TestListDocuments_OneShardHasNoShardStatus(t *testing.T) {
	srv := httptest.NewServer(newMockHandler(map[string]http.HandlerFunc{
		listingRoute: func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"documents":[{"id":"a"}]}`))
		},
	}))
	defer srv.Close()
	it := newTestClient(t, srv).ListDocuments(context.Background(), "t", "i", ListDocumentsRequest{})
	if docs, err := it.All(context.Background()); err != nil || len(docs) != 1 || it.Shards() != nil {
		t.Errorf("docs = %v, err = %v, Shards = %v, want one document and no status", docs, err, it.Shards())
	}
}

func TestListDocuments_NextPageReturnsEmptyPages(t *testing.T) {
	srv, _ := listingServer(t, nil)
	it := newTestClient(t, srv).ListDocuments(context.Background(), "t", "i", ListDocumentsRequest{})
	var pages [][]string
	for {
		docs, next, err := it.NextPage(context.Background())
		if err != nil {
			t.Fatalf("NextPage: %v", err)
		}
		pages = append(pages, documentIDs(docs))
		if next == "" {
			break
		}
	}
	if want := [][]string{{"a", "b"}, {"c", "d"}, {}, {"bb"}, {"e"}}; !reflect.DeepEqual(pages, want) {
		t.Errorf("pages = %v, want %v", pages, want)
	}
}

func TestListDocuments_ResumeRepeatsTheCursor(t *testing.T) {
	srv, cursors := listingServer(t, func(w http.ResponseWriter, _ string, n int64) bool {
		switch n {
		case 1:
			writeRefusal(t, w, http.StatusTooManyRequests, "1")
		case 4:
			writeRefusal(t, w, http.StatusServiceUnavailable, "1")
		default:
			return false
		}
		return true
	})
	it := newTestClient(t, srv).ListDocuments(context.Background(), "t", "i", ListDocumentsRequest{})

	var ids []string
	var failures []*APIError
	for {
		docs, err := it.All(context.Background())
		ids = append(ids, documentIDs(docs)...)
		if err == nil {
			break
		}
		var apiErr *APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("err = %v, want *APIError", err)
		}
		failures = append(failures, apiErr)
		it.Resume()
	}
	if len(failures) != 2 {
		t.Fatalf("failures = %v, want 2", failures)
	}
	if !errors.Is(failures[0], ErrRateLimited) || !errors.Is(failures[1], ErrServer) {
		t.Errorf("failures = %v, want ErrRateLimited and ErrServer", failures)
	}
	details, _ := failures[1].Details.(map[string]any)
	if failures[1].RetryAfter != time.Second || details["shards_total"] != float64(2) {
		t.Errorf("RetryAfter = %v, Details = %v", failures[1].RetryAfter, failures[1].Details)
	}
	if want := []string{"a", "b", "c", "d", "bb", "e"}; !slices.Equal(ids, want) {
		t.Errorf("IDs = %v, want %v", ids, want)
	}
	if want := []string{"", "", "c1", "c2", "c2", "c3", "c4"}; !slices.Equal(*cursors, want) {
		t.Errorf("cursors = %v, want %v", *cursors, want)
	}
}
