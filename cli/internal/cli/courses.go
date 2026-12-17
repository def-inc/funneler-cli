package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

type courseAPI struct {
	baseURL, profile func() string
	jsonEnabled      func() bool
}

func addCourseCommands(root *cobra.Command, baseURL, profile func() string, jsonEnabled func() bool) {
	api := courseAPI{baseURL, profile, jsonEnabled}
	courses := api.commands("courses", "")
	courses.AddCommand(api.commands("prices", "course"))
	lessons := api.commands("lessons", "section")
	lessons.AddCommand(api.commands("lesson_contents", "lesson"))
	root.AddCommand(courses, api.commands("sections", "course"), lessons)
}

func (api courseAPI) commands(resource, parent string) *cobra.Command {
	name := strings.TrimPrefix(resource, "lesson_")
	group := &cobra.Command{Use: name, Short: "Manage " + strings.ReplaceAll(resource, "_", " ")}
	actions := []string{"list", "show", "create", "update", "delete"}
	if resource != "prices" {
		actions = append(actions, "sort")
	}
	if resource != "prices" && resource != "lesson_contents" {
		actions = append(actions, "publish", "unpublish")
	}
	for _, action := range actions {
		group.AddCommand(api.command(resource, parent, action))
	}
	return group
}

func (api courseAPI) command(resource, parent, action string) *cobra.Command {
	cmd := &cobra.Command{Use: action, Args: cobra.NoArgs}
	flags := cmd.Flags()
	member := action != "list" && action != "create" && action != "sort"
	nested := parent != "" && (!member || resource == "prices")
	var id, parentID int64
	var uuid, file string
	var ids []int64
	if nested {
		flags.Int64Var(&parentID, parent+"-id", 0, parent+" ID")
	}
	if member {
		if resource == "prices" {
			flags.StringVar(&uuid, "uuid", "", "Course price UUID")
		} else {
			flags.Int64Var(&id, "id", 0, "Record ID")
		}
	}
	if action == "sort" {
		flags.Int64SliceVar(&ids, "ids", nil, "All sibling IDs, comma-separated in display order")
	}
	writing := action == "create" || action == "update"
	var fields map[string]any
	if writing {
		fields = courseFields(cmd, resource, action, &file)
	}
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		path := "/api/"
		if nested {
			if parentID <= 0 {
				return fmt.Errorf("provide a positive --%s-id", parent)
			}
			path += fmt.Sprintf("%ss/%d/", parent, parentID)
		}
		path += resource
		if member {
			if resource == "prices" {
				if !validUUID.MatchString(uuid) {
					return fmt.Errorf("provide a valid --uuid")
				}
				path += "/" + uuid
			} else {
				if id <= 0 {
					return fmt.Errorf("provide a positive --id")
				}
				path += fmt.Sprintf("/%d", id)
			}
		}
		payload := map[string]any{}
		for key, value := range fields {
			if flags.Changed(key) {
				payload[strings.ReplaceAll(key, "-", "_")] = value
			}
		}
		if writing && len(payload) == 0 && file == "" {
			return fmt.Errorf("provide fields to %s", action)
		}
		method := "GET"
		switch action {
		case "create":
			method = "POST"
		case "update":
			method = "PATCH"
		case "delete":
			method = "DELETE"
		case "publish", "unpublish":
			method = "POST"
			path += "/" + action
		case "sort":
			if len(ids) == 0 {
				return fmt.Errorf("provide --ids")
			}
			method = "PATCH"
			path += "/sort"
			payload["ids"] = ids
		}
		var data json.RawMessage
		var err error
		if file != "" {
			data, err = api.upload(cmd, method, path, file, payload)
		} else {
			data, err = callAPI(cmd, api.baseURL(), api.profile(), method, path, cmd.CommandPath(), payload)
		}
		if err != nil {
			return err
		}
		if !api.jsonEnabled() {
			var pretty bytes.Buffer
			if err := json.Indent(&pretty, data, "", "  "); err != nil {
				return err
			}
			data = pretty.Bytes()
		}
		_, err = fmt.Fprintln(cmd.OutOrStdout(), string(data))
		return err
	}
	return cmd
}

func courseFields(cmd *cobra.Command, resource, action string, file *string) map[string]any {
	fields := map[string]any{}
	flags := cmd.Flags()
	if resource != "lesson_contents" {
		fields["name"] = flags.String("name", "", "Name")
	}
	if resource == "courses" || resource == "prices" {
		fields["description"] = flags.String("description", "", "Description")
	}
	if resource == "courses" || resource == "lesson_contents" {
		flags.StringVar(file, "file", "", "Local attachment path")
	}
	switch resource {
	case "lessons":
		fields["submission-required"] = flags.Bool("submission-required", false, "Require submission")
	case "lesson_contents":
		if action == "create" {
			fields["type"] = flags.String("type", "", "text, embed, video, pdf or resource")
		}
		fields["body"] = flags.String("body", "", "Text or embed HTML")
		cmd.MarkFlagsMutuallyExclusive("body", "file")
	case "prices":
		fields["amount"] = flags.Int64("amount", 0, "Amount in yen")
		fields["plan-type"] = flags.String("plan-type", "", "free, onetime or subscription")
		fields["subscription-interval-unit"] = flags.String("subscription-interval-unit", "", "day, week, month or year")
		fields["subscription-interval-quantity"] = flags.Int64("subscription-interval-quantity", 0, "Subscription interval")
		fields["trial-period-days"] = flags.Int64("trial-period-days", 0, "Trial days")
		fields["order"] = flags.Int64("order", 0, "Display order")
	}

	if action == "create" {
		if resource == "lesson_contents" {
			cmd.MarkFlagRequired("type")
			cmd.MarkFlagsOneRequired("body", "file")
		} else {
			cmd.MarkFlagRequired("name")
		}
		if resource == "prices" {
			cmd.MarkFlagRequired("plan-type")
			cmd.MarkFlagRequired("amount")
		}
	}
	return fields
}

// Buffer only the multipart framing so even large videos have a known Content-Length.
func (api courseAPI) upload(cmd *cobra.Command, method, path, filename string, fields map[string]any) (json.RawMessage, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	for key := range fields {
		flag := cmd.Flags().Lookup(strings.ReplaceAll(key, "_", "-"))
		if err := writer.WriteField(key, flag.Value.String()); err != nil {
			return nil, err
		}
	}
	if _, err := writer.CreateFormFile("file", filepath.Base(filename)); err != nil {
		return nil, err
	}
	split := buf.Len()
	if err := writer.Close(); err != nil {
		return nil, err
	}
	body := io.MultiReader(bytes.NewReader(buf.Bytes()[:split]), file, bytes.NewReader(buf.Bytes()[split:]))
	return sendAPI(cmd, api.baseURL(), api.profile(), method, path, cmd.CommandPath(), body, writer.FormDataContentType(), info.Size()+int64(buf.Len()), time.Hour)
}
