package graphann

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/url"
)

// Bounds of ContextBudget.Tokens, as the server enforces them.
const (
	minContextBudgetTokens = 1
	maxContextBudgetTokens = 32768
)

// validateSearchRequest repeats the server checks that need only the request:
// min_score and min_score_on go together, min_score is finite, and
// context_budget.tokens is within bounds. The error wraps ErrValidation.
func validateSearchRequest(req *SearchRequest) error {
	return validateSearchOptions(req.MinScore, req.MinScoreOn, req.ContextBudget)
}

func validateSearchOptions(minScore *float32, minScoreOn string, budget *ContextBudget) error {
	if minScore == nil {
		if minScoreOn != "" {
			return errors.Join(ErrValidation, errors.New("min_score_on requires min_score"))
		}
	} else {
		if v := float64(*minScore); math.IsNaN(v) || math.IsInf(v, 0) {
			return errors.Join(ErrValidation, errors.New("min_score must be a finite number"))
		}
		if minScoreOn != MinScoreOnScore && minScoreOn != MinScoreOnRerankScore {
			return errors.Join(ErrValidation, errors.New(`min_score_on must be "score" or "rerank_score"`))
		}
	}
	if b := budget; b != nil && (b.Tokens < minContextBudgetTokens || b.Tokens > maxContextBudgetTokens) {
		return errors.Join(ErrValidation, fmt.Errorf("context_budget.tokens must be between %d and %d", minContextBudgetTokens, maxContextBudgetTokens))
	}
	return nil
}

// Search calls POST /v1/tenants/{tid}/indexes/{iid}/search. Either
// req.Query (text) or req.Vector (pre-computed embedding) must be set.
// Honours the Client's query cache and singleflight settings when configured.
//
// Note: the /search/text and /search/vector sub-routes were removed server-side
// as they were strict subsets of /search. Use this method for all search types.
func (c *Client) Search(ctx context.Context, tenantID, indexID string, req SearchRequest) (*SearchResponse, error) {
	return c.runSearch(ctx, "/search", tenantID, indexID, req)
}

// runSearch applies the optional cache + singleflight envelopes around the
// HTTP call.
func (c *Client) runSearch(ctx context.Context, suffix, tenantID, indexID string, req SearchRequest) (*SearchResponse, error) {
	if err := validateSearchRequest(&req); err != nil {
		return nil, err
	}
	path := indexBasePath(tenantID, indexID) + suffix

	// fingerprint over the request and resource so cache + singleflight
	// don't collide across endpoints.
	c.cacheMu.Lock()
	generation := c.cacheGeneration
	key := fingerprint(generation, suffix, tenantID, indexID, req)

	if c.cache != nil && key != "" {
		if cached, ok := c.cache.Get(key); ok {
			c.cacheMu.Unlock()
			return cached, nil
		}
	}
	c.cacheMu.Unlock()

	exec := func() (any, error) {
		var out SearchResponse
		if err := c.do(ctx, "POST", path, req, &out, &requestOpts{readOnly: true}); err != nil {
			return nil, err
		}
		if c.cache != nil && key != "" {
			c.cacheMu.Lock()
			if c.cacheGeneration == generation {
				c.cache.Set(key, &out)
			}
			c.cacheMu.Unlock()
		}
		return &out, nil
	}

	if c.sf != nil && key != "" {
		v, _, err := c.sf.Do(key, exec)
		if err != nil {
			return nil, err
		}
		return v.(*SearchResponse), nil
	}

	v, err := exec()
	if err != nil {
		return nil, err
	}
	return v.(*SearchResponse), nil
}

// BatchSearch calls POST /v1/tenants/{tid}/indexes/{iid}/search/batch.
// Runs multiple independent queries against one index in a single HTTP
// request — each entry in req.Queries is a full SearchRequest, so a batch
// can mix text and vector queries, per-query K, filters, rerank and
// hybrid settings. Capped at 128 queries per request server-side. One
// query failing does not fail the batch: its slot in the response's
// Responses carries Error instead of Results/Total. Bypasses the query
// cache and singleflight envelope that Search uses — intended for
// offline/pipeline callers, not interactive ones. Recency is refused in a
// batch (400 for the whole batch). When an entry has Error set, its
// Results is nil.
func (c *Client) BatchSearch(ctx context.Context, tenantID, indexID string, req BatchSearchRequest) (*BatchSearchResponse, error) {
	for i := range req.Queries {
		q := &req.Queries[i]
		var on string
		if q.MinScoreOn != nil {
			on = string(*q.MinScoreOn)
		}
		if err := validateSearchOptions(q.MinScore, on, q.ContextBudget); err != nil {
			return nil, fmt.Errorf("queries[%d]: %w", i, err)
		}
	}
	path := indexBasePath(tenantID, indexID) + "/search/batch"
	var out BatchSearchResponse
	if err := c.do(ctx, "POST", path, req, &out, &requestOpts{readOnly: true}); err != nil {
		return nil, err
	}
	return &out, nil
}

// MultiSearch calls POST /v1/orgs/{orgID}/users/{userID}/search and
// returns the merged result set across the user's accessible indexes.
func (c *Client) MultiSearch(ctx context.Context, orgID, userID string, req MultiSearchRequest) (*MultiSearchResponse, error) {
	path := "/v1/orgs/" + url.PathEscape(orgID) + "/users/" + url.PathEscape(userID) + "/search"
	var out MultiSearchResponse
	if err := c.do(ctx, "POST", path, req, &out, &requestOpts{readOnly: true}); err != nil {
		return nil, err
	}
	return &out, nil
}

// SyncDocuments calls POST /v1/orgs/{orgID}/documents.
func (c *Client) SyncDocuments(ctx context.Context, orgID string, req SyncDocumentsRequest) (*SyncDocumentsResponse, error) {
	var out SyncDocumentsResponse
	if err := c.do(ctx, "POST", "/v1/orgs/"+url.PathEscape(orgID)+"/documents", req, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListUserIndexes calls GET /v1/orgs/{orgID}/users/{userID}/indexes.
func (c *Client) ListUserIndexes(ctx context.Context, orgID, userID string) (*ListIndexesResponse, error) {
	path := "/v1/orgs/" + url.PathEscape(orgID) + "/users/" + url.PathEscape(userID) + "/indexes"
	var out ListIndexesResponse
	if err := c.do(ctx, "GET", path, nil, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListSharedIndexes calls GET /v1/orgs/{orgID}/shared/indexes.
func (c *Client) ListSharedIndexes(ctx context.Context, orgID string) (*ListIndexesResponse, error) {
	path := "/v1/orgs/" + url.PathEscape(orgID) + "/shared/indexes"
	var out ListIndexesResponse
	if err := c.do(ctx, "GET", path, nil, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}
