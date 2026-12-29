package testsa

import (
	"flag"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// answers_targeted_declared_test.go — #10093, the owner's option (b): an
// activated row that must name a target and declares no answer kind
// carries no answers_now, so smart auto-pass stops its controller under
// every opponent's item, at every opponent's end step and in every combat
// (ADR 0009 §3, a stop over a missed window). Walking Ballista's ping and
// Strip Mine held 485 idle stops in 120 games that way. A row that
// declares its kind (ADR 0142; slice 7 of ADR 0009's #4734 amendment, Q2
// (a)) is matched to the window like any other row.
//
// TestTargetedRowsDeclareAnswers holds the catalog to it with a list that
// only shrinks. Every undeclared targeting row is listed in
// testdata/targeted_answers_undeclared.txt, one per line, sorted:
//
//	<card name> | <catalog key> | <row index>
//
// The scope is a card's own row, a granted bundle's or a token's that may
// be activated at instant speed (not sorcery speed, and a loyalty row only
// on a card that opens its own loyalty abilities at instant speed) and
// whose every announcement names a target. Left out are a row that only
// taps a creature (Purpose.TapsCreature, #8258) and a {T} row whose every
// target is a player (legal.PlayerTapRow, #7758), which are judged without
// a kind. The test fails
//
//   - on an undeclared row in scope that is not listed: a NEW card's row.
//     Declare what it answers (docs/adding-cards.md, "Declaring what an
//     ability answers");
//   - on a listed row that now declares, or is gone: delete the line, or
//     run the update below, which never adds one;
//   - on a list longer than targetedAnswersCeiling. Each sweep lowers it.
//
// A row that answers nothing (an untap, a regrowth, a tutor) can't declare
// `value` (the guard refuses it on a row whose every announcement has a
// target), so it stays listed. A new card with such a row is the one case
// that adds a line: add it, raise the ceiling by one, and say why in the PR.
//
//	go test ./internal/cards/effects/tests/a -run TestTargetedRowsDeclareAnswers -args -update-targeted-answers

var updateTargetedAnswers = flag.Bool("update-targeted-answers", false,
	"delete stale lines from testdata/targeted_answers_undeclared.txt (never adds one)")

const targetedAnswersFile = "../../testdata/targeted_answers_undeclared.txt"

// targetedAnswersCeiling is the most lines the list may hold. It only
// falls: each sweep PR sets it to the new length.
const targetedAnswersCeiling = 1807

// wantTargetedAnswersLines is every catalog row in scope that declares no
// answer kind.
func wantTargetedAnswersLines(t *testing.T) map[string]bool {
	t.Helper()
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	owners := answersKeyOwners()
	want := map[string]bool{}
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		o, ok := owners[key]
		if !ok {
			o = answersKeyOwner{oracle: key, name: key, prefix: "own"}
		}
		instantLoyalty := o.prefix == "own" && effects.OwnLoyaltyAtInstant(d.ActivationTimings)
		for i := range d.Activated {
			ab := d.Activated[i]
			if ab.SorcerySpeed || (ab.Cost.Loyalty != nil && !instantLoyalty) || effects.HasUntargetedAnnouncement(ab) {
				continue
			}
			if ab.Purpose.Answers != 0 || ab.Purpose.TapsCreature || legal.PlayerTapRow(ab) {
				continue
			}
			name := strings.Join(strings.Fields(strings.ReplaceAll(o.name, "|", "/")), " ")
			want[name+" | "+key+" | "+strconv.Itoa(i)] = true
		}
	}
	return want
}

func readTargetedAnswersFile(t *testing.T) ([]string, bool) {
	t.Helper()
	raw, err := os.ReadFile(targetedAnswersFile)
	if os.IsNotExist(err) {
		return nil, false
	}
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, l := range strings.Split(string(raw), "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
			lines = append(lines, l)
		}
	}
	return lines, true
}

const targetedAnswersHeader = "# Activated rows that must name a target and declare no answer kind (#10093).\n" +
	"# Only shrinks: declare Purpose.Answers on a row, then delete its line.\n" +
	"# See internal/cards/effects/tests/a/answers_targeted_declared_test.go.\n"

func writeTargetedAnswersFile(t *testing.T, lines []string) {
	t.Helper()
	sort.Strings(lines)
	body := targetedAnswersHeader + strings.Join(lines, "\n") + "\n"
	if err := os.WriteFile(targetedAnswersFile, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestTargetedRowsDeclareAnswers(t *testing.T) {
	want := wantTargetedAnswersLines(t)
	listed, exists := readTargetedAnswersFile(t)
	if *updateTargetedAnswers {
		if !exists {
			// Bootstrap only: the list is written whole once.
			all := make([]string, 0, len(want))
			for l := range want {
				all = append(all, l)
			}
			writeTargetedAnswersFile(t, all)
			t.Logf("wrote %d lines", len(all))
			return
		}
		var keep []string
		for _, l := range listed {
			if want[l] {
				keep = append(keep, l)
			}
		}
		writeTargetedAnswersFile(t, keep)
		listed = keep
	}
	if !exists && !*updateTargetedAnswers {
		t.Fatalf("%s is missing", targetedAnswersFile)
	}
	seen := map[string]bool{}
	var dup, stale, missing []string
	for _, l := range listed {
		if seen[l] {
			dup = append(dup, l)
		}
		seen[l] = true
		if !want[l] {
			stale = append(stale, l)
		}
	}
	for l := range want {
		if !seen[l] {
			missing = append(missing, l)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("%d activated rows must name a target and declare no answer kind, so smart auto-pass stops their controller under every opponent's item, end step and combat (#10093). Declare Purpose.Answers on each (docs/adding-cards.md, \"Declaring what an ability answers\"):\n  %s",
			len(missing), strings.Join(missing, "\n  "))
	}
	if len(stale) > 0 {
		t.Errorf("%d lines of %s are stale (the row declares now, or is gone): delete them, or run with -args -update-targeted-answers:\n  %s",
			len(stale), targetedAnswersFile, strings.Join(stale, "\n  "))
	}
	if len(dup) > 0 {
		t.Errorf("listed twice:\n  %s", strings.Join(dup, "\n  "))
	}
	if !sort.StringsAreSorted(listed) {
		t.Errorf("%s is not sorted", targetedAnswersFile)
	}
	if len(listed) > targetedAnswersCeiling {
		t.Errorf("%s has %d lines, over targetedAnswersCeiling (%d): the list only shrinks", targetedAnswersFile, len(listed), targetedAnswersCeiling)
	}
	if len(listed) < targetedAnswersCeiling {
		t.Errorf("%s has %d lines: lower targetedAnswersCeiling from %d to %d", targetedAnswersFile, len(listed), targetedAnswersCeiling, len(listed))
	}
	t.Logf("%d undeclared targeting rows listed", len(listed))
}
