package cli

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCourseRequests(t *testing.T) {
	t.Setenv("FUNNEL_ACCESS_TOKEN", "test-token")
	const uuid = "12345678-abcd-4000-8000-123456789abc"
	for _, tc := range []struct{ args, method, path, body string }{
		{"courses list", "GET", "/api/courses", "{}"},
		{"courses prices delete --course-id 3 --uuid " + uuid, "DELETE", "/api/courses/3/prices/" + uuid, "{}"},
		{"sections sort --course-id 3 --ids 5,4", "PATCH", "/api/courses/3/sections/sort", `{"ids":[5,4]}`},
		{"lessons update --id 2 --submission-required=false", "PATCH", "/api/lessons/2", `{"submission_required":false}`},
		{"lessons publish --id 1", "POST", "/api/lessons/1/publish", "{}"},
		{"lessons contents create --lesson-id 7 --type text --body hello", "POST", "/api/lessons/7/lesson_contents", `{"body":"hello","type":"text"}`},
	} {
		t.Run(tc.args, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				data, _ := io.ReadAll(r.Body)
				if r.Method != tc.method || r.URL.Path != tc.path || string(data) != tc.body || r.Header.Get("Authorization") != "Bearer test-token" {
					t.Errorf("unexpected request %s %s %s", r.Method, r.URL, data)
				}
				io.WriteString(w, `{"id":7}`)
			}))
			defer server.Close()
			root := NewRootCommand()
			root.SetArgs(append([]string{"--base-url", server.URL, "--json"}, strings.Fields(tc.args)...))
			var out bytes.Buffer
			root.SetOut(&out)
			if err := root.Execute(); err != nil {
				t.Fatal(err)
			}
			if out.String() != "{\"id\":7}\n" {
				t.Error(out.String())
			}
		})
	}
}

func TestCourseFileUpload(t *testing.T) {
	t.Setenv("FUNNEL_ACCESS_TOKEN", "test-token")
	path := filepath.Join(t.TempDir(), "demo.mp4")
	if err := os.WriteFile(path, []byte("movie"), 0600); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		file, header, err := r.FormFile("file")
		if err != nil {
			t.Error(err)
			return
		}
		defer file.Close()
		data, _ := io.ReadAll(file)
		if r.FormValue("type") != "video" || header.Filename != "demo.mp4" || string(data) != "movie" || r.ContentLength <= 0 {
			t.Error("invalid multipart upload")
		}
		io.WriteString(w, "{}")
	}))
	defer server.Close()
	root := NewRootCommand()
	root.SetArgs([]string{"--base-url", server.URL, "lessons", "contents", "create", "--lesson-id", "1", "--type", "video", "--file", path})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
}
