package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 gap8 g054, seam S8-32 (#6479): the layer locks.

const (
	seam832JustALilGuy = "685f8e69-4086-4dcc-8e20-bdde069732ea"
	seam832Margle      = "1b7d03d5-4592-4188-9e84-91b974159572"
)

// seam832Later registers a later effect on `id` the way a resolving
// spell does: a fresh CR 613.7 timestamp after everything before it.
func seam832Later(t *testing.T, g *game.Game, id uuid.UUID, mods ...game.Mod) {
	t.Helper()
	g.WithWriteLock(func() {
		if !g.RegisterScopedEffectForEffect(id, g.PinnedObjectsLocked(id), mods, g.UntilEndOfTurnDuration(), "a later effect") {
			t.Fatal("the later effect was not registered")
		}
	})
}

func TestSeam832JustALilGuyHoldsTheCreatureAtOneOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 4, 4)
	effectstest.CastFromHandForTest(t, g, me, "Just a Li'l Guy", "Instant", "", seam832JustALilGuy,
		game.CastSpellParams{Targets: effectstest.CardTarget(bear)})
	effectstest.PassPriorityAroundTable(t, g)
	check := func(when string) {
		t.Helper()
		if p, tough := effectstest.MkmMPPT(t, g, bear); p != 1 || tough != 1 {
			t.Errorf("%s: the creature is %d/%d, want 1/1", when, p, tough)
		}
	}
	check("after it resolved")
	for _, kw := range []string{"hexproof", "indestructible"} {
		if !effectstest.P1g2HasKeyword(g, bear, kw) {
			t.Errorf("the creature lacks %s", kw)
		}
	}
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(bear, game.CounterPlusOne, 2); err != nil {
			t.Fatalf("AddCounterForEffect: %v", err)
		}
	})
	check("with two +1/+1 counters")
	seam832Later(t, g, bear, game.ModifyPTMod(3, 3))
	check("with a later +3/+3")
	seam832Later(t, g, bear, game.SetBasePowerMod(7), game.SetBaseToughnessMod(7))
	check("with a later base 7/7")
	seam832Later(t, g, bear, game.ModifyPTMod(0, 5), game.Mod{Kind: game.ModSwitchPT})
	check("with a later +0/+5 and a switch")

	// The lock ends with the turn: the counters count again.
	effectstest.ToNextUpkeep(t, g)
	if p, tough := effectstest.MkmMPPT(t, g, bear); p != 6 || tough != 6 {
		t.Errorf("next turn the creature is %d/%d, want 6/6 (4/4 and two counters)", p, tough)
	}
}

func TestSeam832MargleStripsOtherCreaturesEvenOfLaterGrants(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	flyer := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Flyer", TypeLine: "Creature — Bird", Power: 1, Toughness: 1, Keywords: []string{"flying"}})
	margle := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Margle, Cousin of Yargle",
		TypeLine: "Legendary Creature — Frog Noble", Power: 5, Toughness: 2, OracleID: seam832Margle, Owner: me.ID, Controller: me.ID, Keywords: []string{"vigilance"}})
	theirs := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Their Flyer", TypeLine: "Creature — Bird", Power: 1, Toughness: 1, Keywords: []string{"flying"}})
	g.BumpLayerVersionForTest()
	if effectstest.P1g2HasKeyword(g, flyer, "flying") {
		t.Error("my other creature kept flying")
	}
	if p, tough := effectstest.MkmMPPT(t, g, flyer); p != 3 || tough != 3 {
		t.Errorf("my other creature is %d/%d, want 3/3", p, tough)
	}
	if !effectstest.P1g2HasKeyword(g, margle, "vigilance") {
		t.Error("Margle lost its own ability")
	}
	if p, _ := effectstest.MkmMPPT(t, g, margle); p != 5 {
		t.Errorf("Margle pumped itself to %d", p)
	}
	if !effectstest.P1g2HasKeyword(g, theirs, "flying") {
		t.Error("an opponent's creature lost flying")
	}
	// A grant made after Margle entered: it can't gain abilities.
	seam832Later(t, g, flyer, game.AddKeywordsMod("trample", "hexproof"))
	for _, kw := range []string{"trample", "hexproof"} {
		if effectstest.P1g2HasKeyword(g, flyer, kw) {
			t.Errorf("my other creature gained %s after Margle", kw)
		}
	}
	// Margle gone, the creature has its abilities and the later grant.
	g.WithWriteLock(func() {
		if _, err := g.Battlefield.Remove(margle); err != nil {
			t.Fatalf("remove Margle: %v", err)
		}
	})
	g.BumpLayerVersionForTest()
	if !effectstest.P1g2HasKeyword(g, flyer, "flying") || !effectstest.P1g2HasKeyword(g, flyer, "trample") {
		t.Error("without Margle the creature does not have flying and the later trample")
	}
}
