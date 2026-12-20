package graphann

import (
	"context"
	"net/url"
)

// apiKeysPath returns /v1/tenants/{tenantID}/api-keys, the tenant-scoped
// admin route for API key create/list/revoke.
func apiKeysPath(tenantID string) string {
	return "/v1/tenants/" + url.PathEscape(tenantID) + "/api-keys"
}

// CreateAPIKey calls POST /v1/tenants/{tenantID}/api-keys.
//
// The plaintext key is returned in the response's Plaintext field
// exactly once. The server stores only the argon2id hash; lose the
// plaintext and the only recovery is to rotate the key.
func (c *Client) CreateAPIKey(ctx context.Context, tenantID string, req CreateAPIKeyRequest) (*CreateAPIKeyResponse, error) {
	var out CreateAPIKeyResponse
	if err := c.do(ctx, "POST", apiKeysPath(tenantID), req, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

// RevokeAPIKey calls DELETE /v1/tenants/{tenantID}/api-keys/{keyID}.
// Idempotent: returns ErrNotFound when the key is unknown.
func (c *Client) RevokeAPIKey(ctx context.Context, tenantID, keyID string) error {
	path := apiKeysPath(tenantID) + "/" + url.PathEscape(keyID)
	return c.do(ctx, "DELETE", path, nil, nil, nil)
}

// DeleteUser calls DELETE /v1/tenants/{tenantID}/users/{userID}.
// It revokes every key of the user in the tenant and removes the user record.
// Returns ErrNotFound when the tenant has no record and no key of the user.
// On HTTP 503 the returned *APIError carries RetryAfter, and a retry finishes the delete.
func (c *Client) DeleteUser(ctx context.Context, tenantID, userID string) error {
	path := "/v1/tenants/" + url.PathEscape(tenantID) + "/users/" + url.PathEscape(userID)
	return c.do(ctx, "DELETE", path, nil, nil, nil)
}

// ListAPIKeys calls GET /v1/tenants/{tenantID}/api-keys.
func (c *Client) ListAPIKeys(ctx context.Context, tenantID string) (*ListAPIKeysResponse, error) {
	var out ListAPIKeysResponse
	if err := c.do(ctx, "GET", apiKeysPath(tenantID), nil, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetAPIKeyStatus calls GET /v1/admin/api-key-status. It reports per-tenant
// active key counts and the node's security posture. The response never
// carries key material or hashes.
func (c *Client) GetAPIKeyStatus(ctx context.Context) (*APIKeyStatusResponse, error) {
	var out APIKeyStatusResponse
	if err := c.do(ctx, "GET", "/v1/admin/api-key-status", nil, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}
