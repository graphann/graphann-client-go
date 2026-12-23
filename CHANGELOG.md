# Changelog

All notable changes to the `graphann` Go SDK are documented here.
The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
and the project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.21.0] - 2026-12-23

### Added

- `DeleteChunkByUUID` deletes one chunk by the UUID from `AddDocumentsResponse.ChunkIDs`. Go needs this name because `GetChunk` takes an `int`; Python and TypeScript call the method `delete_chunk` and `deleteChunk`. It sends no body. It needs server v4.177.19 or later; an older server answers 400 and deletes nothing. `ErrNotFound` with the new code `ErrorCodeChunkUUIDUnknown` means that compaction dropped the UUID. The text can still exist, so delete the document by external ID. After a retry, it can also mean that an earlier attempt deleted the chunk.
- `ImportDocumentsResponse.ExternalIDs` names each imported document, in the order of the request. Keep it to list, replace or delete the documents. `DocumentIDs` are numbers of the import queue. Servers before v4.177.19 do not send `ExternalIDs`.
- `ChunkResponse.ExternalID` is set for an index with more than one shard.
- `Iter.Shards` returns the new type `ListShardStatus` for the last page of `ListDocuments`. `Partial` is true when a shard did not answer. `ListDocumentsResponse` has the fields `Partial`, `ShardsTotal`, `ShardsOK` and `DegradedShards`.
- `Iter.Resume` continues an iterator after an error. The next call repeats the request with the same cursor.

### Changed

- **Breaking:** `DeleteChunks` no longer sends a request. It always returns an error.
- The documentation of `GetChunk`, `GetDocument`, `DeleteDocument` and `BulkDeleteDocuments` states that the integer ID is for display. From server v4.177.19 these calls return `ErrConflict` when the ID names more than one item, and always on an index with more than one shard.
- `GetChunkByUUID` on an index with more than one shard asks every replica from server v4.177.19. It returns `ErrServer` (503 with `Retry-After`, retried) when a replica did not answer.
- The document listing drops an ID that the server sends again after a partial page. From the first partial page on, it keeps the returned IDs in memory. A listing without a partial page keeps none.
- The document listing by prefix now covers every shard of an index. The merged listing needs server v4.174.43 or later. An older server lists only the shard of the node that answers, and it sends no shard status.
- The vendored spec is from server commit `032c3198` (release v4.177.19).

### Deprecated

- `DeleteChunks` and `DeleteChunksRequest`. From server v4.177.19 every delete by integer chunk ID answers 409, and on an older server the ID can name a chunk of another document. `DeleteChunks` now sends no request and returns an error that matches `ErrConflict` and names `DeleteChunkByUUID` and `BulkDeleteByExternalIDs`.

### Fixed

- `Iter.Next` and `Iter.All` do not stop at an empty page that has a next cursor. They ended the listing early and returned no error. This applies to `ListDocuments`, `ListJobs` and `ListAllBackups`.

## [0.20.0] - 2026-12-22

### Security

- An ID of `""`, `"."` or `".."` returns the new error `ErrInvalidID`, and the client sends no request. No escape protects these values, because a URL library or a proxy removes such a path segment. The request then had another target. An empty `ListJobsRequest.TenantID` still selects the jobs of the node.
- Formatted output (`%v`, `%+v`, `%#v`) of `Client`, `CreateAPIKeyResponse`, `LLMSettings` and `SwitchEmbeddingModelRequest` does not show a key or token. The field and the JSON body keep it.

### Added

- The restore request accepts `ApplyLaterDeletes`. The server then removes from the restored index the document IDs that the source index no longer holds. The SDK sends the field only when you set it, because servers before v4.174.21 answer 400 to it.
- The restore response has the fields `later_deletes`, `warning` and `deleted_ids`.
- `GetChunkByUUID` reads a chunk by the UUID that ingest returns. `GetChunk` still takes the integer ID. This needs server v4.174.24 or later: an older server answers 400 to a UUID. A UUID stops working after compaction, and the server then answers 404. On a sharded index a UUID can also answer 404 when another node holds the chunk. The response chunk ID stays an integer.
- `examples/quickstart` accepts the node admin token in `GRAPHANN_ADMIN_KEY`. It creates the tenant with the token, mints a tenant key and then uses only that key. If the server refuses the key, it continues with the token.

### Changed

- The vendored spec is from server commit `dc7f198c` (release v4.174.24). It adds the restore fields and the chunk UUID form of get-chunk.

### Fixed

- `examples/quickstart` uses the tenant in `GRAPHANN_TENANT_ID` when you also set `GRAPHANN_API_KEY`. It does not create a second tenant that the key cannot open.
- The short quickstart in `README.md` uses its result, so it compiles.
- `ListBackups`, `CreateBackup`, `CompactAllIndexes`, `BatchSearch` and `GetEmbedSpaceAdmin` return a pointer to an empty list, not a nil pointer, when a list is `null` or absent. The server sends `null` for a list that it does not set. `*resp.Backups` panicked.

## [0.19.1] - 2026-12-21

### Fixed

- The SDK does not retry HTTP 429 with the error code `quota_exceeded`, because a retry cannot clear a quota. It still retries other 429 responses. The error type does not change.

### Changed

- The vendored spec is from server commit `5c925133` (release v4.172.49). It adds the 429 `QuotaExceeded` response to two operations.

## [0.19.0] - 2026-12-20

### Added

- `DeleteUser` calls `DELETE /v1/tenants/{tenantID}/users/{userID}`. It revokes every key of the user in the tenant and removes the user record.
- `DeleteUser` returns `ErrNotFound` when the tenant has no record and no key of the user. On HTTP 503 it returns an `*APIError` with `RetryAfter` set. A retry finishes the delete.

### Changed

- The vendored spec is from server release v4.167.5 (commit `65f49a70`). It also holds the corrected `reembed_spills` and `Retry-After` text. The only contract change is the new operation `deleteUser`.

## [0.18.0] - 2026-12-19

### Added

- `CreateAPIKey` answers `ErrConflict` on HTTP 409 and `RevokeAPIKey` or `CreateAPIKey` return an `*APIError` with `RetryAfter` set on HTTP 503 (`service_unavailable`). The client already did both. Tests now pin them.

### Changed

- The vendored spec is from server commit `15f43538`. The spec text of the two API key operations did not change. A 409 or 503 on them needs a server from v4.154.4 or later.

## [0.17.0] - 2026-12-19

### Added

- `CleanupOrphansResponse.ReembedSpills`: the abandoned re-embed spill directories that the server sweep removed. Under a dry run it lists the directories the sweep would remove. A response without the field decodes to an empty slice.

### Changed

- The vendored spec is from server commit `c28465a1`. It documents that a backup of an index with no data answers 400.

## [0.16.0] - 2026-12-18

### Added

- `Index.Cluster` (`ClusterIndexCounts`): documents, chunks, bytes, shards total, shards ok and partial. A cluster node sets it on an index read.
- `Client.ListClusterJobs` sends `GET /v1/jobs?scope=cluster` and returns `ClusterJobsResponse`: the jobs of every node with `Node`, plus `NodesDown`, `NodesTotal`, `NodesOK` and `Partial`. It sends no cursor, because the server refuses one.
- `TestEverySpecPropertyHasAField` fails when a spec response property has no field in the hand-written types.

## [0.15.0] - 2026-12-18

### Added

- `CompactResponse.Shards`: the shard keys (`<index_id>#<seq>`) that `CompactIndex` queued next to the index. The list is empty when the node hosts no sibling shard. The server sends it since v4.159.6.

### Changed

- `generated/types.go` follows the server spec at `b69f9a84`. It adds `ClusterIndexCounts` and the `cluster` field of an index read.
- `scripts/generate-types.sh` reads `scripts/oapi-codegen.yaml`. The config leaves out the `listAllJobs` operation, because its `oneOf` body makes the generator import `github.com/oapi-codegen/runtime`. The SDK keeps one dependency.

### Removed (breaking)

- `generated.ListAllJobsParams` and `generated.ListAllJobsParamsStatus`. `ListJobs` does not use them. Migration: if your code imports these types, copy them from v0.14.0 into your own package.

## [0.14.0] - 2026-12-14

### Changed (breaking)

- Seven fields change type from `float32` to `float64`, to match the `format: double` in the server spec: `RecencyBoost.Weight`, `TenantQuotaResponse.UsedStorageGb`, `LiveStatsResponse.CompressionRatio`, `LiveStatsResponse.BaseDeletedFraction`, and `Temperature` on `LLMSettings` and `LLMSettingsPatch`. The wire format does not change. Migration: use `float64` where you set, pass or annotate these fields.

### Added

- Client-side validation before a search is sent, and for each query of a batch: `min_score_on` without `min_score`, `min_score` without a valid `min_score_on`, a non-finite `min_score`, and `context_budget.tokens` outside 1 to 32768 now fail at once. The error wraps `ErrValidation`. The SDKs do not check the combinations that need server state.

### Fixed

- Servers before v4.151.90 send `"results": null` for a search, a related search and an org multi-search that find nothing. Batch search is not affected: since server v4.91.35 a failed batch entry has `"results": []`, so the 0.13.0 note about batch `null` was wrong. The Go SDK already decoded `null` as an empty slice. A test now pins it for all three calls.

### Changed

- AGENTS.md lists the options the server refuses together in one table, and explains `recency.half_life`, `recency.field` and `context`.

## [0.13.0] - 2026-12-14

### Added

- Search request fields `SearchRequest.ContextBudget`, `MinScore`, `MinScoreOn` and `Recency`. Each is sent only when set.
- Search response fields `SearchResponse.Answerable`, `MinScoreApplied`, `RecencyApplied` and `Context`; `SearchResult.Tokens` and `Cite`.
- `BatchSearchResult.Answerable`, `MinScoreApplied` and `Context` in a batch search.
- `Index`, `CreateIndexRequest` and `UpdateIndexRequest` gain `ChunkerURL`, `ChunkerAPIKeyEnv`, `ChunkerMaxChunks`, `ChunkerTimeoutMS` (milliseconds), `RerankerURL`, `RerankerAPIKeyEnv` and `RerankerModel`. On `UpdateIndexRequest` they are pointers, so an empty string clears a group. The reranker and chunker are per-index services the server calls.
- `Client.CleanupOrphansWithOptions` with `CleanupOrphansOptions.StaleFiles` sends `stale_files`; `CleanupOrphansResponse.StaleFiles` carries the sweep result. `CleanupOrphans` is unchanged.
- `ExternalChunkerRequest`, `ExternalChunkerResponse` and `ExternalChunk` describe the webhook that the server calls on an index with `chunker_url`. Use them to implement a chunker endpoint.
- `metadata_filter` accepts operator objects (`$eq`, `$ne`, `$gt`, `$gte`, `$lt`, `$lte`, `$in`, `$nin`, `$exists`).

### Notes

- The vendored spec comes from server commit `bb69c00c`. The server answers 502 `bad_gateway` for a failed external chunker and 429 `rate_limited` with `Retry-After` for a cluster search over its rate limit.

## [0.12.0] - 2026-11-06

### Added

- `SearchFilter.OmitMetadata` (`omit_metadata`) drops the `metadata` field from every result. The server refuses it with 400 together with `group_by` or `recency`.

### Notes

- Note: the server spec has further fields (metadata_filter operators, recency, context_budget, min_score) that these SDKs do not yet type.

## [0.11.0] - 2026-11-03

### Added

- Related search: `SearchRequest` gains `RelatedTo`, `Hops`, `Fanout`,
  `NovelOnly` and `Diversity`. `SearchResult` gains `Path` (`[]RelatedHop`),
  `Support` and `DirectScore`. `SearchResponse` gains `Exhaustive` and
  `ShardsProbed`; `BatchSearchResult.Exhaustive` comes from the regenerated
  types.
- `WithAdminToken` option sends the node admin token as the
  `X-GraphANN-Admin-Token` header (the `nodeAdminToken` security scheme).
- `ListIndexesResponse` gains `OrgID` and `UserID`, `ClearPendingResponse`
  gains `Message`, and `UpsertResourceResponse` gains `IndexID`, matching the
  spec.
- `TestSpecOperationCoverage` calls the SDK method for every operation in the
  vendored spec and fails on any operation without one.

### Changed

- Generated types are regenerated from the refreshed `spec.yaml`.

## [0.10.1] - 2026-09-30

### Added

- `ListAllBackupsPage` fetches one page of `GET /v1/admin/backups` and
  returns `AdminBackupList`, including `Total` and `NextCursor`. The
  `ListAllBackups` iterator now calls it.
- A test checks that the `ErrorCode*` constants match the spec's
  `APIError.code` enum exactly.

### Changed

- **Breaking:** removed the `IndexStatusEmpty` constant. The server never
  emits `"empty"`; the spec status enum is `pending`, `building`, `ready`,
  `error` and `deleted`. Use `IndexStatusPending` for a new index.
- Generated types are regenerated from the refreshed `spec.yaml`:
  `APIError.code` gains `bad_gateway` and `unprocessable_entity`, and
  `TenantQuotaResponse`, `APIKeyStatusTenantRow` and `APIKeyStatusResponse`
  mark their fields required.
- The README documents `GetEmbedSpaceAdmin`, `CompactAllIndexes` and
  `ListAllBackupsPage`. AGENTS.md now describes `CreateAPIKeyRequest.UserID`
  as required, and lists the 403, 422 and 507 sentinels.

## [0.10.0] - 2026-09-30

### Added

- Client methods for five new server operations: `GetTenantQuota` and
  `UpdateTenantQuota` (`/v1/tenants/{tid}/quota`), `GetAPIKeyStatus`
  (`GET /v1/admin/api-key-status`), `ListAllBackups` (`GET /v1/admin/backups`,
  a keyset-paginated iterator) and `GetBackupStatus`
  (`GET /v1/admin/backups/status`).
- New types: `TenantQuotaResponse`, `UpdateTenantQuotaRequest`,
  `APIKeyStatusResponse`, `APIKeyStatusTenantRow`, `AdminBackupRow`,
  `AdminBackupList`, `BackupScheduleStatus` and `ListAllBackupsRequest`.
- `CreateIndexRequest` and `Index` carry `ChunkSize` and `ChunkOverlap`.
- `AddDocumentsResponse.Warnings`.
- `SearchRequest.GroupBy` and `MaxPerDoc`, with `SearchGroupByDocument`.
- `CreateAPIKeyRequest.Role` with the `APIKeyRole*` constants.
- `RestoreBackupRequest.Name`, and `EmbedSpaceIndexRow.NumChunks`.
- `IndexStatusResponse` exposes the embed-space fields the server already
  returned, with `EmbedSpaceState` constants that include `EmbedSpaceEmpty`.
  `EmbedSpaceAdminResponse.Counts` now holds seven state keys.
- `ErrInsufficientStorage` (HTTP 507) and `ErrUnprocessable` (HTTP 422)
  sentinels, and `ErrorCode*` constants for `APIError.Code`.
- Fields the server already returned or accepted but the SDK dropped:
  `Index` (`Error`, `LastCompactedAt`, `CreatedBy`, `Metadata`,
  `VectorsExternal`, `Embedding*`), `LiveStatsResponse` size and rebuild
  fields, `UpsertResourceRequest` metadata fields, `MultiSearchRequest.MaxResults`,
  and the `IndexStatusPending` and `IndexStatusDeleted` constants.

### Changed

- Generated types are regenerated from the refreshed `spec.yaml`.
- `APIError.Message` for `GET /ready` 503 responses now carries the server's
  `reason` (for example "shutting down") instead of the generic status text.
- The `CreateAPIKeyRequest.UserID` comment now says the field is required,
  which matches the server.

## [0.9.1] - 2026-09-07

### Fixed

- Regeneration and the staleness check support standalone GitHub checkouts
  with `api/openapi/spec.yaml`, while retaining the shared monorepo schema
  fallback and `GRAPHANN_SPEC` override.
- The runtime User-Agent reports 0.9.1. Installation instructions use the
  GitHub `v0.9.1` tag instead of a local module replacement.

### Distribution

- This SDK is distributed through tagged GitHub source releases. See
  [installation](README.md#install).

## [0.9.0] - 2026-08-11

### Added

- The nine endpoints that no SDK, in any language, previously implemented. All
  nine were absent because `api/openapi/spec.yaml` omitted them, not because any
  one client lagged: backup lifecycle (list, create, delete, restore),
  `POST .../search/batch`, `POST .../indexes/compact-all`, `GET /v1/license/status`,
  `GET /v1/license/audit`, and `GET /v1/admin/embed-space`.
- Six request fields that were likewise unreachable:
  - `hybrid` — fuses dense results with BM25 lexical ranking via RRF. Text
    queries only, default off. Previously undocumented anywhere in the SDKs.
  - `vector_b64` — query vector as base64 little-endian float32, mutually
    exclusive with `vector`. Exists because JSON float parsing measured 17.5% of
    server CPU under load.
  - `omit_text` (on the search filter) — drops chunk text from results. Text is
    ~75% of the response body at k=10, and omitting it also skips a zstd
    decompression server-side.
  - `embedding_endpoint`, `embedding_dimension`, `embedding_api_key_env` — the
    per-index embedder override, which is in production use.

### Changed

- Generated wire types now supplement the handwritten API using the server's
  OpenAPI spec. The spec is vendored at `api/openapi/spec.yaml` in this
  repository, so generation is reproducible from a fresh clone.
- A staleness check regenerates the types and byte-compares them against what is
  committed, failing if they differ. It runs as part of the normal test task.

### Fixed

- Request bodies remain plain JSON above 64 KiB; gzip response decoding is
  retained. The server does not support gzip request bodies.
- Successful mutations invalidate all cached searches. Generation-scoped
  singleflight prevents new reads from joining pre-mutation requests, and
  delayed responses cannot repopulate the cache after invalidation.
- Resource IDs are path-escaped, including slashes, query delimiters, and `%`.
- `SearchResponse.RerankApplied *bool` preserves omitted, false, and true.
  Sharded text searches support coordinator-side reranking.
- The runtime User-Agent was updated to 0.9.0. Installation instructions at
  that time used a local checkout.
- The search documentation described "hybrid search" as supplying either a text
  query or a vector. That is dense search with two input modes; it is not what
  hybrid means. The wording came from the spec, which titled the plain search
  operation "Hybrid search" and never documented the real `hybrid` flag. Corrected
  here and at the source.

### Notes

Generated wire types supplement the handwritten API; they do not replace
every handwritten request or response type. For the current GitHub release,
see [installation](README.md#install).

## [0.8.0] - 2026-06-17

### Fixed

- API-key wire contract corrected to match the server. The create response now decodes
  the one-time secret from the `plaintext` JSON field (was `key`), the list
  response wrapper key is `api_keys` (was `keys`), and the request/response
  structs carry only the fields the server actually emits. Invented fields
  that the server never sends were removed: `prefix`, `expires_at`,
  `tenant_id`, and the list `total`.
  - `CreateAPIKey` now returns `*CreateAPIKeyResponse`
    (`{id, name, user_id, plaintext, created_at}`) instead of `*APIKey`.
  - `ListAPIKeysResponse` now holds `APIKeys []APIKeyListItem`
    (`{id, user_id, name, created_at, last_used_at}`) instead of
    `Keys []APIKey` + `Total`.
  - The `APIKey` struct was removed.

  This is mildly breaking: code that read `resp.Plaintext` on the old
  `*APIKey` create result, or `resp.Keys` / `resp.Total` on the list
  result, must move to `CreateAPIKeyResponse.Plaintext` and
  `ListAPIKeysResponse.APIKeys`. The method names are unchanged.

### Added

- `AGENTS.md` — an LLM-usage guide for coding agents, grounded in the
  current SDK surface.

## [0.7.0] - 2026-06-10

### Added

- `Document.Vector []float32` — precomputed-vector ingest. When every
  document in an `AddDocuments` batch carries a non-empty vector, the
  server skips embedding and ingests the vectors directly. Mixed batches
  (some with, some without) are rejected with 400 `validation_error`.
  Vector length must match the index dimension once set; the first
  ingest into a fresh index fixes the dimension. Precomputed inserts are
  idempotent by external ID, so the per-document `Upsert` flag is
  ignored on this path. Note the server's 16 MB request-body cap limits
  precomputed batches to roughly 1700 documents.
- `AddDocumentsRequest.DeferSave` / `AddDocumentsRequest.Bulk` — bulk-load
  ingest options. `DeferSave` skips the per-batch save (data stays in
  memory, still searchable); `Bulk` additionally defers the per-node HNSW
  insert so the delta graph is built once at flush. Bulk data is not
  searchable until the graph is built — except via build-on-read: the
  first search against a pending deferred build triggers it server-side.
  Defaults (both false) preserve the existing behaviour.
- `Client.FlushIndex` — `POST .../indexes/{iid}/flush`. Persists the live
  index's in-memory delta and builds any pending deferred bulk graph in
  the same flush. Pairs with `DeferSave`/`Bulk`; safe on a clean index.
- `Client.RebuildGraph` — `POST .../indexes/{iid}/rebuild-graph`. In-place
  delta-HNSW rebuild for indexes ingested before the 2026-06
  neighbor-selection fix. Returns 409 (`ErrConflict`) while a compaction
  is running.
- `AddDocumentsResponse.ExternalIDs []string` — present only when the
  server minted at least one ExternalID (sharded ingest of ID-less
  documents). Positionally aligned with the request array, mixing minted
  and client-supplied IDs; persist these as the durable document IDs.
  Absent (nil) on unsharded deployments.
- `SearchRequest.EfSearch` — per-query HNSW beam-width override. Zero
  uses the server default (`--search-ef`, default 64); the server clamps
  negative values to the default and caps at 2000. Binary/PQ flat scans
  ignore ef entirely.
- `SearchResponse.Partial *bool`, `ShardsTotal *int`, `ShardsOK *int`,
  `DegradedShards []string` — optional sharded scatter-gather fields,
  populated only when a clustered server fans the query out across more
  than one shard (`Partial != nil` detects that path). All other
  deployments keep the exact pre-sharding `{results, total}` shape.
  Results are deduplicated by external ID keeping the highest score.
  Sharded text searches now support coordinator-side reranking.

### Changed

- `Client.CompactIndex` now maps any HTTP 409 from the compact endpoint
  to an error matching **both** `ErrCompactInProgress` and `ErrConflict`.
  The server signals an in-flight compaction with the generic `conflict`
  code, which previously only matched `ErrConflict`. Existing
  `errors.Is(err, ErrConflict)` checks keep working.
- `Version` constant bumped to `0.7.0` (was stale at `0.4.0`).

## [0.6.0] - 2026-05-01

### Added

- `SearchRequest.Rerank`, `SearchRequest.CandidateK`, `SearchRequest.RerankK`
  fields wire the optional cross-encoder reranker. When the server has a
  reranker configured (via `--reranker-url`), set `Rerank: true` to rescore
  the top-`CandidateK` HNSW candidates with the reranker and return the
  top-`RerankK` (or top-`K`). Defaults: `CandidateK = max(4*K, 50)`,
  `RerankK = K`. No-op against non-rerank-aware servers — safe to roll
  out unconditionally.
- `SearchResult.RerankScore *float32` — populated only when the server
  actually applied the reranker. Carries the cross-encoder's native
  relevance score (different scale from cosine, typically -10..10 for
  bge-reranker-v2-m3). When non-nil, it also reflects the result
  ordering. When nil, the response is ordered by `Score` (cosine).

### Unchanged

- `SearchResult.Score` is still always the first-stage cosine
  similarity, regardless of rerank state. Existing client code that
  only reads `Score` keeps working — even when accidentally hitting a
  rerank-enabled endpoint.

## [0.5.0] - 2026-04-30

### Changed (BREAKING)

- `Client.CleanupOrphans` signature is now
  `CleanupOrphans(ctx, minAge time.Duration, dryRun bool)`. Pass `0, false`
  to preserve the previous behaviour (server defaults: 1h min-age, real
  sweep). Server enforces a 5-minute floor on positive `minAge` values.
- `CleanupOrphansResponse` gains `MinAge` (Go duration string echoed by
  the server) and `DryRun` fields. Both are present on every response.

## [0.3.0] - 2026-04-28

### Removed (BREAKING)

- `Client.SearchText` — endpoint `POST .../search/text` removed server-side
  (strict subset of `/search`). Use `Client.Search` with `req.Query` set.
- `Client.SearchVector` — endpoint `POST .../search/vector` removed server-side
  (strict subset of `/search`). Use `Client.Search` with `req.Vector` set.
- `Client.BuildIndex` — endpoint `POST .../build` was a no-op stub; removed.
  `BuildIndexResponse` type also removed.

### Added

- `Client.UpsertResource` — `PUT .../indexes/{iid}/resources/{resID}`. Atomic
  upsert: creates or replaces all chunks for a resource by external ID.
- `UpsertResourceRequest` / `UpsertResourceResponse` types for the new endpoint.
- `ErrCompactInProgress` sentinel — returned when `CompactIndex` receives HTTP
  409 with code `compact_in_progress`. Retryable.
- `CreateIndexRequest.Compression` / `CreateIndexRequest.Approximate` fields.
- `UpdateIndexRequest.Compression` / `UpdateIndexRequest.Approximate` fields
  (PATCH endpoint is now fully functional server-side).
- `Index.Compression` / `Index.Approximate` response fields.
- `SearchFilter.Equals` — generic metadata pre-filter (`map[string]string`).

## [0.2.0] - 2026-04-25

### Changed (BREAKING)

- Renamed `Client.GetPending` to `Client.GetPendingStatus` for naming
  parity with the Python (`get_pending_status`) and TypeScript
  (`getPendingStatus`) SDKs. Same signature, same return type, same
  behavior — only the symbol name changed.

  Migration: `s/GetPending/GetPendingStatus/` at every call site.

## [0.1.1] - 2026-04-25

### Added

- `Client.BuildIndex` — `POST /v1/tenants/{tenantID}/indexes/{indexID}/build`.
  Kicks off an asynchronous index build; poll `GetIndexStatus` for completion.
- `Client.CleanupOrphans` — `POST /v1/admin/cleanup-orphans`. Admin-only sweep
  of stale compaction artifacts (1h minimum-age guard server-side).
- `BuildIndexResponse` and `CleanupOrphansResponse` types covering the new
  endpoints.

### Changed

- `Client.GetLLMSettings`, `Client.UpdateLLMSettings`, `Client.DeleteLLMSettings`
  now hit the canonical org-scoped routes that the server actually registers:
  - `GET /v1/orgs/{orgID}/llm-settings`
  - `PATCH /v1/orgs/{orgID}/llm-settings` (was `PUT /v1/orgs/{orgID}/settings/llm`).
    The server applies partial-merge semantics — supplied fields are merged
    onto current settings.
  - `DELETE /v1/orgs/{orgID}/llm-settings`

  Function signatures are unchanged. The previous path/method combination
  was never wired into the server router and would have returned 404 in
  production.

## [0.1.0] - 2026-04-25

### Added

- Initial public release of the synchronous `Client`.
- Full surface coverage for the v1 HTTP API: tenants, indexes, documents,
  search (hybrid / text / vector), batch import, index maintenance
  (compact / clear), live stats, hot model switching, async jobs, cluster
  introspection, org-level multi-source sync, LLM settings, API-key
  administration.
- Hardened HTTP transport: tunable timeouts, connection pooling, automatic
  gzip on request bodies larger than 64 KiB, exponential backoff with
  full jitter, and `Retry-After` header handling on 429/503.
- Typed exception hierarchy backed by sentinel errors and an `APIError`
  wrapper (`ErrConfig`, `ErrNetwork`, `ErrServer`, `ErrNotFound`,
  `ErrConflict`, `ErrPayloadTooLarge`, `ErrRateLimited`, `ErrValidation`,
  `ErrBadRequest`, `ErrUnauthorized`, `ErrForbidden`).
- Cursor pagination via the generic `Iter[T]` helper for `ListDocuments`
  and `ListJobs`.
- Singleflight coalescing of duplicate concurrent search calls plus an
  opt-in LRU + TTL response cache.
- Optional `MetricsHook` for Prometheus / OpenTelemetry integration.
