package requestsio

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

type payload struct {
	Data  string         `json:"data"`
	Items []string       `json:"items"`
	Attrs map[string]int `json:"attrs"`
}

func TestProcessElement(t *testing.T) {
	tests := []struct {
		name     string
		value    any
		status   int
		response string
		wantBody string
		want     string
	}{
		{
			name:     "posts JSON and returns the response body",
			value:    payload{Data: "x", Items: []string{"a"}, Attrs: map[string]int{"b": 2, "a": 1}},
			status:   http.StatusOK,
			response: `{"ok":true}`,
			wantBody: `{"data":"x","items":["a"],"attrs":{"a":1,"b":2}}`,
			want:     `{"ok":true}`,
		},
		{
			// encoding/json/v2 would send [] and {} and would not escape HTML.
			name:     "keeps encoding/json v1 semantics on the wire",
			value:    payload{Data: "<a&b>"},
			status:   http.StatusOK,
			response: "ok",
			wantBody: `{"data":"\u003ca\u0026b\u003e","items":null,"attrs":null}`,
			want:     "ok",
		},
		{
			name:     "returns an empty body on error status",
			value:    payload{Data: "x"},
			status:   http.StatusInternalServerError,
			response: "boom",
			wantBody: `{"data":"x","items":null,"attrs":null}`,
			want:     "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var method, contentType, body string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				b, err := io.ReadAll(r.Body)
				if err != nil {
					t.Errorf("reading request body: %v", err)
				}
				method, contentType, body = r.Method, r.Header.Get("Content-Type"), string(b)

				w.WriteHeader(tt.status)
				if _, err := io.WriteString(w, tt.response); err != nil {
					t.Errorf("writing response: %v", err)
				}
			}))
			defer server.Close()

			got := (&RequestsIO{URL: server.URL}).ProcessElement(t.Context(), tt.value)

			if string(got) != tt.want {
				t.Errorf("response = %q, want %q", got, tt.want)
			}
			if method != http.MethodPost {
				t.Errorf("method = %q, want POST", method)
			}
			if contentType != "application/json" {
				t.Errorf("content type = %q, want application/json", contentType)
			}
			if body != tt.wantBody {
				t.Errorf("request body = %s, want %s", body, tt.wantBody)
			}
		})
	}
}
