package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTriggersCreate(t *testing.T) {
	t.Setenv("FUNNEL_ACCESS_TOKEN", "test-token")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/workflow_pages/42/triggers" || r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var request struct {
			Trigger map[string]any `json:"trigger"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode request: %v", err)
		}
		args := request.Trigger
		if len(args) != 2 || args["trigger_type"] != "form_submit" || args["component_id"] != "form-1" {
			t.Errorf("unexpected payload: %+v", request)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":7,"name":"フォーム送信","trigger_type":"form_submit"}`))
	}))
	defer server.Close()

	root := NewRootCommand()
	root.SetArgs([]string{"--base-url", server.URL, "triggers", "create", "--page-id", "42", "--component-id", "form-1"})
	var output bytes.Buffer
	root.SetOut(&output)
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(output.String()); got != "Created trigger 7: フォーム送信 (form_submit)" {
		t.Errorf("unexpected output: %s", got)
	}
}

func TestTriggersCreateReportsAPIErrors(t *testing.T) {
	t.Setenv("FUNNEL_ACCESS_TOKEN", "test-token")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"error":"duplicate trigger"}`))
	}))
	defer server.Close()

	root := NewRootCommand()
	root.SetArgs([]string{"--base-url", server.URL, "triggers", "create", "--page-id", "42", "--type", "purchase"})
	root.SetOut(&bytes.Buffer{})
	root.SetErr(&bytes.Buffer{})
	err := root.Execute()
	if err == nil || err.Error() != "create trigger: duplicate trigger" {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestTriggersCreateRequiresPageID(t *testing.T) {
	root := NewRootCommand()
	root.SetArgs([]string{"triggers", "create"})
	root.SetOut(&bytes.Buffer{})
	root.SetErr(&bytes.Buffer{})
	if err := root.Execute(); err == nil {
		t.Error("expected an error without --page-id")
	}
}
