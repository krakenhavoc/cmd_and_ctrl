package docsguard_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// promotionGH stands in for gh: it answers a GET from a file named after the
// path, and logs a write.
const promotionGH = `#!/usr/bin/env bash
method=GET
for arg; do
  [ "$prev" = -X ] && method=$arg
  prev=$arg
done
path=${arg%%\?*}
if [ "$method" = GET ]; then
  exec cat "$FIXTURES/${path//\//_}.json"
fi
cat >/dev/null
echo "$method $path" >>"$FIXTURES/writes"
`

// TestPromotionIssueClose runs scripts/main-promotion-issue-close.sh against
// canned API answers: a develop PR counts whether it came from this
// repository, a fork or a deleted fork, and a closing line outside
// `## Issues` is reported but closes nothing (#7607).
func TestPromotionIssueClose(t *testing.T) {
	for _, bin := range []string{"bash", "jq", "awk", "perl"} {
		if _, err := exec.LookPath(bin); err != nil {
			if os.Getenv("CI") != "" {
				t.Fatalf("%s is missing in CI", bin)
			}
			t.Skipf("needs %s", bin)
		}
	}
	const own = `{"full_name":"o/r"}`
	const fork = `{"full_name":"f/r"}`
	pull := func(number, base, baseRepo, headRepo, merged, body string) string {
		return `{"number":` + number + `,"merged_at":` + merged + `,"body":` + body +
			`,"base":{"ref":"` + base + `","repo":` + baseRepo + `},"head":{"ref":"develop","repo":` + headRepo + `}}`
	}
	const merged = `"2026-12-01T00:00:00Z"`
	promotion := func(headRepo string) string {
		return strings.Replace(pull("900", "main", own, headRepo, merged, `"## Issues\nCloses #99"`), "{", `{"commits":1,`, 1)
	}
	fixtures := map[string]string{
		"pulls_900":         promotion(own),
		"pulls_901":         promotion(fork),
		"pulls_902":         promotion("null"),
		"pulls_900_commits": `[{"sha":"abc"}]`,
		"commits_abc_pulls": "[" + strings.Join([]string{
			promotion(own),
			pull("101", "develop", own, own, merged, `"## Issues\r\n\r\nCloses #1\r\n"`),
			pull("102", "develop", own, fork, merged, `"## Issues\n\nFixes #2"`),
			pull("103", "develop", own, "null", merged, `"## Issues\n\nResolves #3\n\n## Notes\nCloses #3"`),
			// Read nothing, warn about 4 and 5, and pass no PR text through.
			pull("104", "develop", own, fork, merged,
				`"Fixes #4\n::error::injected\nCloses #5 ::error::injected\n> Closes #60\n`+
					"```"+`\nCloses #61\n`+"```"+`\n<!-- Closes #62 -->\nThis does not close #63"`),
			pull("105", "main", own, own, merged, `"## Issues\nCloses #90"`),
			pull("106", "develop", fork, fork, merged, `"## Issues\nCloses #91"`),
			pull("107", "develop", own, fork, "null", `"## Issues\nCloses #92"`),
			pull("108", "develop", own, fork, merged, "null"),
		}, ",") + "]",
	}
	for _, n := range []string{"1", "2", "3"} {
		fixtures["issues_"+n] = `{"state":"open"}`
		fixtures["issues_"+n+"_comments"] = `[]`
	}

	run := func(t *testing.T, promotion, dryRun string) (out, writes string, err error) {
		dir := t.TempDir()
		if e := os.WriteFile(filepath.Join(dir, "gh"), []byte(promotionGH), 0o755); e != nil { //nolint:gosec // the stub must be executable
			t.Fatal(e)
		}
		for name, body := range fixtures {
			if e := os.WriteFile(filepath.Join(dir, "repos_o_r_"+name+".json"), []byte(body), 0o600); e != nil {
				t.Fatal(e)
			}
		}
		cmd := exec.Command("bash", "../../../scripts/main-promotion-issue-close.sh", "close", promotion)
		cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"), "FIXTURES="+dir,
			"REPOSITORY=o/r", "DRY_RUN="+dryRun)
		raw, err := cmd.CombinedOutput()
		log, _ := os.ReadFile(filepath.Join(dir, "writes"))
		return string(raw), string(log), err
	}

	const warnings = "::warning::PR #104 has a closing line for #4 outside its '## Issues' section, so it closes nothing. If #4 is done, close it by hand.\n" +
		"::warning::PR #104 has a closing line for #5 outside its '## Issues' section, so it closes nothing. If #5 is done, close it by hand.\n"
	for _, tc := range []struct{ dryRun, out, writes string }{
		{"true", "Would close #1: PR #101 reached main in #900.\n" +
			"Would close #2: PR #102 reached main in #900.\n" +
			"Would close #3: PR #103 reached main in #900.\n", ""},
		{"false", "Closed #1: PR #101 reached main in #900.\n" +
			"Closed #2: PR #102 reached main in #900.\n" +
			"Closed #3: PR #103 reached main in #900.\n",
			"POST repos/o/r/issues/1/comments\nPATCH repos/o/r/issues/1\n" +
				"POST repos/o/r/issues/2/comments\nPATCH repos/o/r/issues/2\n" +
				"POST repos/o/r/issues/3/comments\nPATCH repos/o/r/issues/3\n"},
	} {
		out, writes, err := run(t, "900", tc.dryRun)
		if err != nil {
			t.Errorf("DRY_RUN=%s: %v", tc.dryRun, err)
		}
		if out != warnings+tc.out {
			t.Errorf("DRY_RUN=%s printed:\n%s\nwant:\n%s", tc.dryRun, out, warnings+tc.out)
		}
		if writes != tc.writes {
			t.Errorf("DRY_RUN=%s wrote:\n%s\nwant:\n%s", tc.dryRun, writes, tc.writes)
		}
	}

	// The promotion itself must still come from this repository.
	for _, promotion := range []string{"901", "902"} {
		out, writes, err := run(t, promotion, "false")
		if err == nil || !strings.Contains(out, "is not a merged develop → main promotion") || writes != "" {
			t.Errorf("promotion %s from elsewhere: err %v, wrote %q, printed:\n%s", promotion, err, writes, out)
		}
	}
}
