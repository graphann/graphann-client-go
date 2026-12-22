package graphann

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// indexBasePath returns /v1/tenants/{tid}/indexes/{iid}.
func indexBasePath(tenantID, indexID string) string {
	return "/v1/tenants/" + url.PathEscape(tenantID) + "/indexes/" + url.PathEscape(indexID)
}

// indexCollectionPath returns /v1/tenants/{tid}/indexes.
func indexCollectionPath(tenantID string) string {
	return "/v1/tenants/" + url.PathEscape(tenantID) + "/indexes"
}

// CreateIndex calls POST /v1/tenants/{tenantID}/indexes.
func (c *Client) CreateIndex(ctx context.Context, tenantID string, req CreateIndexRequest) (*Index, error) {
	var out Index
	if err := c.do(ctx, "POST", indexCollectionPath(tenantID), req, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetIndex calls GET /v1/tenants/{tenantID}/indexes/{indexID}.
func (c *Client) GetIndex(ctx context.Context, tenantID, indexID string) (*Index, error) {
	var out Index
	if err := c.do(ctx, "GET", indexBasePath(tenantID, indexID), nil, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListIndexes calls GET /v1/tenants/{tenantID}/indexes.
func (c *Client) ListIndexes(ctx context.Context, tenantID string) (*ListIndexesResponse, error) {
	var out ListIndexesResponse
	if err := c.do(ctx, "GET", indexCollectionPath(tenantID), nil, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateIndex calls PATCH /v1/tenants/{tenantID}/indexes/{indexID}.
//
// Accepts optional Compression and Approximate fields.
func (c *Client) UpdateIndex(ctx context.Context, tenantID, indexID string, req UpdateIndexRequest) (*Index, error) {
	var out Index
	if err := c.do(ctx, "PATCH", indexBasePath(tenantID, indexID), req, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteIndex calls DELETE /v1/tenants/{tenantID}/indexes/{indexID}.
func (c *Client) DeleteIndex(ctx context.Context, tenantID, indexID string) error {
	return c.do(ctx, "DELETE", indexBasePath(tenantID, indexID), nil, nil, nil)
}

// GetIndexStatus calls GET /v1/tenants/{tenantID}/indexes/{indexID}/status.
func (c *Client) GetIndexStatus(ctx context.Context, tenantID, indexID string) (*IndexStatusResponse, error) {
	var out IndexStatusResponse
	if err := c.do(ctx, "GET", indexBasePath(tenantID, indexID)+"/status", nil, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetLiveStats calls GET /v1/tenants/{tenantID}/indexes/{indexID}/live-stats.
func (c *Client) GetLiveStats(ctx context.Context, tenantID, indexID string) (*LiveStatsResponse, error) {
	var out LiveStatsResponse
	if err := c.do(ctx, "GET", indexBasePath(tenantID, indexID)+"/live-stats", nil, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

// CompactIndex calls POST /v1/tenants/{tenantID}/indexes/{indexID}/compact.
//
// Compaction runs asynchronously server-side — the 200 response only
// acknowledges the start. The endpoint provides no poll handle;
// completion is observed via GetLiveStats or server logs.
//
// Returns an error matching both ErrCompactInProgress and ErrConflict
// when the server responds 409 because a compaction is already running.
// This is retryable — callers should back off and try again.
func (c *Client) CompactIndex(ctx context.Context, tenantID, indexID string) (*CompactResponse, error) {
	var out CompactResponse
	if err := c.do(ctx, "POST", indexBasePath(tenantID, indexID)+"/compact", struct{}{}, &out, nil); err != nil {
		// The server signals "compaction already running" as a plain 409
		// with code "conflict". Join the dedicated sentinel so callers can
		// errors.Is(err, ErrCompactInProgress) without string matching,
		// while errors.Is(err, ErrConflict) keeps working.
		var apiErr *APIError
		if errors.As(err, &apiErr) && apiErr.Status == http.StatusConflict {
			apiErr.sentinel = errors.Join(apiErr.sentinel, ErrCompactInProgress)
		}
		return nil, err
	}
	return &out, nil
}

// FlushIndex calls POST /v1/tenants/{tenantID}/indexes/{indexID}/flush.
//
// Persists the live index's in-memory delta. Any pending deferred bulk
// graph (from AddDocumentsRequest.Bulk) is built once — concurrently —
// inside the flush and persisted with it. Pairs with the
// DeferSave/Bulk ingest options; safe to call on a clean index.
func (c *Client) FlushIndex(ctx context.Context, tenantID, indexID string) (*FlushIndexResponse, error) {
	var out FlushIndexResponse
	if err := c.do(ctx, "POST", indexBasePath(tenantID, indexID)+"/flush", struct{}{}, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

// RebuildGraph calls POST /v1/tenants/{tenantID}/indexes/{indexID}/rebuild-graph.
//
// In-place delta-HNSW rebuild — a migration endpoint for indexes
// ingested before the 2026-06 neighbor-selection fix, whose fragmented
// graphs cap recall. Returns 409 (ErrConflict) while a compaction is in
// progress.
func (c *Client) RebuildGraph(ctx context.Context, tenantID, indexID string) (*RebuildGraphResponse, error) {
	var out RebuildGraphResponse
	if err := c.do(ctx, "POST", indexBasePath(tenantID, indexID)+"/rebuild-graph", struct{}{}, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

// ClearIndex calls POST /v1/tenants/{tenantID}/indexes/{indexID}/clear.
func (c *Client) ClearIndex(ctx context.Context, tenantID, indexID string) (*ClearIndexResponse, error) {
	var out ClearIndexResponse
	if err := c.do(ctx, "POST", indexBasePath(tenantID, indexID)+"/clear", struct{}{}, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpsertResource calls PUT /v1/tenants/{tenantID}/indexes/{indexID}/resources/{resID}.
//
// Atomically replaces all chunks for the given resource ID with the
// re-chunked content of req.Text. If the resource does not exist it is
// created (operation="create"); if it does, old chunks are tombstoned and
// new ones are written (operation="update").
func (c *Client) UpsertResource(ctx context.Context, tenantID, indexID, resourceID string, req UpsertResourceRequest) (*UpsertResourceResponse, error) {
	path := indexBasePath(tenantID, indexID) + "/resources/" + url.PathEscape(resourceID)
	var out UpsertResourceResponse
	if err := c.do(ctx, "PUT", path, req, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

// CleanupOrphans calls POST /v1/admin/cleanup-orphans. Admin-only on the
// server; sweeps stale compaction artifacts (*.old, *.compact, *.backup,
// *.failed) and pre-reembed snapshots (*.pre-reembed.<timestamp>) from
// every tenant's data directory.
//
// minAge is the minimum age before an orphan is eligible for removal; pass
// 0 to use the server default (1h). The server enforces a 5-minute floor —
// passing a smaller positive value is rejected with 400.
//
// When dryRun is true, the server enumerates what *would* have been
// removed without touching disk. The returned response echoes the
// effective min_age and dry_run so callers can confirm what happened.
func (c *Client) CleanupOrphans(ctx context.Context, minAge time.Duration, dryRun bool) (*CleanupOrphansResponse, error) {
	return c.CleanupOrphansWithOptions(ctx, CleanupOrphansOptions{MinAge: minAge, DryRun: dryRun})
}

// CleanupOrphansOptions are the query parameters of POST /v1/admin/cleanup-orphans.
type CleanupOrphansOptions struct {
	// StaleFiles switches the stale .part and temporary file sweep on or off
	// for this call. Nil leaves the decision to the server, which runs the sweep
	// unless GRAPHANN_SWEEP_STALE_FILES turns it off.
	StaleFiles *bool
	// MinAge and DryRun are as in CleanupOrphans.
	MinAge time.Duration
	DryRun bool
}

// CleanupOrphansWithOptions is CleanupOrphans with the stale_files switch.
// When the sweep runs, the response carries StaleFiles.
func (c *Client) CleanupOrphansWithOptions(ctx context.Context, o CleanupOrphansOptions) (*CleanupOrphansResponse, error) {
	q := url.Values{}
	if o.MinAge > 0 {
		q.Set("min_age", o.MinAge.String())
	}
	if o.DryRun {
		q.Set("dry_run", strconv.FormatBool(o.DryRun))
	}
	if o.StaleFiles != nil {
		q.Set("stale_files", strconv.FormatBool(*o.StaleFiles))
	}
	var out CleanupOrphansResponse
	opts := &requestOpts{}
	if len(q) > 0 {
		opts.query = q
	}
	if err := c.do(ctx, "POST", "/v1/admin/cleanup-orphans", struct{}{}, &out, opts); err != nil {
		return nil, err
	}
	return &out, nil
}

// RunIndexGC calls POST /v1/tenants/{tid}/indexes/{iid}/gc. Sweeps every
// document whose sidecar ExpiresAt has passed and returns the count
// reclaimed. Idempotent — calling twice in a row returns 0 the second time.
func (c *Client) RunIndexGC(ctx context.Context, tenantID, indexID string) (*GCResponse, error) {
	var out GCResponse
	if err := c.do(ctx, "POST", indexBasePath(tenantID, indexID)+"/gc", struct{}{}, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

// RunAdminGC calls POST /v1/admin/gc. Sweeps expired documents across every
// loaded index in one shot. Admin-only.
func (c *Client) RunAdminGC(ctx context.Context) (*GCResponse, error) {
	var out GCResponse
	if err := c.do(ctx, "POST", "/v1/admin/gc", struct{}{}, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

// CompactAllIndexes calls POST /v1/tenants/{tenantID}/indexes/compact-all.
// Queues every index owned by the tenant onto the compaction scheduler;
// indexes compact one at a time. An index already queued or in flight is
// reported in the response's Skipped rather than re-queued. Returns 409
// (ErrConflict) if the server has no compaction scheduler wired. Track
// progress via ListJobs.
func (c *Client) CompactAllIndexes(ctx context.Context, tenantID string) (*CompactAllResponse, error) {
	var out CompactAllResponse
	if err := c.do(ctx, "POST", indexCollectionPath(tenantID)+"/compact-all", struct{}{}, &out, nil); err != nil {
		return nil, err
	}
	emptyIfNil(&out.Queued)
	emptyIfNil(&out.Skipped)
	return &out, nil
}

// GetEmbedSpaceAdmin calls GET /v1/admin/embed-space. Admin-only
// fleet-wide embedding-space observability: one row per catalog index
// (cold indexes included — their on-disk header is peeked, not loaded)
// reporting whether it's being fingerprint-checked and against what
// state. sum(Counts) always equals len(Indexes).
func (c *Client) GetEmbedSpaceAdmin(ctx context.Context) (*EmbedSpaceAdminResponse, error) {
	var out EmbedSpaceAdminResponse
	if err := c.do(ctx, "GET", "/v1/admin/embed-space", nil, &out, nil); err != nil {
		return nil, err
	}
	emptyIfNil(&out.Indexes)
	return &out, nil
}
