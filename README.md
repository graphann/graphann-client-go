# graphann-go

Official Go client SDK for the [GraphANN](https://graphann.com) vector
database.

- Module: `github.com/graphann/graphann-client-go`
- Version: `v0.21.0`
- License: see [`./LICENSE`](./LICENSE)

The SDK speaks the v1 HTTP API and exposes idiomatic Go types for
tenant, index, document, search, job, cluster, and settings operations.

## Install

Install the tagged release from GitHub:

```bash
go get github.com/graphann/graphann-client-go@v0.21.0
```

## Short quickstart

```go
c, _ := graphann.NewClient(graphann.WithBaseURL("http://localhost:38888"))
defer c.Close()
idx, _ := c.CreateIndex(context.Background(), "t_demo", graphann.CreateIndexRequest{Name: "demo"})
_, _ = c.AddDocuments(context.Background(), "t_demo", idx.ID, graphann.AddDocumentsRequest{Documents: []graphann.Document{{Text: "hello"}}})
res, _ := c.Search(context.Background(), "t_demo", idx.ID, graphann.SearchRequest{Query: "hello", K: 5})
fmt.Println(res.Total)
```

A full end-to-end example (tenant + index + ingest + search + hot model
swap) lives at [`examples/quickstart/main.go`](./examples/quickstart/main.go):

```bash
GRAPHANN_BASE_URL=http://localhost:38888 \
GRAPHANN_ADMIN_KEY=<node admin token> \
go run ./examples/quickstart
```

Set `GRAPHANN_ADMIN_KEY` when the server requires the node admin token to
create a tenant. This is the case with `--strict-auth`, or when an admin token
is configured and any tenant has a key. The example creates the tenant
with the token, mints a tenant key and then uses only that key. It ignores the
token when you set both `GRAPHANN_TENANT_ID` and `GRAPHANN_API_KEY`.

The node admin token passes every tenant check on the node, so it reads and
changes the data of all tenants. Keep it with the operator, and give
applications a tenant key. The server answers 401 to a wrong token.

### Cross-encoder reranking (optional)

When the server has a reranker configured (via `--reranker-url`), opt in
per-query with `Rerank: true`. The reranker rescores the top-`CandidateK`
HNSW candidates and returns the top-`RerankK` (or top-`K`) by relevance.
No-op against servers without a reranker — safe to set unconditionally.

```go
res, _ := c.Search(ctx, "t_demo", idx.ID, graphann.SearchRequest{
    Query:      "what does the standard say about audit trails?",
    K:          10,
    Rerank:     true,   // opt-in per query
    CandidateK: 50,     // HNSW pool size before rerank (optional, default max(4*K, 50))
    RerankK:    10,     // post-rerank result count (optional, default K)
})
// res.Results[i].Score remains the cosine similarity (always populated).
// res.Results[i].RerankScore is non-nil ONLY when the server actually
// reranked this result; it carries the cross-encoder's native score
// and reflects the result ordering. When nil, the server didn't
// rerank and ordering is by Score (cosine).
// res.RerankApplied distinguishes true, explicit false, and absent (nil).
// Sharded text searches can rerank on the coordinator.
for _, r := range res.Results {
    if r.RerankScore != nil {
        // Reranked: ordered by *r.RerankScore.
    } else {
        // First-stage only: ordered by r.Score.
    }
}
```

See `docs/RERANKER.md` in the server repo for setup, model choice
(bge-reranker-v2-m3 vs qwen3-reranker), and tuning guidance.

## Public surface

```go
type Client struct { /* opaque */ }

func NewClient(opts ...Option) (*Client, error)

// Construction options
type Option func(*config) error
func WithBaseURL(url string) Option
func WithAPIKey(tenantID, apiKey string) Option
func WithAdminToken(token string) Option // X-GraphANN-Admin-Token
func WithHTTPClient(*http.Client) Option
func WithTLSConfig(*tls.Config) Option
func WithRetryPolicy(RetryPolicy) Option
func WithUserAgent(string) Option
func WithLogger(slog.Handler) Option
func WithSingleflight(window time.Duration) Option
func WithQueryCache(maxEntries int, ttl time.Duration) Option
func WithMetricsHook(MetricsHook) Option

// Health
func (c *Client) Health(ctx context.Context) (*HealthResponse, error)
func (c *Client) Ready(ctx context.Context)  (*HealthResponse, error)

// Tenants
func (c *Client) CreateTenant(ctx context.Context, req CreateTenantRequest) (*Tenant, error)
func (c *Client) GetTenant   (ctx context.Context, tenantID string)         (*Tenant, error)
func (c *Client) ListTenants (ctx context.Context)                          (*ListTenantsResponse, error)
func (c *Client) DeleteTenant(ctx context.Context, tenantID string)         (*DeleteTenantResponse, error)
func (c *Client) GetTenantQuota   (ctx context.Context, tenantID string)                                   (*TenantQuotaResponse, error)
func (c *Client) UpdateTenantQuota(ctx context.Context, tenantID string, req UpdateTenantQuotaRequest)     (*TenantQuotaResponse, error)

// Indexes
func (c *Client) CreateIndex   (ctx context.Context, tenantID string, req CreateIndexRequest)              (*Index, error)
func (c *Client) GetIndex      (ctx context.Context, tenantID, indexID string)                             (*Index, error)
func (c *Client) ListIndexes   (ctx context.Context, tenantID string)                                      (*ListIndexesResponse, error)
func (c *Client) UpdateIndex   (ctx context.Context, tenantID, indexID string, req UpdateIndexRequest)     (*Index, error)
func (c *Client) DeleteIndex   (ctx context.Context, tenantID, indexID string)                             error
func (c *Client) GetIndexStatus(ctx context.Context, tenantID, indexID string)                             (*IndexStatusResponse, error)
func (c *Client) GetLiveStats  (ctx context.Context, tenantID, indexID string)                             (*LiveStatsResponse, error)
func (c *Client) CompactIndex  (ctx context.Context, tenantID, indexID string)                             (*CompactResponse, error)
func (c *Client) ClearIndex    (ctx context.Context, tenantID, indexID string)                             (*ClearIndexResponse, error)
func (c *Client) CompactAllIndexes(ctx context.Context, tenantID string)                                   (*CompactAllResponse, error)
func (c *Client) GetEmbedSpaceAdmin(ctx context.Context)                                                   (*EmbedSpaceAdminResponse, error)
func (c *Client) FlushIndex    (ctx context.Context, tenantID, indexID string)                             (*FlushIndexResponse, error)
func (c *Client) RebuildGraph  (ctx context.Context, tenantID, indexID string)                             (*RebuildGraphResponse, error)
func (c *Client) UpsertResource(ctx context.Context, tenantID, indexID, resourceID string, req UpsertResourceRequest) (*UpsertResourceResponse, error)

// Maintenance
func (c *Client) CleanupOrphans           (ctx context.Context, minAge time.Duration, dryRun bool) (*CleanupOrphansResponse, error)
func (c *Client) CleanupOrphansWithOptions(ctx context.Context, o CleanupOrphansOptions)           (*CleanupOrphansResponse, error)
func (c *Client) RunIndexGC               (ctx context.Context, tenantID, indexID string)          (*GCResponse, error)
func (c *Client) RunAdminGC               (ctx context.Context)                                    (*GCResponse, error)

// License
func (c *Client) GetLicenseStatus(ctx context.Context)            (*LicenseStatus, error)
func (c *Client) GetLicenseAudit (ctx context.Context, limit int) ([]LicenseAuditEvent, error)

// Lifecycle
func (c *Client) Close() error

// Documents
func (c *Client) AddDocuments         (ctx context.Context, tenantID, indexID string, req AddDocumentsRequest)         (*AddDocumentsResponse, error)
func (c *Client) ImportDocuments      (ctx context.Context, tenantID, indexID string, req ImportDocumentsRequest)      (*ImportDocumentsResponse, error)
func (c *Client) GetPendingStatus     (ctx context.Context, tenantID, indexID string)                                  (*PendingStatusResponse, error)
func (c *Client) ProcessPending       (ctx context.Context, tenantID, indexID string)                                  (*ProcessPendingResponse, error)
func (c *Client) ClearPending         (ctx context.Context, tenantID, indexID string)                                  (*ClearPendingResponse, error)
func (c *Client) GetDocument          (ctx context.Context, tenantID, indexID string, docID int)                       (*DocumentResponse, error)
func (c *Client) DeleteDocument       (ctx context.Context, tenantID, indexID string, docID int)                       (*DeleteDocumentResponse, error)
func (c *Client) BulkDeleteDocuments  (ctx context.Context, tenantID, indexID string, req BulkDeleteDocumentsRequest)  (*BulkDeleteDocumentsResponse, error)
func (c *Client) BulkDeleteByExternalIDs(ctx context.Context, tenantID, indexID string, req BulkDeleteByExternalIDsRequest) (*BulkDeleteByExternalIDsResponse, error)
func (c *Client) ListDocuments        (ctx context.Context, tenantID, indexID string, req ListDocumentsRequest)        *Iter[ListDocumentEntry]
func (c *Client) GetChunk             (ctx context.Context, tenantID, indexID string, chunkID int)                     (*ChunkResponse, error)
func (c *Client) GetChunkByUUID       (ctx context.Context, tenantID, indexID, chunkUUID string)                      (*ChunkResponse, error)
func (c *Client) DeleteChunkByUUID    (ctx context.Context, tenantID, indexID, chunkUUID string)                      (*DeleteChunksResponse, error)
// Deprecated: returns ErrConflict and sends no request.
func (c *Client) DeleteChunks         (ctx context.Context, tenantID, indexID string, req DeleteChunksRequest)         (*DeleteChunksResponse, error)

// Search — unified: text via req.Query, vector via req.Vector (one of the two required)
func (c *Client) Search       (ctx context.Context, tenantID, indexID string, req SearchRequest)      (*SearchResponse, error)
func (c *Client) BatchSearch  (ctx context.Context, tenantID, indexID string, req BatchSearchRequest) (*BatchSearchResponse, error)
func (c *Client) MultiSearch  (ctx context.Context, orgID, userID string, req MultiSearchRequest)     (*MultiSearchResponse, error)
func (c *Client) SyncDocuments(ctx context.Context, orgID string, req SyncDocumentsRequest)           (*SyncDocumentsResponse, error)
func (c *Client) ListUserIndexes  (ctx context.Context, orgID, userID string)                         (*ListIndexesResponse, error)
func (c *Client) ListSharedIndexes(ctx context.Context, orgID string)                                 (*ListIndexesResponse, error)

// Async jobs
func (c *Client) SwitchEmbeddingModel(ctx context.Context, tenantID, indexID string, req SwitchEmbeddingModelRequest) (*SwitchEmbeddingModelResponse, error)
func (c *Client) GetJob             (ctx context.Context, jobID string)                                                (*Job, error)
func (c *Client) ListJobs           (ctx context.Context, req ListJobsRequest)                                         *Iter[Job]
func (c *Client) ListClusterJobs    (ctx context.Context, req ListJobsRequest)                                         (*ClusterJobsResponse, error)

// Cluster (read-only)
func (c *Client) GetClusterNodes (ctx context.Context) (*ListClusterNodesResponse, error)
func (c *Client) GetClusterShards(ctx context.Context) (*ListClusterShardsResponse, error)
func (c *Client) GetClusterHealth(ctx context.Context) (*ClusterHealthResponse, error)

// LLM settings (per organization)
func (c *Client) GetLLMSettings   (ctx context.Context, orgID string)                          (*LLMSettings, error)
func (c *Client) UpdateLLMSettings(ctx context.Context, orgID string, settings LLMSettings)    (*LLMSettings, error)
func (c *Client) DeleteLLMSettings(ctx context.Context, orgID string)                          (*DeleteLLMSettingsResponse, error)

// API key management (admin-only)
func (c *Client) CreateAPIKey(ctx context.Context, tenantID string, req CreateAPIKeyRequest) (*CreateAPIKeyResponse, error)
func (c *Client) RevokeAPIKey(ctx context.Context, tenantID, keyID string)                    error
func (c *Client) DeleteUser  (ctx context.Context, tenantID, userID string)                   error
func (c *Client) ListAPIKeys (ctx context.Context, tenantID string)                          (*ListAPIKeysResponse, error)
func (c *Client) GetAPIKeyStatus(ctx context.Context)                                         (*APIKeyStatusResponse, error)

// Backups (server needs --backup-dir or --backup-s3-bucket)
func (c *Client) CreateBackup (ctx context.Context, tenantID, indexID string)                                       (*CreateBackupResponse, error)
func (c *Client) ListBackups  (ctx context.Context, tenantID string)                                                (*ListBackupsResponse, error)
func (c *Client) RestoreBackup(ctx context.Context, tenantID, backupID string, req RestoreBackupRequest)            (*RestoreBackupResponse, error)
func (c *Client) DeleteBackup (ctx context.Context, tenantID, backupID string)                                      (*DeleteBackupResponse, error)
func (c *Client) ListAllBackups   (ctx context.Context, req ListAllBackupsRequest)                                  *Iter[AdminBackupRow]
func (c *Client) ListAllBackupsPage(ctx context.Context, req ListAllBackupsRequest, cursor string)                  (*AdminBackupList, error)
func (c *Client) GetBackupStatus  (ctx context.Context)                                                             (*BackupScheduleStatus, error)
```

`ListAllBackups` and `GetBackupStatus` are admin routes. `ListAllBackups`
follows the server's keyset `next_cursor`, so you never handle cursors yourself.
`ListAllBackupsPage` fetches a single page instead. It returns `Total` (every
backup matching the filters) and `NextCursor` (empty on the last page); pass
an empty cursor for the first page.
`UpdateTenantQuota` needs the node admin token when the node requires one.
A quota of 0 removes the limit, and ingest over the quota fails with
`ErrInsufficientStorage`.

`CompactAllIndexes` queues every index of a tenant for compaction. Indexes
compact one at a time. The response lists the queued IDs and, in `Skipped`,
indexes already queued or running. It returns `ErrConflict` when the server
has no compaction scheduler; track progress with `ListJobs`.
`GetEmbedSpaceAdmin` is an admin-only, fleet-wide report of embedding-space
state: one row per index in `Indexes`, per-state totals in `Counts`, and the
serving embedder's `ServerModel`, `ServerDimension` and `Policy`.

`SearchRequest` accepts `GroupBy: graphann.SearchGroupByDocument` with
`MaxPerDoc` to cap the chunks returned per document. `CreateIndexRequest`
accepts `ChunkSize` and `ChunkOverlap` together. `CreateAPIKeyRequest` accepts
a `Role` (`APIKeyRoleAdmin`, `APIKeyRoleEditor` or `APIKeyRoleViewer`).
`AddDocumentsResponse.Warnings` lists advisory notices for a request that
still succeeded.

Related search is a normal `Search` call with `RelatedTo` (a stored
document's external ID) and no `Query` or `Vector`. `Hops` (1-3), `Fanout`
(1-50), `NovelOnly` and `Diversity` (0-1) shape the walk. A walk sets
`SearchResult.Path`, `Support` and `DirectScore`, and `SearchResponse.Exhaustive`.
`SearchResponse.ShardsProbed` reports the shards a query visited. In
`BatchSearch`, each query is a `generated.SearchRequest` and takes the same
fields, plus `group_by` and `max_per_doc`.

## Listing documents

```go
it := c.ListDocuments(ctx, tenantID, indexID, graphann.ListDocumentsRequest{Prefix: "notes/"})
for {
    for it.Next(ctx) {
        doc := it.Item()
        _ = doc.ID
        if s := it.Shards(); s != nil && s.Partial {
            log.Printf("missing for now: %v", s.DegradedShards)
        }
    }
    var ae *graphann.APIError
    if !errors.As(it.Err(), &ae) || ae.RetryAfter == 0 || ae.Code == graphann.ErrorCodeQuotaExceeded {
        break
    }
    time.Sleep(ae.RetryAfter)
    it.Resume() // repeats the same cursor
}
if err := it.Err(); err != nil {
    return err
}
```

- **End.** Only an absent `next_cursor` ends a listing. A page can be short or empty before that. The cursor is opaque: do not build one from an external ID.
- **Partial pages.** `it.Shards()` is the shard status of the last page. It is nil for an index with one shard. `Partial` is true when a shard did not answer. The documents of the missing shard come on a later page, possibly after higher IDs. A listing that reaches its end is complete.
- **Repeats.** After a partial page the server can send an ID again. The iterator drops it. It holds no IDs before the first partial page. After it, the memory grows with the number of IDs that the listing returns.
- **429 and 503.** The client waits for `Retry-After` and repeats the same cursor, up to its retry limit. After that `Next` returns false and `Err` returns the error. `APIError.Details` of a 503 can hold the shard status. Call `Resume` to continue with the same cursor.
- **Server upgrade.** Start a listing again if it ran during a server upgrade. An older node can end it early without an error.
- **Saved cursors.** `NextPage` returns the cursor and `SetCursor` starts a new iterator at it. The new iterator does not know the IDs of the old one, so your code must drop repeats across the two.
- **Server version.** The merged listing needs server v4.174.43 or later. An older server lists only the shard of the node that answers, and it sends no shard status.

## Errors

Every operation returns either nil or a wrapped `*APIError`. Use
sentinel matchers:

```go
res, err := c.Search(ctx, t, i, req)
switch {
case errors.Is(err, graphann.ErrRateLimited):
    var ae *graphann.APIError
    errors.As(err, &ae)
    time.Sleep(ae.RetryAfter)
case errors.Is(err, graphann.ErrIndexNotReady):
    // back off and try again later
case errors.Is(err, graphann.ErrUnauthorized):
    // refresh credentials
case err != nil:
    return err
}
```

Sentinels: `ErrUnauthorized`, `ErrForbidden`, `ErrNotFound`,
`ErrConflict`, `ErrPayloadTooLarge`, `ErrRateLimited`,
`ErrIndexNotReady`, `ErrServer`, `ErrNetwork`, `ErrBadRequest`,
`ErrValidation`, `ErrNotImplemented`, `ErrUnprocessable`,
`ErrInsufficientStorage`, `ErrConfig`. `ErrInsufficientStorage` (HTTP 507) is
not retried. The `ErrorCode*` constants name the values of `APIError.Code`.

## Production knobs

- **Hardened HTTP client**: tuned `DialContext`, `TLSHandshakeTimeout`,
  `ResponseHeaderTimeout`, `ExpectContinueTimeout`,
  `MaxIdleConnsPerHost`, `IdleConnTimeout`. Override with
  `WithHTTPClient` for instrumented transports.
- **Retries with jitter**: exponential backoff, honours `Retry-After`
  on 429/503 (integer-seconds and HTTP-date forms). Configure with
  `WithRetryPolicy`. Default: 3 attempts, 100ms base, 5s cap, 20% jitter.
  A 429 with the code `quota_exceeded` is not retried.
- **Body cap**: every response body is read through
  `io.LimitReader(resp.Body, 50 MiB)` to bound memory usage.
- **gzip**: request bodies remain plain JSON at every size. The SDK
  requests and decodes gzip-compressed responses.
- **User-Agent**: `graphann-go/0.21.0 (go1.21+; goos/goarch)` by default.
- **Singleflight**: opt-in with `WithSingleflight(window)`. Concurrent
  identical search requests are coalesced; the result stays sticky for
  `window` after completion.
- **Query cache**: opt-in with `WithQueryCache(max, ttl)`. LRU + TTL
  cache of `*SearchResponse`, keyed on
  `(tenantID, indexID, request fingerprint)`.
  Successful mutations invalidate the full cache and singleflight generation.
  Reads already in flight can return their original result, but cannot seed
  the new cache or be joined by reads started after a mutation completes.
- **Metrics hook**: `WithMetricsHook` registers a callback invoked on
  every request — useful for Prometheus counters or OpenTelemetry spans.

## Regenerating wire types

Install `oapi-codegen`, then run the generator:

```bash
go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@latest
scripts/generate-types.sh
```

The generator and staleness test prefer `api/openapi/spec.yaml` in this
repository, then `../api/openapi/spec.yaml` in the shared SDK checkout.
Set `GRAPHANN_SPEC` to override the schema path. The staleness test runs
with the unit tests when `oapi-codegen` is available.

## Testing

Unit tests stub the HTTP layer with `httptest.NewServer`:

```bash
go test -race -count=1 ./...
```

Integration tests are gated by the `integration` build tag and require
`GRAPHANN_BASE_URL`. Optional: `GRAPHANN_TENANT_ID`, `GRAPHANN_API_KEY`.

```bash
GRAPHANN_BASE_URL=http://localhost:38888 \
GRAPHANN_TENANT_ID=t_demo GRAPHANN_API_KEY=k \
go test -tags integration -count=1 ./...
```

## License

Commercial — see [`./LICENSE`](./LICENSE).
