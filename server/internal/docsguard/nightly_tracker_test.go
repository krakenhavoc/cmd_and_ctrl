package docsguard_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// nightlyWorkflow is the nightly workflow relative to this package.
const nightlyWorkflow = "../../../.github/workflows/e2e-nightly.yml"

// TestNightlyTrackerWaitsForEveryJob: a job missing from nightly-tracker's
// `needs` may still be running when the tracker reads the results, so its
// failure would tell nobody (#7509).
func TestNightlyTrackerWaitsForEveryJob(t *testing.T) {
	raw, err := os.ReadFile(nightlyWorkflow)
	if err != nil {
		t.Fatal(err)
	}
	_, body, ok := strings.Cut(string(raw), "\njobs:\n")
	if !ok {
		t.Fatal("no jobs: block")
	}
	var want []string
	for _, m := range regexp.MustCompile(`(?m)^  ([a-z0-9-]+):$`).FindAllStringSubmatch(body, -1) {
		if m[1] != "nightly-tracker" {
			want = append(want, m[1])
		}
	}
	m := regexp.MustCompile(`(?m)^  nightly-tracker:\n    needs: \[([^\]]*)\]$`).FindStringSubmatch(body)
	if m == nil {
		t.Fatal("nightly-tracker has no one-line needs: [...]")
	}
	got := strings.Split(m[1], ", ")
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("nightly-tracker needs %v, want every other job: %v", got, want)
	}
}

// TestNightlyTrackerScript runs scripts/nightly-tracker.sh against a stand-in
// for the GitHub API.
func TestNightlyTrackerScript(t *testing.T) {
	for _, bin := range []string{"bash", "curl", "jq"} {
		if _, err := exec.LookPath(bin); err != nil {
			if os.Getenv("CI") != "" {
				t.Fatalf("%s is missing in CI", bin)
			}
			t.Skipf("needs %s", bin)
		}
	}
	const jobs = `{"jobs":[
		{"name":"new-red","conclusion":"failure","html_url":"https://x/1","steps":[{"name":"Say \"hi\" $(id)","conclusion":"failure"}]},
		{"name":"old-red (1)","conclusion":"success","html_url":"https://x/2","steps":[]},
		{"name":"old-red (2)","conclusion":"cancelled","html_url":"https://x/3","steps":[]},
		{"name":"fixed (1)","conclusion":"success","html_url":"https://x/4","steps":[]},
		{"name":"fixed (2)","conclusion":"success","html_url":"https://x/5","steps":[]},
		{"name":"fine","conclusion":"success","html_url":"https://x/6","steps":[]},
		{"name":"skipped","conclusion":"skipped","html_url":"https://x/7","steps":[]},
		{"name":"nightly-tracker","conclusion":null,"html_url":"https://x/8","steps":[]}]}`
	const issues = `[
		{"number":11,"title":"Nightly job is red: old-red"},
		{"number":12,"title":"Nightly job is red: fixed","labels":[{"name":"ci"},{"name":"in-progress"}]},
		{"number":13,"title":"Nightly job is red: skipped"},
		{"number":14,"title":"Nightly job is red: new-red, says a pull request","pull_request":{}}]`

	run := func(t *testing.T, failOn string) (writes []string, bodies map[string]string, err error) {
		bodies = map[string]string{}
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet {
				if strings.HasSuffix(r.URL.Path, "/actions/runs/99/jobs") {
					_, _ = io.WriteString(w, jobs)
				} else {
					_, _ = io.WriteString(w, issues)
				}
				return
			}
			key := r.Method + " " + r.URL.Path
			raw, _ := io.ReadAll(r.Body)
			var p struct{ Title, Body, State string }
			if e := json.Unmarshal(raw, &p); e != nil && r.Method != http.MethodDelete {
				t.Errorf("%s: body is not JSON: %v", key, e)
			}
			writes = append(writes, key)
			bodies[key] = p.Title + "|" + p.State + "|" + p.Body
			if key == failOn {
				w.WriteHeader(http.StatusForbidden)
			}
		}))
		defer srv.Close()
		cmd := exec.Command("bash", "../../../scripts/nightly-tracker.sh")
		cmd.Env = append(os.Environ(), "GH_TOKEN=x", "API="+srv.URL, "RUN_ID=99",
			"RUN_URL=https://x/run", "SHA=abc123", "BRANCH=develop", "NO_PROXY=127.0.0.1", "no_proxy=127.0.0.1")
		out, err := cmd.CombinedOutput()
		t.Logf("%s", out)
		return writes, bodies, err
	}

	want := []string{ // jq's group_by sorts by job name
		"POST /issues/12/comments", "PATCH /issues/12", "DELETE /issues/12/labels/in-progress",
		"POST /issues",
		"POST /issues/11/comments",
	}
	writes, bodies, err := run(t, "")
	if err != nil {
		t.Fatalf("script failed: %v", err)
	}
	if !slices.Equal(writes, want) {
		t.Errorf("writes %v, want %v", writes, want)
	}
	for key, parts := range map[string][]string{
		"POST /issues": {"Nightly job is red: new-red|", "`abc123` on `develop`",
			`- [new-red](https://x/1): failure, at "Say "hi" $(id)"`},
		"POST /issues/11/comments": {"[old-red (2)](https://x/3): cancelled"},
		"PATCH /issues/12":         {"|closed|"},
	} {
		for _, p := range parts {
			if !strings.Contains(bodies[key], p) {
				t.Errorf("%s sent %q, want it to contain %q", key, bodies[key], p)
			}
		}
	}
	if strings.Contains(bodies["POST /issues/11/comments"], "old-red (1)") {
		t.Error("the comment lists a shard that passed")
	}

	// One refused write must not hide the others, and must fail the job.
	writes, _, err = run(t, "POST /issues/12/comments")
	if err == nil {
		t.Error("a refused write did not fail the script")
	}
	if !slices.Equal(writes, want) {
		t.Errorf("after a refused write: %v, want %v", writes, want)
	}

	// An issue that could not be closed keeps its claim.
	writes, _, err = run(t, "PATCH /issues/12")
	if err == nil {
		t.Error("a refused close did not fail the script")
	}
	if slices.Contains(writes, "DELETE /issues/12/labels/in-progress") {
		t.Error("the claim was dropped from an issue that is still open")
	}
}
