package graphann

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/graphann/graphann-client-go/generated"
)

func TestFormattedValuesHideSecrets(t *testing.T) {
	const secret = "ak_secret_0123456789"
	c, err := NewClient(WithBaseURL("http://example.test"), WithAPIKey("t_1", secret), WithAdminToken(secret))
	if err != nil {
		t.Fatal(err)
	}
	created := CreateAPIKeyResponse{ID: "key_1", Plaintext: secret}
	for name, v := range map[string]any{
		"CreateAPIKeyResponse":           created,
		"*CreateAPIKeyResponse":          &created,
		"generated.CreateAPIKeyResponse": generated.CreateAPIKeyResponse{Plaintext: secret},
		"LLMSettings":                    LLMSettings{APIKey: secret},
		"SwitchEmbeddingModelRequest":    SwitchEmbeddingModelRequest{APIKey: secret},
		"*Client":                        c,
	} {
		for _, verb := range []string{"%v", "%+v", "%#v", "%s"} {
			if out := fmt.Sprintf(verb, v); strings.Contains(out, secret) {
				t.Errorf("%s with %s shows the secret: %s", name, verb, out)
			}
		}
	}
	if out := fmt.Sprintf("%+v", created); !strings.Contains(out, "key_1") || !strings.Contains(out, "<redacted>") {
		t.Errorf("output = %s", out)
	}
	raw, err := json.Marshal(created)
	if err != nil || !strings.Contains(string(raw), secret) || created.Plaintext != secret {
		t.Errorf("the value must stay readable: %s, %v", raw, err)
	}
}
