package game

import "testing"

// melee_team_8692_test.go — #8692: under shared team turns both teammates
// attack (CR 805.10b), and each one's melee counts the opponents that
// player attacked with a creature this combat (CR 702.121a): a teammate's
// melee is not zero, and a teammate's attack is not the active seat's.
func TestMeleeAtATeamTableCountsEachTeammatesOwnAttacks(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	me, mate, o1, o2 := g.Seats[0], g.Seats[1], g.Seats[2], g.Seats[3]
	if !g.AreTeammates(me.ID, mate.ID) || g.AreTeammates(me.ID, o1.ID) {
		t.Fatal("seats 0 and 1 are not one team against 2 and 3")
	}
	var mine, mates, matesOther = meleeAttackerForTest(g, me.ID, KeywordMelee), meleeAttackerForTest(g, mate.ID, KeywordMelee), meleeAttackerForTest(g, mate.ID)
	advanceToStepOfSeat(t, g, 0, StepDeclareAttackers)
	// The active seat attacks one opponent; its teammate attacks both.
	declareAt(t, g, mine, o1.ID)
	if err := g.PassPriority(); err != nil {
		t.Fatalf("the active seat's pass: %v", err)
	}
	declareAt(t, g, mates, o1.ID)
	declareAt(t, g, matesOther, o2.ID)
	if err := g.PassPriority(); err != nil {
		t.Fatalf("the teammate's pass: %v", err)
	}
	if n := len(meleeItems(g)); n != 2 {
		t.Fatalf("%d melee triggers, want one for each teammate's melee creature", n)
	}
	resolveMeleeItems(t, g, 2)
	if ch := scopedEffectChar(t, g, mine); ch.Power != 3 || ch.Toughness != 3 {
		t.Errorf("the active seat's melee creature is %d/%d, want 3/3: it attacked one opponent, its teammate's attack is not its own", ch.Power, ch.Toughness)
	}
	if ch := scopedEffectChar(t, g, mates); ch.Power != 4 || ch.Toughness != 4 {
		t.Errorf("the teammate's melee creature is %d/%d, want 4/4: the teammate attacked two opponents", ch.Power, ch.Toughness)
	}
}
