package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFunnelsCreate(t *testing.T) {
	t.Setenv("FUNNEL_ACCESS_TOKEN", "test-token")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/funnels" || r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var request struct {
			Funnel struct {
				Name       string `json:"name"`
				CategoryID int64  `json:"funnel_step_type_category_id"`
			} `json:"funnel"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode request: %v", err)
		}
		if request.Funnel.Name != "Lead magnet" || request.Funnel.CategoryID != 2 {
			t.Errorf("unexpected payload: %+v", request)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":42,"name":"Lead magnet"}`))
	}))
	defer server.Close()

	root := NewRootCommand()
	root.SetArgs([]string{"--base-url", server.URL, "--json", "funnels", "create", "--name", "Lead magnet", "--category-id", "2"})
	var output bytes.Buffer
	root.SetOut(&output)
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(output.String()); got != `{"id":42,"name":"Lead magnet"}` {
		t.Errorf("unexpected output: %s", got)
	}
}
