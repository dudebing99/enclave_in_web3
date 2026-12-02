package middleware

import (
	"encoding/json"
	"strings"
)

// sensitiveJSONFields are request body fields that must never reach the access
// log. Keys are compared case-insensitively because protojson accepts both the
// proto field name and its lowerCamelCase form.
var sensitiveJSONFields = map[string]struct{}{
	"entropy": {},
}

// redactRequestBody returns a log-safe representation of body.
//
// Only endpoints that carry secrets are rewritten: for /api/entropy/set the
// entropy value is replaced with "***", so the raw entropy can never be read
// back from the access log. Other endpoints are logged unchanged to keep the
// log useful for debugging.
func redactRequestBody(path string, body []byte) string {
	if !isSensitiveRequestBodyPath(path) {
		return string(body)
	}
	return redactJSONFields(body)
}

func isSensitiveRequestBodyPath(path string) bool {
	return strings.EqualFold(strings.TrimSuffix(path, "/"), "/api/entropy/set")
}

func redactJSONFields(body []byte) string {
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(body, &payload); err != nil {
		// A malformed body cannot be redacted field by field. Drop it entirely
		// when it mentions a sensitive field, otherwise log it unchanged.
		if containsSensitiveField(body) {
			return "[redacted request body]"
		}
		return string(body)
	}

	redacted := false
	for key := range payload {
		if _, ok := sensitiveJSONFields[strings.ToLower(key)]; ok {
			payload[key] = json.RawMessage(`"***"`)
			redacted = true
		}
	}
	if !redacted {
		return string(body)
	}

	encoded, err := json.Marshal(payload)
	if err != nil {
		return "[redacted request body]"
	}
	return string(encoded)
}

func containsSensitiveField(body []byte) bool {
	lower := strings.ToLower(string(body))
	for field := range sensitiveJSONFields {
		if strings.Contains(lower, field) {
			return true
		}
	}
	return false
}
