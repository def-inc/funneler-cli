package cli

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBillingCommands(t *testing.T) {
	t.Setenv("FUNNEL_ACCESS_TOKEN", "test-token")
	for _, tc := range []struct{ args, input, request, body string }{
		{"orders list", "", "GET /orders", "[]"},
		{"orders show --id 42", "", "GET /orders/42", `{"id":42}`},
		{"subscriptions list", "", "GET /subscriptions", "[]"},
		{"subscriptions show --id 7", "", "GET /subscriptions/7", `{"id":7}`},
		{"subscriptions cancel --id 7", "yes\n", "PATCH /subscriptions/7/cancel", `{"status":"canceled"}`},
		{"subscriptions cancel --id 7 --yes", "", "PATCH /subscriptions/7/cancel", `{"status":"canceled"}`},
		{"subscriptions cancel --id 7", "n\n", "", ""},
		{"subscriptions cancel --id 7", "", "", ""},
		{"subscriptions cancel --id 0 --yes", "", "", ""},
	} {
		t.Run(tc.args, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if got := r.Method + " " + r.URL.Path; got != tc.request {
					t.Errorf("unexpected request %s", got)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()
			root := NewRootCommand()
			root.SetArgs(append([]string{"--base-url", server.URL, "--json"}, strings.Fields(tc.args)...))
			var output, stderr bytes.Buffer
			root.SetOut(&output)
			root.SetErr(&stderr)
			root.SetIn(strings.NewReader(tc.input))
			err := root.Execute()
			if (err != nil) != (tc.request == "") {
				t.Fatalf("unexpected result: %v", err)
			}
			if strings.TrimSpace(output.String()) != tc.body {
				t.Errorf("unexpected stdout: %s", output.String())
			}
			if prompted := strings.Contains(stderr.String(), "[y/N]"); prompted != (tc.args == "subscriptions cancel --id 7") {
				t.Errorf("unexpected prompt: %s", stderr.String())
			}
		})
	}
}
