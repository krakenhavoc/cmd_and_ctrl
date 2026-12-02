package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_c026_test.go — GAP4 batch c026 (#5579, #5585, #5642, #5574,
// #5639): each test plays the real catalog entry through the real cast,
// activation and trigger paths.

const (
	oldC026WhiteKnight = "ddb021df-ae4a-4ac1-8353-d0b375761714"
	oldC026Numot       = "1c6d4322-1588-4fc2-a60a-5b5e724638c5"
	oldC026Barrier     = "90cd8274-3f21-4b78-8910-dcaa5f8fe25d"
)

func TestOldC026CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldC026WhiteKnight: "White Knight",
		oldC026Numot:       "Numot, the Devastator",
		oldC026Barrier:     "Relic Barrier",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

// --- White Knight ---

func TestOldC026WhiteKnightHasFirstStrikeAndProtectionFromBlack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	knight := effectstest.B12Push(g, me.ID, "White Knight", "Creature — Human Knight", oldC026WhiteKnight, 2, 2)
	for _, kw := range []string{"first strike", "protection from black"} {
		if !effectstest.HasEffectiveKeyword(t, g, knight, kw) {
			t.Errorf("White Knight has no %s", kw)
		}
	}
	if effectstest.HasEffectiveKeyword(t, g, knight, "protection from white") {
		t.Error("White Knight has protection from white")
	}
	_ = opp
}

// --- Relic Barrier ---

func TestOldC026RelicBarrierTapsTargetArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	barrier := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Relic Barrier", OracleID: oldC026Barrier, TypeLine: "Artifact"})
	rock := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Rock", TypeLine: "Artifact"})
	bear := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	if err := g.ActivateCatalogAbility(me.ID, barrier, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Fatal("a nonartifact creature was a legal target")
	}
	effectstest.ApaActivate(t, g, me, barrier, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(rock)})
	if !effectstest.ApaLive(g, rock).Tapped {
		t.Error("the target artifact is untapped")
	}
	if !effectstest.ApaLive(g, barrier).Tapped {
		t.Error("Relic Barrier did not tap as its cost")
	}
	if err := g.ActivateCatalogAbility(me.ID, barrier, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(rock)}); err == nil {
		t.Error("a tapped Relic Barrier activated again")
	}
}

// --- Numot, the Devastator ---

func oldC026NumotHit(t *testing.T, pay bool, pick func(a, b, c uuid.UUID) []uuid.UUID) (*game.Game, [3]uuid.UUID, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	numot := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Numot, the Devastator", OracleID: oldC026Numot,
		TypeLine: "Legendary Creature — Dragon", Power: 6, Toughness: 6, Keywords: []string{"flying"}, Colors: []string{"U", "R", "W"}})
	lands := [3]uuid.UUID{
		effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Plains", TypeLine: "Basic Land — Plains"}),
		effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Island", TypeLine: "Basic Land — Island"}),
		effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Mountain", TypeLine: "Basic Land — Mountain"}),
	}
	effectstest.AttackWith(t, g, opp.ID, numot)
	targetPick := effectstest.LatestPickTarget(g, me.ID)
	if targetPick == nil {
		t.Fatal("no target prompt for Numot's trigger")
	}
	if targetPick.PickTargetMin != 0 || targetPick.PickTargetMax != 2 {
		t.Errorf("target bounds %d..%d, want 0..2", targetPick.PickTargetMin, targetPick.PickTargetMax)
	}
	var refs []game.TargetRef
	for _, id := range pick(lands[0], lands[1], lands[2]) {
		refs = append(refs, game.TargetRef{Kind: game.TargetCard, ID: id})
	}
	if err := g.ResolvePickTargets(targetPick.ID, me.ID, refs); err != nil {
		t.Fatalf("ResolvePickTargets: %v", err)
	}
	effectstest.ApaMana(me, "R", "R", "R")
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, pay)
	return g, lands, opp
}

func oldC026OnBattlefield(g *game.Game, id uuid.UUID) bool {
	found := false
	g.ReadSnapshot(func() { found = effectstest.FindBattlefieldCardForTest(g, id) != nil })
	return found
}

func TestOldC026NumotPaidDestroysUpToTwoTargetLands(t *testing.T) {
	g, lands, opp := oldC026NumotHit(t, true, func(a, _, c uuid.UUID) []uuid.UUID { return []uuid.UUID{a, c} })
	effectstest.PassPriorityAroundTable(t, g)
	if oldC026OnBattlefield(g, lands[0]) || oldC026OnBattlefield(g, lands[2]) {
		t.Error("a target land survived the paid trigger")
	}
	if !oldC026OnBattlefield(g, lands[1]) {
		t.Error("the untargeted land was destroyed")
	}
	if opp.Life != 40-6 {
		t.Errorf("the opponent is at %d, want 34", opp.Life)
	}
}

func TestOldC026NumotDeclinedDestroysNothing(t *testing.T) {
	g, lands, _ := oldC026NumotHit(t, false, func(a, b, _ uuid.UUID) []uuid.UUID { return []uuid.UUID{a, b} })
	effectstest.PassPriorityAroundTable(t, g)
	for i, id := range lands {
		if !oldC026OnBattlefield(g, id) {
			t.Errorf("land %d was destroyed though {2}{R} was declined", i)
		}
	}
}
