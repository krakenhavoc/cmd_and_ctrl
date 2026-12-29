package game

import (
	"slices"
	"testing"
)

// emperor_ability_targets_test.go: #10169. A "target spell or ability"
// or "target activated or triggered ability" picker at an Emperor
// table lists only the ability items whose controller is within the
// chooser's range of influence (CR 801.4, ADR 0250). The legality
// check already refused the rest, so before #10169 the list offered a
// Deflecting Swat at an out-of-range emperor's goad that the cast then
// refused as an illegal target (data172, seed 17220300 T11).
func TestEmperorAbilityTargetsListOnlyAbilitiesWithinRange(t *testing.T) {
	g := newEmperorGame(t)
	advanceTo(t, g, StepPrecombatMain)
	// Chair 3 is team 2's general, range 1: it reaches chairs 2 and 4.
	// Chair 1 is team 1's emperor, two seats away.
	general := g.Seats[3]
	far := announceAbility(t, g, g.Seats[1], pushStackTargetPermanent(g, g.Seats[1], "Far Rock"), "the far emperor's ability")
	near := announceAbility(t, g, g.Seats[2], pushStackTargetPermanent(g, g.Seats[2], "Near Rock"), "the near general's ability")

	for _, spec := range []*TargetSpec{spellOrAbilitySpec(), abilityOnlySpec()} {
		var lt LegalTargets
		var farLegal, nearLegal bool
		g.WithWriteLock(func() {
			src := SourceChooser(general.ID)
			lt = g.legalTargetsLocked(src, spec)
			farLegal = g.targetLegalLocked(src, spec, TargetRef{Kind: TargetCard, ID: far.ID})
			nearLegal = g.targetLegalLocked(src, spec, TargetRef{Kind: TargetCard, ID: near.ID})
		})
		if slices.Contains(lt.Cards, far.ID) {
			t.Errorf("%s: the picker offers the ability of the emperor out of range: %v", spec.Mode, lt.Cards)
		}
		if !slices.Contains(lt.Cards, near.ID) {
			t.Errorf("%s: the picker leaves out the ability of the general in range: %v", spec.Mode, lt.Cards)
		}
		if farLegal || !nearLegal {
			t.Errorf("%s: the legality check moved: far %v, near %v (want false, true)", spec.Mode, farLegal, nearLegal)
		}
	}

	// The far emperor's own teammate on chair 0 is a general too, one
	// seat from chair 1, so it is offered the same ability.
	var lt LegalTargets
	g.WithWriteLock(func() {
		lt = g.legalTargetsLocked(SourceChooser(g.Seats[0].ID), abilityOnlySpec())
	})
	if !slices.Contains(lt.Cards, far.ID) || slices.Contains(lt.Cards, near.ID) {
		t.Errorf("chair 0 (range 1) should see chair 1's ability and not chair 2's: %v", lt.Cards)
	}
}
