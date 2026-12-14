package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

const (
	callbackTimeout = 5 * time.Minute
	clientName      = "Funnel CLI"
)

type Options struct {
	BaseURL string
	Profile string
}

type Manager struct {
	baseURL string
	profile string
	store   *Store
	client  *http.Client
}

type registrationResponse struct {
	ClientID string `json:"client_id"`
}

type callbackResult struct {
	code  string
	state string
	err   error
}

func NewManager(options Options) *Manager {
	profile := options.Profile
	if profile == "" {
		profile = "default"
	}
	store, err := NewStore(profile)
	if err != nil {
		store = &Store{}
	}
	return &Manager{
		baseURL: strings.TrimRight(options.BaseURL, "/"),
		profile: profile,
		store:   store,
		client:  &http.Client{Timeout: 30 * time.Second},
	}
}

func (m *Manager) Login(ctx context.Context, out io.Writer) error {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("start OAuth callback server: %w", err)
	}
	defer listener.Close()

	redirectURL := "http://" + listener.Addr().String() + "/callback"
	clientID, err := m.registerClient(ctx, redirectURL)
	if err != nil {
		return err
	}

	verifier, err := randomString(32)
	if err != nil {
		return fmt.Errorf("generate PKCE verifier: %w", err)
	}
	state, err := randomString(32)
	if err != nil {
		return fmt.Errorf("generate OAuth state: %w", err)
	}
	config := &oauth2.Config{
		ClientID:    clientID,
		Endpoint:    oauth2.Endpoint{AuthURL: m.baseURL + "/oauth/authorize", TokenURL: m.baseURL + "/oauth/token"},
		RedirectURL: redirectURL,
		Scopes:      []string{"read", "write"},
	}
	authURL := config.AuthCodeURL(
		state,
		oauth2.AccessTypeOffline,
		oauth2.SetAuthURLParam("code_challenge", pkceChallenge(verifier)),
		oauth2.SetAuthURLParam("code_challenge_method", "S256"),
	)

	resultCh := make(chan callbackResult, 1)
	server := &http.Server{Handler: http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/callback" {
			http.NotFound(response, request)
			return
		}
		response.Header().Set("Content-Type", "text/html; charset=utf-8")
		if oauthError := request.URL.Query().Get("error"); oauthError != "" {
			resultCh <- callbackResult{err: errors.New(oauthError)}
			fmt.Fprint(response, callbackPage(false))
			return
		}
		resultCh <- callbackResult{code: request.URL.Query().Get("code"), state: request.URL.Query().Get("state")}
		fmt.Fprint(response, callbackPage(true))
	})}
	go func() { _ = server.Serve(listener) }()
	defer server.Shutdown(context.Background())

	fmt.Fprintln(out, "Open this URL in your browser if needed:")
	fmt.Fprintln(out, authURL)
	fmt.Fprintln(out, "Opening your browser to sign in to Funnel...")
	if err := openBrowser(authURL); err != nil {
		fmt.Fprintf(out, "Could not open a browser automatically: %v\n", err)
	}

	callbackCtx, cancel := context.WithTimeout(ctx, callbackTimeout)
	defer cancel()
	var result callbackResult
	select {
	case result = <-resultCh:
	case <-callbackCtx.Done():
		return fmt.Errorf("waiting for OAuth callback: %w", callbackCtx.Err())
	}
	if result.err != nil {
		return fmt.Errorf("OAuth authorization failed: %w", result.err)
	}
	if result.code == "" || result.state != state {
		return errors.New("invalid OAuth callback")
	}

	token, err := config.Exchange(ctx, result.code, oauth2.SetAuthURLParam("code_verifier", verifier))
	if err != nil {
		return fmt.Errorf("exchange OAuth authorization code: %w", err)
	}
	if token.RefreshToken == "" {
		return errors.New("OAuth provider did not return a refresh token")
	}
	if err := m.store.Save(&Credentials{ClientID: clientID, Token: *token}); err != nil {
		return err
	}
	fmt.Fprintln(out, "Logged in to Funnel.")
	return nil
}

func (m *Manager) Status(ctx context.Context) (string, error) {
	if accessToken := os.Getenv("FUNNEL_ACCESS_TOKEN"); accessToken != "" {
		return fmt.Sprintf("Logged in to Funnel via FUNNEL_ACCESS_TOKEN (profile: %s, %s)", m.profile, m.baseURL), nil
	}
	credentials, err := m.store.Load()
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "Not logged in to Funnel", nil
		}
		return "", err
	}
	token, err := m.refreshIfNeeded(ctx, credentials)
	if err != nil {
		return "", err
	}
	if !token.Valid() {
		return "Not logged in to Funnel", nil
	}
	if token.Expiry.IsZero() {
		return fmt.Sprintf("Logged in to Funnel (profile: %s, %s; expiry unknown)", m.profile, m.baseURL), nil
	}
	return fmt.Sprintf("Logged in to Funnel (profile: %s, %s; expires %s)", m.profile, m.baseURL, token.Expiry.Format(time.RFC3339)), nil
}

func (m *Manager) Logout() error {
	return m.store.Delete()
}

func (m *Manager) Token(ctx context.Context) (*oauth2.Token, error) {
	if accessToken := os.Getenv("FUNNEL_ACCESS_TOKEN"); accessToken != "" {
		return &oauth2.Token{AccessToken: accessToken, TokenType: "Bearer"}, nil
	}
	credentials, err := m.store.Load()
	if err != nil {
		return nil, err
	}
	return m.refreshIfNeeded(ctx, credentials)
}

func (m *Manager) refreshIfNeeded(ctx context.Context, credentials *Credentials) (*oauth2.Token, error) {
	if credentials.Token.Valid() {
		return &credentials.Token, nil
	}
	if credentials.Token.RefreshToken == "" {
		return nil, errors.New("Funnel login has expired; run `funnel auth login`")
	}
	config := &oauth2.Config{
		ClientID: credentials.ClientID,
		Endpoint: oauth2.Endpoint{TokenURL: m.baseURL + "/oauth/token"},
	}
	token, err := config.TokenSource(ctx, &credentials.Token).Token()
	if err != nil {
		return nil, fmt.Errorf("refresh Funnel login: %w", err)
	}
	if token.RefreshToken == "" {
		token.RefreshToken = credentials.Token.RefreshToken
	}
	credentials.Token = *token
	if err := m.store.Save(credentials); err != nil {
		return nil, err
	}
	return token, nil
}

func (m *Manager) registerClient(ctx context.Context, redirectURL string) (string, error) {
	body, err := json.Marshal(map[string]any{
		"client_name":                clientName,
		"redirect_uris":              []string{redirectURL},
		"grant_types":                []string{"authorization_code"},
		"response_types":             []string{"code"},
		"token_endpoint_auth_method": "none",
	})
	if err != nil {
		return "", fmt.Errorf("encode OAuth client registration: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, m.baseURL+"/oauth/register", strings.NewReader(string(body)))
	if err != nil {
		return "", fmt.Errorf("create OAuth client registration request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := m.client.Do(request)
	if err != nil {
		return "", fmt.Errorf("register OAuth client: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return "", fmt.Errorf("register OAuth client: server returned %s", response.Status)
	}
	var registration registrationResponse
	if err := json.NewDecoder(response.Body).Decode(&registration); err != nil {
		return "", fmt.Errorf("decode OAuth client registration: %w", err)
	}
	if registration.ClientID == "" {
		return "", errors.New("OAuth client registration returned no client ID")
	}
	return registration.ClientID, nil
}

func randomString(size int) (string, error) {
	bytes := make([]byte, size)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(bytes), nil
}

func pkceChallenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func callbackPage(completed bool) string {
	if completed {
		return `<!doctype html>
<html lang="ja">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Funnel ログイン完了</title>
  <style>
    :root { color-scheme: light; font-family: system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif; }
    body { margin: 0; min-height: 100vh; display: grid; place-items: center; background: #f4f7fb; color: #172033; }
    main { width: min(90vw, 440px); box-sizing: border-box; padding: 40px 32px; text-align: center; background: #fff; border: 1px solid #e4eaf2; border-radius: 20px; box-shadow: 0 16px 40px rgb(25 45 80 / 10%); }
    .icon { width: 56px; height: 56px; margin: 0 auto 20px; display: grid; place-items: center; border-radius: 50%; background: #e8f7ee; color: #168548; font-size: 30px; }
    h1 { margin: 0 0 12px; font-size: 24px; }
    p { margin: 0; color: #5b667a; line-height: 1.7; }
  </style>
</head>
<body><main>
  <div class="icon" aria-hidden="true">✓</div>
  <h1>Funnel にログインしました</h1>
  <p>認証が完了しました。この画面を閉じて、Funnel CLI に戻ってください。</p>
</main></body>
</html>`
	}

	return `<!doctype html>
<html lang="ja">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Funnel ログインエラー</title>
  <style>
    :root { color-scheme: light; font-family: system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif; }
    body { margin: 0; min-height: 100vh; display: grid; place-items: center; background: #fff7f5; color: #2b1b1a; }
    main { width: min(90vw, 440px); box-sizing: border-box; padding: 40px 32px; text-align: center; background: #fff; border: 1px solid #f2d7d2; border-radius: 20px; box-shadow: 0 16px 40px rgb(100 35 25 / 10%); }
    .icon { width: 56px; height: 56px; margin: 0 auto 20px; display: grid; place-items: center; border-radius: 50%; background: #ffebe8; color: #c0392b; font-size: 30px; }
    h1 { margin: 0 0 12px; font-size: 24px; }
    p { margin: 0; color: #765b57; line-height: 1.7; }
  </style>
</head>
<body><main>
  <div class="icon" aria-hidden="true">!</div>
  <h1>ログインできませんでした</h1>
  <p>認証が完了しませんでした。この画面を閉じて、Funnel CLI で再度お試しください。</p>
</main></body>
</html>`
}

func openBrowser(target string) error {
	var command string
	var args []string
	switch runtime.GOOS {
	case "darwin":
		command, args = "open", []string{target}
	case "windows":
		command, args = "rundll32", []string{"url.dll,FileProtocolHandler", target}
	default:
		command, args = "xdg-open", []string{target}
	}
	return exec.Command(command, args...).Start()
}
