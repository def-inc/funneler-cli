package cli

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/spf13/cobra"
)

func newEmailCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	cmd := newSiteGetUpdateCommand("emails", "/tenant_emails", baseURL, profile, jsonEnabled)
	var id int64
	reconfirm := &cobra.Command{Use: "reconfirm", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if id <= 0 {
			return fmt.Errorf("provide a positive --id")
		}
		return runSiteRequest(cmd, http.MethodPost, "/tenant_emails/"+strconv.FormatInt(id, 10)+"/reconfirm", baseURL(), profile(), jsonEnabled(), nil)
	}}
	reconfirm.Flags().Int64Var(&id, "id", 0, "Email ID")
	cmd.AddCommand(reconfirm)
	return cmd
}

func newSendingDomainsCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	cmd := newSiteGetUpdateCommand("sending-domains", "/sending_domains", baseURL, profile, jsonEnabled)
	var id int64
	verify := &cobra.Command{Use: "verify", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if id <= 0 {
			return fmt.Errorf("provide a positive --id")
		}
		return runSiteRequest(cmd, http.MethodPost, fmt.Sprintf("/sending_domains/%d/verify", id), baseURL(), profile(), jsonEnabled(), nil)
	}}
	verify.Flags().Int64Var(&id, "id", 0, "Sending domain ID")
	cmd.AddCommand(verify)
	return cmd
}
