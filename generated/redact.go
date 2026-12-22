package generated

import "fmt"

// String hides Plaintext.
func (r CreateAPIKeyResponse) String() string {
	type plain CreateAPIKeyResponse
	if r.Plaintext != "" {
		r.Plaintext = "<redacted>"
	}
	return fmt.Sprintf("%+v", plain(r))
}

// GoString hides Plaintext.
func (r CreateAPIKeyResponse) GoString() string { return r.String() }
