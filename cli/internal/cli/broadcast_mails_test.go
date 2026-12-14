package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBroadcastMailCreate(t *testing.T) {
	t.Setenv("FUNNEL_ACCESS_TOKEN", "test-token")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/broadcast_mails" || r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if payload["subject"] != "今週のニュース" || payload["content"] != "# 本文" ||
			payload["tenant_email_id"] != float64(2) || payload["scheduled_at"] != "2026-12-20T10:00:00+09:00" {
			t.Errorf("unexpected payload: %+v", payload)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":12,"subject":"今週のニュース","status":"draft"}`))
	}))
	defer server.Close()

	root := NewRootCommand()
	root.SetArgs([]string{"--base-url", server.URL, "broadcast-mails", "create", "--subject", "今週のニュース", "--content", "# 本文", "--from-email-id", "2", "--scheduled-at", "2026-12-20T10:00:00+09:00"})
	var output bytes.Buffer
	root.SetOut(&output)
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(output.String()); got != "Created newsletter draft 12: 今週のニュース" {
		t.Errorf("unexpected output: %s", got)
	}
}

func TestBroadcastMailCreateRequiresContent(t *testing.T) {
	root := NewRootCommand()
	root.SetArgs([]string{"broadcast-mails", "create", "--subject", "件名", "--from-email-id", "1"})
	root.SetOut(&bytes.Buffer{})
	root.SetErr(&bytes.Buffer{})
	if err := root.Execute(); err == nil {
		t.Error("expected an error without content")
	}
}
