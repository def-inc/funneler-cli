package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPKCEChallenge(t *testing.T) {
	got := pkceChallenge("dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk")
	want := "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"
	if got != want {
		t.Fatalf("pkceChallenge() = %q, want %q", got, want)
	}
}

func TestRegisterClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost || request.URL.Path != "/oauth/register" {
			t.Errorf("request = %s %s", request.Method, request.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["token_endpoint_auth_method"] != "none" {
			t.Errorf("token endpoint auth method = %v", body["token_endpoint_auth_method"])
		}
		response.Header().Set("Content-Type", "application/json")
		_, _ = response.Write([]byte(`{"client_id":"test-client"}`))
	}))
	defer server.Close()

	manager := NewManager(Options{BaseURL: server.URL})
	clientID, err := manager.registerClient(context.Background(), "http://127.0.0.1:12345/callback")
	if err != nil {
		t.Fatal(err)
	}
	if clientID != "test-client" {
		t.Fatalf("client ID = %q, want test-client", clientID)
	}
}
