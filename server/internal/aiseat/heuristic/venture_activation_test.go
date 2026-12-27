package heuristic_test

import (
	"math"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// venture_activation_test.go pins #8338's Config.PriceVentureActivations
// (venture_activation.go): an activation that sets off the bot's own
// venture trigger is worth the venture.

// clueToken is a Clue the seat controls.
func clueToken(id string, controller int) protocol.CardView {
	return protocol.CardView{
		InstanceID: id, Name: "Clue", IsToken: true, KnownByYou: true,
		Owner: seatID(controller).String(), Controller: seatID(controller).String(), TypeLine: "Token Artifact — Clue",
		ActivatedAbilities: []protocol.ActivatedAbilityView{{
			Index: 0, Label: "{2}, Sacrifice this artifact: Draw a card.",
			ManaCost: "{2}", SacrificeSelf: true,
			Purpose: &protocol.PurposeView{Answers: &[]string{"value"}, Draws: 1},
		}},
	}
}

// ventureOn is a noncreature permanent with one triggered row that
// ventures at the frequency fires.
func ventureOn(id string, controller int, name, typeLine, fires string) protocol.CardView {
	return protocol.CardView{
		InstanceID: id, Name: name, KnownByYou: true, TypeLine: typeLine,
		Owner: seatID(controller).String(), Controller: seatID(controller).String(),
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{Fires: fires, Ventures: 1}}},
	}
}

// activationVentures is how many ventures the switch adds to the first
// activation on offer, at half Tomb of Annihilation's 3.5 each.
func activationVentures(t *testing.T, cfg func(*heuristic.Config), act legal.Move, board ...protocol.CardView) float64 {
	t.Helper()
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(swamps(6, 40), board...)...), withTurn(5, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), act}
	on := withConfig(cfg)
	off := withConfig(func(c *heuristic.Config) { cfg(c); c.PriceVentureActivations = false })
	return (valueOf(t, on, v, 1, moves...) - valueOf(t, off, v, 1, moves...)) / (0.5 * 3.5)
}

func TestActivationsPriceTheVenturesTheySetOff(t *testing.T) {
	clue, mine, theirs, mine2 := cardID(1), cardID(2), cardID(3), cardID(4)
	crack := activateMove(t, 0, clue, "Crack the Clue", &legal.MoveCost{Mana: "{2}"})
	investigation := func(id string, seat int) protocol.CardView {
		return ventureOn(id, seat, "Thorough Investigation", "Enchantment", "you_sacrifice_clue")
	}
	rod := ventureOn(cardID(5), 0, "Immovable Rod", "Artifact", "self_untaps")
	rod.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: "{3}{W}, {T}: another target permanent loses all abilities and can't attack or block.",
		ManaCost: "{3}{W}", TapCost: true,
	}}
	bear := creature(cardID(6), 1, "Bear", 3, 3)
	lock := activateMove(t, 0, rod.InstanceID, "Lock the Bear", &legal.MoveCost{Mana: "{3}{W}"}, map[string]string{"kind": "card", "id": bear.InstanceID})
	plain := rod
	plain.AbilityRows = nil
	same := func(*heuristic.Config) {}
	for _, tc := range []struct {
		name  string
		cfg   func(*heuristic.Config)
		act   legal.Move
		board []protocol.CardView
		want  float64
	}{
		{"a Clue beside Thorough Investigation", same, crack, []protocol.CardView{clueToken(clue, 0), investigation(mine, 0)}, 1},
		{"a Clue beside two of them", same, crack, []protocol.CardView{clueToken(clue, 0), investigation(mine, 0), investigation(mine2, 0)}, 2},
		{"a Clue beside an opponent's", same, crack, []protocol.CardView{clueToken(clue, 0), investigation(theirs, 1)}, 0},
		{"a Clue with nothing to set off", same, crack, []protocol.CardView{clueToken(clue, 0)}, 0},
		{"Immovable Rod's lock", same, lock, []protocol.CardView{rod, bear}, 1},
		{"a tap row with no untap venture", same, lock, []protocol.CardView{plain, bear}, 0},
		{"PriceVentures off", func(c *heuristic.Config) { c.PriceVentures = false }, crack, []protocol.CardView{clueToken(clue, 0), investigation(mine, 0)}, 0},
	} {
		if got := activationVentures(t, tc.cfg, tc.act, tc.board...); math.Abs(got-tc.want) > 0.01 {
			t.Errorf("%s: priced %.2f ventures, want %.2f", tc.name, got, tc.want)
		}
	}
}
