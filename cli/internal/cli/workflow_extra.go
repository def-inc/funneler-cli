package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

func printResource(cmd *cobra.Command, data json.RawMessage, label string, jsonEnabled func() bool) error {
	if jsonEnabled() {
		_, err := fmt.Fprintln(cmd.OutOrStdout(), string(data))
		return err
	}
	var value struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	_, err := fmt.Fprintf(cmd.OutOrStdout(), "%s %d: %s\n", label, value.ID, value.Name)
	return err
}

func newJSONResourceCommand(use, listPath, singular string, baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	cmd := &cobra.Command{Use: use, Short: "Manage " + singular}
	cmd.AddCommand(&cobra.Command{Use: "list", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		data, err := callAPI(cmd, baseURL(), profile(), http.MethodGet, listPath, "list "+singular, nil)
		if err != nil {
			return err
		}
		if jsonEnabled() {
			_, err = fmt.Fprintln(cmd.OutOrStdout(), string(data))
			return err
		}
		var values []struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
		}
		if err = json.Unmarshal(data, &values); err != nil {
			return err
		}
		for _, value := range values {
			if _, err = fmt.Fprintf(cmd.OutOrStdout(), "%d: %s\n", value.ID, value.Name); err != nil {
				return err
			}
		}
		return nil
	}})
	return cmd
}

func newFunnelManagementCommands(baseURL, profile func() string, jsonEnabled func() bool) []*cobra.Command {
	var id int64
	var name string
	show := &cobra.Command{Use: "show", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if id <= 0 {
			return fmt.Errorf("provide a positive --id")
		}
		data, err := callAPI(cmd, baseURL(), profile(), http.MethodGet, fmt.Sprintf("/funnels/%d", id), "show funnel", nil)
		if err != nil {
			return err
		}
		return printResource(cmd, data, "Funnel", jsonEnabled)
	}}
	show.Flags().Int64Var(&id, "id", 0, "Funnel ID")
	update := &cobra.Command{Use: "update", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if id <= 0 || strings.TrimSpace(name) == "" {
			return fmt.Errorf("provide a positive --id and --name")
		}
		data, err := callAPI(cmd, baseURL(), profile(), http.MethodPatch, fmt.Sprintf("/funnels/%d", id), "update funnel", map[string]any{"funnel": map[string]any{"name": name}})
		if err != nil {
			return err
		}
		return printResource(cmd, data, "Updated funnel", jsonEnabled)
	}}
	update.Flags().Int64Var(&id, "id", 0, "Funnel ID")
	update.Flags().StringVar(&name, "name", "", "Funnel name")
	var deleteID int64
	remove := &cobra.Command{Use: "delete", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if deleteID <= 0 {
			return fmt.Errorf("provide a positive --id")
		}
		data, err := callAPI(cmd, baseURL(), profile(), http.MethodDelete, fmt.Sprintf("/funnels/%d", deleteID), "delete funnel", nil)
		if err != nil {
			return err
		}
		return printResource(cmd, data, "Deleted funnel", jsonEnabled)
	}}
	remove.Flags().Int64Var(&deleteID, "id", 0, "Funnel ID")
	return []*cobra.Command{show, update, remove}
}

func newPageManagementCommands(baseURL, profile func() string, jsonEnabled func() bool) []*cobra.Command {
	var id int64
	show := &cobra.Command{Use: "show", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if id <= 0 {
			return fmt.Errorf("provide a positive --id")
		}
		data, err := callAPI(cmd, baseURL(), profile(), http.MethodGet, fmt.Sprintf("/workflow_pages/%d", id), "show page", nil)
		if err != nil {
			return err
		}
		return printResource(cmd, data, "Page", jsonEnabled)
	}}
	show.Flags().Int64Var(&id, "id", 0, "Page ID")
	remove := &cobra.Command{Use: "delete", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if id <= 0 {
			return fmt.Errorf("provide a positive --id")
		}
		data, err := callAPI(cmd, baseURL(), profile(), http.MethodDelete, fmt.Sprintf("/workflow_pages/%d", id), "delete page", nil)
		if err != nil {
			return err
		}
		return printResource(cmd, data, "Deleted page", jsonEnabled)
	}}
	remove.Flags().Int64Var(&id, "id", 0, "Page ID")
	var publishID int64
	publish := func(unpublish bool) *cobra.Command {
		name := "publish"
		if unpublish {
			name = "unpublish"
		}
		c := &cobra.Command{Use: name, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
			if publishID <= 0 {
				return fmt.Errorf("provide a positive --id")
			}
			payload := map[string]any{"published_at": nil}
			if !unpublish {
				payload["published_at"] = time.Now().Format("2006-01-02T15:04:05")
			}
			data, err := callAPI(cmd, baseURL(), profile(), http.MethodPatch, fmt.Sprintf("/workflow_pages/%d", publishID), name+" page", payload)
			if err != nil {
				return err
			}
			return printResource(cmd, data, strings.Title(name)+" page", jsonEnabled)
		}}
		c.Flags().Int64Var(&publishID, "id", 0, "Page ID")
		return c
	}
	return []*cobra.Command{show, remove, publish(false), publish(true)}
}

func newPageAssociationCommands(baseURL, profile func() string, jsonEnabled func() bool) []*cobra.Command {
	var pageID int64
	pageFlag := func(cmd *cobra.Command) { cmd.Flags().Int64Var(&pageID, "page-id", 0, "Page ID") }

	var priceID string
	offer := &cobra.Command{Use: "offer", Short: "Set or remove the page offer"}
	set := &cobra.Command{Use: "set", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if pageID <= 0 || strings.TrimSpace(priceID) == "" {
			return fmt.Errorf("provide a positive --page-id and --price-id")
		}
		data, err := callAPI(cmd, baseURL(), profile(), http.MethodPost, fmt.Sprintf("/workflow_pages/%d/offer", pageID), "set page offer", map[string]any{"price_id": priceID})
		if err != nil {
			return err
		}
		return printResource(cmd, data, "Page offer", jsonEnabled)
	}}
	pageFlag(set)
	set.Flags().StringVar(&priceID, "price-id", "", "Product price ID or UUID")
	remove := &cobra.Command{Use: "remove", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if pageID <= 0 {
			return fmt.Errorf("provide a positive --page-id")
		}
		data, err := callAPI(cmd, baseURL(), profile(), http.MethodDelete, fmt.Sprintf("/workflow_pages/%d/offer", pageID), "remove page offer", nil)
		if err != nil {
			return err
		}
		return printResource(cmd, data, "Removed page offer", jsonEnabled)
	}}
	pageFlag(remove)
	offer.AddCommand(set, remove)

	var bumpPrice, bumpDescription string
	var bumpPosition int
	bump := &cobra.Command{Use: "order-bump", Short: "Manage page order bumps"}
	addBump := &cobra.Command{Use: "add", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if pageID <= 0 || strings.TrimSpace(bumpPrice) == "" {
			return fmt.Errorf("provide a positive --page-id and --price-id")
		}
		payload := map[string]any{"price_id": bumpPrice, "position": bumpPosition}
		if bumpDescription != "" {
			payload["description"] = bumpDescription
		}
		data, err := callAPI(cmd, baseURL(), profile(), http.MethodPost, fmt.Sprintf("/workflow_pages/%d/order_bumps", pageID), "add order bump", payload)
		if err != nil {
			return err
		}
		return printResource(cmd, data, "Order bump", jsonEnabled)
	}}
	pageFlag(addBump)
	addBump.Flags().StringVar(&bumpPrice, "price-id", "", "Product price ID or UUID")
	addBump.Flags().StringVar(&bumpDescription, "description", "", "Order bump description")
	addBump.Flags().IntVar(&bumpPosition, "position", 0, "Display position")
	var bumpID int64
	removeBump := &cobra.Command{Use: "remove", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if pageID <= 0 || bumpID <= 0 {
			return fmt.Errorf("provide positive --page-id and --id")
		}
		data, err := callAPI(cmd, baseURL(), profile(), http.MethodDelete, fmt.Sprintf("/workflow_pages/%d/order_bumps/%d", pageID, bumpID), "remove order bump", nil)
		if err != nil {
			return err
		}
		return printResource(cmd, data, "Removed order bump", jsonEnabled)
	}}
	pageFlag(removeBump)
	removeBump.Flags().Int64Var(&bumpID, "id", 0, "Order bump ID")
	bump.AddCommand(addBump, removeBump)

	var courseID int64
	course := &cobra.Command{Use: "course", Short: "Manage page courses"}
	addCourse := &cobra.Command{Use: "add", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if pageID <= 0 || courseID <= 0 {
			return fmt.Errorf("provide positive --page-id and --course-id")
		}
		data, err := callAPI(cmd, baseURL(), profile(), http.MethodPost, fmt.Sprintf("/workflow_pages/%d/courses", pageID), "add page course", map[string]any{"course_id": courseID})
		if err != nil {
			return err
		}
		return printResource(cmd, data, "Page course", jsonEnabled)
	}}
	pageFlag(addCourse)
	addCourse.Flags().Int64Var(&courseID, "course-id", 0, "Course ID")
	removeCourse := &cobra.Command{Use: "remove", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if pageID <= 0 || courseID <= 0 {
			return fmt.Errorf("provide positive --page-id and --course-id")
		}
		data, err := callAPI(cmd, baseURL(), profile(), http.MethodDelete, fmt.Sprintf("/workflow_pages/%d/courses/%d", pageID, courseID), "remove page course", nil)
		if err != nil {
			return err
		}
		return printResource(cmd, data, "Removed page course", jsonEnabled)
	}}
	pageFlag(removeCourse)
	removeCourse.Flags().Int64Var(&courseID, "course-id", 0, "Course ID")
	course.AddCommand(addCourse, removeCourse)

	return []*cobra.Command{offer, bump, course}
}

func newTriggerManagementCommands(baseURL, profile func() string, jsonEnabled func() bool) []*cobra.Command {
	var pageID int64
	list := &cobra.Command{Use: "list", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if pageID <= 0 {
			return fmt.Errorf("provide a positive --page-id")
		}
		data, err := callAPI(cmd, baseURL(), profile(), http.MethodGet, fmt.Sprintf("/workflow_pages/%d/triggers", pageID), "list triggers", nil)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(cmd.OutOrStdout(), string(data))
		return err
	}}
	list.Flags().Int64Var(&pageID, "page-id", 0, "Page ID")
	var id int64
	var name string
	update := &cobra.Command{Use: "update", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if id <= 0 || name == "" {
			return fmt.Errorf("provide a positive --id and --name")
		}
		data, err := callAPI(cmd, baseURL(), profile(), http.MethodPatch, fmt.Sprintf("/workflow_page_triggers/%d", id), "update trigger", map[string]any{"trigger": map[string]any{"name": name}})
		if err != nil {
			return err
		}
		return printResource(cmd, data, "Updated trigger", jsonEnabled)
	}}
	update.Flags().Int64Var(&id, "id", 0, "Trigger ID")
	update.Flags().StringVar(&name, "name", "", "Trigger name")
	remove := &cobra.Command{Use: "delete", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if id <= 0 {
			return fmt.Errorf("provide a positive --id")
		}
		data, err := callAPI(cmd, baseURL(), profile(), http.MethodDelete, fmt.Sprintf("/workflow_page_triggers/%d", id), "delete trigger", nil)
		if err != nil {
			return err
		}
		return printResource(cmd, data, "Deleted trigger", jsonEnabled)
	}}
	remove.Flags().Int64Var(&id, "id", 0, "Trigger ID")
	return []*cobra.Command{list, update, remove}
}

func newActionManagementCommands(baseURL, profile func() string, jsonEnabled func() bool) []*cobra.Command {
	var triggerID int64
	list := &cobra.Command{Use: "list", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if triggerID <= 0 {
			return fmt.Errorf("provide a positive --trigger-id")
		}
		data, err := callAPI(cmd, baseURL(), profile(), http.MethodGet, fmt.Sprintf("/workflow_page_triggers/%d/actions", triggerID), "list actions", nil)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(cmd.OutOrStdout(), string(data))
		return err
	}}
	list.Flags().Int64Var(&triggerID, "trigger-id", 0, "Trigger ID")
	var id int64
	var name string
	update := &cobra.Command{Use: "update", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if id <= 0 || name == "" {
			return fmt.Errorf("provide a positive --id and --name")
		}
		data, err := callAPI(cmd, baseURL(), profile(), http.MethodPatch, fmt.Sprintf("/workflow_page_trigger_actions/%d", id), "update action", map[string]any{"automation": map[string]any{"name": name}})
		if err != nil {
			return err
		}
		return printResource(cmd, data, "Updated action", jsonEnabled)
	}}
	update.Flags().Int64Var(&id, "id", 0, "Action ID")
	update.Flags().StringVar(&name, "name", "", "Action name")
	remove := &cobra.Command{Use: "delete", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if id <= 0 {
			return fmt.Errorf("provide a positive --id")
		}
		data, err := callAPI(cmd, baseURL(), profile(), http.MethodDelete, fmt.Sprintf("/workflow_page_trigger_actions/%d", id), "delete action", nil)
		if err != nil {
			return err
		}
		return printResource(cmd, data, "Deleted action", jsonEnabled)
	}}
	remove.Flags().Int64Var(&id, "id", 0, "Action ID")
	return []*cobra.Command{list, update, remove}
}
