package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/spf13/cobra"
)

func newBillingCommands(baseURL, profile func() string, jsonEnabled func() bool) []*cobra.Command {
	orders := &cobra.Command{Use: "orders", Short: "View customer orders"}
	subscriptions := &cobra.Command{Use: "subscriptions", Short: "View and cancel customer subscriptions"}
	for _, resource := range []*cobra.Command{orders, subscriptions} {
		resource.AddCommand(newBillingCommand(resource.Name(), "list", baseURL, profile, jsonEnabled))
		resource.AddCommand(newBillingCommand(resource.Name(), "show", baseURL, profile, jsonEnabled))
	}
	subscriptions.AddCommand(newBillingCommand("subscriptions", "cancel", baseURL, profile, jsonEnabled))
	return []*cobra.Command{orders, subscriptions}
}

func newBillingCommand(resource, action string, baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	var id int64
	var yes bool
	cmd := &cobra.Command{Use: action, SilenceUsage: true, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		method, path := http.MethodGet, "/"+resource
		if action != "list" {
			if id <= 0 {
				return fmt.Errorf("provide a positive --id")
			}
			path += fmt.Sprintf("/%d", id)
		}
		if action == "cancel" {
			if !yes {
				fmt.Fprintf(cmd.ErrOrStderr(), "Cancel subscription %d with the payment provider? This cannot be undone. [y/N] ", id)
				input := bufio.NewScanner(cmd.InOrStdin())
				if !input.Scan() {
					return fmt.Errorf("confirmation required to cancel subscription")
				}
				answer := strings.ToLower(strings.TrimSpace(input.Text()))
				if answer != "y" && answer != "yes" {
					return fmt.Errorf("cancellation aborted")
				}
			}
			method = http.MethodPatch
			path += "/cancel"
		}
		data, err := callAPI(cmd, baseURL(), profile(), method, path, resource+" "+action, nil)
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
	if action != "list" {
		cmd.Flags().Int64Var(&id, "id", 0, "Resource ID")
	}
	if action == "cancel" {
		cmd.Flags().BoolVar(&yes, "yes", false, "Skip cancellation confirmation")
	}
	return cmd
}
