package respond

import (
	"encoding/json"
	"net/http"
)

// ProblemDetails represents an RFC 7807 problem detail response.
type ProblemDetails struct {
	Type     string                 `json:"type,omitempty"`
	Title    string                 `json:"title"`
	Status   int                    `json:"status"`
	Detail   string                 `json:"detail,omitempty"`
	Instance string                 `json:"instance,omitempty"`
	Errors   map[string]string      `json:"errors,omitempty"`
	Extra    map[string]interface{} `json:"extra,omitempty"`
}

// Problem writes an RFC 7807 compliant problem response with "application/problem+json" Content-Type.
func Problem(w http.ResponseWriter, status int, title, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(ProblemDetails{
		Type:   "about:blank",
		Title:  title,
		Status: status,
		Detail: detail,
	})
}
