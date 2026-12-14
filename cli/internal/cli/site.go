package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

func newSiteCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	root := &cobra.Command{Use: "site", Aliases: []string{"settings"}, Short: "Manage site settings"}
	for _, law := range []struct{ name, path string }{
		{"privacy-policy", "/privacy_policy"}, {"terms-of-service", "/terms_of_service"}, {"company-law", "/company_law"},
		{"specified-commercial-transaction", "/specified_commercial_transaction"},
	} {
		root.AddCommand(newSiteResourceCommand(law.name, law.path, baseURL, profile, jsonEnabled))
	}
	root.AddCommand(newSiteGetUpdateCommand("domains", "/tenant_domains", baseURL, profile, jsonEnabled))
	root.AddCommand(newSiteGetUpdateCommand("redirects", "/redirects", baseURL, profile, jsonEnabled))
	root.AddCommand(newSiteGetUpdateCommand("inquiries", "/inquiries", baseURL, profile, jsonEnabled))
	return root
}

func newSiteResourceCommand(name, path string, baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	cmd := &cobra.Command{Use: name, Short: "Manage " + strings.ReplaceAll(name, "-", " ")}
	cmd.AddCommand(newSiteRequestCommand("get", http.MethodGet, path, baseURL, profile, jsonEnabled, nil))
	var content string
	update := &cobra.Command{Use: "update", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if content == "" {
			return fmt.Errorf("provide --content")
		}
		return runSiteRequest(cmd, http.MethodPatch, path, baseURL(), profile(), jsonEnabled(), map[string]any{"content": content})
	}}
	update.Flags().StringVar(&content, "content", "", "Page content")
	cmd.AddCommand(update)
	return cmd
}

func newSiteGetUpdateCommand(name, path string, baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	cmd := &cobra.Command{Use: name, Short: "Manage " + name}
	cmd.AddCommand(newSiteRequestCommand("list", http.MethodGet, path, baseURL, profile, jsonEnabled, nil))
	var id int64
	get := newSiteRequestCommand("get", http.MethodGet, path, baseURL, profile, jsonEnabled, nil)
	get.Flags().Int64Var(&id, "id", 0, "Resource ID")
	get.RunE = func(cmd *cobra.Command, _ []string) error {
		if id <= 0 {
			return fmt.Errorf("provide a positive --id")
		}
		return runSiteRequest(cmd, http.MethodGet, fmt.Sprintf("%s/%d", path, id), baseURL(), profile(), jsonEnabled(), nil)
	}
	cmd.AddCommand(get)
	var createPayload string
	create := &cobra.Command{Use: "create", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		payload, err := parseSitePayload(createPayload)
		if err != nil {
			return err
		}
		return runSiteRequest(cmd, http.MethodPost, path, baseURL(), profile(), jsonEnabled(), payload)
	}}
	create.Flags().StringVar(&createPayload, "payload", "{}", "Request JSON object")
	cmd.AddCommand(create)
	var updatePayload string
	update := &cobra.Command{Use: "update", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if id <= 0 {
			return fmt.Errorf("provide a positive --id")
		}
		payload, err := parseSitePayload(updatePayload)
		if err != nil {
			return err
		}
		return runSiteRequest(cmd, http.MethodPatch, fmt.Sprintf("%s/%d", path, id), baseURL(), profile(), jsonEnabled(), payload)
	}}
	update.Flags().Int64Var(&id, "id", 0, "Resource ID")
	update.Flags().StringVar(&updatePayload, "payload", "{}", "Request JSON object")
	cmd.AddCommand(update)
	remove := &cobra.Command{Use: "delete", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if id <= 0 {
			return fmt.Errorf("provide a positive --id")
		}
		return runSiteRequest(cmd, http.MethodDelete, fmt.Sprintf("%s/%d", path, id), baseURL(), profile(), jsonEnabled(), nil)
	}}
	remove.Flags().Int64Var(&id, "id", 0, "Resource ID")
	cmd.AddCommand(remove)
	return cmd
}

func parseSitePayload(raw string) (map[string]any, error) {
	var payload map[string]any
	if err := json.Unmarshal([]byte(raw), &payload); err != nil || payload == nil {
		return nil, fmt.Errorf("payload must be a JSON object")
	}
	return payload, nil
}

func newSiteRequestCommand(name, method, path string, baseURL, profile func() string, jsonEnabled func() bool, payload map[string]any) *cobra.Command {
	return &cobra.Command{Use: name, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		return runSiteRequest(cmd, method, path, baseURL(), profile(), jsonEnabled(), payload)
	}}
}

func runSiteRequest(cmd *cobra.Command, method, path, baseURL, profile string, jsonEnabled bool, payload map[string]any) error {
	data, err := callAPI(cmd, baseURL, profile, method, path, "site settings request", payload)
	if err != nil {
		return err
	}
	if jsonEnabled {
		_, err = fmt.Fprintln(cmd.OutOrStdout(), string(data))
		return err
	}
	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	if object, ok := value.(map[string]any); ok {
		if number, ok := object["id"].(float64); ok {
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Updated site setting %s\n", strconv.FormatInt(int64(number), 10))
			return err
		}
	}
	_, err = fmt.Fprintln(cmd.OutOrStdout(), "Site settings retrieved")
	return err
}
