# AGENTS.md — graphann-go for coding agents

LLM-usage guide for the Go client SDK. Every snippet below uses real method
names and signatures from this package (`package graphann`). Import path:
`github.com/graphann/graphann-client-go`. Package name in code: `graphann`.

All methods take a `context.Context` first and return `(*T, error)` (or just
`error` for `DeleteIndex` / `RevokeAPIKey`). List methods such as
`ListDocuments`, `ListJobs` and `ListAllBackups` return an `*Iter[T]`;
`ListAllBackupsPage` returns one page with its `Total` and `NextCursor`.

## Install

Install the GitHub release with
`go get github.com/graphann/graphann-client-go@v0.21.0`;
see [README installation](README.md#install).

## Client construction + auth

`NewClient(opts ...Option)` requires at least `WithBaseURL`. `WithAPIKey`
sets the tenant ID and API key sent as `X-Tenant-ID` / `X-API-Key` on every
request. `WithAdminToken` sets the node admin token sent as
`X-GraphANN-Admin-Token` for node-level admin routes. Call `Close()` when done.

```go
import (
    "context"
    graphann "github.com/graphann/graphann-client-go"
)

c, err := graphann.NewClient(
    graphann.WithBaseURL("https://graphann.example.com"),
    graphann.WithAPIKey("t_demo", "gak_secret"),
)
if err != nil {
    return err
}
defer c.Close()

ctx := context.Background()
```

Other options: `WithHTTPClient`, `WithTLSConfig`, `WithRetryPolicy`,
`WithUserAgent`, `WithLogger`, `WithSingleflight`, `WithQueryCache`,
`WithMetricsHook`. The client reads no environment variables.

## Create tenant

```go
tnt, err := c.CreateTenant(ctx, graphann.CreateTenantRequest{Name: "demo"})
// tnt.ID is the tenant ID. An existing ID returns ErrConflict unless you
// send the node admin token, which returns the existing tenant.
```

## Create index

`Compression` and `Approximate` are pointers — leave nil to take the server
default. Compression values: "scalar", "binary", "pq",
`"recompute"`.

```go
approx := true
compression := "scalar"
idx, err := c.CreateIndex(ctx, tnt.ID, graphann.CreateIndexRequest{
    Name:        "docs",
    Compression: &compression,
    Approximate: &approx,
})
// idx.ID is the index ID used by the calls below.
```

## Ingest text documents

```go
res, err := c.AddDocuments(ctx, tnt.ID, idx.ID, graphann.AddDocumentsRequest{
    Documents: []graphann.Document{
        {ID: "doc-1", Text: "the quick brown fox", Metadata: map[string]any{"lang": "en"}},
        {ID: "doc-2", Text: "lorem ipsum dolor sit amet"},
    },
})
// res.Added, res.ChunkIDs ([]string), res.ExternalIDs (sharded ingest only).
```

Set `Document.Upsert = true` to make ingest idempotent by external ID (deletes
prior chunks with the same ID first).

## Ingest precomputed vectors

Set `Document.Vector` on EVERY document in the batch (mixed batches are
rejected with 400). Vector length must match the index dimension; the first
ingest into a fresh index fixes it. On this path the per-document `Upsert`
flag is ignored (precomputed inserts are upsert-by-external-ID already).

```go
res, err := c.AddDocuments(ctx, tnt.ID, idx.ID, graphann.AddDocumentsRequest{
    Documents: []graphann.Document{
        {ID: "v-1", Vector: []float32{0.1, 0.2, 0.3 /* ... */}},
        {ID: "v-2", Vector: []float32{0.4, 0.5, 0.6 /* ... */}},
    },
})
```

## Search (text, vector, rerank, ef_search)

Related search: set `RelatedTo` (a stored document's external ID) and leave
`Query`/`Vector` empty. `Hops` (1-3), `Fanout` (1-50), `NovelOnly` and
`Diversity` (0-1) shape a multi-hop walk; results then carry `Path`,
`Support` and `DirectScore`, and the response carries `Exhaustive`.
`SearchResponse.ShardsProbed` counts the shards visited. `BatchSearch`
queries are `generated.SearchRequest` values with the same fields.

Set either `Query` (text) or `Vector` (precomputed embedding). `Rerank` only
applies to the text `Query` path; `CandidateK` / `RerankK` are effective only
when `Rerank` is true. `EfSearch` overrides the HNSW beam width per query.

```go
sr, err := c.Search(ctx, tnt.ID, idx.ID, graphann.SearchRequest{
    Query:      "brown fox",
    K:          10,
    EfSearch:   128,
    Rerank:     true,
    CandidateK: 50,
    RerankK:    10,
    Filter: graphann.SearchFilter{
        RepoIDs: []string{"repo-a"},
        Equals:  map[string]string{"lang": "en"},
    },
})
for _, hit := range sr.Results {
    // hit.Score is always first-stage cosine. hit.RerankScore is non-nil
    // only when the server actually reranked this result.
    _ = hit.ID
    _ = hit.Score
    _ = hit.RerankScore
}
```

### Context budget, min_score, recency, citations

Answer-grounding options (each sent only when set):

- `ContextBudget` returns the passages of the `k`-result pool that fit a token budget (1 to 32768), with exact duplicates dropped. Each kept result gains `tokens` and, for a text query, `cite` (up to 2 best-matching sentences with UTF-8 byte offsets). The response gains `context`.
- `MinScore` drops results below a score; `MinScoreOn` (`score` or `rerank_score`) is required with it. The response gains `answerable` (false when nothing reached the threshold) and `min_score_applied` (false when `rerank_score` was asked but the reranker did not run, so results are unfiltered).
- `Recency` boosts fresh documents: `weight * 2^(-age/half_life)` is added to the score, where `age` comes from an RFC3339 string in the sidecar `field`. The response sets `recency_applied`.

Options the server refuses together (each row is a 400 from the server source; wire names are shown, and the Go fields are CamelCase):

| Option | Refused with | Rule |
|---|---|---|
| `context_budget` | `related_to` | not supported with related search |
| `context_budget` | `group_by` | cannot be combined |
| `context_budget` | `filter.omit_text` | needs passage text |
| `context_budget` | a sharded index | not supported on sharded indexes yet |
| `context_budget.tokens` | outside 1 to 32768 | must be between 1 and 32768 |
| `min_score_on` | no `min_score` | requires `min_score` |
| `min_score` | no `min_score_on`, or a value other than `score` or `rerank_score` | `min_score_on` must be `score` or `rerank_score`; `min_score` must be finite |
| `min_score_on: "score"` | `hybrid: true` | the hybrid order is RRF, not the order of `score`; use `rerank_score` with `rerank` |
| `min_score_on: "rerank_score"` | `rerank` not true | requires `rerank=true` |
| `min_score` | `related_to` | not supported with related search |
| `recency` | `related_to` | not supported with related search |
| `recency` | a sharded index | not supported on sharded indexes yet |
| `recency` | `search/batch` | not supported in a batch; the whole batch gets 400 |
| `recency` | `filter.omit_metadata` | `omit_metadata` cannot be combined with `recency` |
| `recency.half_life` | not a positive Go duration | for example `"720h"` |
| `recency.weight` | not a finite number above 0 | must be positive |
| `recency.field` | empty | required |
| `group_by` | a sharded index | not supported on sharded indexes yet |
| `filter.omit_metadata` | `group_by` | `chunk_count` is reported in the metadata |
| `search/batch` | a sharded index | send each query to `/search` |

The SDK returns an error that wraps `ErrValidation` before it sends a request for `min_score_on` without `min_score`, `min_score` without a valid `min_score_on`, a non-finite `min_score`, and `context_budget.tokens` outside 1 to 32768. For a batch, the error names the query index. It does not check the other rows, which need server state.

`recency.half_life` is a Go `time.ParseDuration` string such as `"720h"` or `"90m"`; units are `ns`, `us`, `ms`, `s`, `m` and `h` (there is no day unit). `recency.field` is a key of the document's metadata (the sidecar metadata you ingest) whose value is an RFC3339 timestamp such as `"2026-11-03T00:00:00Z"`. A row whose field is missing or not RFC3339 keeps its score.

`context` (response, set with `context_budget`) has `token_count_source` (`local_tokenizer`, `byte_bound` or `mixed`), `budget`, `tokens_used` (at most `budget`), `candidates` (the pool size), `dropped_duplicates` and `dropped_over_budget`.

Limits: a request with `context_budget` or `recency` skips the server's result cache. The `tokens` counts come from the server's tokenizer (`context.token_count_source` says which), not from your model, so leave headroom.

Compatibility: an older server returns 400 for an option it does not know, because it decodes requests with `DisallowUnknownFields`. The SDKs do not send unset options. The options below need server v4.151.81 or later, the first tag that contains `bb69c00c`.

```go
minScore := float32(0.35)
sr, err := c.Search(ctx, tnt.ID, idx.ID, graphann.SearchRequest{
    Query:         "refund policy",
    K:             20,
    ContextBudget: &graphann.ContextBudget{Tokens: 2000},
    MinScore:      &minScore,
    MinScoreOn:    graphann.MinScoreOnScore,
    Recency:       &graphann.RecencyBoost{Field: "published_at", HalfLife: "720h", Weight: 0.05},
})
if err != nil {
    return err
}
if sr.Answerable != nil && !*sr.Answerable {
    // nothing relevant by this measure: do not answer from this index
}
for _, hit := range sr.Results {
    for _, cite := range hit.Cite {
        _ = hit.Text[cite.Start:cite.End] // equals cite.Text
    }
}
```

### Per-index chunker and reranker

Set them on `CreateIndexRequest` at create, or change them with `UpdateIndexRequest`. Setting `chunker_url` or `reranker_url` to `""` clears that whole group. `*_api_key_env` is the NAME of an environment variable on the server, never the key. `chunker_timeout_ms` (milliseconds, 0 = 10000, max 120000) and `chunker_max_chunks` (0 = 2000, max 100000) bound one chunker call. Index create is admin-only, and changing these fields on update needs the admin role. Operators should set the server flag `--embedding-key-env-allowlist` to limit which env vars a caller can name. A chunker endpoint built from the exported `ExternalChunkerRequest` and `ExternalChunkerResponse` types must authenticate the server's key and must not trust the request body.

```go
idx, err := c.CreateIndex(ctx, tnt.ID, graphann.CreateIndexRequest{
    Name:             "docs",
    ChunkerURL:       "https://chunker.internal/split",
    ChunkerAPIKeyEnv: "CHUNKER_KEY", // env var NAME on the server
    ChunkerTimeoutMS: 5000,
})
```

### Orphan sweep: stale files

The orphan sweep also removes stale `.part` and `.tmp.<digits>` files that are at least 24 h old. The server default is on; pass `stale_files=false` to skip it. Pass `CleanupOrphansOptions{StaleFiles: &off}` to `CleanupOrphansWithOptions` with `off := false` to skip it. The result `stale_files` has `removed`, `freed_bytes`, `failed`, `protected` and `error`.

## Bulk ingest with defer_save / bulk + FlushIndex

`DeferSave` skips the per-batch save (data stays in memory, still searchable).
`Bulk` implies `DeferSave` and additionally defers the HNSW insert so the
delta graph is built once at flush — bulk data is not searchable until then,
except via build-on-read (the first search against a pending build triggers
it). Persist with `FlushIndex` after the batch sequence.

```go
for _, batch := range batches {
    if _, err := c.AddDocuments(ctx, tnt.ID, idx.ID, graphann.AddDocumentsRequest{
        Documents: batch,
        Bulk:      true, // implies DeferSave
    }); err != nil {
        return err
    }
}
fr, err := c.FlushIndex(ctx, tnt.ID, idx.ID) // builds the deferred graph + persists
_ = fr // fr.Flushed
```

`RebuildGraph` rebuilds the HNSW graph in place; `CompactIndex` runs
compaction (409 → `ErrCompactInProgress`, which also matches `ErrConflict`).

## API keys (create / list / revoke)

The create response carries the secret in `Plaintext` exactly ONCE — the
server stores only an argon2id hash, so persist it client-side immediately.
Admin-only endpoints.

```go
created, err := c.CreateAPIKey(ctx, tnt.ID, graphann.CreateAPIKeyRequest{
    UserID: "u_1", // required; must name an existing user unless Role is set
    Name:   "ci-runner",
    Role:   graphann.APIKeyRoleAdmin, // required when UserID names no existing user
})
// created.ID, created.Name, created.UserID, created.Plaintext, created.CreatedAt
secret := created.Plaintext // store NOW — not recoverable later

list, err := c.ListAPIKeys(ctx, tnt.ID)
for _, k := range list.APIKeys { // wrapper field is APIKeys
    _ = k.ID
    _ = k.UserID
    _ = k.Name
    _ = k.CreatedAt  // string
    _ = k.LastUsedAt // string, omitempty
}

err = c.RevokeAPIKey(ctx, tnt.ID, created.ID) // returns only error

// DeleteUser revokes every key of the user and removes the user record.
// ErrNotFound: no record and no key in this tenant. On 503 the APIError
// carries RetryAfter, and a retry finishes the delete.
err = c.DeleteUser(ctx, tnt.ID, "u_1") // returns only error
```

## List documents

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

## Error handling idioms

Errors wrap package sentinels — match with `errors.Is`, or pull structured
detail with `errors.As(&graphann.APIError{})`.

```go
import "errors"

_, err := c.GetIndex(ctx, tnt.ID, "missing")
if errors.Is(err, graphann.ErrNotFound) {
    // 404
}

var apiErr *graphann.APIError
if errors.As(err, &apiErr) {
    _ = apiErr.Status     // HTTP status
    _ = apiErr.Code       // server error code, e.g. "not_found"
    _ = apiErr.Message
    _ = apiErr.RequestID  // X-Request-ID when present
    _ = apiErr.RetryAfter // parsed Retry-After on 429/503
}
```

Sentinels: `ErrUnauthorized` (401), `ErrForbidden` (403), `ErrNotFound` (404),
`ErrConflict` (409), `ErrCompactInProgress` (409 on compact, also matches
`ErrConflict`), `ErrRateLimited` (429), `ErrBadRequest` (400), `ErrValidation`,
`ErrUnprocessable` (422), `ErrInsufficientStorage` (507). `APIError.Code`
values have matching `ErrorCode*` constants.

## Key gotchas

- `CreateAPIKey` returns the plaintext token ONCE in `Plaintext`. Lose it and
  the only recovery is to rotate (revoke + create).
- Request body cap is 16 MB server-side. For precomputed-vector ingest this
  limits a batch to roughly 1700 documents — split larger loads.
- `GetChunk` takes the integer chunk ID. `GetChunkByUUID` takes a UUID from
  `AddDocumentsResponse.ChunkIDs`. A UUID stops working after compaction: the
  server then answers 404 (`ErrNotFound`). The response `ChunkID` is always the
  integer ID.
  Servers before v4.174.24 answer 400 to a UUID.
- **Integer IDs are for display.** The server gives a chunk ID or a document ID
  to another chunk or document after a compaction, a delete or a restart. From
  server v4.177.19, `GetChunk`, `GetDocument`, `DeleteDocument` and
  `BulkDeleteDocuments` return `ErrConflict` (409) when the ID names more than
  one item, and always on an index with more than one shard. Store the external
  ID and use `ListDocuments` with it as prefix, or `BulkDeleteByExternalIDs`.
- `GetChunkByUUID` on an index with more than one shard asks every replica and
  sets `ExternalID`. It returns `ErrServer` (503, retried) when a replica did
  not answer.
- `DeleteChunkByUUID` deletes one chunk by the UUID from ingest. It sends no
  body. `ErrNotFound` with code `ErrorCodeChunkUUIDUnknown` means that
  compaction dropped the UUID; the text can still exist, so delete the document
  by external ID. After a retry, it can also mean that an earlier attempt
  deleted the chunk. The server returns `ErrConflict` on an index with more
  than one shard. It needs server v4.177.19 or later.
- `DeleteChunks` is deprecated. It sends no request and returns `ErrConflict`,
  because the server refuses every delete by integer chunk ID.
- `ImportDocumentsResponse.DocumentIDs` are numbers of the import queue. Keep
  `ExternalIDs` (server v4.177.19 or later) to find the documents.
- Bulk-ingested data (`Bulk: true`) is not searchable until `FlushIndex` or a
  build-on-read search. Call `FlushIndex` when you need durability and full
  searchability after a bulk load.
- `Search.Rerank` is a no-op on the text path when the server has no reranker
  configured, and is ignored on vector-only requests. Sharded text searches
  support coordinator-side reranking; inspect `SearchResponse.RerankApplied`.
- `CreateIndexRequest.Compression` / `Approximate` are pointers: nil means
  "server default", not "off".
