package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

func newFunnelCreateCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	var name string
	var categoryID int64

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a funnel",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if strings.TrimSpace(name) == "" || categoryID <= 0 {
				return fmt.Errorf("provide --name and a positive --category-id")
			}
			funnel, err := createFunnel(cmd, baseURL(), profile(), map[string]any{
				"name":                         name,
				"funnel_step_type_category_id": categoryID,
			})
			if err != nil {
				return err
			}
			if jsonEnabled() {
				_, err = fmt.Fprintln(cmd.OutOrStdout(), string(funnel))
				return err
			}
			var created struct {
				ID   int64  `json:"id"`
				Name string `json:"name"`
			}
			if err := json.Unmarshal(funnel, &created); err != nil || created.ID <= 0 {
				return fmt.Errorf("funnel creation returned an invalid funnel")
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Created funnel %d: %s\n", created.ID, created.Name)
			return err
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "Funnel name")
	cmd.Flags().Int64Var(&categoryID, "category-id", 0, "Funnel step type category ID")
	return cmd
}

func createFunnel(cmd *cobra.Command, baseURL, profile string, args map[string]any) (json.RawMessage, error) {
	token, err := manager(baseURL, profile).Token(cmd.Context())
	if err != nil {
		return nil, fmt.Errorf("get Funnel credentials (run funnel auth login): %w", err)
	}
	body, err := json.Marshal(map[string]any{"funnel": args})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(cmd.Context(), http.MethodPost, baseURL+"/funnels", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	token.SetAuthHeader(req)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request funnel creation: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("create funnel: HTTP %d", res.StatusCode)
	}

	var response struct {
		ID    int64  `json:"id"`
		Name  string `json:"name"`
		Error string `json:"error,omitempty"`
	}
	if err := json.NewDecoder(res.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("decode funnel creation response: %w", err)
	}
	if response.Error != "" {
		return nil, fmt.Errorf("create funnel: %s", response.Error)
	}
	if response.ID <= 0 {
		return nil, fmt.Errorf("funnel creation returned an invalid funnel")
	}
	return json.Marshal(response)
}
