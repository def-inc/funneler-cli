package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/spf13/cobra"
)

func newCampaignsCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	root := &cobra.Command{Use: "campaigns", Short: "Manage campaigns"}
	root.AddCommand(newCampaignListCommand(baseURL, profile, jsonEnabled))
	root.AddCommand(newCampaignShowCommand(baseURL, profile, jsonEnabled))
	root.AddCommand(newCampaignCreateCommand(baseURL, profile, jsonEnabled))
	root.AddCommand(newCampaignUpdateCommand(baseURL, profile, jsonEnabled))
	root.AddCommand(newCampaignDeleteCommand(baseURL, profile, jsonEnabled))
	return root
}

func newCampaignListCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	return newCampaignRequestCommand("list", http.MethodGet, "/campaigns", baseURL, profile, jsonEnabled, nil)
}

func newCampaignShowCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	var id int64
	cmd := newCampaignRequestCommand("show", http.MethodGet, "/campaigns", baseURL, profile, jsonEnabled, nil)
	cmd.Flags().Int64Var(&id, "id", 0, "Campaign ID")
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		if id <= 0 {
			return fmt.Errorf("provide a positive --id")
		}
		return runCampaignRequest(cmd, http.MethodGet, fmt.Sprintf("/campaigns/%d", id), baseURL(), profile(), jsonEnabled(), nil)
	}
	return cmd
}

func newCampaignCreateCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	var name, campaignType, fixedDeadline, expiredRedirect, barMessage string
	var days, hours, minutes int
	cmd := &cobra.Command{Use: "create", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if strings.TrimSpace(name) == "" || strings.TrimSpace(campaignType) == "" {
			return fmt.Errorf("provide --name and --campaign-type")
		}
		payload := map[string]any{"name": name, "campaign_type": campaignType, "deadline_days": days, "deadline_hours": hours, "deadline_minutes": minutes}
		if fixedDeadline != "" {
			payload["fixed_deadline_at"] = fixedDeadline
		}
		if expiredRedirect != "" {
			payload["expired_redirect_url"] = expiredRedirect
		}
		if barMessage != "" {
			payload["bar_message"] = barMessage
		}
		return runCampaignRequest(cmd, http.MethodPost, "/campaigns", baseURL(), profile(), jsonEnabled(), payload)
	}}
	cmd.Flags().StringVar(&name, "name", "", "Campaign name")
	cmd.Flags().StringVar(&campaignType, "campaign-type", "evergreen", "Campaign type: evergreen, tripwire, or product_launch")
	cmd.Flags().IntVar(&days, "deadline-days", 0, "Deadline in days")
	cmd.Flags().IntVar(&hours, "deadline-hours", 0, "Deadline in hours")
	cmd.Flags().IntVar(&minutes, "deadline-minutes", 0, "Deadline in minutes")
	cmd.Flags().StringVar(&fixedDeadline, "fixed-deadline-at", "", "Fixed deadline in ISO 8601 format")
	cmd.Flags().StringVar(&expiredRedirect, "expired-redirect-url", "", "Redirect URL after expiration")
	cmd.Flags().StringVar(&barMessage, "bar-message", "", "Campaign bar message")
	return cmd
}

func newCampaignUpdateCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	var id int64
	var name, campaignType, fixedDeadline, expiredRedirect, barMessage string
	var days, hours, minutes int
	cmd := &cobra.Command{Use: "update", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if id <= 0 {
			return fmt.Errorf("provide a positive --id")
		}
		payload := map[string]any{}
		if cmd.Flags().Changed("name") {
			payload["name"] = name
		}
		if cmd.Flags().Changed("campaign-type") {
			payload["campaign_type"] = campaignType
		}
		if cmd.Flags().Changed("deadline-days") {
			payload["deadline_days"] = days
		}
		if cmd.Flags().Changed("deadline-hours") {
			payload["deadline_hours"] = hours
		}
		if cmd.Flags().Changed("deadline-minutes") {
			payload["deadline_minutes"] = minutes
		}
		if cmd.Flags().Changed("fixed-deadline-at") {
			payload["fixed_deadline_at"] = fixedDeadline
		}
		if cmd.Flags().Changed("expired-redirect-url") {
			payload["expired_redirect_url"] = expiredRedirect
		}
		if cmd.Flags().Changed("bar-message") {
			payload["bar_message"] = barMessage
		}
		if len(payload) == 0 {
			return fmt.Errorf("provide at least one campaign field to update")
		}
		return runCampaignRequest(cmd, http.MethodPatch, fmt.Sprintf("/campaigns/%d", id), baseURL(), profile(), jsonEnabled(), payload)
	}}
	cmd.Flags().Int64Var(&id, "id", 0, "Campaign ID")
	cmd.Flags().StringVar(&name, "name", "", "Campaign name")
	cmd.Flags().StringVar(&campaignType, "campaign-type", "", "Campaign type")
	cmd.Flags().IntVar(&days, "deadline-days", 0, "Deadline in days")
	cmd.Flags().IntVar(&hours, "deadline-hours", 0, "Deadline in hours")
	cmd.Flags().IntVar(&minutes, "deadline-minutes", 0, "Deadline in minutes")
	cmd.Flags().StringVar(&fixedDeadline, "fixed-deadline-at", "", "Fixed deadline in ISO 8601 format")
	cmd.Flags().StringVar(&expiredRedirect, "expired-redirect-url", "", "Redirect URL after expiration")
	cmd.Flags().StringVar(&barMessage, "bar-message", "", "Campaign bar message")
	return cmd
}

func newCampaignDeleteCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	var id int64
	cmd := &cobra.Command{Use: "delete", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if id <= 0 {
			return fmt.Errorf("provide a positive --id")
		}
		return runCampaignRequest(cmd, http.MethodDelete, fmt.Sprintf("/campaigns/%d", id), baseURL(), profile(), jsonEnabled(), nil)
	}}
	cmd.Flags().Int64Var(&id, "id", 0, "Campaign ID")
	return cmd
}

func newCampaignRequestCommand(use, method, path string, baseURL, profile func() string, jsonEnabled func() bool, payload map[string]any) *cobra.Command {
	return &cobra.Command{Use: use, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		return runCampaignRequest(cmd, method, path, baseURL(), profile(), jsonEnabled(), payload)
	}}
}

func runCampaignRequest(cmd *cobra.Command, method, path, baseURL, profile string, jsonEnabled bool, payload map[string]any) error {
	data, err := callAPI(cmd, baseURL, profile, method, path, "campaign request", payload)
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
	_, err = fmt.Fprintln(cmd.OutOrStdout(), "Campaign request completed")
	return err
}
