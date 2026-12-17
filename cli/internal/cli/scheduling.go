package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/spf13/cobra"
)

func newSchedulingCommand(resource string, baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	root := &cobra.Command{Use: resource, Short: "Manage " + resource}
	actions := []string{"list", "get", "create", "update", "delete"}
	if resource == "bookings" {
		actions = []string{"list", "update", "cancel"}
	}
	for _, action := range actions {
		var id int64
		var raw string
		member := action != "list" && action != "create"
		write := action == "create" || action == "update"
		command := &cobra.Command{Use: action, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
			path := "/" + resource
			if member {
				if id <= 0 {
					return fmt.Errorf("provide a positive --id")
				}
				path += fmt.Sprintf("/%d", id)
			}
			method := http.MethodGet
			switch action {
			case "create":
				method = http.MethodPost
			case "update":
				method = http.MethodPatch
			case "delete":
				method = http.MethodDelete
			case "cancel":
				method = http.MethodPatch
				path += "/cancel"
			}
			var payload map[string]any
			if write {
				var err error
				payload, err = parseSitePayload(raw)
				if err != nil {
					return err
				}
			}
			data, err := callAPI(cmd, baseURL(), profile(), method, path, action+" "+resource, payload)
			if err != nil {
				return err
			}
			if !jsonEnabled() {
				var pretty bytes.Buffer
				if err := json.Indent(&pretty, data, "", "  "); err != nil {
					return err
				}
				data = pretty.Bytes()
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), string(data))
			return err
		}}
		if member {
			command.Flags().Int64Var(&id, "id", 0, "Resource ID")
		}
		if write {
			command.Flags().StringVar(&raw, "payload", "", "Request JSON object")
		}
		root.AddCommand(command)
	}
	return root
}
