package graphann

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

const indexWithClusterBody = `{"id":"idx1","tenant_id":"t1","name":"docs","status":"ready","num_docs":120,"num_chunks":900,"dimension":384,"created_at":"2026-12-01T10:00:00Z","cluster":{"documents":240,"chunks":1800,"bytes":73400320,"shards_total":2,"shards_ok":1,"partial":true}}`

func TestGetIndex_DecodesClusterTotals(t *testing.T) {
	srv := httptest.NewServer(newMockHandler(map[string]http.HandlerFunc{
		"GET /v1/tenants/t1/indexes/idx1": func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(indexWithClusterBody))
		},
	}))
	defer srv.Close()
	got, err := newTestClient(t, srv).GetIndex(context.Background(), "t1", "idx1")
	if err != nil {
		t.Fatalf("GetIndex: %v", err)
	}
	want := ClusterIndexCounts{Documents: 240, Chunks: 1800, Bytes: 73400320, ShardsTotal: 2, ShardsOK: 1, Partial: true}
	if got.Cluster == nil || *got.Cluster != want {
		t.Fatalf("Cluster = %+v, want %+v", got.Cluster, want)
	}
}

func TestGetIndex_ClusterAbsentOnOlderServer(t *testing.T) {
	srv := httptest.NewServer(newMockHandler(map[string]http.HandlerFunc{
		"GET /v1/tenants/t1/indexes/idx1": func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"idx1","tenant_id":"t1","name":"docs","status":"ready","num_docs":1,"num_chunks":2,"dimension":384,"created_at":"2026-12-01T10:00:00Z"}`))
		},
	}))
	defer srv.Close()
	got, err := newTestClient(t, srv).GetIndex(context.Background(), "t1", "idx1")
	if err != nil {
		t.Fatalf("GetIndex: %v", err)
	}
	if got.Cluster != nil {
		t.Fatalf("Cluster = %+v, want nil", got.Cluster)
	}
}

func TestListClusterJobs_SendsScopeAndDecodesNodes(t *testing.T) {
	var gotQuery map[string][]string
	srv := httptest.NewServer(newMockHandler(map[string]http.HandlerFunc{
		"GET /v1/jobs": func(w http.ResponseWriter, r *http.Request) {
			gotQuery = r.URL.Query()
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"jobs":[{"job_id":"j2","kind":"compaction","tenant_id":"t1","index_id":"idx1","status":"running","progress":{"chunks_done":5,"chunks_total":10},"created_at":"2026-12-18T10:00:00Z","node":"node-b"},{"job_id":"j1","kind":"backup","tenant_id":"t1","index_id":"idx1","status":"completed","progress":{"chunks_done":3,"chunks_total":3},"created_at":"2026-12-18T09:00:00Z","node":"node-a"}],"nodes_down":["node-c"],"total":2,"nodes_total":3,"nodes_ok":2,"partial":true}`))
		},
	}))
	defer srv.Close()
	got, err := newTestClient(t, srv).ListClusterJobs(context.Background(), ListJobsRequest{Status: JobStatusRunning, Limit: 25})
	if err != nil {
		t.Fatalf("ListClusterJobs: %v", err)
	}
	if gotQuery["scope"][0] != "cluster" || gotQuery["status"][0] != "running" || gotQuery["limit"][0] != "25" {
		t.Errorf("query = %v", gotQuery)
	}
	if _, has := gotQuery["cursor"]; has {
		t.Errorf("the cluster scope must not send a cursor: %v", gotQuery)
	}
	if len(got.Jobs) != 2 || got.Jobs[0].JobID != "j2" || got.Jobs[0].Node != "node-b" || got.Jobs[0].Progress.ChunksDone != 5 {
		t.Errorf("jobs = %+v", got.Jobs)
	}
	if got.Total != 2 || got.NodesTotal != 3 || got.NodesOK != 2 || !got.Partial || len(got.NodesDown) != 1 || got.NodesDown[0] != "node-c" {
		t.Errorf("envelope = %+v", got)
	}
}

func TestListClusterJobs_SingleNodeLocalList(t *testing.T) {
	srv := httptest.NewServer(newMockHandler(map[string]http.HandlerFunc{
		"GET /v1/jobs": func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"jobs":[],"total":0}`))
		},
	}))
	defer srv.Close()
	got, err := newTestClient(t, srv).ListClusterJobs(context.Background(), ListJobsRequest{})
	if err != nil {
		t.Fatalf("ListClusterJobs: %v", err)
	}
	if got.Total != 0 || got.NodesTotal != 0 || got.Partial || len(got.NodesDown) != 0 {
		t.Errorf("envelope = %+v", got)
	}
}
