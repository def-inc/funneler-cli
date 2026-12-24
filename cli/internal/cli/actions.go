package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/spf13/cobra"
)

func newActionCreateCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	var triggerID, resourceID, fromEmailID int64
	var actionType, name, subject, body, recipientEmail string

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Add an action after a funnel trigger",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if triggerID <= 0 || strings.TrimSpace(actionType) == "" {
				return fmt.Errorf("provide a positive --trigger-id and --type")
			}
			args := map[string]any{"action_type": actionType}
			if resourceID > 0 {
				args["resource_id"] = resourceID
			}
			if fromEmailID > 0 {
				args["tenant_email_id"] = fromEmailID
			}
			for key, value := range map[string]string{
				"name": name, "subject": subject, "email_content": body, "recipient_email": recipientEmail,
			} {
				if value != "" {
					args[key] = value
				}
			}
			path := fmt.Sprintf("/workflow_page_triggers/%d/actions", triggerID)
			action, err := callAPI(cmd, baseURL(), profile(), http.MethodPost, path, "create action", map[string]any{"automation": args})
			if err != nil {
				return err
			}
			if jsonEnabled() {
				_, err = fmt.Fprintln(cmd.OutOrStdout(), string(action))
				return err
			}
			var created struct {
				ID   int64  `json:"id"`
				Name string `json:"name"`
				Type string `json:"action_type"`
			}
			if err := json.Unmarshal(action, &created); err != nil || created.ID <= 0 {
				return fmt.Errorf("action creation returned an invalid action")
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Created action %d: %s (%s)\n", created.ID, created.Name, created.Type)
			return err
		},
	}
	cmd.Flags().Int64Var(&triggerID, "trigger-id", 0, "Trigger ID (id from triggers create)")
	cmd.Flags().StringVar(&actionType, "type", "", "Action type, such as add_tag, register_step_mail, or send_mail_to_user")
	cmd.Flags().Int64Var(&resourceID, "resource-id", 0, "ID of the tag, sequence, product, course, campaign, or webhook endpoint the action targets")
	cmd.Flags().StringVar(&name, "name", "", "Action name (named after the type if omitted)")
	cmd.Flags().StringVar(&subject, "subject", "", "Mail subject (mail actions)")
	cmd.Flags().Int64Var(&fromEmailID, "from-email-id", 0, "Sender tenant email ID (mail actions)")
	cmd.Flags().StringVar(&body, "body", "", "Mail body, HTML allowed (mail actions)")
	cmd.Flags().StringVar(&recipientEmail, "recipient-email", "", "Recipient address (send_mail_to_specific_email)")
	return cmd
}
