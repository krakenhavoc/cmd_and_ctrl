package game

import "testing"

// attack_player_after_turn_test.go — #5630: Taunt's "During target
// player's next turn, creatures that player controls attack you if able".
// CR 508.1d: the active player checks each creature they control for
// requirements ("effects that say a creature attacks if able"). The
// player requirement (ModAttackPlayerIfAble) takes the turn stamp
// ModAttackPermanentIfAble has: held back in the turn it was made in,
// binding from the next, and obeyed only by attacking that player.

func TestAttackPlayerRequirementIsHeldBackUntilALaterTurn(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	walker := pushPlaneswalkerForTest(g, opp.ID, "Test Walker", 5)
	bear := pushKeywordCreature(t, g, me, 2, 2)
	registerScopedEffectForTest(t, g, bear, []Mod{AttackPlayerIfAbleAfterTurnMod(opp.ID, g.Turn.Seq)}, IndefiniteDuration())
	advanceIntoStep(t, g, StepDeclareAttackers)
	if err := g.PassPriority(); err != nil {
		t.Fatalf("the turn it was made in: %v, want nothing owed yet", err)
	}
	advanceToSeatStep(t, g, 0, StepDeclareAttackers, true)
	requirementErr(t, func() error { _, err := g.AdvanceStep(); return err }())
	// An attack on that player's planeswalker does not obey it.
	requirementErr(t, g.DeclareAttacker(bear, walker))
	if err := g.DeclareAttacker(bear, opp.ID); err != nil {
		t.Fatalf("attack the named player: %v", err)
	}
	if err := g.PassPriority(); err != nil {
		t.Fatalf("pass with the requirement obeyed: %v", err)
	}
}

func TestAttackPlayerRequirementStampIsChecked(t *testing.T) {
	g := newActiveGame(t)
	if attackPermanentModProblem(AttackPlayerIfAbleAfterTurnMod(g.Seats[1].ID, 4)) != "" {
		t.Error("a stamped player requirement was refused")
	}
	if attackPermanentModProblem(Mod{Kind: ModAttackPlayerIfAble, Player: g.Seats[1].ID, AfterTurn: -1}) == "" {
		t.Error("a negative stamp was accepted")
	}
	if attackPermanentModProblem(Mod{Kind: ModAddAttackRequirement, AfterTurn: 2}) == "" {
		t.Error("a stamp on the plain requirement was accepted")
	}
}
