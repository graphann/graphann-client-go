package graphann

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func marshalMap(t *testing.T, v any) map[string]any {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestSearchRequestV013FieldsOmittedWhenUnset(t *testing.T) {
	m := marshalMap(t, SearchRequest{Query: "q"})
	for _, k := range []string{"context_budget", "min_score", "min_score_on", "recency"} {
		if _, ok := m[k]; ok {
			t.Errorf("unset %s must be omitted, got %v", k, m)
		}
	}
}

func TestSearchRequestV013FieldsEncoded(t *testing.T) {
	zero := float32(0)
	m := marshalMap(t, SearchRequest{
		Query:         "q",
		ContextBudget: &ContextBudget{Tokens: 2000},
		MinScore:      &zero,
		MinScoreOn:    MinScoreOnRerankScore,
		Recency:       &RecencyBoost{Field: "at", HalfLife: "24h", Weight: 0.5},
	})
	cb, _ := m["context_budget"].(map[string]any)
	if cb["tokens"] != 2000.0 {
		t.Errorf("context_budget = %v", m["context_budget"])
	}
	if v, ok := m["min_score"]; !ok || v != 0.0 {
		t.Errorf("min_score 0 must be sent, got %v (present=%v)", v, ok)
	}
	if m["min_score_on"] != "rerank_score" {
		t.Errorf("min_score_on = %v", m["min_score_on"])
	}
	rc, _ := m["recency"].(map[string]any)
	if rc["field"] != "at" || rc["half_life"] != "24h" || rc["weight"] != 0.5 {
		t.Errorf("recency = %v", m["recency"])
	}
}

func TestSearchResponseV013Decode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"results":[{"id":"d1","text":"Alpha beta. Gamma delta.","score":0.61,
			"tokens":7,"cite":[{"text":"Gamma delta.","start":12,"end":24}]}],
			"total":1,"answerable":true,"min_score_applied":true,"recency_applied":true,
			"context":{"token_count_source":"local_tokenizer","budget":2000,"tokens_used":7,
			"candidates":10,"dropped_duplicates":1,"dropped_over_budget":2}}`))
	}))
	defer srv.Close()
	c := newTestClient(t, srv)

	res, err := c.Search(context.Background(), "t", "i", SearchRequest{Query: "q"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Answerable == nil || !*res.Answerable || res.MinScoreApplied == nil || !*res.MinScoreApplied ||
		res.RecencyApplied == nil || !*res.RecencyApplied {
		t.Fatalf("flags not decoded: %+v", res)
	}
	r0 := res.Results[0]
	if r0.Tokens != 7 || len(r0.Cite) != 1 || r0.Cite[0].Text != "Gamma delta." || r0.Cite[0].Start != 12 || r0.Cite[0].End != 24 {
		t.Errorf("result tokens/cite = %+v", r0)
	}
	ci := res.Context
	if ci == nil || ci.Budget != 2000 || ci.TokensUsed != 7 || ci.Candidates != 10 ||
		ci.DroppedDuplicates != 1 || ci.DroppedOverBudget != 2 || string(ci.TokenCountSource) != "local_tokenizer" {
		t.Errorf("context = %+v", ci)
	}
}

func TestSearchResponseV013AbsentWhenNotSet(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"results":[{"id":"d1","score":0.5}],"total":1}`))
	}))
	defer srv.Close()
	res, err := newTestClient(t, srv).Search(context.Background(), "t", "i", SearchRequest{Query: "q"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Answerable != nil || res.MinScoreApplied != nil || res.RecencyApplied != nil || res.Context != nil ||
		res.Results[0].Cite != nil || res.Results[0].Tokens != 0 {
		t.Errorf("absent fields must stay unset: %+v", res)
	}
}

func TestBatchSearchResultV013Decode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"responses":[{"results":[],"total":0,"answerable":false,"min_score_applied":true,
			"context":{"token_count_source":"byte_bound","budget":10,"tokens_used":0,"candidates":3,
			"dropped_duplicates":0,"dropped_over_budget":3}}]}`))
	}))
	defer srv.Close()
	res, err := newTestClient(t, srv).BatchSearch(context.Background(), "t", "i", BatchSearchRequest{})
	if err != nil {
		t.Fatal(err)
	}
	r0 := (*res.Responses)[0]
	if r0.Answerable == nil || *r0.Answerable || r0.MinScoreApplied == nil || !*r0.MinScoreApplied ||
		r0.Context == nil || r0.Context.DroppedOverBudget != 3 {
		t.Errorf("batch result = %+v", r0)
	}
}

func TestCreateIndexRequestExternalServicesEncoding(t *testing.T) {
	m := marshalMap(t, CreateIndexRequest{Name: "n"})
	for _, k := range []string{"reranker_url", "reranker_model", "reranker_api_key_env",
		"chunker_url", "chunker_api_key_env", "chunker_timeout_ms", "chunker_max_chunks"} {
		if _, ok := m[k]; ok {
			t.Errorf("unset %s must be omitted", k)
		}
	}
	m = marshalMap(t, CreateIndexRequest{
		Name: "n", RerankerURL: "https://rr.internal/v1/rerank", RerankerModel: "bge", RerankerAPIKeyEnv: "RR_KEY",
		ChunkerURL: "https://ch.internal/split", ChunkerAPIKeyEnv: "CH_KEY", ChunkerTimeoutMS: 5000, ChunkerMaxChunks: 500,
	})
	want := map[string]any{
		"reranker_url": "https://rr.internal/v1/rerank", "reranker_model": "bge", "reranker_api_key_env": "RR_KEY",
		"chunker_url": "https://ch.internal/split", "chunker_api_key_env": "CH_KEY",
		"chunker_timeout_ms": 5000.0, "chunker_max_chunks": 500.0,
	}
	for k, v := range want {
		if m[k] != v {
			t.Errorf("%s = %v, want %v", k, m[k], v)
		}
	}
}

func TestUpdateIndexRequestExternalServicesEncoding(t *testing.T) {
	if m := marshalMap(t, UpdateIndexRequest{}); len(m) != 0 {
		t.Errorf("empty update must encode as {}, got %v", m)
	}
	empty, zero := "", 0
	m := marshalMap(t, UpdateIndexRequest{ChunkerURL: &empty, ChunkerTimeoutMS: &zero, RerankerURL: &empty})
	if v, ok := m["chunker_url"]; !ok || v != "" {
		t.Errorf("empty chunker_url must be sent to clear the group, got %v", m)
	}
	if v, ok := m["reranker_url"]; !ok || v != "" {
		t.Errorf("empty reranker_url must be sent to clear the group, got %v", m)
	}
	if v, ok := m["chunker_timeout_ms"]; !ok || v != 0.0 {
		t.Errorf("zero chunker_timeout_ms must be sent, got %v", m)
	}
}

func TestIndexV013DecodeExternalServices(t *testing.T) {
	var ix Index
	raw := `{"id":"i","tenant_id":"t","name":"n","status":"ready","num_docs":0,"num_chunks":0,"dimension":384,
		"reranker_url":"https://rr/v1/rerank","reranker_model":"bge","reranker_api_key_env":"RR_KEY",
		"chunker_url":"https://ch/split","chunker_api_key_env":"CH_KEY","chunker_timeout_ms":5000,"chunker_max_chunks":500}`
	if err := json.Unmarshal([]byte(raw), &ix); err != nil {
		t.Fatal(err)
	}
	if ix.RerankerURL != "https://rr/v1/rerank" || ix.RerankerModel != "bge" || ix.RerankerAPIKeyEnv != "RR_KEY" ||
		ix.ChunkerURL != "https://ch/split" || ix.ChunkerAPIKeyEnv != "CH_KEY" ||
		ix.ChunkerTimeoutMS != 5000 || ix.ChunkerMaxChunks != 500 {
		t.Errorf("index = %+v", ix)
	}
}

func TestExternalChunkerWireTypes(t *testing.T) {
	m := marshalMap(t, ExternalChunkerRequest{Text: "hello"})
	if m["text"] != "hello" || m["chunk_size"] != 0.0 || m["chunk_overlap"] != 0.0 {
		t.Errorf("request must always carry the three keys, got %v", m)
	}
	var resp ExternalChunkerResponse
	if err := json.Unmarshal([]byte(`{"chunks":[{"text":"a","start":0,"end":1},{"text":"b"}]}`), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Chunks) != 2 || resp.Chunks[0].End == nil || *resp.Chunks[0].End != 1 || resp.Chunks[1].Start != nil {
		t.Errorf("response = %+v", resp)
	}
	b, _ := json.Marshal(ExternalChunkerResponse{Chunks: []ExternalChunk{{Text: "b"}}})
	if string(b) != `{"chunks":[{"text":"b"}]}` {
		t.Errorf("optional offsets must be omitted, got %s", b)
	}
}

func TestCleanupOrphansStaleFiles(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		gotQuery = r.URL.RawQuery
		_, _ = w.Write([]byte(`{"removed":[],"freed_bytes":0,"min_age":"1h0m0s","dry_run":true,
			"stale_files":{"removed":["/data/x.part"],"freed_bytes":42,"failed":1,"protected":2,"error":"boom"}}`))
	}))
	defer srv.Close()
	c := newTestClient(t, srv)

	off := false
	got, err := c.CleanupOrphansWithOptions(context.Background(), CleanupOrphansOptions{DryRun: true, StaleFiles: &off})
	if err != nil {
		t.Fatal(err)
	}
	if gotQuery != "dry_run=true&stale_files=false" {
		t.Errorf("query = %q", gotQuery)
	}
	sf := got.StaleFiles
	if sf == nil || len(sf.Removed) != 1 || sf.FreedBytes != 42 || sf.Failed != 1 || sf.Protected != 2 ||
		sf.Error == nil || *sf.Error != "boom" {
		t.Errorf("stale_files = %+v", sf)
	}

	if _, err := c.CleanupOrphans(context.Background(), 0, false); err != nil {
		t.Fatal(err)
	}
	if gotQuery != "" {
		t.Errorf("legacy call must send no stale_files, query = %q", gotQuery)
	}
}

func TestCleanupOrphansReembedSpills(t *testing.T) {
	body := `{"removed":[],"freed_bytes":7,"min_age":"1h0m0s","dry_run":false,"reembed_spills":["/data/.reembed-resume/t/i"]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	c := newTestClient(t, srv)

	got, err := c.CleanupOrphans(context.Background(), 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.ReembedSpills) != 1 || got.ReembedSpills[0] != "/data/.reembed-resume/t/i" {
		t.Errorf("reembed_spills = %v", got.ReembedSpills)
	}

	body = `{"removed":[],"freed_bytes":0}`
	got, err = c.CleanupOrphans(context.Background(), 0, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.ReembedSpills) != 0 {
		t.Errorf("absent reembed_spills must decode empty, got %v", got.ReembedSpills)
	}
}

func TestSearchFilterMetadataFilterOperatorObjects(t *testing.T) {
	m := marshalMap(t, SearchFilter{MetadataFilter: map[string]any{
		"at":       map[string]any{"$gte": "2026-11-03T00:00:00Z"},
		"severity": map[string]any{"$in": []any{3, 4}},
		"team":     "core",
	}})
	mf, _ := m["metadata_filter"].(map[string]any)
	at, _ := mf["at"].(map[string]any)
	sev, _ := mf["severity"].(map[string]any)
	if at["$gte"] != "2026-11-03T00:00:00Z" || len(sev["$in"].([]any)) != 2 || mf["team"] != "core" {
		t.Errorf("metadata_filter = %v", mf)
	}
}
