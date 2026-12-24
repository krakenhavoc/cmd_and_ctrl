package coverage

import (
	"regexp"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// enters_steals_purpose_test.go — #7654: Purpose.EntersSteals is held to
// the printed words in both directions.

// entersStealWords is an enters trigger that is nothing but a lasting
// steal of one target permanent (an Equipment may be attached to the
// thief besides); its groups are the kicker condition, what
// the clause can target and the mana value X limit.
var entersStealWords = regexp.MustCompile(`(?m)^(?:[A-Z][\w ]+ — )?When (?:this \w+|[^\n,]*?) enters, (if it was kicked, )?gain control of target ([a-z ]+?)( with mana value X or less)?(?: an opponent controls)?(?: for as long as [^\n.]*)?\.(?: If that artifact is an Equipment, attach it to this creature\.)?$`)

// entersStealKinds is each clause the declaration can express; a narrower
// one (a noncreature artifact) declares nothing.
var entersStealKinds = map[string]string{
	"artifact":                 "artifact",
	"creature":                 "creature",
	"creature or planeswalker": "creature,planeswalker",
}

func TestEntersStealsMatchesThePrintedCard(t *testing.T) {
	fx := loadOracleFixture(t)
	declared := 0
	for _, spec := range effects.All() {
		p, kicked := spec.Purpose, false
		if p.Kicked != nil && p.Kicked.EntersSteals != "" {
			p, kicked = *p.Kicked, true
		}
		if p.EntersSteals != "" {
			declared++
		}
		base, _, _ := strings.Cut(spec.OracleID, "#")
		want, wantKicked, wantX := "", false, false
		card, ok := fx[base]
		if ok {
			for _, f := range card.AllFaces() {
				if m := entersStealWords.FindStringSubmatch(f.Text); m != nil {
					if want = entersStealKinds[m[2]]; want != "" {
						wantKicked, wantX = m[1] != "", m[3] != ""
					}
				}
			}
		}
		if p.EntersSteals != want || kicked != wantKicked || p.EntersStealsUpToX != wantX {
			t.Errorf("%s declares EntersSteals %q (kicked %v, up to X %v), its printed enters trigger gives %q (%v, %v)",
				spec.Name, p.EntersSteals, kicked, p.EntersStealsUpToX, want, wantKicked, wantX)
		}
	}
	if declared == 0 {
		t.Error("no card declares EntersSteals")
	}
}

// tokenDoublerWords is the replacement DoublesTokens declares: every kind
// of token, its controller's only, twice that many, always (Kaya, Geist
// Hunter's lasts a turn).
var tokenDoublerWords = regexp.MustCompile(`(?m)^If (?:one or more tokens would be created under your control, twice that many of those tokens are created instead|an effect would create one or more tokens under your control, it creates twice that many of those tokens instead|you would create one or more tokens, instead create twice that many(?: of those tokens)?)`)

func TestDoublesTokensMatchesThePrintedCard(t *testing.T) {
	fx := loadOracleFixture(t)
	declared := 0
	for _, spec := range effects.All() {
		if spec.Purpose.DoublesTokens {
			declared++
		}
		base, _, _ := strings.Cut(spec.OracleID, "#")
		want := false
		if card, ok := fx[base]; ok && len(card.AllFaces()) == 1 {
			want = tokenDoublerWords.MatchString(card.AllFaces()[0].Text)
		}
		if spec.Purpose.DoublesTokens != want {
			t.Errorf("%s declares DoublesTokens %v, its printed text gives %v", spec.Name, spec.Purpose.DoublesTokens, want)
		}
	}
	if declared == 0 {
		t.Error("no card declares DoublesTokens")
	}
}
