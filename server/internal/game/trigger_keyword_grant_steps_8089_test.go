package game

import "testing"

// trigger_keyword_grant_steps_8089_test.go — #8089: the steps ADR 0018's
// eighty-eighth to ninety-seventh amendments read (#8508, #8581, #8648,
// #8674, #8673, #8617, #8741, #8742, #8489) are on neither of the keyword
// write class's lists, alone or after a step that is, so an item with one
// keeps the prompt beside a keyword grant.
func TestTheNewestStepsAreNotKnownToReadNoKeyword(t *testing.T) {
	draw := FootprintStep{Kind: FootprintDraw, N: 1}
	if !keywordBlindSteps([]FootprintStep{draw}) {
		t.Fatal("a plain draw should be on the list; the cases below would prove nothing")
	}
	for _, k := range []FootprintKind{
		FootprintMayPayMana, FootprintPumpOtherAttackers, FootprintSubjectDamagesTarget,
		FootprintNextSpellPromise, FootprintReturnTargetByExperience, FootprintCondition,
		FootprintEvolve, FootprintKeywordOnSubject, FootprintTransformSourceAtCounters,
		FootprintSacrificeSource, FootprintUntapCounteredYouControl, FootprintManifest,
		FootprintCounterOnDamager, FootprintDamageOtherOpponents, FootprintDamagedPlayerLosesHalfLife,
		FootprintGainControlOfDamagedPlayersArtifacts, FootprintRemoveCounterFromDamagedPlayersExile,
		FootprintPayEnergy, FootprintCreateTokenCopyOfTarget,
	} {
		s := FootprintStep{Kind: k, N: 1}
		if keywordBlindSteps([]FootprintStep{s}) || keywordBlindSteps([]FootprintStep{draw, s}) || keywordBlindSteps([]FootprintStep{s, draw}) {
			t.Errorf("%s: counted as a step that reads no keyword", k)
		}
		if keywordTieSteps([]FootprintStep{s}) {
			t.Errorf("%s: counted as a step that commutes with a grant on the same creature", k)
		}
	}
}
