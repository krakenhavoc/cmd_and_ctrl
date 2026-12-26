package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_agyrem_endstep_8089_test.go — #8089: Agyrem's
// delayed returns ("return it to the battlefield under its owner's
// control" and "return it to its owner's hand", at the beginning of the
// next end step) declared no footprint, so after a wipe under the plane
// the end step asked for the order of returns that each move only their
// own card (seed 4501000 asked again at T6 end).

const charmingPrinceOracle8089 = "c48d844c-3976-4fa5-8e0d-3f0e535e7619"

// agyremToEndStep wipes as agyremWipe does, resolves the death batch and
// advances to the end step, where the five delayed returns trigger.
func agyremToEndStep(t *testing.T, g *game.Game, me, opp *game.Player, white ...uuid.UUID) (whites, nonwhite []uuid.UUID) {
	t.Helper()
	whites, nonwhite = agyremWipeWith(t, g, me, opp, white...)
	for i := 0; i < 8 && !(effectstest.StackFullyEmpty(g) && len(g.PendingChoices) == 0); i++ {
		if ch := effectstest.TriggerOrderPromptFor(g, me.ID); ch != nil {
			if err := g.ResolveTriggerOrder(ch.ID, me.ID, ch.TriggerOrderIDs); err != nil {
				t.Fatalf("ordering the death batch: %v", err)
			}
			continue
		}
		agyremResolveStack(t, g)
	}
	effectstest.AdvanceToEndStep(t, g)
	return whites, nonwhite
}

// agyremWipeWith is agyremWipe with extra white creatures of mine in the
// wipe.
func agyremWipeWith(t *testing.T, g *game.Game, me, opp *game.Player, extra ...uuid.UUID) (white, nonwhite []uuid.UUID) {
	t.Helper()
	if len(extra) == 0 {
		return agyremWipe(t, g, me, opp)
	}
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	white = append([]uuid.UUID{agyremCreature(g, opp.ID, "White Theirs", "W")}, extra...)
	nonwhite = []uuid.UUID{agyremCreature(g, me.ID, "Green Mine", "G")}
	ids := append(append([]uuid.UUID(nil), white...), nonwhite...)
	g.WithWriteLock(func() {
		if n := g.DestroyPermanentsForEffect(ids); n != len(ids) {
			t.Fatalf("destroyed %d, want %d", n, len(ids))
		}
	})
	g.RunStateChecksForTest()
	return white, nonwhite
}

func TestAgyremEndStepReturnsDoNotAsk(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, agyrem8089)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	white, nonwhite := agyremToEndStep(t, g, me, opp)
	if ch := effectstest.TriggerOrderPromptFor(g, me.ID); ch != nil {
		t.Fatalf("asked for the order of the end-step returns: %q", ch.TriggerOrderWhy)
	}
	agyremResolveStack(t, g)
	for _, id := range white {
		if !g.Battlefield.Contains(id) {
			t.Errorf("white creature %v was not returned to the battlefield", id)
		}
	}
	for _, id := range nonwhite {
		c, ok := g.LookupCardForEffect(id)
		if !ok {
			t.Fatalf("card %v is gone", id)
		}
		if owner := g.PlayerByIDForEffect(c.Owner); owner == nil || !owner.Hand.Contains(id) {
			t.Errorf("nonwhite creature %v is not in its owner's hand", id)
		}
	}
}

// A returning white creature with an enters trigger of its own (Charming
// Prince) puts an item the step does not describe onto the stack, so the
// end step still asks.
func TestAgyremEndStepReturnOfACreatureWithATriggerStillAsks(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, agyrem8089)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	prince := uuid.New()
	g.Battlefield.PushTop(game.Card{
		InstanceID: prince, Name: "Charming Prince", TypeLine: "Creature — Human Noble", OracleID: charmingPrinceOracle8089,
		Power: 2, Toughness: 2, Colors: []string{"W"}, Owner: me.ID, Controller: me.ID,
	})
	agyremToEndStep(t, g, me, opp, prince)
	ch := effectstest.TriggerOrderPromptFor(g, me.ID)
	if ch == nil {
		t.Fatal("no prompt, want one: Charming Prince's return brings its enters trigger")
	}
	t.Logf("%q", ch.TriggerOrderWhy)
}
