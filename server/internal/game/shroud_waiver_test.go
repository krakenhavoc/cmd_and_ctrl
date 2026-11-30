package game

import (
	"testing"

	"github.com/google/uuid"
)

// shroud_waiver_test.go — #5635: "can be the target of spells and
// abilities controlled by target player as though it didn't have shroud"
// (Autumn Willow). CR 702.18a: "Shroud means 'This permanent or player
// can't be the target of spells or abilities.'"

func canTargetForShroudTest(g *Game, id, by uuid.UUID) bool {
	var ok bool
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		ok = g.canBeTargetedByLocked(findBattlefieldCard(g, id), ZoneBattlefield, TargetSource{Controller: by})
	})
	return ok
}

// The record waives shroud for its named player only, keeps the keyword,
// and does not touch hexproof.
func TestShroudWaiverIsForOnePlayer(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	a, b, c := g.Seats[0], g.Seats[1], g.Seats[2]
	willow := pushProtectedCreature(g, a, "Willow", "shroud")
	ask := func(by uuid.UUID) bool { return canTargetForShroudTest(g, willow, by) }
	if ask(a.ID) || ask(b.ID) {
		t.Fatal("a shrouded permanent was targetable before any waiver")
	}
	registerScopedEffectForTest(t, g, willow, []Mod{WaiveShroudForPlayerMod(b.ID)}, Duration{Kind: UntilEndOfTurn})
	if !ask(b.ID) {
		t.Error("the named player cannot target the permanent")
	}
	if ask(a.ID) || ask(c.ID) {
		t.Error("a player the waiver does not name can target the permanent")
	}
	// A hexproof creature is not covered by a shroud waiver.
	g.WithWriteLock(func() {
		findBattlefieldCard(g, willow).Keywords = []string{"shroud", "hexproof"}
		g.BumpLayerVersionForTest()
	})
	if ask(b.ID) {
		t.Error("a shroud waiver waived an opponent's hexproof")
	}
}

// A waiver with no player is a programming error, refused on registration.
func TestShroudWaiverNeedsAPlayer(t *testing.T) {
	if hexproofModProblem(Mod{Kind: ModWaiveShroud}) == "" {
		t.Error("a waiveShroud mod with no player was accepted")
	}
	if hexproofModProblem(WaiveShroudForPlayerMod(uuid.New())) != "" {
		t.Error("a waiveShroud mod naming a player was refused")
	}
}

// The record rides a restore point (additive, #522).
func TestShroudWaiverRoundTrips(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	a, b := g.Seats[0], g.Seats[1]
	willow := pushProtectedCreature(g, a, "Willow", "shroud")
	registerScopedEffectForTest(t, g, willow, []Mod{WaiveShroudForPlayerMod(b.ID)}, Duration{Kind: UntilEndOfTurn})
	_, restored := roundTrip(t, g)
	if !canTargetForShroudTest(restored, willow, b.ID) || canTargetForShroudTest(restored, willow, a.ID) {
		t.Error("the waiver did not survive a restore point")
	}
}
