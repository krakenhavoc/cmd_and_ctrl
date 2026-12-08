package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S9-21 (#6479): The Judge of Height gets +1/+0 for each creature it's
// taller than (toughness plus mana value).

const seam921JudgeOfHeight = "f868bc09-60dd-4fe5-8de2-a604ea0ace93"

func seam921PushCreature(g *game.Game, owner uuid.UUID, name, cost, oracle string, power, toughness int) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: name, TypeLine: "Creature — Test",
		ManaCost: cost, OracleID: oracle, Power: power, Toughness: toughness, Owner: owner, Controller: owner})
}

func TestSeam921JudgeOfHeightCountsShorterCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	// The Judge: toughness 6 + mana value 5 = height 11.
	judge := seam921PushCreature(g, me.ID, "The Judge of Height", "{3}{R}{W}", seam921JudgeOfHeight, 0, 6)
	seam921PushCreature(g, me.ID, "Short", "{1}", "", 2, 2)             // height 3
	theirs := seam921PushCreature(g, opp.ID, "Theirs", "{4}", "", 3, 5) // height 9
	seam921PushCreature(g, opp.ID, "Equal", "{2}{G}", "", 1, 8)         // height 11
	tall := seam921PushCreature(g, opp.ID, "Tall", "{6}{G}", "", 7, 7)  // height 14
	g.BumpLayerVersionForTest()
	check := func(when string, wantP, wantT int) {
		t.Helper()
		if p, tough := effectstest.MkmMPPT(t, g, judge); p != wantP || tough != wantT {
			t.Errorf("%s: the Judge is %d/%d, want %d/%d", when, p, tough, wantP, wantT)
		}
	}
	check("taller than two of four", 2, 6)
	if !effectstest.P1g2HasKeyword(g, judge, "trample") {
		t.Error("the Judge lacks trample")
	}

	// A later pump on another creature counts (the Judge's effect depends
	// on it): Theirs at 3/7 is height 11, no longer shorter.
	seam921Register(t, g, theirs, g.UntilEndOfTurnDuration, game.ModifyPTMod(0, 2))
	check("after +0/+2 on a 9-tall creature", 1, 6)
	// A +1/+1 counter on the Judge makes it taller than Equal.
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(judge, game.CounterPlusOne, 1); err != nil {
			t.Fatalf("AddCounterForEffect: %v", err)
		}
	})
	check("with a +1/+1 counter (height 12)", 4, 7)
	// A switch on Tall measures its toughness before the switch: 7/7
	// becomes -/-, so give it 1/7 then switch to 7/1; still height 14.
	seam921Register(t, g, tall, g.UntilEndOfTurnDuration, game.ModifyPTMod(-6, 0))
	seam921Register(t, g, tall, g.UntilEndOfTurnDuration, game.SwitchPTMod())
	check("Tall switched to 7/1 (still 7 toughness before the switch)", 4, 7)
}

func TestSeam921JudgeOfHeightSwitchedAndWithoutAbilities(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	judge := seam921PushCreature(g, me.ID, "The Judge of Height", "{3}{R}{W}", seam921JudgeOfHeight, 0, 6)
	seam921PushCreature(g, me.ID, "Short", "{1}", "", 2, 2)
	seam921PushCreature(g, me.ID, "Shorter", "", "", 1, 1)
	g.BumpLayerVersionForTest()
	if p, tough := effectstest.MkmMPPT(t, g, judge); p != 2 || tough != 6 {
		t.Fatalf("the Judge is %d/%d, want 2/6", p, tough)
	}
	// Switched: the +2/+0 was in power before 7d, so it ends in toughness,
	// and the Judge's height is still the 6 toughness it had before.
	seam921Register(t, g, judge, g.UntilEndOfTurnDuration, game.SwitchPTMod())
	if p, tough := effectstest.MkmMPPT(t, g, judge); p != 6 || tough != 2 {
		t.Errorf("the switched Judge is %d/%d, want 6/2", p, tough)
	}
	// Losing its abilities, it gets nothing.
	seam921Register(t, g, judge, g.UntilEndOfTurnDuration, game.Mod{Kind: game.ModLoseAllAbilities})
	if p, tough := effectstest.MkmMPPT(t, g, judge); p != 6 || tough != 0 {
		t.Errorf("the Judge without abilities is %d/%d, want 6/0", p, tough)
	}
}

func TestSeam921JudgeOfHeightIsRegistered(t *testing.T) {
	spec, ok := effects.Lookup(seam921JudgeOfHeight)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 || spec.PowerPerShorterCreature != 1 {
		t.Fatalf("The Judge of Height: %+v", spec)
	}
}
