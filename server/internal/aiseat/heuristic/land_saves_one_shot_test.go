package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_saves_one_shot_test.go pins #8642's Config.LandBeforeOneShotMana
// on judged103's seed 10300100, round 5, at a readable size: four lands
// and two Treasures, a five-mana dragon in hand priced above the land
// drop, and a Mountain in hand. Cast first, the dragon takes a Treasure
// and the Mountain is played after it.

// landTreasureBoard is the bot's precombat main phase with `lands` untapped
// Mountains, `treasures` Treasures and `extra` in hand beside the dragon
// and the Mountain. The moves are pass, the dragon, the land, then a cast
// of each extra card.
func landTreasureBoard(t *testing.T, lands, treasures int, extra ...protocol.CardView) (protocol.GameView, []legal.Move) {
	t.Helper()
	dragon := creature(cardID(1), 0, "Fire Dragon", 7, 7, keywords("flying"))
	dragon.ManaCost = "{3}{R}{R}"
	mountain := land(cardID(2), 0)
	bf := manaLands(lands, 0, 100)
	for i := 0; i < treasures; i++ {
		bf = append(bf, treasure(cardID(200+i), 0))
	}
	bf = append(bf, creature(cardID(300), 1, "Bear", 2, 2))
	hand := append([]protocol.CardView{dragon, mountain}, extra...)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(40), withHand(hand...)), newSeat(1, withLife(40))},
		withBattlefield(bf...), withTurn(5, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(1), "Cast Fire Dragon"), landMove(t, 0, cardID(2))}
	for _, c := range extra {
		moves = append(moves, castMove(t, 0, c.InstanceID, "Cast "+c.Name))
	}
	return v, moves
}

func landTreasurePolicy(on bool) *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.LandBeforeOneShotMana = on })
}

// Four lands don't pay for the dragon, so a Treasure would: the Mountain
// goes first. Off, the dragon is cast first, as on develop.
func TestLandPaysInPlaceOfATreasure8642(t *testing.T) {
	v, moves := landTreasureBoard(t, 4, 2)
	if i, why := decideOn(t, landTreasurePolicy(false), v, moves...); i != 1 {
		t.Fatalf("switch off: chose %d (%s); want the dragon first, or the test shows nothing", i, why)
	}
	if i, why := decideOn(t, landTreasurePolicy(true), v, moves...); i != 2 {
		t.Fatalf("chose %d (%s); want the Mountain before the cast", i, why)
	}
}

// Five lands already pay for it, and with no Treasure there is nothing to
// save: either way the decision is the one the switch off makes.
func TestLandWaitsOnlyWhenATreasureWouldPay8642(t *testing.T) {
	for _, tc := range []struct {
		name             string
		lands, treasures int
	}{
		{"five lands pay", 5, 2},
		{"no Treasure", 4, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v, moves := landTreasureBoard(t, tc.lands, tc.treasures)
			off, _ := decideOn(t, landTreasurePolicy(false), v, moves...)
			if on, why := decideOn(t, landTreasurePolicy(true), v, moves...); on != off {
				t.Fatalf("chose %d (%s), switch off %d; want the same decision", on, why, off)
			}
		})
	}
}

// A landfall payoff on offer keeps the cast first, so the land can set it
// off once it is down.
func TestLandfallPayoffKeepsTheCastFirst8642(t *testing.T) {
	payoff := creature(cardID(3), 0, "Landfall Cub", 2, 2)
	payoff.ManaCost = "{1}{R}"
	payoff.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Landfall — create a 1/1",
		Purpose: &protocol.PurposeView{LandfallPayoff: &protocol.LandfallPayoffView{Tokens: 1}}}}
	v, moves := landTreasureBoard(t, 4, 2, payoff)
	off, _ := decideOn(t, landTreasurePolicy(false), v, moves...)
	if moves[off].Kind == legal.KindLand {
		t.Fatalf("switch off already plays the land; the test shows nothing")
	}
	if on, why := decideOn(t, landTreasurePolicy(true), v, moves...); on != off {
		t.Fatalf("chose %d (%s), switch off %d; want the cast kept first beside a landfall payoff", on, why, off)
	}
}
