package middleware

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRedactRequestBody(t *testing.T) {
	tests := []struct {
		name        string
		path        string
		body        string
		mustHave    []string
		mustNotHave []string
	}{
		{
			name:        "entropy value is masked",
			path:        "/api/entropy/set",
			body:        `{"entropy":"000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f"}`,
			mustHave:    []string{`"entropy":"***"`},
			mustNotHave: []string{"0001020304"},
		},
		{
			name:        "field name is matched case-insensitively",
			path:        "/api/entropy/set",
			body:        `{"Entropy":"deadbeef"}`,
			mustHave:    []string{`"Entropy":"***"`},
			mustNotHave: []string{"deadbeef"},
		},
		{
			name:        "unrelated fields survive",
			path:        "/api/entropy/set",
			body:        `{"entropy":"deadbeef","echo":"hello"}`,
			mustHave:    []string{`"entropy":"***"`, `"echo":"hello"`},
			mustNotHave: []string{"deadbeef"},
		},
		{
			name:     "trailing slash still matches",
			path:     "/api/entropy/set/",
			body:     `{"entropy":"deadbeef"}`,
			mustHave: []string{`"entropy":"***"`}, mustNotHave: []string{"deadbeef"},
		},
		{
			name:     "other endpoints are logged unchanged",
			path:     "/api/address/generate",
			body:     `{"entropy":"deadbeef"}`,
			mustHave: []string{"deadbeef"},
		},
		{
			name:        "malformed body mentioning entropy is dropped",
			path:        "/api/entropy/set",
			body:        `{"entropy":"deadbeef"`,
			mustHave:    []string{"[redacted request body]"},
			mustNotHave: []string{"deadbeef"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := redactRequestBody(test.path, []byte(test.body))
			for _, want := range test.mustHave {
				if !strings.Contains(got, want) {
					t.Fatalf("redacted body %q does not contain %q", got, want)
				}
			}
			for _, unwanted := range test.mustNotHave {
				if strings.Contains(got, unwanted) {
					t.Fatalf("redacted body %q still contains %q", got, unwanted)
				}
			}
		})
	}

	if got := redactRequestBody("/api/entropy/set", nil); got != "" {
		t.Fatalf("empty body = %q, want empty", got)
	}
}

func TestRedactEntropyKeepsValidJSON(t *testing.T) {
	body := []byte(`{"entropy":"deadbeef","entropy_id":"abc"}`)
	got := redactRequestBody("/api/entropy/set", body)

	var payload map[string]string
	if err := json.Unmarshal([]byte(got), &payload); err != nil {
		t.Fatalf("redacted body is not valid JSON: %v (%s)", err, got)
	}
	if payload["entropy"] != "***" {
		t.Fatalf("entropy = %q, want ***", payload["entropy"])
	}
	if payload["entropy_id"] != "abc" {
		t.Fatalf("entropy_id = %q, want abc", payload["entropy_id"])
	}
}
