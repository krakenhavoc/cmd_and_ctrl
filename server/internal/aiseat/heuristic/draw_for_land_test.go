package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// draw_for_land_test.go is #7654 (Config.DrawForLandFirst): with a land
// drop left and no land in hand, a draw goes before a cast that a land it
// finds would also pay for.

// drawForLandBoard is three untapped Swamps, a landfall mana permanent,
// one unused land drop, and a two-mana draw-two beside a two-mana
// creature. tweak changes the view before the decision.
func drawForLandBoard(t *testing.T, tweak func(*protocol.GameView)) aiseat.Input {
	t.Helper()
	nissa := creature(cardID(5), 0, "Landfall Mana", 3, 3)
	nissa.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Landfall: add one mana of any color",
		Purpose: &protocol.PurposeView{LandfallPayoff: &protocol.LandfallPayoffView{Mana: 1}}}}
	me := newSeat(0, withHand(
		creature(cardID(11), 0, "Bear", 3, 3, withCost("{1}{B}")),
		sorcery(cardID(10), 0, "Whisper", "{1}{B}", &protocol.PurposeView{Draws: 2}),
	))
	me.LandDropsPerTurn = 1
	v := newView(
		[]protocol.PlayerView{me, newSeat(1)},
		withTurn(8, 0, "precombat_main"),
		withBattlefield(planSwamp(cardID(1)), planSwamp(cardID(2)), planSwamp(cardID(3)), nissa),
	)
	if tweak != nil {
		tweak(&v)
	}
	return input(0, v,
		passMove(0),
		stampedCast(t, cardID(11), "Cast Bear", "{1}{B}"),
		stampedCast(t, cardID(10), "Cast Whisper", "{1}{B}"),
	)
}

func TestDrawForTheLandDropGoesFirst(t *testing.T) {
	in := drawForLandBoard(t, nil)
	off := decideWith(t, in, func(c *heuristic.Config) { c.DrawForLandFirst = false })
	if got := moveLabel(in, off); got != "Cast Bear" {
		t.Fatalf("with DrawForLandFirst off the bot makes %q (%s); this board no longer shows the problem", got, off.Reason)
	}
	on := decideWith(t, in, nil)
	if got := moveLabel(in, on); got != "Cast Whisper" {
		t.Errorf("the bot makes %q (%s), want the draw first", got, on.Reason)
	}
}

// TestDrawForLandLeavesTheCastFirst: the cast keeps its place when a
// drawn land could not be played, or would not pay for the cast.
func TestDrawForLandLeavesTheCastFirst(t *testing.T) {
	for name, tweak := range map[string]func(*protocol.GameView){
		"land drop used": func(v *protocol.GameView) { v.Seats[0].LandsPlayedThisTurn = 1 },
		"a land in hand": func(v *protocol.GameView) {
			v.Seats[0].Hand.Cards = append(v.Seats[0].Hand.Cards, planSwamp(cardID(12)))
			v.Seats[0].Hand.Count++
		},
		"the land is one mana short": func(v *protocol.GameView) {
			v.Battlefield.Cards = v.Battlefield.Cards[1:]
			v.Battlefield.Cards[2].AbilityRows = nil
		},
		"the draw discards": func(v *protocol.GameView) { v.Seats[0].Hand.Cards[1].Purpose.Discards = 1 },
	} {
		in := drawForLandBoard(t, tweak)
		if d := decideWith(t, in, nil); moveLabel(in, d) != "Cast Bear" {
			t.Errorf("%s: the bot makes %q (%s), want the creature", name, moveLabel(in, d), d.Reason)
		}
	}
}
