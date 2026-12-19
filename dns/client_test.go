package dns

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/MagaluCloud/mgc-sdk-go/client"
)

func assertEqual(t *testing.T, expected, actual interface{}, msgAndArgs ...interface{}) {
	t.Helper()
	if expected != actual {
		t.Errorf("Expected %v but got %v. %v", expected, actual, msgAndArgs)
	}
}

func assertError(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Error("Expected error but got nil")
	}
}

func assertNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Errorf("Expected no error but got: %v", err)
	}
}

// assertValidationError checks that err is a *client.ValidationError for the given API field.
func assertValidationError(t *testing.T, err error, field string) {
	t.Helper()
	validationErr, ok := err.(*client.ValidationError)
	if !ok {
		t.Fatalf("Expected *client.ValidationError but got %T: %v", err, err)
	}
	assertEqual(t, field, validationErr.Field)
}

// canonicalJSON re-encodes a JSON document so two encodings of the same object compare equal.
func canonicalJSON(t *testing.T, raw string) string {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		t.Fatalf("invalid JSON %q: %v", raw, err)
	}
	out, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("could not re-encode JSON: %v", err)
	}
	return string(out)
}

func testDNSClient(baseURL string) *DNSClient {
	core := client.NewMgcClient(
		client.WithAPIKey("test-api-key"),
		client.WithBaseURL(client.MgcUrl(baseURL)),
		client.WithHTTPClient(&http.Client{}),
	)
	return New(core)
}

func TestNew(t *testing.T) {
	t.Parallel()

	t.Run("nil core returns nil", func(t *testing.T) {
		t.Parallel()
		if New(nil) != nil {
			t.Error("Expected nil client for nil core")
		}
	})

	t.Run("services are reachable from the client", func(t *testing.T) {
		t.Parallel()
		c := testDNSClient("http://localhost")
		if c.Domains() == nil {
			t.Error("Expected a domain service")
		}
		if c.Records() == nil {
			t.Error("Expected a record service")
		}
	})
}
