package cli

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPricesUpdateByUUID(t *testing.T) {
	t.Setenv("FUNNEL_ACCESS_TOKEN", "test-token")
	const uuid = "12345678-abcd-4000-8000-123456789abc"
	const body = `{"uuid":"` + uuid + `","name":"更新価格"}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/prices/"+uuid {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()
	root := NewRootCommand()
	root.SetArgs([]string{"--base-url", server.URL, "prices", "update", "--uuid", uuid, "--name", "更新価格", "--json"})
	var output bytes.Buffer
	root.SetOut(&output)
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(output.String()); got != body {
		t.Errorf("unexpected output: %s", got)
	}
}

func TestPricesUpdateRejectsNumericID(t *testing.T) {
	root := NewRootCommand()
	root.SetArgs([]string{"prices", "update", "--uuid", "34", "--name", "更新価格"})
	if err := root.Execute(); err == nil || !strings.Contains(err.Error(), "valid --uuid") {
		t.Fatalf("unexpected error: %v", err)
	}
}
