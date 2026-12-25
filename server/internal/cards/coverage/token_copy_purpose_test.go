package coverage

import (
	"regexp"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/oracletext"
)

// printedTokenCopy is a whole line that only makes a token that's a plain
// copy of its target. "Create a token that's a copy of target creature,
// except it isn't legendary" has more to say and does not match; what
// follows in the same line (Rite of Replication's kicker) may. A
// permanent's ability starts its line with a cost or a trigger condition,
// and a mode with a bullet, so only a spell's own instruction matches.
var printedTokenCopy = regexp.MustCompile(`^create a token that's a copy of target [^.,]*(?:, creature, or land)?\.(.*)$`)

// printedHasteCopy is the red "copy with haste" spell (#8072): Heat
// Shimmer, Electroduplicate, Kindle the Inner Flame, Molten Duplication and
// Twinflame. Its exception only adds haste, an end-step sacrifice or exile,
// or the artifact type, so the copy keeps every supertype and meets the
// legend rule as a plain copy does. An exception that says anything else
// ("isn't legendary", another ability) does not match.
var printedHasteCopy = regexp.MustCompile(`^(?:choose any number of target creatures you control\. for each of them, )?create a token that's a copy of (?:target [^.,]*|that creature), except (?:it has haste\.|it has haste and "at the beginning of the end step, (?:sacrifice|exile) this token\."$|it's an artifact in addition to its other types\.)`)

// printedCopiesWithAbility is "create X tokens that are copies of target
// creature you control, except they have" one more ability (Aggressive
// Biomancy, #8072): each copy keeps the name and the supertypes, so the
// legend rule meets them as plain copies.
var printedCopiesWithAbility = regexp.MustCompile(`^create (?:x|two|three) tokens that are copies of target [^.,]*(?:\.$|, except they have ")`)

// TestMakesTokenCopyMatchesThePrintedCard holds
// TargetPurpose.MakesTokenCopy (#7575) to the printed card, both ways: a
// spell in the catalog whose own line is the plain copy, or the copy with
// haste (#8072), declares it, and no other card does. A modal card's modes, and a copy the
// same line goes on to change or remove, are left undeclared.
func TestMakesTokenCopyMatchesThePrintedCard(t *testing.T) {
	fx := loadOracleFixture(t)
	declared := 0
	for _, s := range effects.All() {
		base, _, _ := strings.Cut(s.OracleID, "#")
		card, ok := fx[base]
		if !ok {
			continue
		}
		want := false
		for _, f := range card.AllFaces() {
			if f.Name != s.Name && len(card.AllFaces()) > 1 {
				continue
			}
			for _, line := range strings.Split(f.Text, "\n") {
				text := strings.ToLower(strings.TrimSpace(oracletext.StripReminder(line)))
				m := printedTokenCopy.FindStringSubmatch(text)
				if printedHasteCopy.MatchString(text) || printedCopiesWithAbility.MatchString(text) {
					want = true
				}
				// Mythos of Illuna's copy may have an ability that fights.
				if m != nil && !strings.Contains(m[1], "except") && !strings.Contains(m[1], "sacrifice") {
					want = true
				}
			}
		}
		got := false
		for _, e := range s.Purpose.Targets.List() {
			got = got || e.MakesTokenCopy
		}
		if got != want {
			t.Errorf("%s declares MakesTokenCopy %v, the printed card says %v", s.Name, got, want)
		}
		if want {
			declared++
		}
	}
	if declared == 0 {
		t.Fatal("no catalog card prints the copy: the guard reads nothing")
	}
}
