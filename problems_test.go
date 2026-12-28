package problems

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestToHTTPResponse(t *testing.T) {
	factory := NewProblemFactory(traceId)
	one := factory.NewHTTPProblem("about:blank", "Forbidden", http.StatusForbidden, "Balance is 30")
	many := factory.NewHttpProblems(*one, *one)
	member := map[string]any{
		"type": "about:blank", "title": "Forbidden", "status": 403.0,
		"detail": "Balance is 30", "instance": "",
	}

	tests := []struct {
		name       string
		response   func() (*http.Response, error)
		wantStatus int
		want       any
	}{
		{name: "one problem", response: one.ToHTTPResponse, wantStatus: http.StatusForbidden, want: member},
		{name: "several problems", response: many.ToHTTPResponse, wantStatus: http.StatusMultiStatus, want: []any{member, member}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := tt.response()
			if err != nil {
				t.Fatalf("ToHTTPResponse() error = %v", err)
			}
			defer func() { _ = resp.Body.Close() }() // reading is what can fail
			if resp.StatusCode != tt.wantStatus {
				t.Errorf("ToHTTPResponse() status = %d, want %d", resp.StatusCode, tt.wantStatus)
			}
			var got any
			if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
				t.Fatalf("decoding body: %v", err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("ToHTTPResponse() body mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

const (
	traceId = "trace-id"
)
