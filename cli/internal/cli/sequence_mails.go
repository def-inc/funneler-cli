package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

func newSequenceMailsCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	root := &cobra.Command{
		Use:     "sequence-mails",
		Aliases: []string{"step-mail", "step-mails"},
		Short:   "Manage sequence emails",
	}
	root.AddCommand(newSequenceMailCreateCommand(baseURL, profile, jsonEnabled))
	var sequenceID int64
	list := &cobra.Command{Use: "list", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if sequenceID <= 0 {
			return fmt.Errorf("provide a positive --sequence-id")
		}
		return runSiteRequest(cmd, http.MethodGet, fmt.Sprintf("/sequences/%d/sequence_mails", sequenceID), baseURL(), profile(), jsonEnabled(), nil)
	}}
	list.Flags().Int64Var(&sequenceID, "sequence-id", 0, "Sequence ID")
	root.AddCommand(list)
	var id int64
	for _, method := range []struct{ name, verb string }{{"update", http.MethodPatch}, {"delete", http.MethodDelete}} {
		command := method
		item := &cobra.Command{Use: command.name, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
			if id <= 0 {
				return fmt.Errorf("provide a positive --id")
			}
			return runSiteRequest(cmd, command.verb, fmt.Sprintf("/sequence_mails/%d", id), baseURL(), profile(), jsonEnabled(), map[string]any{})
		}}
		item.Flags().Int64Var(&id, "id", 0, "Sequence email ID")
		root.AddCommand(item)
	}
	return root
}

func newSequenceMailCreateCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	var sequenceID, tenantEmailID, delayAmount, sendHours, sendMinutes int64
	var subject, content, contentFile, delayUnit, status string

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a sequence email",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if sequenceID <= 0 || tenantEmailID <= 0 || strings.TrimSpace(subject) == "" {
				return fmt.Errorf("provide positive --sequence-id and --from-email-id, and --subject")
			}
			if !cmd.Flags().Changed("delay-amount") || delayAmount < 0 {
				return fmt.Errorf("provide a non-negative --delay-amount")
			}
			if delayUnit != "minutes" && delayUnit != "hours" && delayUnit != "days" {
				return fmt.Errorf("--delay-unit must be minutes, hours, or days")
			}
			if status != "draft" && status != "ready" {
				return fmt.Errorf("--status must be draft or ready")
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
			if (cmd.Flags().Changed("send-hours") || cmd.Flags().Changed("send-minutes")) &&
				(!cmd.Flags().Changed("send-hours") || !cmd.Flags().Changed("send-minutes")) {
				return fmt.Errorf("provide both --send-hours and --send-minutes")
			}
			if sendHours < 0 || sendHours > 23 || sendMinutes < 0 || sendMinutes > 59 {
				return fmt.Errorf("send time must be between 00:00 and 23:59")
			}

			payload := map[string]any{
				"subject":         subject,
				"content":         content,
				"tenant_email_id": tenantEmailID,
				"delay_amount":    delayAmount,
				"delay_unit":      delayUnit,
				"status":          status,
			}
			if cmd.Flags().Changed("send-hours") {
				payload["send_hours"] = sendHours
				payload["send_minutes"] = sendMinutes
			}

			path := fmt.Sprintf("/sequences/%d/sequence_mails", sequenceID)
			data, err := callAPI(cmd, baseURL(), profile(), http.MethodPost, path, "create sequence email", payload)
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
				Order   int64  `json:"order"`
			}
			if err := json.Unmarshal(data, &created); err != nil || created.ID <= 0 {
				return fmt.Errorf("sequence email creation returned an invalid response")
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Created sequence email %d: %s (order %d)\n", created.ID, created.Subject, created.Order)
			return err
		},
	}
	cmd.Flags().Int64Var(&sequenceID, "sequence-id", 0, "Sequence ID")
	cmd.Flags().StringVar(&subject, "subject", "", "Email subject")
	cmd.Flags().StringVar(&content, "content", "", "Email content in Markdown")
	cmd.Flags().StringVar(&contentFile, "content-file", "", "Read email Markdown content from a file")
	cmd.Flags().Int64Var(&tenantEmailID, "from-email-id", 0, "Sender tenant email ID")
	cmd.Flags().Int64Var(&delayAmount, "delay-amount", 0, "Delay amount (0 or greater)")
	cmd.Flags().StringVar(&delayUnit, "delay-unit", "", "Delay unit: minutes, hours, or days")
	cmd.Flags().Int64Var(&sendHours, "send-hours", 0, "Send hour for day delays (0-23)")
	cmd.Flags().Int64Var(&sendMinutes, "send-minutes", 0, "Send minute for day delays (0-59)")
	cmd.Flags().StringVar(&status, "status", "draft", "Status: draft or ready")
	return cmd
}
