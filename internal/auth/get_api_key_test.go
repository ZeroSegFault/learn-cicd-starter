package auth

import (
	"errors"
	"net/http"
	"testing"
)

func TestGetAPIKeyValidHeader(t *testing.T) {
	headers := make(http.Header)
	headers.Set("Authorization", "ApiKey test-key")

	key, err := GetAPIKey(headers)
	if err != nil {
		t.Fatalf("GetAPIKey returned an unexpected error: %v", err)
	}
	if key != "test-key" {
		t.Errorf("GetAPIKey returned %q, want %q", key, "test-key")
	}
}

func TestGetAPIKeyMissingHeader(t *testing.T) {
	key, err := GetAPIKey(make(http.Header))
	if !errors.Is(err, ErrNoAuthHeaderIncluded) {
		t.Errorf("GetAPIKey returned error %v, want %v", err, ErrNoAuthHeaderIncluded)
	}
	if key != "" {
		t.Errorf("GetAPIKey returned %q, want an empty key", key)
	}
}
