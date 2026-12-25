package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// life_share_loss_test.go — #8333: Dire Fleet Ravager's "each player
// loses a third of their life, rounded up", priced on its encore and its
// cast.

func noLifeShareLoss() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceLifeShareLoss = false
	return heuristic.NewWithConfig(cfg)
}

// ravagerWindow is bot138's seed 13820002, round 9: seat 0 at 16 life
// with Dire Fleet Ravager's granted encore in its graveyard and Aetherborn
// Marauder in hand, against one opponent left, at 26, in its own first
// main phase.
func ravagerWindow(t *testing.T) (protocol.GameView, []legal.Move) {
	t.Helper()
	share := &protocol.PurposeView{EachPlayerLosesLifeShare: 3}
	rav := graveyardCreature(cardID(1), "Dire Fleet Ravager", 4, 4, "Encore {5}", "{5}", "encore", true)
	rav.ManaCost, rav.Abilities, rav.Purpose = "{3}{B}{B}", []string{"menace", "deathtouch"}, share
	mar := creature(cardID(2), 0, "Aetherborn Marauder", 2, 3)
	mar.ManaCost, mar.Abilities = "{3}{B}", []string{"flying", "lifelink"}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(16), withGraveyard(rav), withHand(mar)), newSeat(1, withLife(26)),
		newSeat(2, withLife(0), withEliminated()), newSeat(3, withLife(0), withEliminated())},
		withBattlefield(swamps(5, 40)...), withTurn(9, 0, "precombat_main"))
	return v, []legal.Move{passMove(0), activateMove(t, 0, rav.InstanceID, "Dire Fleet Ravager: Encore {5}", nil),
		castMove(t, 0, mar.InstanceID, "Cast Aetherborn Marauder")}
}

func TestRavagerEncorePricesEachPlayersThird(t *testing.T) {
	v, moves := ravagerWindow(t)
	on, off := valueOf(t, heuristic.New(), v, 1, moves...), valueOf(t, noLifeShareLoss(), v, 1, moves...)
	// The opponent's 9 at DamageToOpponent, less the bot's 6 on its life
	// curve: a net gain at 16 against 26.
	if on <= off+1 {
		t.Errorf("Ravager's encore scored %.2f, %.2f with PriceLifeShareLoss off: want the opponent's 9 less the bot's 6 on top", on, off)
	}
}

// Into an opponent at 1 after combat, when the copy attacks nobody, the
// third is its last point: the encore is the kill, above the Marauder
// cast. Off, the copy is worth nothing there.
func TestRavagerEncoreKillsAtOne(t *testing.T) {
	v, moves := ravagerWindow(t)
	v.Seats[1].Life = 1
	v.Turn.Step = "postcombat_main"
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("chose %q (%s), want the encore's lethal third", moves[i].Label, why)
	}
	if i, why := decideOn(t, noLifeShareLoss(), v, moves...); i == 1 {
		t.Errorf("PriceLifeShareLoss off: chose %q (%s), want the window as before", moves[i].Label, why)
	}
}

// The bot's own third is a cost: at 6 life the loss puts it at 4 for an
// opponent's 9, which the life curve prices as worse than at 16.
func TestRavagerOwnThirdCostsMoreWhenLow(t *testing.T) {
	v, moves := ravagerWindow(t)
	high := valueOf(t, heuristic.New(), v, 1, moves...)
	v.Seats[0].Life = 6
	low := valueOf(t, heuristic.New(), v, 1, moves...)
	if low >= high {
		t.Errorf("encore at 6 life scored %.2f, at 16 %.2f: want the bot's own loss to cost more near danger", low, high)
	}
}

// A cast from hand is priced by the same loss.
func TestRavagerCastPricesEachPlayersThird(t *testing.T) {
	rav := creature(cardID(1), 0, "Dire Fleet Ravager", 4, 4)
	rav.ManaCost, rav.Abilities, rav.Purpose = "{3}{B}{B}", []string{"menace", "deathtouch"}, &protocol.PurposeView{EachPlayerLosesLifeShare: 3}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(30), withHand(rav)), newSeat(1, withLife(30)), newSeat(2, withLife(30)), newSeat(3, withLife(30))},
		withBattlefield(swamps(5, 40)...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, rav.InstanceID, "Cast Dire Fleet Ravager")}
	on, off := valueOf(t, heuristic.New(), v, 1, moves...), valueOf(t, noLifeShareLoss(), v, 1, moves...)
	if on <= off {
		t.Errorf("Ravager's cast at 30 into three at 30 scored %.2f, %.2f off: want three tens less its own ten on top", on, off)
	}
}
