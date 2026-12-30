package game

import (
	"testing"

	"github.com/google/uuid"
)

// #9903: a declared grant may give indestructible beside the combat
// keywords; any other keyword left out of combatOnlyGrantKeywords keeps
// the grant undescribed.
func TestGrantKeywordsDescribedIndestructible(t *testing.T) {
	for _, tc := range []struct {
		kws             []string
		ok, indestructe bool
	}{
		{[]string{"trample"}, true, false},
		{[]string{"indestructible"}, true, true},
		{[]string{"trample", "indestructible"}, true, true},
		{[]string{"hexproof"}, false, false},
		{[]string{"indestructible", "lifelink"}, false, false},
		{nil, false, false},
	} {
		ok, ind := grantKeywordsDescribed(tc.kws)
		if ok != tc.ok || ind != tc.indestructe {
			t.Errorf("%v: (%v, %v), want (%v, %v)", tc.kws, ok, ind, tc.ok, tc.indestructe)
		}
	}
}

// A target among the grant's creatures, or any target beside a token
// copy's static grant, is not outside the grant.
func TestTargetsOutsideGrant(t *testing.T) {
	mine, theirs := uuid.New(), uuid.New()
	grant := &triggerAccess{keywordSet: true, writes: map[uuid.UUID]bool{mine: true}, reads: map[uuid.UUID]bool{mine: true}}
	at := func(id uuid.UUID) *StackItem { return &StackItem{Targets: []TargetRef{{Kind: TargetCard, ID: id}}} }
	if !targetsOutsideGrant(at(theirs), grant) {
		t.Error("an opponent's creature is outside a grant to my creatures")
	}
	if targetsOutsideGrant(at(mine), grant) {
		t.Error("my creature is inside the grant")
	}
	static := &triggerAccess{keywordStatic: true}
	if targetsOutsideGrant(at(theirs), static) {
		t.Error("a token copy's static grant reaches creatures that come later")
	}
	if !targetsOutsideGrant(&StackItem{}, grant) {
		t.Error("an item with no target is outside the grant")
	}
}

// Tapping, energy and a team pump that lowers nothing tie with a keyword
// grant; a team pump that lowers is never declared, and an energy payment
// ties only as what it pays for does.
func TestKeywordTieStepsTapsAndPayments(t *testing.T) {
	ok := [][]FootprintStep{
		{{Kind: FootprintTapTargets}},
		{{Kind: FootprintPumpEachCreature, N: 2}},
		{{Kind: FootprintPayEnergy, N: 2, Paid: []FootprintStep{{Kind: FootprintCounterOnSource, N: 1, Counter: CounterPlusOne}, {Kind: FootprintTapTargets}}}},
	}
	for _, s := range ok {
		if !keywordTieSteps(s) {
			t.Errorf("%v: want a tie step", s)
		}
	}
	bad := [][]FootprintStep{
		{{Kind: FootprintPumpEachCreature, N: -1}},
		{{Kind: FootprintPayEnergy, N: 2, Paid: []FootprintStep{{Kind: FootprintDraw, N: 1}}}},
		{{Kind: FootprintUntapTargets}},
	}
	for _, s := range bad {
		if keywordTieSteps(s) {
			t.Errorf("%v: want no tie step", s)
		}
	}
	if !keywordBlindSteps([]FootprintStep{{Kind: FootprintPayEnergy, N: 2, Paid: []FootprintStep{{Kind: FootprintDraw, N: 1}}}}) {
		t.Error("an energy payment for a draw reads no keyword")
	}
	if !keywordBlindSteps([]FootprintStep{{Kind: FootprintAddMana, N: 1, PerAttacker: true}}) {
		t.Error("mana counted off attackers reads no keyword")
	}
}

// #8852: a team pump narrowed to the attackers with a keyword (Kangee, Sky
// Warden's flying attackers) reads that keyword, so it is no tie with a
// keyword grant and not keyword blind.
func TestKeywordNarrowedAttackerPumpReadsAKeyword(t *testing.T) {
	s := []FootprintStep{{Kind: FootprintPumpEachCreature, N: 2, Attacking: true, WithKeyword: "flying"}}
	if keywordTieSteps(s) {
		t.Error("a pump of the attackers with flying ties with a keyword grant")
	}
	if keywordBlindSteps(s) {
		t.Error("a pump of the attackers with flying reads no keyword")
	}
	if !keywordTieSteps([]FootprintStep{{Kind: FootprintPumpEachCreature, N: 2, Attacking: true}}) {
		t.Error("a pump of every attacker no longer ties")
	}
}
