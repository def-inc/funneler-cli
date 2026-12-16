package cli

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/spf13/cobra"
)

func newTriggerCreateCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	var pageID int64
	var triggerType, componentID, name string

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Add a trigger to a funnel page",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if pageID <= 0 {
				return fmt.Errorf("provide a positive --page-id")
			}
			path := fmt.Sprintf("/workflow_pages/%d/triggers", pageID)
			args := map[string]any{"trigger_type": triggerType}
			if componentID != "" {
				args["component_id"] = componentID
			}
			if name != "" {
				args["name"] = name
			}
			trigger, err := callAPI(cmd, baseURL(), profile(), http.MethodPost, path, "create trigger", map[string]any{"trigger": args})
			if err != nil {
				return err
			}
			if jsonEnabled() {
				_, err = fmt.Fprintln(cmd.OutOrStdout(), string(trigger))
				return err
			}
			var created struct {
				ID   int64  `json:"id"`
				Name string `json:"name"`
				Type string `json:"trigger_type"`
			}
			if err := json.Unmarshal(trigger, &created); err != nil || created.ID <= 0 {
				return fmt.Errorf("trigger creation returned an invalid trigger")
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Created trigger %d: %s (%s)\n", created.ID, created.Name, created.Type)
			return err
		},
	}
	cmd.Flags().Int64Var(&pageID, "page-id", 0, "Page ID (id from pages create)")
	cmd.Flags().StringVar(&triggerType, "type", "form_submit", "Trigger type: form_submit, purchase, or event_booking_completed")
	cmd.Flags().StringVar(&componentID, "component-id", "", "Target component ID (all forms on the page if omitted for form_submit)")
	cmd.Flags().StringVar(&name, "name", "", "Trigger name (named after the type if omitted)")
	return cmd
}
