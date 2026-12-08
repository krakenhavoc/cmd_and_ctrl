package game

import (
	"testing"

	"github.com/google/uuid"
)

// divide_among_defender_test.go — S82 seam S10-19 (#6479): Butcher Orgg's
// "You may assign this creature's combat damage divided as you choose among
// defending player and/or any number of creatures they control."

const orggOracle = "test-butcher-orgg"

func withOrggHook(t *testing.T) {
	t.Helper()
	prev := CatalogDividesAmongDefender
	CatalogDividesAmongDefender = func(key string) bool { return key == orggOracle }
	t.Cleanup(func() { CatalogDividesAmongDefender = prev })
}

func pushOrgg(t *testing.T, g *Game, owner *Player, keywords ...string) uuid.UUID {
	t.Helper()
	id := pushCombatant(t, g, owner, "Butcher Orgg", 6, 6, keywords...)
	setAssignOracle(g, id, orggOracle)
	return id
}

func orggEntries(ids []uuid.UUID, amounts map[uuid.UUID]int) []DamageAssignmentEntry {
	out := make([]DamageAssignmentEntry, 0, len(ids))
	for _, id := range ids {
		out = append(out, DamageAssignmentEntry{BlockerID: id, Amount: amounts[id]})
	}
	return out
}

// Unblocked, it divides among the defending player and a creature that is
// not blocking; no creature is owed lethal damage first.
func TestButcherOrggDividesUnblockedDamage(t *testing.T) {
	withOrggHook(t)
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	orgg := pushOrgg(t, g, me)
	bear := pushCombatant(t, g, opp, "Bear", 2, 2)
	wall := pushCombatant(t, g, opp, "Wall", 0, 5)
	declareAttacks(t, g, orgg)
	advanceIntoStep(t, g, StepCombatDamage)
	choice := damageChoice(g)
	if choice == nil || choice.Chooser != me.ID {
		t.Fatalf("prompt = %+v, want the Orgg's controller asked", choice)
	}
	f := choice.DamageAssignment
	if !f.AmongDefender || f.DefendingPlayer != opp.ID || f.UsualTarget != uuid.Nil || len(f.BlockerIDs) != 2 || f.AllowTrample {
		t.Fatalf("frame = %+v, want a division among the defender's two creatures and the player", *f)
	}
	if err := g.ResolveDamageAssignment(choice.ID, me.ID, orggEntries(f.BlockerIDs, map[uuid.UUID]int{bear: 2, wall: 1}), 4); err == nil {
		t.Fatal("a division of 7 from a 6-power attacker was accepted")
	}
	if err := g.ResolveDamageAssignment(choice.ID, me.ID, orggEntries(f.BlockerIDs, map[uuid.UUID]int{bear: 2, wall: 1}), 3); err != nil {
		t.Fatalf("divide 2/1/3: %v", err)
	}
	if findBattlefieldCard(g, bear) != nil {
		t.Error("the Bear took 2 and survived")
	}
	if got := damageOn(g, wall); got != 1 {
		t.Errorf("the Wall has %d damage, want 1", got)
	}
	if opp.Life != StartingLife-3 {
		t.Errorf("the defender lost %d life, want 3", StartingLife-opp.Life)
	}
}

// Blocked, it may still put everything on the player, and the blocker is
// owed nothing.
func TestButcherOrggBlockedMayHitThePlayer(t *testing.T) {
	withOrggHook(t)
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	orgg := pushOrgg(t, g, me)
	bear := pushCombatant(t, g, opp, "Bear", 2, 2)
	declareAttacks(t, g, orgg)
	if err := block(t, g, bear, orgg); err != nil {
		t.Fatal(err)
	}
	advanceIntoStep(t, g, StepCombatDamage)
	choice := damageChoice(g)
	if choice == nil || !choice.DamageAssignment.AmongDefender {
		t.Fatalf("prompt = %+v, want the Orgg's division", choice)
	}
	f := choice.DamageAssignment
	if len(f.BlockerIDs) != 1 || f.BlockerIDs[0] != bear {
		t.Fatalf("recipients = %v, want the blocker", f.BlockerIDs)
	}
	if err := g.ResolveDamageAssignment(choice.ID, me.ID, orggEntries(f.BlockerIDs, nil), 6); err != nil {
		t.Fatalf("all to the player: %v", err)
	}
	if opp.Life != StartingLife-6 || damageOn(g, bear) != 0 {
		t.Errorf("defender life %d, bear damage %d; want 6 to the player and none to the bear", opp.Life, damageOn(g, bear))
	}
}

// Nothing to ask: unblocked, at a player who controls no creature.
func TestButcherOrggAsksNothingWhenItChangesNothing(t *testing.T) {
	withOrggHook(t)
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	orgg := pushOrgg(t, g, me)
	declareAttacks(t, g, orgg)
	advanceIntoStep(t, g, StepCombatDamage)
	if c := damageChoice(g); c != nil {
		t.Fatalf("asked %+v", c)
	}
	if opp.Life != StartingLife-6 {
		t.Errorf("defender life %d, want %d", opp.Life, StartingLife-6)
	}
}

// Attacking a planeswalker: the player share goes to the walker's
// controller, never the walker; all of it on the walker is the ordinary
// assignment, and part of it on the walker is refused.
func TestButcherOrggAttackingAPlaneswalker(t *testing.T) {
	withOrggHook(t)
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	orgg := pushOrgg(t, g, me)
	walker := pushPlaneswalkerForTest(g, opp.ID, "Test Walker", 10)
	advanceIntoStep(t, g, StepDeclareAttackers)
	if err := g.DeclareAttacker(orgg, walker); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	advanceIntoStep(t, g, StepDeclareBlockers)
	advanceIntoStep(t, g, StepCombatDamage)
	choice := damageChoice(g)
	if choice == nil {
		t.Fatal("no prompt for an Orgg attacking a planeswalker")
	}
	f := choice.DamageAssignment
	if f.UsualTarget != walker || len(f.BlockerIDs) != 1 || f.BlockerIDs[0] != walker || f.DefendingPlayer != opp.ID {
		t.Fatalf("frame = %+v, want the walker as the ordinary answer", *f)
	}
	if err := g.ResolveDamageAssignment(choice.ID, me.ID, orggEntries(f.BlockerIDs, map[uuid.UUID]int{walker: 2}), 4); err == nil {
		t.Fatal("part on the walker and part on the player was accepted")
	}
	if err := g.ResolveDamageAssignment(choice.ID, me.ID, orggEntries(f.BlockerIDs, nil), 6); err != nil {
		t.Fatalf("all to the defending player: %v", err)
	}
	if opp.Life != StartingLife-6 || counterOn(g, walker, CounterLoyalty) != 10 {
		t.Errorf("defender life %d, walker loyalty %d; want 6 to the player and the walker untouched", opp.Life, counterOn(g, walker, CounterLoyalty))
	}
}

// The ordinary answer at a planeswalker: all of it on the walker.
func TestButcherOrggUsualAssignmentToAPlaneswalker(t *testing.T) {
	withOrggHook(t)
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	orgg := pushOrgg(t, g, me)
	walker := pushPlaneswalkerForTest(g, opp.ID, "Test Walker", 10)
	advanceIntoStep(t, g, StepDeclareAttackers)
	if err := g.DeclareAttacker(orgg, walker); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	advanceIntoStep(t, g, StepDeclareBlockers)
	advanceIntoStep(t, g, StepCombatDamage)
	choice := damageChoice(g)
	if choice == nil {
		t.Fatal("no prompt")
	}
	f := choice.DamageAssignment
	if err := g.ResolveDamageAssignment(choice.ID, me.ID, orggEntries(f.BlockerIDs, map[uuid.UUID]int{walker: 6}), 0); err != nil {
		t.Fatalf("all to the walker: %v", err)
	}
	if opp.Life != StartingLife || counterOn(g, walker, CounterLoyalty) != 4 {
		t.Errorf("defender life %d, walker loyalty %d; want the walker at 4", opp.Life, counterOn(g, walker, CounterLoyalty))
	}
}

// Without the ability nothing changes: a blocked 6/6 owes its blocker
// lethal before trample, and an unblocked one is not asked.
func TestWithoutButcherOrggsAbilityNothingIsAsked(t *testing.T) {
	withOrggHook(t)
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	beast := pushCombatant(t, g, me, "Beast", 6, 6)
	pushCombatant(t, g, opp, "Bear", 2, 2)
	declareAttacks(t, g, beast)
	advanceIntoStep(t, g, StepCombatDamage)
	if c := damageChoice(g); c != nil {
		t.Fatalf("asked %+v", c)
	}
}
