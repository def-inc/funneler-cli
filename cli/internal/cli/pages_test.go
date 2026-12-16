package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPagesCreate(t *testing.T) {
	t.Setenv("FUNNEL_ACCESS_TOKEN", "test-token")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/workflow_pages" || r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var request struct {
			FunnelID   int                     `json:"funnel_id"`
			Components []struct{ Type string } `json:"component_layout"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode request: %v", err)
		}
		if request.FunnelID != 123 || len(request.Components) != 1 || request.Components[0].Type != "form" {
			t.Errorf("unexpected payload: %+v", request)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":42,"published":false}`))
	}))
	defer server.Close()

	root := NewRootCommand()
	root.SetArgs([]string{"--base-url", server.URL, "--json", "pages", "create", "--funnel-id", "123", "--name", "Register", "--components", "-"})
	root.SetIn(strings.NewReader(`[{"type":"form","id":"7eb96da1-d549-4d38-9c4e-d5daeaf88afb","version":1,"config":{"label":"Register"}}]`))
	var output bytes.Buffer
	root.SetOut(&output)
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(output.String()); got != `{"id":42,"published":false}` {
		t.Errorf("unexpected output: %s", got)
	}
}

func TestPagesUpdate(t *testing.T) {
	t.Setenv("FUNNEL_ACCESS_TOKEN", "test-token")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/workflow_pages/42" || r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var request struct {
			Components []struct{ Type string } `json:"component_layout"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode request: %v", err)
		}
		if len(request.Components) != 1 || request.Components[0].Type != "heading" {
			t.Errorf("unexpected payload: %+v", request)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":42,"component_layout":[{"type":"heading"}]}`))
	}))
	defer server.Close()

	root := NewRootCommand()
	root.SetArgs([]string{"--base-url", server.URL, "pages", "update", "--page-id", "42", "--components", "-"})
	root.SetIn(strings.NewReader(`[{"type":"heading","id":"7eb96da1-d549-4d38-9c4e-d5daeaf88afb","version":1,"config":{"text":"Hello"}}]`))
	var output bytes.Buffer
	root.SetOut(&output)
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(output.String()); got != "Updated draft page 42: 1 components" {
		t.Errorf("unexpected output: %s", got)
	}
}

func TestPagesUpdateReportsAPIErrors(t *testing.T) {
	t.Setenv("FUNNEL_ACCESS_TOKEN", "test-token")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"errors":["invalid layout"]}`))
	}))
	defer server.Close()

	root := NewRootCommand()
	root.SetArgs([]string{"--base-url", server.URL, "pages", "update", "--page-id", "42", "--components", "-"})
	root.SetIn(strings.NewReader(`[]`))
	root.SetOut(&bytes.Buffer{})
	root.SetErr(&bytes.Buffer{})
	err := root.Execute()
	if err == nil || err.Error() != "update page: invalid layout" {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestPagesUpdateRequiresComponents(t *testing.T) {
	root := NewRootCommand()
	root.SetArgs([]string{"pages", "update", "--page-id", "42"})
	root.SetOut(&bytes.Buffer{})
	root.SetErr(&bytes.Buffer{})
	if err := root.Execute(); err == nil {
		t.Error("expected an error without --components")
	}
}
