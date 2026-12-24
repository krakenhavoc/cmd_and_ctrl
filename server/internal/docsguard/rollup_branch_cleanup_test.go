package docsguard_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const cleanupScript = "../../../scripts/rollup-branch-cleanup.sh"

// queueComment is what rollup-branch-cleanup.sh reads of a queue comment.
type queueComment struct {
	Body   string `json:"body"`
	Author string `json:"author_association"`
	At     string `json:"created_at"`
}

// rollupRemote makes a bare origin holding the branches, all at one commit,
// and a clone the script runs in.
func rollupRemote(t *testing.T, branches ...string) (clone, sha string) {
	t.Helper()
	dir := t.TempDir()
	origin := filepath.Join(dir, "origin.git")
	clone = filepath.Join(dir, "clone")
	git(t, dir, "init", "-q", "--bare", origin)
	git(t, dir, "clone", "-q", origin, clone)
	sha = commit(t, clone, "taken")
	for _, b := range append([]string{"develop", "main"}, branches...) {
		git(t, clone, "push", "-q", "origin", "HEAD:refs/heads/"+b)
	}
	return clone, sha
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func commit(t *testing.T, clone, msg string) string {
	t.Helper()
	git(t, clone, "commit", "-q", "--allow-empty", "-m", msg)
	return git(t, clone, "rev-parse", "HEAD")
}

func remoteHas(t *testing.T, clone, branch string) bool {
	t.Helper()
	return git(t, clone, "ls-remote", "origin", "refs/heads/"+branch) != ""
}

// rollupAPI serves PR 50 (merged unless told otherwise), the queue's comments
// and the open PRs of the branches in open. brokenPRs makes that last read fail.
func rollupAPI(t *testing.T, merged bool, open map[string]bool, brokenPRs bool, comments []queueComment) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("unexpected %s %s", r.Method, r.URL)
		}
		q := r.URL.Query()
		switch r.URL.Path {
		case "/repos/o/r/pulls/50":
			at := "null"
			if merged {
				at = `"2026-12-24T03:00:00Z"`
			}
			_, _ = fmt.Fprintf(w, `{"merged_at":%s,"created_at":"2026-12-24T01:00:00Z","base":{"ref":"develop"}}`, at)
		case "/repos/o/r/issues/9/comments":
			if q.Get("page") != "1" {
				_, _ = io.WriteString(w, "[]")
				return
			}
			_ = json.NewEncoder(w).Encode(comments)
		case "/repos/o/r/pulls":
			if brokenPRs {
				w.WriteHeader(http.StatusBadGateway)
				return
			}
			if open[strings.TrimPrefix(q.Get("head"), "o:")] || open["base:"+q.Get("base")] {
				_, _ = io.WriteString(w, `[{"number":1}]`)
				return
			}
			_, _ = io.WriteString(w, "[]")
		default:
			t.Errorf("unexpected read of %s", r.URL)
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func runCleanup(t *testing.T, clone, api string, env ...string) (string, error) {
	t.Helper()
	script, err := filepath.Abs(cleanupScript)
	if err != nil {
		t.Fatal(err)
	}
	// The script reads origin of its working directory; sleep is stubbed so
	// that a failing read's retries cost nothing.
	wrap := `sleep() { :; }; export -f sleep; cd "$1" && exec bash "$2" clean 50`
	env = append([]string{"STUB_API=" + api, "REPOSITORY=o/r", "QUEUE_ISSUE=9"}, env...)
	return runBash(t, env, "-c", wrap, "bash", clone, script)
}

func taken(sha string, branches ...string) string {
	b := "TAKEN into #50 (roll-up 1), with the commit each branch pointed at when taken:"
	for _, name := range branches {
		b += "\n- `" + name + "` at " + sha
	}
	return b
}

func TestRollupBranchCleanup(t *testing.T) {
	needBins(t, "bash", "curl", "git", "jq")
	const at, later = "2026-12-24T01:10:00Z", "2026-12-24T02:00:00Z"
	all := []string{"feat/taken", "feat/moved", "feat/returned", "feat/head", "feat/base", "feat/stranger", "feat/other-pr", "promote/x"}
	clone, sha := rollupRemote(t, all...)
	moved := commit(t, clone, "more work")
	git(t, clone, "push", "-q", "origin", moved+":refs/heads/feat/moved")

	comments := []queueComment{
		{taken(sha, "feat/taken", "feat/moved", "feat/returned", "feat/head", "feat/base", "feat/gone", "promote/x", "develop", "main"), "COLLABORATOR", at},
		{"RETURNED, rollup1: `feat/returned` at `" + sha[:9] + "`. A test fails.", "COLLABORATOR", later},
		{taken(sha, "feat/stranger"), "NONE", at},
		{strings.Replace(taken(sha, "feat/other-pr"), "#50", "#501", 1), "OWNER", at},
		{"RETURNED: `feat/taken`", "CONTRIBUTOR", later},
	}
	api := rollupAPI(t, true, map[string]bool{"feat/head": true, "base:feat/base": true}, false, comments)

	out, err := runCleanup(t, clone, api, "DRY_RUN=true")
	if err != nil || !strings.Contains(out, "Would delete feat/taken at "+sha) || strings.Count(out, "Would delete") != 1 {
		t.Errorf("dry run: err %v; want feat/taken alone", err)
	}
	if !remoteHas(t, clone, "feat/taken") {
		t.Fatal("the dry run deleted a branch")
	}
	for range 2 { // a rerun changes nothing
		if _, err := runCleanup(t, clone, api); err != nil {
			t.Fatal(err)
		}
		if remoteHas(t, clone, "feat/taken") {
			t.Error("feat/taken was not deleted")
		}
		for _, b := range append([]string{"develop", "main"}, all[1:]...) {
			if !remoteHas(t, clone, b) {
				t.Errorf("%s was deleted", b)
			}
		}
	}
}

// Nothing goes while the roll-up is unmerged, or when the open PRs can't be read.
func TestRollupBranchCleanupKeepsWhenUnsure(t *testing.T) {
	needBins(t, "bash", "curl", "git", "jq")
	clone, sha := rollupRemote(t, "feat/taken")
	comments := []queueComment{{taken(sha, "feat/taken"), "OWNER", "2026-12-24T01:10:00Z"}}

	if _, err := runCleanup(t, clone, rollupAPI(t, false, nil, false, comments)); err != nil {
		t.Errorf("unmerged: %v", err)
	}
	if _, err := runCleanup(t, clone, rollupAPI(t, true, nil, true, comments)); err == nil {
		t.Error("a failed read of the open PRs passed")
	}
	if !remoteHas(t, clone, "feat/taken") {
		t.Error("the branch was deleted")
	}
}

// A push that lands after the check wins: the delete carries a lease on the
// recorded commit.
func TestRollupBranchCleanupLosesToALatePush(t *testing.T) {
	needBins(t, "bash", "curl", "git", "jq")
	clone, sha := rollupRemote(t, "feat/taken")
	moved := commit(t, clone, "late work")
	hook := filepath.Join(clone, ".git", "hooks", "pre-push")
	if err := os.MkdirAll(filepath.Dir(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	// The script's own push runs this hook first; it moves the branch.
	late := "#!/bin/sh\nrm -f \"$0\"\ngit push -q --force origin " + moved + ":refs/heads/feat/taken\n"
	if err := os.WriteFile(hook, []byte(late), 0o755); err != nil {
		t.Fatal(err)
	}
	api := rollupAPI(t, true, nil, false, []queueComment{{taken(sha, "feat/taken"), "OWNER", "2026-12-24T01:10:00Z"}})
	out, err := runCleanup(t, clone, api)
	if err != nil || !strings.Contains(out, "moved while this ran") {
		t.Errorf("err %v; want the branch kept as moved", err)
	}
	if !remoteHas(t, clone, "feat/taken") {
		t.Error("the late push was deleted")
	}
}
