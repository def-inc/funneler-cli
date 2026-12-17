package cli

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSchedulingCommands(t *testing.T) {
	t.Setenv("FUNNEL_ACCESS_TOKEN", "test-token")
	for _, tc := range []struct{ args, method, path, payload string }{
		{"events create", "POST", "/events", `{"name":"相談","schedule_id":3}`},
		{"events get --id 2", "GET", "/events/2", ""},
		{"events update --id 2", "PATCH", "/events/2", `{"published":false}`},
		{"events delete --id 2", "DELETE", "/events/2", ""},
		{"schedules update --id 3", "PATCH", "/schedules/3", `{"date_overrides_attributes":[{"is_available":false,"override_date":"2030-01-01"}]}`},
		{"bookings list", "GET", "/bookings", ""},
		{"bookings update --id 4", "PATCH", "/bookings/4", `{"notes":"変更"}`},
		{"bookings cancel --id 4", "PATCH", "/bookings/4/cancel", ""},
	} {
		t.Run(tc.args, func(t *testing.T) {
			const body = `{"id":2}`
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != tc.method || r.URL.Path != tc.path {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				if tc.payload != "" {
					data, err := io.ReadAll(r.Body)
					if err != nil || string(data) != tc.payload {
						t.Errorf("unexpected payload %s: %v", data, err)
					}
				}
				_, _ = io.WriteString(w, body)
			}))
			defer server.Close()
			root := NewRootCommand()
			args := append([]string{"--base-url", server.URL, "--json"}, strings.Fields(tc.args)...)
			if tc.payload != "" {
				args = append(args, "--payload", tc.payload)
			}
			root.SetArgs(args)
			var output bytes.Buffer
			root.SetOut(&output)
			if err := root.Execute(); err != nil {
				t.Fatal(err)
			}
			if strings.TrimSpace(output.String()) != body {
				t.Fatal(output.String())
			}
		})
	}
}
