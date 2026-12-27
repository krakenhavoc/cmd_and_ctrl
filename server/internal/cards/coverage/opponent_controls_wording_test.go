package coverage

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// opponent_controls_wording_test.go — #8732. OpponentControls() is "an
// opponent controls" and YouDontControl() is "you don't control". They are
// the same set at a free-for-all table, so a swap shows only at a team
// table, where a teammate's permanent is one and not the other (CR 102.3).
// This reads each card file against the printed text of the cards it
// declares, and fails a file that uses one predicate when its cards print
// only the other wording. A card that prints both, or neither, is not
// judged.

var (
	predicateOpponentControls = regexp.MustCompile(`\bOpponentControls\(\)`)
	predicateYouDontControl   = regexp.MustCompile(`\bYouDontControl\(\)`)
	printedOpponentControls   = regexp.MustCompile(`(?i)\bopponents? controls?\b|\bthey control\b`)
	printedYouDontControl     = regexp.MustCompile(`(?i)\byou don[’']t control\b`)
	declaredOracleID          = regexp.MustCompile(`OracleID:\s*"([0-9a-f-]{36})"`)
)

func TestOpponentControlsAndYouDontControlMatchThePrintedText(t *testing.T) {
	judged := 0
	err := filepath.WalkDir(catalogDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var code strings.Builder
		for line := range strings.Lines(string(raw)) {
			if !strings.HasPrefix(strings.TrimSpace(line), "//") {
				code.WriteString(line)
			}
		}
		src := code.String()
		opp, you := predicateOpponentControls.MatchString(src), predicateYouDontControl.MatchString(src)
		if !opp && !you {
			return nil
		}
		var printed strings.Builder
		for _, m := range declaredOracleID.FindAllStringSubmatch(src, -1) {
			text, err := os.ReadFile(OracleFixtureFile(m[1]))
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return err
			}
			printed.Write(text)
		}
		saysOpp, saysYou := printedOpponentControls.MatchString(printed.String()), printedYouDontControl.MatchString(printed.String())
		if saysOpp == saysYou {
			return nil
		}
		judged++
		if opp && saysYou {
			t.Errorf(`%s: the card prints "you don't control", which a teammate's permanent is; use YouDontControl(), not OpponentControls()`, path)
		}
		if you && saysOpp {
			t.Errorf(`%s: the card prints "an opponent controls", which a teammate's permanent is not (CR 102.3); use OpponentControls(), not YouDontControl()`, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if judged < 500 {
		t.Fatalf("judged %d card files; the scan has lost the catalog", judged)
	}
	t.Logf("%d card files judged", judged)
}
