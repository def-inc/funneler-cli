package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

func newUsersCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	root := &cobra.Command{Use: "users", Short: "Manage users"}
	root.AddCommand(newUsersListCommand(baseURL, profile, jsonEnabled), newUsersShowCommand(baseURL, profile, jsonEnabled), newUsersCreateCommand(baseURL, profile, jsonEnabled), newUsersUpdateCommand(baseURL, profile, jsonEnabled), newUsersDeleteCommand(baseURL, profile, jsonEnabled), newUsersImportCommand(baseURL, profile, jsonEnabled))
	return root
}

func newUsersListCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	var query string
	var tagID int64
	cmd := &cobra.Command{Use: "list", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		path := "/users"
		params := []string{}
		if query != "" {
			params = append(params, "query="+url.QueryEscape(query))
		}
		if tagID > 0 {
			params = append(params, fmt.Sprintf("tag_id=%d", tagID))
		}
		if len(params) > 0 {
			path += "?" + strings.Join(params, "&")
		}
		return runUsersRequest(cmd, http.MethodGet, path, baseURL(), profile(), jsonEnabled(), nil)
	}}
	cmd.Flags().StringVar(&query, "query", "", "Search name or email")
	cmd.Flags().Int64Var(&tagID, "tag-id", 0, "Filter by tag ID")
	return cmd
}

func newUsersShowCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	var id int64
	cmd := &cobra.Command{Use: "show", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if id <= 0 {
			return fmt.Errorf("provide a positive --id")
		}
		return runUsersRequest(cmd, http.MethodGet, fmt.Sprintf("/users/%d", id), baseURL(), profile(), jsonEnabled(), nil)
	}}
	cmd.Flags().Int64Var(&id, "id", 0, "User ID")
	return cmd
}

func newUsersCreateCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	var email, name, firstName, lastName, tel string
	var tagIDs []int64
	cmd := &cobra.Command{Use: "create", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if strings.TrimSpace(email) == "" {
			return fmt.Errorf("provide --email")
		}
		payload := map[string]any{"email": email}
		addChangedString(cmd, payload, "name", name)
		addChangedString(cmd, payload, "first_name", firstName)
		addChangedString(cmd, payload, "last_name", lastName)
		addChangedString(cmd, payload, "tel", tel)
		if cmd.Flags().Changed("tag-ids") {
			payload["tag_ids"] = tagIDs
		}
		return runUsersRequest(cmd, http.MethodPost, "/users", baseURL(), profile(), jsonEnabled(), payload)
	}}
	cmd.Flags().StringVar(&email, "email", "", "Email address")
	cmd.Flags().StringVar(&name, "name", "", "Name")
	cmd.Flags().StringVar(&firstName, "first-name", "", "First name")
	cmd.Flags().StringVar(&lastName, "last-name", "", "Last name")
	cmd.Flags().StringVar(&tel, "tel", "", "Telephone number")
	cmd.Flags().Int64SliceVar(&tagIDs, "tag-ids", nil, "Tag IDs")
	return cmd
}

func newUsersUpdateCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	var id int64
	var email, name, firstName, lastName, tel string
	var tagIDs []int64
	cmd := &cobra.Command{Use: "update", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if id <= 0 {
			return fmt.Errorf("provide a positive --id")
		}
		payload := map[string]any{}
		addChangedString(cmd, payload, "email", email)
		addChangedString(cmd, payload, "name", name)
		addChangedString(cmd, payload, "first_name", firstName)
		addChangedString(cmd, payload, "last_name", lastName)
		addChangedString(cmd, payload, "tel", tel)
		if cmd.Flags().Changed("tag-ids") {
			payload["tag_ids"] = tagIDs
		}
		if len(payload) == 0 {
			return fmt.Errorf("provide at least one user field to update")
		}
		return runUsersRequest(cmd, http.MethodPatch, fmt.Sprintf("/users/%d", id), baseURL(), profile(), jsonEnabled(), payload)
	}}
	cmd.Flags().Int64Var(&id, "id", 0, "User ID")
	cmd.Flags().StringVar(&email, "email", "", "Email address")
	cmd.Flags().StringVar(&name, "name", "", "Name")
	cmd.Flags().StringVar(&firstName, "first-name", "", "First name")
	cmd.Flags().StringVar(&lastName, "last-name", "", "Last name")
	cmd.Flags().StringVar(&tel, "tel", "", "Telephone number")
	cmd.Flags().Int64SliceVar(&tagIDs, "tag-ids", nil, "Replace tag IDs")
	return cmd
}

func newUsersDeleteCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	var id int64
	cmd := &cobra.Command{Use: "delete", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if id <= 0 {
			return fmt.Errorf("provide a positive --id")
		}
		return runUsersRequest(cmd, http.MethodDelete, fmt.Sprintf("/users/%d", id), baseURL(), profile(), jsonEnabled(), nil)
	}}
	cmd.Flags().Int64Var(&id, "id", 0, "User ID")
	return cmd
}

func newUsersImportCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	var filename string
	cmd := &cobra.Command{Use: "import", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if filename == "" {
			return fmt.Errorf("provide --file")
		}
		data, err := uploadUsersCSV(cmd, baseURL(), profile(), filename)
		if err != nil {
			return err
		}
		return printUsersResponse(cmd, data, jsonEnabled())
	}}
	cmd.Flags().StringVar(&filename, "file", "", "CSV file path")
	return cmd
}

func newEnrollmentsCommand(baseURL, profile func() string, jsonEnabled func() bool) *cobra.Command {
	root := &cobra.Command{Use: "enrollments", Short: "Manage course enrollments"}
	var userID, courseID int64
	list := &cobra.Command{Use: "list", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if userID <= 0 {
			return fmt.Errorf("provide a positive --user-id")
		}
		return runUsersRequest(cmd, http.MethodGet, fmt.Sprintf("/users/%d/enrollments", userID), baseURL(), profile(), jsonEnabled(), nil)
	}}
	list.Flags().Int64Var(&userID, "user-id", 0, "User ID")
	create := &cobra.Command{Use: "create", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if userID <= 0 || courseID <= 0 {
			return fmt.Errorf("provide positive --user-id and --course-id")
		}
		return runUsersRequest(cmd, http.MethodPost, fmt.Sprintf("/users/%d/enrollments", userID), baseURL(), profile(), jsonEnabled(), map[string]any{"course_id": courseID})
	}}
	create.Flags().Int64Var(&userID, "user-id", 0, "User ID")
	create.Flags().Int64Var(&courseID, "course-id", 0, "Course ID")
	var id int64
	remove := &cobra.Command{Use: "delete", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if id <= 0 {
			return fmt.Errorf("provide a positive --id")
		}
		return runUsersRequest(cmd, http.MethodDelete, fmt.Sprintf("/enrollments/%d", id), baseURL(), profile(), jsonEnabled(), nil)
	}}
	remove.Flags().Int64Var(&id, "id", 0, "Enrollment ID")
	root.AddCommand(list, create, remove)
	return root
}

func addChangedString(cmd *cobra.Command, payload map[string]any, name, value string) {
	if cmd.Flags().Changed(strings.ReplaceAll(name, "_", "-")) {
		payload[name] = value
	}
}

func runUsersRequest(cmd *cobra.Command, method, path, baseURL, profile string, jsonEnabled bool, payload map[string]any) error {
	data, err := callAPI(cmd, baseURL, profile, method, path, "users request", payload)
	if err != nil {
		return err
	}
	return printUsersResponse(cmd, data, jsonEnabled)
}

func printUsersResponse(cmd *cobra.Command, data json.RawMessage, jsonEnabled bool) error {
	if jsonEnabled {
		_, err := fmt.Fprintln(cmd.OutOrStdout(), string(data))
		return err
	}
	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	if values, ok := value.([]any); ok {
		for _, item := range values {
			if user, ok := item.(map[string]any); ok {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%v: %v <%v>\n", user["id"], user["name"], user["email"])
			}
		}
		return nil
	}
	_, err := fmt.Fprintln(cmd.OutOrStdout(), string(data))
	return err
}

func uploadUsersCSV(cmd *cobra.Command, baseURL, profile, filename string) (json.RawMessage, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", filepath.Base(filename))
	if err != nil {
		return nil, err
	}
	if _, err = io.Copy(part, file); err != nil {
		return nil, err
	}
	if err = writer.Close(); err != nil {
		return nil, err
	}
	return sendAPI(cmd, baseURL, profile, http.MethodPost, "/users/import", "import users", bytes.NewReader(body.Bytes()), writer.FormDataContentType(), int64(body.Len()), 30*time.Second)
}
