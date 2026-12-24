package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestActionsCreate(t *testing.T) {
	t.Setenv("FUNNEL_ACCESS_TOKEN", "test-token")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/workflow_page_triggers/7/actions" || r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var request struct {
			Automation map[string]any `json:"automation"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode request: %v", err)
		}
		args := request.Automation
		if len(args) != 2 || args["action_type"] != "add_tag" || args["resource_id"] != float64(3) {
			t.Errorf("unexpected payload: %+v", request)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":9,"name":"タグ追加","action_type":"add_tag"}`))
	}))
	defer server.Close()

	root := NewRootCommand()
	root.SetArgs([]string{"--base-url", server.URL, "actions", "create", "--trigger-id", "7", "--type", "add_tag", "--resource-id", "3"})
	var output bytes.Buffer
	root.SetOut(&output)
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(output.String()); got != "Created action 9: タグ追加 (add_tag)" {
		t.Errorf("unexpected output: %s", got)
	}
}

func TestActionsCreateSendsMailFields(t *testing.T) {
	t.Setenv("FUNNEL_ACCESS_TOKEN", "test-token")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Automation map[string]any `json:"automation"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode request: %v", err)
		}
		args := request.Automation
		if len(args) != 4 || args["action_type"] != "send_mail_to_user" || args["subject"] != "Welcome" ||
			args["tenant_email_id"] != float64(1) || args["email_content"] != "<p>Hi</p>" {
			t.Errorf("unexpected payload: %+v", request)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":10,"action_type":"send_mail_to_user"}`))
	}))
	defer server.Close()

	root := NewRootCommand()
	root.SetArgs([]string{"--base-url", server.URL, "--json", "actions", "create", "--trigger-id", "7", "--type", "send_mail_to_user",
		"--subject", "Welcome", "--from-email-id", "1", "--body", "<p>Hi</p>"})
	var output bytes.Buffer
	root.SetOut(&output)
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(output.String()); got != `{"id":10,"action_type":"send_mail_to_user"}` {
		t.Errorf("unexpected output: %s", got)
	}
}

func TestActionsCreateReportsAPIErrors(t *testing.T) {
	t.Setenv("FUNNEL_ACCESS_TOKEN", "test-token")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"error":"resource is invalid"}`))
	}))
	defer server.Close()

	root := NewRootCommand()
	root.SetArgs([]string{"--base-url", server.URL, "actions", "create", "--trigger-id", "7", "--type", "add_tag"})
	root.SetOut(&bytes.Buffer{})
	root.SetErr(&bytes.Buffer{})
	err := root.Execute()
	if err == nil || err.Error() != "create action: resource is invalid" {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestActionsCreateRequiresTriggerAndType(t *testing.T) {
	root := NewRootCommand()
	root.SetArgs([]string{"actions", "create", "--trigger-id", "7"})
	root.SetOut(&bytes.Buffer{})
	root.SetErr(&bytes.Buffer{})
	if err := root.Execute(); err == nil {
		t.Error("expected an error without --type")
	}
}
