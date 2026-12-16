package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

func newPageCreateCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	var funnelID int64
	var name, stepType, slug, componentsFile string

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a draft funnel page",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if funnelID <= 0 || strings.TrimSpace(name) == "" || strings.TrimSpace(stepType) == "" {
				return fmt.Errorf("provide a positive --funnel-id, --name, and --step-type")
			}
			components, err := readPageComponents(cmd, componentsFile)
			if err != nil {
				return err
			}

			args := map[string]any{
				"funnel_id": funnelID, "name": name, "step_type": stepType, "component_layout": components,
			}
			if slug != "" {
				args["slug"] = slug
			}
			page, err := callAPI(cmd, baseURL(), profile(), http.MethodPost, "/workflow_pages", "create page", args)
			if err != nil {
				return err
			}
			if jsonEnabled() {
				_, err = fmt.Fprintln(cmd.OutOrStdout(), string(page))
				return err
			}
			var draft struct {
				ID   int64  `json:"id"`
				Name string `json:"name"`
				Slug string `json:"slug"`
			}
			if err := json.Unmarshal(page, &draft); err != nil || draft.ID <= 0 {
				return fmt.Errorf("page creation returned an invalid draft")
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Created draft page %d: %s (%s)\n", draft.ID, draft.Name, draft.Slug)
			return err
		},
	}
	cmd.Flags().Int64Var(&funnelID, "funnel-id", 0, "Funnel ID")
	cmd.Flags().StringVar(&name, "name", "", "Page name")
	cmd.Flags().StringVar(&stepType, "step-type", "sales_page", "Funnel step type")
	cmd.Flags().StringVar(&slug, "slug", "", "Page slug (generated if omitted)")
	cmd.Flags().StringVar(&componentsFile, "components", "", "JSON array file, or - to read from stdin")
	return cmd
}

func newPageUpdateCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	var pageID int64
	var componentsFile string

	cmd := &cobra.Command{
		Use:   "update",
		Short: "Replace the draft components of a funnel page",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if pageID <= 0 || componentsFile == "" {
				return fmt.Errorf("provide a positive --page-id and --components")
			}
			components, err := readPageComponents(cmd, componentsFile)
			if err != nil {
				return err
			}

			path := fmt.Sprintf("/workflow_pages/%d", pageID)
			page, err := callAPI(cmd, baseURL(), profile(), http.MethodPatch, path, "update page", map[string]any{
				"component_layout": components,
			})
			if err != nil {
				return err
			}
			if jsonEnabled() {
				_, err = fmt.Fprintln(cmd.OutOrStdout(), string(page))
				return err
			}
			var draft struct {
				ID         int64             `json:"id"`
				Components []json.RawMessage `json:"component_layout"`
			}
			if err := json.Unmarshal(page, &draft); err != nil || draft.ID <= 0 {
				return fmt.Errorf("page update returned an invalid draft")
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Updated draft page %d: %d components\n", draft.ID, len(draft.Components))
			return err
		},
	}
	cmd.Flags().Int64Var(&pageID, "page-id", 0, "Page ID (id from pages create)")
	cmd.Flags().StringVar(&componentsFile, "components", "", "JSON array file, or - to read from stdin")
	return cmd
}

func readPageComponents(cmd *cobra.Command, filename string) ([]json.RawMessage, error) {
	components := []json.RawMessage{}
	if filename == "" {
		return components, nil
	}

	var data []byte
	var err error
	if filename == "-" {
		data, err = io.ReadAll(cmd.InOrStdin())
	} else {
		data, err = os.ReadFile(filename)
	}
	if err != nil {
		return nil, fmt.Errorf("read page components: %w", err)
	}
	if err := json.Unmarshal(data, &components); err != nil || components == nil {
		return nil, fmt.Errorf("page components must be a JSON array")
	}
	return components, nil
}
