package graphann

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// The server encodes an unset list as null. Each call must read it as empty.
func TestNullListsDecodeAsEmpty(t *testing.T) {
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if _, err := w.Write([]byte(body)); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()
	c := newTestClient(t, srv)
	ctx := context.Background()

	for _, tc := range []struct {
		name, body string
		call       func() (int, error)
	}{
		{"ListBackups", `{"backups":null}`, func() (int, error) {
			r, err := c.ListBackups(ctx, "t_1")
			return len(*r.Backups), err
		}},
		{"ProcessPending", `{"chunk_ids":null}`, func() (int, error) {
			r, err := c.ProcessPending(ctx, "t_1", "i_1")
			return len(r.ChunkIDs), err
		}},
		{"ListAPIKeys", `{"api_keys":null}`, func() (int, error) {
			r, err := c.ListAPIKeys(ctx, "t_1")
			return len(r.APIKeys), err
		}},
		{"GetAPIKeyStatus", `{"tenants":null}`, func() (int, error) {
			r, err := c.GetAPIKeyStatus(ctx)
			return len(r.Tenants), err
		}},
		{"GetLicenseAudit", `null`, func() (int, error) {
			r, err := c.GetLicenseAudit(ctx, 0)
			return len(r), err
		}},
		{"CreateBackup", `{"manifest":{"chunks":null}}`, func() (int, error) {
			r, err := c.CreateBackup(ctx, "t_1", "i_1")
			return len(*r.Manifest.Chunks), err
		}},
		{"CompactAllIndexes", `{"queued":null,"skipped":null}`, func() (int, error) {
			r, err := c.CompactAllIndexes(ctx, "t_1")
			return len(*r.Queued) + len(*r.Skipped), err
		}},
		{"BatchSearch", `{"responses":null}`, func() (int, error) {
			r, err := c.BatchSearch(ctx, "t_1", "i_1", BatchSearchRequest{})
			return len(*r.Responses), err
		}},
		{"BatchSearch results", `{"responses":[{"results":null}]}`, func() (int, error) {
			r, err := c.BatchSearch(ctx, "t_1", "i_1", BatchSearchRequest{})
			return len(*(*r.Responses)[0].Results), err
		}},
		{"GetEmbedSpaceAdmin", `{"indexes":null}`, func() (int, error) {
			r, err := c.GetEmbedSpaceAdmin(ctx)
			return len(*r.Indexes), err
		}},
		{"GetClusterShards", `{"shards":[{"replicas":null}]}`, func() (int, error) {
			r, err := c.GetClusterShards(ctx)
			return len(r.Shards[0].Replicas), err
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body = tc.body
			if n, err := tc.call(); err != nil || n != 0 {
				t.Errorf("got %d entries, err %v", n, err)
			}
		})
	}
}
