package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

func newBroadcastMailsCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	root := &cobra.Command{
		Use:     "broadcast-mails",
		Aliases: []string{"broadcasts", "newsletter", "newsletters"},
		Short:   "Manage newsletter broadcasts",
	}
	root.AddCommand(newBroadcastMailCreateCommand(baseURL, profile, jsonEnabled))
	root.AddCommand(newSiteRequestCommand("list", http.MethodGet, "/broadcast_mails", baseURL, profile, jsonEnabled, nil))
	var id int64
	get := newSiteRequestCommand("get", http.MethodGet, "/broadcast_mails", baseURL, profile, jsonEnabled, nil)
	get.Flags().Int64Var(&id, "id", 0, "Broadcast ID")
	get.RunE = func(cmd *cobra.Command, _ []string) error {
		if id <= 0 {
			return fmt.Errorf("provide a positive --id")
		}
		return runSiteRequest(cmd, http.MethodGet, fmt.Sprintf("/broadcast_mails/%d", id), baseURL(), profile(), jsonEnabled(), nil)
	}
	root.AddCommand(get)
	remove := &cobra.Command{Use: "delete", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if id <= 0 {
			return fmt.Errorf("provide a positive --id")
		}
		return runSiteRequest(cmd, http.MethodDelete, fmt.Sprintf("/broadcast_mails/%d", id), baseURL(), profile(), jsonEnabled(), nil)
	}}
	remove.Flags().Int64Var(&id, "id", 0, "Broadcast ID")
	root.AddCommand(remove)
	send := &cobra.Command{Use: "send", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if id <= 0 {
			return fmt.Errorf("provide a positive --id")
		}
		return runSiteRequest(cmd, http.MethodPost, fmt.Sprintf("/broadcast_mails/%d/send", id), baseURL(), profile(), jsonEnabled(), nil)
	}}
	send.Flags().Int64Var(&id, "id", 0, "Broadcast ID")
	root.AddCommand(send)
	return root
}

func newBroadcastMailCreateCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	var subject, content, contentFile, scheduledAt string
	var tenantEmailID int64
	var tagIDs []string

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a newsletter draft",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if strings.TrimSpace(subject) == "" || tenantEmailID <= 0 {
				return fmt.Errorf("provide --subject and a positive --from-email-id")
			}
			if content != "" && contentFile != "" {
				return fmt.Errorf("use only one of --content or --content-file")
			}
			if contentFile != "" {
				data, err := os.ReadFile(contentFile)
				if err != nil {
					return fmt.Errorf("read content file: %w", err)
				}
				content = string(data)
			}
			if strings.TrimSpace(content) == "" {
				return fmt.Errorf("provide --content or --content-file")
			}

			payload := map[string]any{
				"subject":         subject,
				"content":         content,
				"tenant_email_id": tenantEmailID,
			}
			if scheduledAt != "" {
				payload["scheduled_at"] = scheduledAt
			}
			if len(tagIDs) > 0 {
				ids := make([]int64, 0, len(tagIDs))
				for _, raw := range tagIDs {
					id, err := strconv.ParseInt(raw, 10, 64)
					if err != nil || id <= 0 {
						return fmt.Errorf("invalid --tag-id: %s", raw)
					}
					ids = append(ids, id)
				}
				payload["tag_ids"] = ids
			}

			data, err := callAPI(cmd, baseURL(), profile(), http.MethodPost, "/broadcast_mails", "create newsletter", payload)
			if err != nil {
				return err
			}
			if jsonEnabled() {
				_, err = fmt.Fprintln(cmd.OutOrStdout(), string(data))
				return err
			}
			var created struct {
				ID      int64  `json:"id"`
				Subject string `json:"subject"`
			}
			if err := json.Unmarshal(data, &created); err != nil || created.ID <= 0 {
				return fmt.Errorf("newsletter creation returned an invalid response")
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Created newsletter draft %d: %s\n", created.ID, created.Subject)
			return err
		},
	}
	cmd.Flags().StringVar(&subject, "subject", "", "Newsletter subject")
	cmd.Flags().StringVar(&content, "content", "", "Newsletter content in Markdown")
	cmd.Flags().StringVar(&contentFile, "content-file", "", "Read newsletter Markdown content from a file")
	cmd.Flags().Int64Var(&tenantEmailID, "from-email-id", 0, "Sender tenant email ID")
	cmd.Flags().StringVar(&scheduledAt, "scheduled-at", "", "Scheduled time in ISO 8601 format")
	cmd.Flags().StringSliceVar(&tagIDs, "tag-id", nil, "Target tag ID (repeatable)")
	return cmd
}
