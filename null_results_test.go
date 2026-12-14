package graphann

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Servers before the GRAPH-392 fix send "results": null for a search, a
// one-hop related search and an org multi-search with no hits.
func nullResultsClient(t *testing.T, body string) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return newTestClient(t, srv)
}

func TestSearchDecodesNullResults(t *testing.T) {
	c := nullResultsClient(t, `{"results": null, "total": 0}`)
	for name, req := range map[string]SearchRequest{
		"text":    {Query: "q"},
		"vector":  {Vector: []float32{0.1, 0.2}},
		"related": {RelatedTo: "doc-1"},
	} {
		res, err := c.Search(context.Background(), "t", "i", req)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(res.Results) != 0 || res.Total != 0 {
			t.Errorf("%s: results = %v, total = %d", name, res.Results, res.Total)
		}
	}
}

func TestMultiSearchDecodesNullResults(t *testing.T) {
	c := nullResultsClient(t, `{"results": null, "total": 0, "query": "q", "org_id": "o1", "user_id": "u1"}`)
	res, err := c.MultiSearch(context.Background(), "o1", "u1", MultiSearchRequest{Query: "q"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Results) != 0 || res.Total != 0 || res.OrgID != "o1" {
		t.Errorf("response = %+v", res)
	}
}
