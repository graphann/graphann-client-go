package graphann

import (
	"context"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/graphann/graphann-client-go/generated"
)

func f32(v float32) *float32 { return &v }

func TestSearchRequestValidation(t *testing.T) {
	cases := []struct {
		name string
		req  SearchRequest
		want string // empty means valid
	}{
		{"plain", SearchRequest{Query: "q"}, ""},
		{"min_score with score", SearchRequest{Query: "q", MinScore: f32(0.3), MinScoreOn: MinScoreOnScore}, ""},
		{"min_score zero with rerank_score", SearchRequest{Query: "q", MinScore: f32(0), MinScoreOn: MinScoreOnRerankScore}, ""},
		{"min_score_on without min_score", SearchRequest{Query: "q", MinScoreOn: MinScoreOnScore}, "min_score_on requires min_score"},
		{"min_score without min_score_on", SearchRequest{Query: "q", MinScore: f32(0.3)}, "min_score_on must be"},
		{"min_score with unknown min_score_on", SearchRequest{Query: "q", MinScore: f32(0.3), MinScoreOn: "cosine"}, "min_score_on must be"},
		{"min_score NaN", SearchRequest{Query: "q", MinScore: f32(float32(math.NaN())), MinScoreOn: MinScoreOnScore}, "finite"},
		{"min_score Inf", SearchRequest{Query: "q", MinScore: f32(float32(math.Inf(1))), MinScoreOn: MinScoreOnScore}, "finite"},
		{"budget 1", SearchRequest{Query: "q", ContextBudget: &ContextBudget{Tokens: 1}}, ""},
		{"budget 32768", SearchRequest{Query: "q", ContextBudget: &ContextBudget{Tokens: 32768}}, ""},
		{"budget 0", SearchRequest{Query: "q", ContextBudget: &ContextBudget{Tokens: 0}}, "between 1 and 32768"},
		{"budget 32769", SearchRequest{Query: "q", ContextBudget: &ContextBudget{Tokens: 32769}}, "between 1 and 32768"},
		{"budget -1", SearchRequest{Query: "q", ContextBudget: &ContextBudget{Tokens: -1}}, "between 1 and 32768"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var hits atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hits.Add(1)
				_, _ = w.Write([]byte(`{"results":[],"total":0}`))
			}))
			defer srv.Close()
			_, err := newTestClient(t, srv).Search(context.Background(), "t", "i", tc.req)
			if tc.want == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !errors.Is(err, ErrValidation) || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want ErrValidation containing %q", err, tc.want)
			}
			if hits.Load() != 0 {
				t.Errorf("an invalid request must not be sent")
			}
		})
	}
}

func TestBatchSearchValidatesEachQuery(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_, _ = w.Write([]byte(`{"responses":[]}`))
	}))
	defer srv.Close()
	c := newTestClient(t, srv)

	on := generated.SearchRequestMinScoreOn("score")
	ok := generated.SearchRequest{MinScore: f32(0.2), MinScoreOn: &on}
	if _, err := c.BatchSearch(context.Background(), "t", "i", BatchSearchRequest{Queries: []generated.SearchRequest{ok}}); err != nil {
		t.Fatalf("valid batch: %v", err)
	}

	bad := []generated.SearchRequest{ok, {MinScoreOn: &on}}
	_, err := c.BatchSearch(context.Background(), "t", "i", BatchSearchRequest{Queries: bad})
	if !errors.Is(err, ErrValidation) || !strings.Contains(err.Error(), "queries[1]") {
		t.Fatalf("err = %v, want ErrValidation naming queries[1]", err)
	}
	big := []generated.SearchRequest{{ContextBudget: &generated.ContextBudget{Tokens: 32769}}}
	if _, err := c.BatchSearch(context.Background(), "t", "i", BatchSearchRequest{Queries: big}); !errors.Is(err, ErrValidation) {
		t.Fatalf("err = %v, want ErrValidation", err)
	}
	if hits.Load() != 1 {
		t.Errorf("only the valid batch must reach the server, got %d requests", hits.Load())
	}
}
