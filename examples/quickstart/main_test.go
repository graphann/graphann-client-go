package main

import (
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestQuickstartUsesExistingTenant(t *testing.T) {
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		body := `{}`
		switch {
		case r.URL.Path == "/v1/tenants/t_mine":
			body = `{"id":"t_mine","name":"mine"}`
		case strings.HasSuffix(r.URL.Path, "/indexes"):
			body = `{"id":"i_1"}`
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()

	t.Setenv("GRAPHANN_BASE_URL", srv.URL)
	t.Setenv("GRAPHANN_TENANT_ID", "t_mine")
	t.Setenv("GRAPHANN_API_KEY", "ak_mine")
	t.Setenv("GRAPHANN_ADMIN_KEY", "")
	t.Setenv("GRAPHANN_NEW_BACKEND", "")

	main()

	if slices.Contains(seen, "POST /v1/tenants") {
		t.Error("created a tenant although one was supplied")
	}
	if !slices.Contains(seen, "POST /v1/tenants/t_mine/indexes") {
		t.Errorf("index not created in the supplied tenant: %v", seen)
	}
}

// captureOutput returns what fn writes to stdout and to the default logger.
func captureOutput(t *testing.T, fn func()) string {
	t.Helper()
	f, err := os.Create(filepath.Join(t.TempDir(), "out"))
	if err != nil {
		t.Fatal(err)
	}
	stdout, logOut := os.Stdout, log.Writer()
	os.Stdout = f
	log.SetOutput(f)
	defer func() {
		os.Stdout = stdout
		log.SetOutput(logOut)
		_ = f.Close()
	}()
	fn()
	out, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestQuickstartAdminToken(t *testing.T) {
	const (
		token     = "node-admin-token"
		tenantKey = "ak_quickstart_secret_0123456789"
	)
	for _, tc := range []struct {
		name          string
		mintStatus    int
		wantKey       string
		wantTokenLast string
	}{
		{"uses the new tenant key", http.StatusCreated, tenantKey, ""},
		{"keeps the token when the key is refused", http.StatusForbidden, "", token},
	} {
		t.Run(tc.name, func(t *testing.T) {
			headers := map[string]http.Header{}
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				headers[r.Method+" "+r.URL.Path] = r.Header.Clone()
				w.Header().Set("Content-Type", "application/json")
				body := `{}`
				switch {
				case r.URL.Path == "/v1/tenants":
					body = `{"id":"t_1","name":"n"}`
				case strings.HasSuffix(r.URL.Path, "/api-keys"):
					w.WriteHeader(tc.mintStatus)
					body = `{"id":"key_1","plaintext":"` + tenantKey + `"}`
					if tc.mintStatus != http.StatusCreated {
						body = `{"error":{"code":"forbidden","message":"node admin required"}}`
					}
				case strings.HasSuffix(r.URL.Path, "/indexes"):
					body = `{"id":"i_1"}`
				}
				if _, err := w.Write([]byte(body)); err != nil {
					t.Error(err)
				}
			}))
			defer srv.Close()

			t.Setenv("GRAPHANN_BASE_URL", srv.URL)
			t.Setenv("GRAPHANN_TENANT_ID", "")
			t.Setenv("GRAPHANN_API_KEY", "")
			t.Setenv("GRAPHANN_ADMIN_KEY", token)
			t.Setenv("GRAPHANN_NEW_BACKEND", "")

			out := captureOutput(t, main)
			for _, secret := range []string{token, tenantKey} {
				if strings.Contains(out, secret) {
					t.Errorf("output contains a credential:\n%s", out)
				}
			}
			if !strings.Contains(out, "initial search:") {
				t.Errorf("output not captured:\n%s", out)
			}

			create := headers["POST /v1/tenants"]
			if got := create.Get("X-GraphANN-Admin-Token"); got != token {
				t.Errorf("create tenant token = %q", got)
			}
			if got := create.Get("X-API-Key"); got != "" {
				t.Errorf("create tenant sent API key %q", got)
			}
			search := headers["POST /v1/tenants/t_1/indexes/i_1/search"]
			if got := search.Get("X-API-Key"); got != tc.wantKey {
				t.Errorf("search API key = %q, want %q", got, tc.wantKey)
			}
			if got := search.Get("X-GraphANN-Admin-Token"); got != tc.wantTokenLast {
				t.Errorf("search token = %q, want %q", got, tc.wantTokenLast)
			}
		})
	}
}
