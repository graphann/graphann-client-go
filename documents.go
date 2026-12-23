package graphann

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// AddDocuments calls POST /v1/tenants/{tid}/indexes/{iid}/documents.
func (c *Client) AddDocuments(ctx context.Context, tenantID, indexID string, req AddDocumentsRequest) (*AddDocumentsResponse, error) {
	var out AddDocumentsResponse
	if err := c.do(ctx, "POST", indexBasePath(tenantID, indexID)+"/documents", req, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

// ImportDocuments calls POST /v1/tenants/{tid}/indexes/{iid}/import.
// The server queues and processes in the background — the call returns
// immediately. Keep the ExternalIDs of the response to find the documents
// later; the DocumentIDs are queue numbers.
func (c *Client) ImportDocuments(ctx context.Context, tenantID, indexID string, req ImportDocumentsRequest) (*ImportDocumentsResponse, error) {
	var out ImportDocumentsResponse
	if err := c.do(ctx, "POST", indexBasePath(tenantID, indexID)+"/import", req, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetPendingStatus calls GET /v1/tenants/{tid}/indexes/{iid}/pending.
func (c *Client) GetPendingStatus(ctx context.Context, tenantID, indexID string) (*PendingStatusResponse, error) {
	var out PendingStatusResponse
	if err := c.do(ctx, "GET", indexBasePath(tenantID, indexID)+"/pending", nil, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

// ProcessPending calls POST /v1/tenants/{tid}/indexes/{iid}/process.
func (c *Client) ProcessPending(ctx context.Context, tenantID, indexID string) (*ProcessPendingResponse, error) {
	var out ProcessPendingResponse
	if err := c.do(ctx, "POST", indexBasePath(tenantID, indexID)+"/process", struct{}{}, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

// ClearPending calls DELETE /v1/tenants/{tid}/indexes/{iid}/pending.
func (c *Client) ClearPending(ctx context.Context, tenantID, indexID string) (*ClearPendingResponse, error) {
	var out ClearPendingResponse
	if err := c.do(ctx, "DELETE", indexBasePath(tenantID, indexID)+"/pending", nil, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetDocument calls GET /v1/tenants/{tid}/indexes/{iid}/documents/{docID}.
// The integer document ID is for display. The server answers 409 (ErrConflict)
// when several documents have the ID, and always on an index with more than one
// shard. Use ListDocuments with the external ID as prefix.
func (c *Client) GetDocument(ctx context.Context, tenantID, indexID string, docID int) (*DocumentResponse, error) {
	var out DocumentResponse
	path := indexBasePath(tenantID, indexID) + "/documents/" + strconv.Itoa(docID)
	if err := c.do(ctx, "GET", path, nil, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteDocument calls DELETE /v1/tenants/{tid}/indexes/{iid}/documents/{docID}.
// The integer document ID is for display. The server answers 409 (ErrConflict)
// and deletes nothing when several documents have the ID, and always on an
// index with more than one shard. Use BulkDeleteByExternalIDs.
func (c *Client) DeleteDocument(ctx context.Context, tenantID, indexID string, docID int) (*DeleteDocumentResponse, error) {
	var out DeleteDocumentResponse
	path := indexBasePath(tenantID, indexID) + "/documents/" + strconv.Itoa(docID)
	if err := c.do(ctx, "DELETE", path, nil, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

// BulkDeleteDocuments calls DELETE /v1/tenants/{tid}/indexes/{iid}/documents.
// It has the limits of DeleteDocument for each ID: the server answers 409
// (ErrConflict) and deletes nothing when one ID names several documents or the
// index has more than one shard. Use BulkDeleteByExternalIDs.
func (c *Client) BulkDeleteDocuments(ctx context.Context, tenantID, indexID string, req BulkDeleteDocumentsRequest) (*BulkDeleteDocumentsResponse, error) {
	var out BulkDeleteDocumentsResponse
	if err := c.do(ctx, "DELETE", indexBasePath(tenantID, indexID)+"/documents", req, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

// BulkDeleteByExternalIDs calls DELETE
// /v1/tenants/{tid}/indexes/{iid}/documents/by-external-id.
func (c *Client) BulkDeleteByExternalIDs(ctx context.Context, tenantID, indexID string, req BulkDeleteByExternalIDsRequest) (*BulkDeleteByExternalIDsResponse, error) {
	var out BulkDeleteByExternalIDsResponse
	if err := c.do(ctx, "DELETE", indexBasePath(tenantID, indexID)+"/documents/by-external-id", req, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListDocumentsRequest narrows GET .../documents by prefix and paginates.
type ListDocumentsRequest struct {
	Prefix string
	Limit  int
}

// ListDocuments calls GET /v1/tenants/{tid}/indexes/{iid}/documents and
// returns an iterator over the prefix-paginated stream.
//
// On an index with more than one shard, Iter.Shards reports whether the last
// page lacks the documents of a shard. They come on a later page, so a listing
// that reaches its end is complete. From the first partial page on, the iterator
// keeps the returned IDs in memory and drops an ID that comes again.
func (c *Client) ListDocuments(ctx context.Context, tenantID, indexID string, req ListDocumentsRequest) *Iter[ListDocumentEntry] {
	var it *Iter[ListDocumentEntry]
	var repeats repeatFilter
	fetch := func(ctx context.Context, cursor string) ([]ListDocumentEntry, string, error) {
		q := url.Values{}
		if req.Prefix != "" {
			q.Set("prefix", req.Prefix)
		}
		if req.Limit > 0 {
			q.Set("limit", strconv.Itoa(req.Limit))
		}
		if cursor != "" {
			q.Set("cursor", cursor)
		}
		var out ListDocumentsResponse
		if err := c.do(ctx, "GET", indexBasePath(tenantID, indexID)+"/documents", nil, &out, &requestOpts{query: q}); err != nil {
			return nil, "", err
		}
		it.shards = out.shardStatus()
		return repeats.drop(out.Documents, it.shards), out.NextCursor, nil
	}
	it = newIter[ListDocumentEntry](fetch)
	return it
}

// repeatFilter drops the documents that a listing returns a second time. Only
// an ID of a partial page or a later page can come again, so it holds no ID
// before the first partial page.
type repeatFilter struct {
	seen map[string]struct{}
}

func (f *repeatFilter) drop(docs []ListDocumentEntry, shards *ListShardStatus) []ListDocumentEntry {
	if f.seen == nil {
		if shards == nil || !shards.Partial {
			return docs
		}
		f.seen = make(map[string]struct{}, len(docs))
	}
	kept := make([]ListDocumentEntry, 0, len(docs))
	for _, d := range docs {
		if _, repeated := f.seen[d.ID]; repeated {
			continue
		}
		f.seen[d.ID] = struct{}{}
		kept = append(kept, d)
	}
	return kept
}

// GetChunk calls GET /v1/tenants/{tid}/indexes/{iid}/chunks/{chunkID} with the
// integer chunk ID. The ID is for display: the server gives the number to
// another chunk after a compaction, a delete or a restart. When two chunks
// have the number, or the index has more than one shard, the server answers
// 409 (ErrConflict). Use GetChunkByUUID for the UUID that ingest returns.
func (c *Client) GetChunk(ctx context.Context, tenantID, indexID string, chunkID int) (*ChunkResponse, error) {
	var out ChunkResponse
	path := indexBasePath(tenantID, indexID) + "/chunks/" + strconv.Itoa(chunkID)
	if err := c.do(ctx, "GET", path, nil, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetChunkByUUID is GetChunk for a chunk UUID from AddDocumentsResponse.ChunkIDs.
// The ChunkID of the response is the integer ID.
//
// A UUID stops working when the server compacts the chunk. The call then
// returns ErrNotFound with the code ErrorCodeChunkUUIDUnknown, although the
// text still exists: read the document by external ID. On an index with more
// than one shard, the server asks every replica and sets ExternalID in the
// response. It answers 503 (ErrServer, with RetryAfter) when a replica did not
// answer. Servers before v4.177.19 can answer 404 on such an index when another
// node holds the chunk. Servers before v4.174.24 answer 400 to a UUID.
func (c *Client) GetChunkByUUID(ctx context.Context, tenantID, indexID, chunkUUID string) (*ChunkResponse, error) {
	var out ChunkResponse
	path := indexBasePath(tenantID, indexID) + "/chunks/" + url.PathEscape(chunkUUID)
	if err := c.do(ctx, "GET", path, nil, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteChunkByUUID calls DELETE /v1/tenants/{tid}/indexes/{iid}/chunks/{chunkUUID}
// without a body. It deletes the one chunk that has a UUID from
// AddDocumentsResponse.ChunkIDs.
//
// ErrNotFound with the code ErrorCodeChunkUUIDUnknown does not mean that the
// text is deleted: after compaction a chunk has no UUID. Delete the document
// with BulkDeleteByExternalIDs then. After a retry, it can also mean that an
// earlier attempt deleted the chunk. The server answers 409 (ErrConflict) on an
// index with more than one shard, and on an index with replicas when the chunk
// is only a part of a document. It answers 503 with Retry-After while a
// compaction or other writes hold the index. The client retries 503.
//
// This needs server v4.177.19 or later. An older server answers
// 400 and deletes nothing.
func (c *Client) DeleteChunkByUUID(ctx context.Context, tenantID, indexID, chunkUUID string) (*DeleteChunksResponse, error) {
	var out DeleteChunksResponse
	path := indexBasePath(tenantID, indexID) + "/chunks/" + url.PathEscape(chunkUUID)
	if err := c.do(ctx, "DELETE", path, nil, &out, nil); err != nil {
		return nil, err
	}
	return &out, nil
}

// errDeleteChunksByID is the answer of the deprecated DeleteChunks.
var errDeleteChunksByID = fmt.Errorf("%w: DeleteChunks cannot delete by integer chunk ID, because the server gives the numbers to other chunks after a compaction, a delete or a restart. "+
	"Use DeleteChunkByUUID with a UUID from AddDocumentsResponse.ChunkIDs, or BulkDeleteByExternalIDs. No request was sent", ErrConflict)

// DeleteChunks sends no request and returns an error that matches ErrConflict.
// Servers from v4.177.19 refuse every delete by integer chunk ID with 409, and
// on an older server the ID can name a chunk of another document.
//
// Deprecated: use DeleteChunkByUUID with a UUID from AddDocumentsResponse.ChunkIDs,
// or BulkDeleteByExternalIDs.
func (c *Client) DeleteChunks(_ context.Context, _, _ string, _ DeleteChunksRequest) (*DeleteChunksResponse, error) {
	return nil, errDeleteChunksByID
}
