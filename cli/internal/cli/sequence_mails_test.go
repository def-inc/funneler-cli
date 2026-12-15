package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSequenceMailCreate(t *testing.T) {
	t.Setenv("FUNNEL_ACCESS_TOKEN", "test-token")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/sequences/12/sequence_mails" || r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if payload["subject"] != "登録ありがとうございます" || payload["content"] != "# 本文" ||
			payload["tenant_email_id"] != float64(1) || payload["delay_amount"] != float64(1) ||
			payload["delay_unit"] != "days" || payload["send_hours"] != float64(10) || payload["send_minutes"] != float64(0) {
			t.Errorf("unexpected payload: %+v", payload)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":21,"subject":"登録ありがとうございます","order":2}`))
	}))
	defer server.Close()

	root := NewRootCommand()
	root.SetArgs([]string{"--base-url", server.URL, "sequence-mails", "create", "--sequence-id", "12", "--subject", "登録ありがとうございます", "--content", "# 本文", "--from-email-id", "1", "--delay-amount", "1", "--delay-unit", "days", "--send-hours", "10", "--send-minutes", "0"})
	var output bytes.Buffer
	root.SetOut(&output)
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(output.String()); got != "Created sequence email 21: 登録ありがとうございます (order 2)" {
		t.Errorf("unexpected output: %s", got)
	}
}

func TestSequenceMailCreateRequiresDelay(t *testing.T) {
	root := NewRootCommand()
	root.SetArgs([]string{"sequence-mails", "create", "--sequence-id", "12", "--subject", "件名", "--content", "本文", "--from-email-id", "1", "--delay-unit", "days"})
	root.SetOut(&bytes.Buffer{})
	root.SetErr(&bytes.Buffer{})
	if err := root.Execute(); err == nil {
		t.Error("expected an error without delay amount")
	}
}
