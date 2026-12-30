package docsguard_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// budgetScript is scripts/go-test-budget.sh relative to this package.
const budgetScript = "../../../scripts/go-test-budget.sh"

// TestGoTestBudget is #9942's contract for scripts/go-test-budget.sh: it
// reads the package times that `go test` and scripts/go-test-parallel.sh
// print, warns past the warning line, fails past the failure line, and
// fails when it finds no time at all (a log it cannot read is not a pass).
func TestGoTestBudget(t *testing.T) {
	const pkg = "github.com/krakenhavoc/cmd_and_ctrl/server/internal/"
	for _, tc := range []struct {
		name, log string
		wantExit  int
		want      []string
		notWant   []string
	}{
		{
			name:     "under budget",
			log:      "ok  \t" + pkg + "ws\t155.977s\tcoverage: 80.8% of statements\n?   \t" + pkg + "x\t[no test files]\n",
			want:     []string{"1 package times read"},
			notWant:  []string{"::warning", "::error"},
			wantExit: 0,
		},
		{
			name:     "a warning past half the timeout",
			log:      "ok  \t" + pkg + "lobby\t901.2s\tcoverage: 70.0% of statements\n",
			want:     []string{"::warning title=Test time budget::" + pkg + "lobby took 901s"},
			notWant:  []string{"::error"},
			wantExit: 0,
		},
		{
			// develop fbb733bd6, server-test (rest), 2026-12-28.
			name:     "a failure past the limit, even for a package that passed",
			log:      "ok  \t" + pkg + "aiseat/heuristic\t1602.733s\tcoverage: 91.0% of statements\nok  \t" + pkg + "legal\t533.863s\n",
			want:     []string{"::error title=Test time budget::" + pkg + "aiseat/heuristic took 1602s", "2 package times read"},
			wantExit: 1,
		},
		{
			name:     "a failed package is timed too",
			log:      "FAIL\t" + pkg + "botarena\t1700.100s\n",
			want:     []string{"::error title=Test time budget::" + pkg + "botarena took 1700s"},
			wantExit: 1,
		},
		{
			name:     "a go-test-parallel.sh part",
			log:      pkg + "game part 1/2: 4248 tests, built in 129s\nok " + pkg + "game part 1/2: 4248 of 4248 tests in 1000s\n",
			want:     []string{"::warning title=Test time budget::" + pkg + "game part 1/2 took 1000s"},
			wantExit: 0,
		},
		{
			name:     "no times found",
			log:      "# build failed\n",
			want:     []string{"::error title=Test time budget::no package times found"},
			wantExit: 1,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "go-test.log")
			if err := os.WriteFile(path, []byte(tc.log), 0o600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("bash", budgetScript, path)
			cmd.Env = append(os.Environ(), "GO_TEST_BUDGET_WARN=", "GO_TEST_BUDGET_FAIL=")
			out, err := cmd.CombinedOutput()
			exit := 0
			var ee *exec.ExitError
			if errors.As(err, &ee) {
				exit = ee.ExitCode()
			} else if err != nil {
				t.Fatal(err)
			}
			if exit != tc.wantExit {
				t.Errorf("exit %d, want %d; output:\n%s", exit, tc.wantExit, out)
			}
			for _, w := range tc.want {
				if !strings.Contains(string(out), w) {
					t.Errorf("output lacks %q:\n%s", w, out)
				}
			}
			for _, w := range tc.notWant {
				if strings.Contains(string(out), w) {
					t.Errorf("output has %q:\n%s", w, out)
				}
			}
		})
	}
}

// TestEveryTestShardChecksItsTimeBudget holds the workflow to running the
// budget check on the log the test step writes (#9942).
func TestEveryTestShardChecksItsTimeBudget(t *testing.T) {
	ci, err := os.ReadFile(ciWorkflow)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"        id: test\n",
		"          set -f -o pipefail\n",
		"        if: ${{ !cancelled() && (steps.test.outcome == 'success' || steps.test.outcome == 'failure') }}\n" +
			"        run: scripts/go-test-budget.sh \"$RUNNER_TEMP/go-test.log\"\n",
	} {
		if !strings.Contains(string(ci), want) {
			t.Errorf("%s lacks %q", ciWorkflow, want)
		}
	}
}
