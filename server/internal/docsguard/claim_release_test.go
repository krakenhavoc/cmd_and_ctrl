package docsguard_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// Closing an issue drops its in-progress claim (docs/lanes.md). A close by a
// person or a session is handled by issue-claim-release.yml. GitHub starts no
// workflow for a close made with Actions' own token, so each script that
// closes issues drops the label itself; nightly-tracker.sh's half is in
// TestNightlyTrackerScript.

const claimWorkflow = "../../../.github/workflows/issue-claim-release.yml"

// ghStub stands in for the gh CLI: `gh api` goes to $STUB_API, `gh issue
// list` prints $STUB_LIST, and any other `gh issue` call is sent on as a
// write named after the subcommand.
const ghStub = `#!/usr/bin/env bash
set -euo pipefail
if [ "$1" = issue ]; then
  if [ "$2" = list ]; then printf '%s' "$STUB_LIST"; exit; fi
  exec curl -sS --fail -X POST "$STUB_API/gh-issue-$2/$3"
fi
[ "$1" = api ] || exit 0
shift
method=GET data=()
while [ $# -gt 0 ]; do
  case "$1" in
    -X) method="$2"; shift ;;
    -H) shift ;;
    --input) data=(--data-binary @-); shift ;;
    --silent) ;;
    *) path="$1" ;;
  esac
  shift
done
exec curl -sS --fail -X "$method" "${data[@]}" "$STUB_API/$path"
`

func needBins(t *testing.T, bins ...string) {
	t.Helper()
	for _, bin := range bins {
		if _, err := exec.LookPath(bin); err != nil {
			if os.Getenv("CI") != "" {
				t.Fatalf("%s is missing in CI", bin)
			}
			t.Skipf("needs %s", bin)
		}
	}
}

// fakeGitHub serves reads and records writes; the write named failOn gets status.
func fakeGitHub(t *testing.T, reads map[string]string, failOn string, status int) (url string, writes *[]string) {
	t.Helper()
	writes = &[]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			body, ok := reads[r.URL.Path]
			if !ok {
				t.Errorf("unexpected read of %s", r.URL.Path)
				body = "null"
			}
			_, _ = io.WriteString(w, body)
			return
		}
		key := r.Method + " " + r.URL.Path
		*writes = append(*writes, key)
		if key == failOn {
			w.WriteHeader(status)
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL, writes
}

func runBash(t *testing.T, env []string, args ...string) (string, error) {
	t.Helper()
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(ghStub), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", args...)
	cmd.Env = append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"), "GH_TOKEN=x",
		"NO_PROXY=127.0.0.1", "no_proxy=127.0.0.1")
	cmd.Env = append(cmd.Env, env...)
	out, err := cmd.CombinedOutput()
	t.Logf("%s", out)
	return string(out), err
}

func TestClaimReleaseWorkflow(t *testing.T) {
	needBins(t, "bash", "curl")
	raw, err := os.ReadFile(claimWorkflow)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "  issues:\n    types: [closed]\n") {
		t.Error("the workflow does not run on issues: closed alone")
	}
	_, block, ok := strings.Cut(string(raw), "\n        run: |\n")
	if !ok {
		t.Fatal("no run: block")
	}
	script := regexp.MustCompile(`(?m)^ {10}`).ReplaceAllString(block, "")

	const del = "DELETE /issues/7/labels/in-progress"
	for _, tc := range []struct {
		status int
		ok     bool
	}{{http.StatusOK, true}, {http.StatusNotFound, true}, {http.StatusForbidden, false}} {
		url, writes := fakeGitHub(t, nil, del, tc.status)
		_, err := runBash(t, []string{"ISSUE_API=" + url + "/issues/7", "NUMBER=7", "LABEL=in-progress"}, "-c", script)
		if (err == nil) != tc.ok {
			t.Errorf("HTTP %d: err = %v, want success %v", tc.status, err, tc.ok)
		}
		if !slices.Equal(*writes, []string{del}) {
			t.Errorf("HTTP %d: writes %v", tc.status, *writes)
		}
	}
}

func TestPromotionCloseoutDropsClaims(t *testing.T) {
	needBins(t, "bash", "curl", "jq", "awk", "perl", "base64")
	const api = "/repos/o/r"
	const head = `"head":{"ref":"%s","repo":{"full_name":"o/r"}}`
	reads := map[string]string{
		api + "/pulls/50":         `{"commits":1,"merged_at":"x","base":{"ref":"main"},` + fmt.Sprintf(head, "develop") + `}`,
		api + "/pulls/50/commits": `[{"sha":"abc"}]`,
		api + "/commits/abc/pulls": `[{"number":40,"merged_at":"x","base":{"ref":"develop","repo":{"full_name":"o/r"}},` + fmt.Sprintf(head, "f") +
			`,"body":"## Issues\n\nCloses #1\nCloses #2\nCloses #3\nCloses #4\n"}]`,
		api + "/issues/1":          `{"state":"open","labels":[{"name":"bug"},{"name":"in-progress"}]}`,
		api + "/issues/2":          `{"state":"open","labels":[{"name":"bug"}]}`,
		api + "/issues/3":          `{"state":"closed","labels":[{"name":"in-progress"}]}`,
		api + "/issues/4":          `{"state":"closed","labels":[]}`,
		api + "/issues/1/comments": `[]`,
		api + "/issues/2/comments": `[]`,
	}
	want := []string{
		"POST " + api + "/issues/1/comments", "PATCH " + api + "/issues/1",
		"DELETE " + api + "/issues/1/labels/in-progress",
		"POST " + api + "/issues/2/comments", "PATCH " + api + "/issues/2",
		"DELETE " + api + "/issues/3/labels/in-progress",
	}
	run := func(failOn, dryRun string) ([]string, string, error) {
		url, writes := fakeGitHub(t, reads, failOn, http.StatusForbidden)
		out, err := runBash(t, []string{"STUB_API=" + url, "REPOSITORY=o/r", "DRY_RUN=" + dryRun},
			"../../../scripts/main-promotion-issue-close.sh", "close", "50")
		return *writes, out, err
	}

	writes, _, err := run("", "false")
	if err != nil {
		t.Fatalf("script failed: %v", err)
	}
	if !slices.Equal(writes, want) {
		t.Errorf("writes %v, want %v", writes, want)
	}

	// A refused label removal fails the job without hiding the later issues.
	writes, out, err := run(want[2], "false")
	if err == nil || !strings.Contains(out, "drop in-progress from #1") {
		t.Errorf("a refused label removal was not reported: err = %v", err)
	}
	if !slices.Equal(writes, want) {
		t.Errorf("after a refused removal: %v, want %v", writes, want)
	}

	writes, _, err = run("", "true")
	if err != nil || len(writes) > 0 {
		t.Errorf("dry run: err = %v, writes %v", err, writes)
	}
}

func TestUptimeWatchDropsClaim(t *testing.T) {
	needBins(t, "bash", "curl", "jq")
	const del = "DELETE /repos/o/r/issues/9/labels/in-progress"
	for _, tc := range []struct{ name, labels string }{
		{"claimed", `[{"name":"outage"},{"name":"in-progress"}]`},
		{"unclaimed", `[{"name":"outage"}]`},
	} {
		url, writes := fakeGitHub(t, nil, "", 0)
		_, err := runBash(t, []string{
			"STUB_API=" + url, "GITHUB_REPOSITORY=o/r", "DRY_RUN=false", "DISCORD_WEBHOOK=",
			fmt.Sprintf("HEARTBEAT=%d", time.Now().Unix()),
			"STUB_LIST=" + "[{\"number\":9,\"title\":\"`monitoring` heartbeat lost\",\"createdAt\":\"2026-12-01T00:00:00Z\",\"url\":\"u\",\"labels\":" + tc.labels + "}]",
		}, "../../../scripts/uptime-watch.sh")
		if err != nil {
			t.Errorf("%s: %v", tc.name, err)
		}
		want := []string{"POST /gh-issue-comment/9", "POST /gh-issue-close/9"}
		if tc.name == "claimed" {
			want = append(want, del)
		}
		if !slices.Equal(*writes, want) {
			t.Errorf("%s: writes %v, want %v", tc.name, *writes, want)
		}
	}
}
