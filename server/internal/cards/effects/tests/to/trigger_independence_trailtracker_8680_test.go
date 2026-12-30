package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_trailtracker_8680_test.go — #8680's Trailtracker
// Scout row: "whenever you expend 8, return up to one target permanent card
// from your graveyard to your hand" is the Do step
// effects.ReturnChosenGraveyardCardsToHand (game.FootprintReturnToHandTargets).
// Beside Guttersnipe's damage on the same instant the order can't matter: the
// card goes from my graveyard to my hand, and the damage reaches only my
// opponents.

const o8680TrailtrackerScout = "d38646dc-d1ea-473c-aaf1-df8ba327459f"

func TestTrailtrackerScoutDeclaresItsReturn8680(t *testing.T) {
	d := effects.Defs[o8680TrailtrackerScout]
	if d == nil || len(d.Triggered) != 1 {
		t.Fatalf("Trailtracker Scout: %+v", d)
	}
	if fp := d.Triggered[0].Footprint; len(fp) != 1 || fp[0].Kind != game.FootprintReturnToHandTargets {
		t.Fatalf("Trailtracker Scout's row declares %+v, want one return of its targets to hand", fp)
	}
}

// o8680ScoutBeside casts an eight-mana instant with Trailtracker Scout, a
// Bear card in my graveyard and the given permanent of mine, answers the
// Scout's target with the Bear, and passes until the batch asks or settles.
func o8680ScoutBeside(t *testing.T, name, typeLine, oracle string) (g *game.Game, me *game.Player, bear uuid.UUID, oppLife int, ch *game.PendingChoice) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me = g.Seats[0]
	oppLife = g.Seats[1].Life
	effectstest.PushDiesCreatureForTest(g, me.ID, "Trailtracker Scout", o8680TrailtrackerScout, "Creature — Raccoon Scout", 1, 3)
	effectstest.PushCatalogPermanent(g, me.ID, name, typeLine, oracle, false)
	bear = effectstest.PushGraveyardCardTyped(me, "Dead Bear", "Creature — Bear")
	effectstest.ToMainForCost(t, g)
	effectstest.CastPaid(t, g, me, "Eight", "{7}{G}", "CCCCCCCG")
	if effectstest.LatestPickTarget(g, me.ID) != nil {
		effectstest.AnswerTriggerTargets(t, g, me.ID, bear)
	}
	return g, me, bear, oppLife, effectstest.SettleUntilOrderPrompt(t, g)
}

func TestTrailtrackerScoutBesideGuttersnipeDoesNotAsk8680(t *testing.T) {
	g, me, bear, oppLife, ch := o8680ScoutBeside(t, "Guttersnipe", "Creature — Goblin Shaman", effectstest.B03GuttersnipeOracle)
	opp := g.Seats[1]
	if ch != nil {
		t.Fatalf("Trailtracker Scout beside Guttersnipe asked: %q", ch.TriggerOrderWhy)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(bear) {
		t.Error("the Bear card should be back in my hand")
	}
	if opp.Life != oppLife-2 {
		t.Errorf("opponent life %d → %d, want Guttersnipe's 2 damage", oppLife, opp.Life)
	}
}
