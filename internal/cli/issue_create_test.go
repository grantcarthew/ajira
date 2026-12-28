package cli

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/spf13/cobra"
)

func TestIssueCreateDryRun(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /rest/api/3/issue/createmeta/DEMO/issuetypes":
			fmt.Fprint(w, `{"issueTypes":[{"name":"Task"}]}`)
		case "GET /rest/api/3/user/search":
			fmt.Fprint(w, `[{"accountId":"example-user"}]`)
		default:
			t.Errorf("unexpected request during dry run: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()
	transport := http.DefaultTransport
	http.DefaultTransport = server.Client().Transport
	defer func() { http.DefaultTransport = transport }()

	t.Setenv("JIRA_BASE_URL", server.URL)
	t.Setenv("JIRA_EMAIL", "user@example.org")
	t.Setenv("JIRA_API_TOKEN", "unused")

	oldProject, oldSummary, oldAssignee, oldDryRun := project, createSummary, createAssignee, dryRun
	defer func() {
		project, createSummary, createAssignee, dryRun = oldProject, oldSummary, oldAssignee, oldDryRun
	}()
	project, createSummary, createAssignee, dryRun = "DEMO", "Example", "me", true

	cmd := &cobra.Command{}
	cmd.SetContext(t.Context())
	out, err := os.CreateTemp(t.TempDir(), "preview")
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	stdout := os.Stdout
	os.Stdout = out
	defer func() { os.Stdout = stdout }()
	if err := runIssueCreate(cmd, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := out.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(out)
	if err != nil {
		t.Fatal(err)
	}
	want := "Would create issue in DEMO (Task): \"Example\" (assignee: example-user)\n"
	if string(got) != want {
		t.Errorf("preview = %q, want %q", got, want)
	}
}
