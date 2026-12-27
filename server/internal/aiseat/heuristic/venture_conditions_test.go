package heuristic_test

import (
	"math"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// venture_conditions_test.go is #8338's Config.PriceVentureConditions
// (venture_conditions.go): a trigger that ventures on a condition or at a
// frequency of its own is priced by the board it needs.

// venturesOf is how many ventures the switch adds to casting card, at half
// Tomb of Annihilation's 3.5 each, with rest beside it in hand.
func venturesOf(t *testing.T, card protocol.CardView, pp protocol.PurposeView, board, rest []protocol.CardView, opts ...seatOpt) float64 {
	t.Helper()
	pp.Ventures = 1
	card.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Purpose: &pp}}
	me := append([]seatOpt{withHand(append([]protocol.CardView{card}, rest...)...)}, opts...)
	v := newView([]protocol.PlayerView{newSeat(0, me...), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(swamps(6, 40), board...)...), withTurn(5, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, card.InstanceID, "Cast Venturer")}
	off := withConfig(func(c *heuristic.Config) { c.PriceVentureConditions = false })
	d := valueOf(t, heuristic.New(), v, 1, moves...) - valueOf(t, off, v, 1, moves...)
	return d / (0.5 * 3.5)
}

func TestConditionalVenturersArePricedByTheBoard(t *testing.T) {
	body := creature(cardID(1), 0, "Venturer", 3, 2)
	body.ManaCost = "{2}{G}"
	gear := creature(cardID(1), 0, "Delver's Torch", 0, 0)
	gear.TypeLine, gear.ManaCost = "Artifact — Equipment", "{2}{W}"
	mine := creature(cardID(2), 0, "Bear", 3, 3)
	theirs := creature(cardID(3), 1, "Bear", 3, 3)
	wall := creature(cardID(4), 0, "Wall", 0, 4)
	clue := creature(cardID(5), 0, "Clue", 0, 0)
	clue.TypeLine, clue.IsToken = "Token Artifact — Clue", true
	forest := land(cardID(6), 0)
	cards := func(c ...protocol.CardView) []protocol.CardView { return c }
	played := func(p *protocol.PlayerView) { p.LandsPlayedThisTurn = 1 }
	for _, tc := range []struct {
		name        string
		card        protocol.CardView
		pp          protocol.PurposeView
		board, hand []protocol.CardView
		opts        []seatOpt
		want        float64
	}{
		{"Zombie Ogre with a creature about", body, protocol.PurposeView{Fires: "your_end_step", FiresIf: "creature_died"}, cards(theirs), nil, nil, 1},
		{"Zombie Ogre alone", body, protocol.PurposeView{Fires: "your_end_step", FiresIf: "creature_died"}, nil, nil, nil, 0},
		{"Wandering Troubadour with a land in hand", body, protocol.PurposeView{Fires: "your_end_step", FiresIf: "land_entered"}, nil, cards(forest), nil, 1},
		{"Wandering Troubadour after a land drop", body, protocol.PurposeView{Fires: "your_end_step", FiresIf: "land_entered"}, nil, cards(forest), []seatOpt{played}, 2},
		{"Wandering Troubadour with no land", body, protocol.PurposeView{Fires: "your_end_step", FiresIf: "land_entered"}, nil, nil, nil, 0},
		{"Intrepid Outlander beside three power", body, protocol.PurposeView{Fires: "self_attacks", FiresIf: "pack_tactics"}, cards(mine), nil, nil, 1},
		{"Intrepid Outlander beside a wall", body, protocol.PurposeView{Fires: "self_attacks", FiresIf: "pack_tactics"}, cards(wall), nil, nil, 0},
		{"Delver's Torch with a host", gear, protocol.PurposeView{Fires: "host_attacks"}, cards(mine), nil, nil, 0.5},
		{"Delver's Torch with none", gear, protocol.PurposeView{Fires: "host_attacks"}, cards(theirs), nil, nil, 0},
		{"Zalto", body, protocol.PurposeView{Fires: "self_damaged"}, nil, nil, nil, 0.5},
		{"Immovable Rod", gear, protocol.PurposeView{Fires: "self_untaps"}, nil, nil, nil, 0.5},
		{"Sefris with another creature", body, protocol.PurposeView{Fires: "your_creature_card_binned", OncePerTurn: true}, cards(mine), nil, nil, 1},
		{"Sefris alone", body, protocol.PurposeView{Fires: "your_creature_card_binned", OncePerTurn: true}, cards(theirs), nil, nil, 0},
		{"Thorough Investigation with a Clue", gear, protocol.PurposeView{Fires: "you_sacrifice_clue"}, cards(clue), nil, nil, 1},
		{"Thorough Investigation with a Clue and an attacker", gear, protocol.PurposeView{Fires: "you_sacrifice_clue"}, cards(clue, mine), nil, nil, 2},
		{"Thorough Investigation on an empty board", gear, protocol.PurposeView{Fires: "you_sacrifice_clue"}, nil, nil, nil, 0},
	} {
		if got := venturesOf(t, tc.card, tc.pp, tc.board, tc.hand, tc.opts...); math.Abs(got-tc.want) > 0.01 {
			t.Errorf("%s: priced %.2f ventures, want %.2f", tc.name, got, tc.want)
		}
	}
}
