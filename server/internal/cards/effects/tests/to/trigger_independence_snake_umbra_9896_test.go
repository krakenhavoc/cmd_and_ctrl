package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_snake_umbra_9896_test.go — #9896 (trig189). Snake
// Umbra's umbra armor ("if enchanted creature would be destroyed, instead
// remove all damage from it and destroy this Aura") is a replacement that
// watches zone moves, so the trigger-order check read it as a reactor for
// every batch that moved a card: "Snake Umbra watches cards changing
// zones" beside Thopter Engineer's offspring copy and its Thopter
// (trig132's audit, 13502 t8), which destroy nothing. Umbra armor applies
// only to a destruction (CR 702.89a), and every described step that
// destroys now refuses a permanent with umbra armor
// (footprintDestroyableLocked), so a batch read step by step reads past it.

// t189UmbraBatch puts a Snake Umbra on a creature of host's, then casts a
// Noxious Gearhulk under Agate Instigator with an opponent's 2/3 Bear for
// its target, and returns the first order prompt.
func t189UmbraBatch(t *testing.T, onTheTarget bool) (g *game.Game, me *game.Player, bear, umbra uuid.UUID, ch *game.PendingChoice) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Agate Instigator", "Creature — Frog Monk", effectstest.OracleByName("Agate Instigator"), false)
	bear = effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 3)
	host := bear
	if !onTheTarget {
		host = effectstest.B12Creature(g, opp.ID, "Snake Host", "Creature — Snake", 1, 1)
	}
	umbra = effectstest.PushAuraOnLand(t, g, opp.ID, "Snake Umbra", effects.SnakeUmbraOracleID, host)
	effectstest.ToMain(t, g)
	t9881Settle(t, g, bear)
	t9881CastGearhulk(t, g)
	return g, me, bear, umbra, t9881Settle(t, g, bear)
}

// Snake Umbra on a creature the batch doesn't destroy: the destroy of the
// Bear and the Instigator's ping can't reach it. On develop this asked
// "Snake Umbra watches cards changing zones".
func TestSnakeUmbraBesideABatchThatSparesItsHostDoesNotAsk9896(t *testing.T) {
	g, _, bear, umbra, ch := t189UmbraBatch(t, false)
	if ch != nil {
		t.Fatalf("Snake Umbra on another creature asked: %q", ch.TriggerOrderWhy)
	}
	if t9881OnBattlefield(g, bear) {
		t.Error("the Bear is still on the battlefield, want it destroyed")
	}
	if !t9881OnBattlefield(g, umbra) {
		t.Error("Snake Umbra left the battlefield")
	}
}

// The control: Snake Umbra on the Gearhulk's target. The destroy is
// replaced, so the batch still asks, and the Bear survives as umbra
// armor says.
func TestSnakeUmbraOnTheDestroyedCreatureStillAsks9896(t *testing.T) {
	g, _, bear, umbra, ch := t189UmbraBatch(t, true)
	if ch == nil {
		t.Fatal("a destroy of Snake Umbra's host didn't ask")
	}
	if !t9881OnBattlefield(g, bear) {
		t.Error("the Bear was destroyed through its umbra armor")
	}
	if t9881OnBattlefield(g, umbra) {
		t.Error("Snake Umbra is still on the battlefield, want it destroyed instead")
	}
}
