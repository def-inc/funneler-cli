package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// callAPI sends payload as JSON to a Funnel REST API endpoint and returns the
// response body. action names the operation in error messages, such as
// "create page".
func callAPI(cmd *cobra.Command, baseURL, profile, method, path, action string, payload map[string]any) (json.RawMessage, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return sendAPI(cmd, baseURL, profile, method, path, action, bytes.NewReader(body), "application/json", int64(len(body)), 30*time.Second)
}

func sendAPI(cmd *cobra.Command, baseURL, profile, method, path, action string, body io.Reader, contentType string, size int64, timeout time.Duration) (json.RawMessage, error) {
	ctx := cmd.Context()
	token, err := manager(baseURL, profile).Token(ctx)
	if err != nil {
		return nil, fmt.Errorf("get Funnel credentials (run funnel auth login): %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, method, baseURL+path, body)
	if err != nil {
		return nil, err
	}
	token.SetAuthHeader(req)
	req.ContentLength = size
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Accept", "application/json")

	client := &http.Client{
		Timeout: timeout,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", action, err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("%s: read response: %w", action, err)
	}
	if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusCreated {
		// Endpoints report failures as {"error": "..."} or {"errors": ["..."]}.
		var failure struct {
			Error  string   `json:"error"`
			Errors []string `json:"errors"`
		}
		if json.Unmarshal(data, &failure) == nil {
			if failure.Error != "" {
				return nil, fmt.Errorf("%s: %s", action, failure.Error)
			}
			if len(failure.Errors) > 0 {
				return nil, fmt.Errorf("%s: %s", action, strings.Join(failure.Errors, ", "))
			}
		}
		return nil, fmt.Errorf("%s: HTTP %d", action, res.StatusCode)
	}
	return bytes.TrimSpace(data), nil
}
