package main

// Tests of the tasks API and pages, written by tenon gen resource.

import (
	"encoding/json/v2"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// taskRequest sends a request and returns the status and body,
// without following redirects.
func taskRequest(t *testing.T, method, target, contentType, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(method, target, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(out)
}

func TestTasksAPI(t *testing.T) {
	base := start(t) + "/api/tasks"
	body := `{"title": "Sample Title", "done": true}`

	code, out := taskRequest(t, "POST", base, "application/json", body)
	if code != 201 {
		t.Fatalf("create = %d %s", code, out)
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(out), &created); err != nil || created.ID == "" {
		t.Fatalf("created %s: %v", out, err)
	}
	one := base + "/" + created.ID
	code, out = taskRequest(t, "GET", one, "", "")
	if code != 200 {
		t.Fatalf("get = %d %s", code, out)
	}
	for _, want := range []string{`"title":"Sample Title"`, `"done":true`} {
		if !strings.Contains(out, want) {
			t.Errorf("get: %s lacks %s", out, want)
		}
	}
	if code, out := taskRequest(t, "GET", base, "", ""); code != 200 || !strings.Contains(out, created.ID) || !strings.Contains(out, `"has_next":false`) {
		t.Fatalf("list = %d %s", code, out)
	}
	if code, out := taskRequest(t, "PUT", one, "application/json", body); code != 200 {
		t.Fatalf("update = %d %s", code, out)
	}
	invalid := strings.Replace(body, `"title": "Sample Title"`, `"title": ""`, 1)
	if code, out := taskRequest(t, "POST", base, "application/json", invalid); code != 422 || !strings.Contains(out, `"title"`) {
		t.Fatalf("create without title = %d %s", code, out)
	}
	if code, out := taskRequest(t, "DELETE", one, "", ""); code != 204 {
		t.Fatalf("delete = %d %s", code, out)
	}
	if code, _ := taskRequest(t, "GET", one, "", ""); code != 404 {
		t.Fatalf("get after delete = %d", code)
	}
}

func TestTasksPages(t *testing.T) {
	base := start(t) + "/tasks"
	if code, out := taskRequest(t, "GET", base, "", ""); code != 200 || !strings.Contains(out, "<form") {
		t.Fatalf("index = %d %s", code, out)
	}
	form := url.Values{}
	form.Set("title", "Sample Title")
	form.Set("done", "on")
	const formType = "application/x-www-form-urlencoded"
	if code, out := taskRequest(t, "POST", base, formType, form.Encode()); code != 303 {
		t.Fatalf("create = %d %s", code, out)
	}
	code, out := taskRequest(t, "GET", base, "", "")
	for _, want := range []string{"Sample Title", "yes"} {
		if code != 200 || !strings.Contains(out, want) {
			t.Errorf("index = %d, lacks %q", code, want)
		}
	}
	edit := strings.Index(out, `href="/tasks/`)
	if edit < 0 {
		t.Fatalf("no edit link in %s", out)
	}
	link := out[edit+len(`href="`):]
	link = link[:strings.IndexByte(link, '"')]
	if code, out := taskRequest(t, "GET", base[:len(base)-len("/tasks")]+link, "", ""); code != 200 || !strings.Contains(out, "<form") {
		t.Fatalf("edit = %d %s", code, out)
	}
	form.Set("title", "")
	if code, out := taskRequest(t, "POST", base, formType, form.Encode()); code != 422 || !strings.Contains(out, `class="error"`) {
		t.Fatalf("create without title = %d %s", code, out)
	}
}
