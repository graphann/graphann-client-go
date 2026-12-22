package graphann

import "fmt"

// redact hides a secret in formatted output and keeps an unset one empty.
func redact(secret string) string {
	if secret == "" {
		return ""
	}
	return "<redacted>"
}

// String hides the credentials of the client.
func (c *Client) String() string {
	return fmt.Sprintf("graphann.Client{baseURL: %q, tenantID: %q}", c.cfg.baseURL, c.cfg.tenantID)
}

// GoString hides the credentials of the client.
func (c *Client) GoString() string { return c.String() }

// String hides Plaintext.
func (r CreateAPIKeyResponse) String() string {
	type plain CreateAPIKeyResponse
	r.Plaintext = redact(r.Plaintext)
	return fmt.Sprintf("%+v", plain(r))
}

// GoString hides Plaintext.
func (r CreateAPIKeyResponse) GoString() string { return r.String() }

// String hides APIKey.
func (s LLMSettings) String() string {
	type plain LLMSettings
	s.APIKey = redact(s.APIKey)
	return fmt.Sprintf("%+v", plain(s))
}

// GoString hides APIKey.
func (s LLMSettings) GoString() string { return s.String() }

// String hides APIKey.
func (r SwitchEmbeddingModelRequest) String() string {
	type plain SwitchEmbeddingModelRequest
	r.APIKey = redact(r.APIKey)
	return fmt.Sprintf("%+v", plain(r))
}

// GoString hides APIKey.
func (r SwitchEmbeddingModelRequest) GoString() string { return r.String() }
