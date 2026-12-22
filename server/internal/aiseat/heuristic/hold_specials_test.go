package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// hold_specials_test.go is #7115's Config.HoldUpChargesSpecials
// (hold_specials.go).

func freeSpecials() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.HoldUpChargesSpecials = false })
}

// foretellTable is 54402 B T8 cut down: the bot's own main phase, an
// opposing 6/6 Demon attacking next turn, Infernal Grasp held for it (the
// Pongify of the game), and a card to foretell for {2}. lands is how many
// Mountains the bot has.
func foretellTable(t *testing.T, lands int, held bool) aiseat.Input {
	t.Helper()
	demon := creature(cardID(1), 1, "Demon of Fate's Design", 6, 6, keywords("flying"))
	grasp := spell(cardID(20), 0, "Infernal Grasp", "{1}{R}")
	grasp.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	blessing := spell(cardID(21), 0, "Lifestream's Blessing", "{4}{R}{R}")
	charged := "{2}"
	blessing.SpecialActions = []protocol.SpecialActionView{{Kind: "foretell", Label: "Foretell {2}", Cost: "{2}", ChargedCost: &charged, Available: true}}
	hand := []protocol.CardView{blessing}
	if held {
		hand = append(hand, grasp)
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4))},
		withBattlefield(append([]protocol.CardView{demon}, manaLands(lands, 0, 100)...)...),
		withTurn(8, 0, "postcombat_main"))
	moves := []legal.Move{passMove(0), {
		Type: legal.TypeSpecialAction, Player: seatID(0), Kind: legal.KindSpecialAction,
		Label: "Foretell {2} Lifestream's Blessing", Source: uuid.MustParse(blessing.InstanceID),
		Params: mustJSON(t, map[string]any{"card_id": blessing.InstanceID, "kind": "foretell"}),
	}}
	if held {
		moves = append(moves, castMove(t, 0, grasp.InstanceID, "Grasp the Demon", cardTarget(demon.InstanceID)))
	}
	return input(0, v, moves...)
}

// 54402 B, T8: the foretell tapped the lands Pongify was held on.
func TestForetellKeepsHeldRemovalMana(t *testing.T) {
	in := foretellTable(t, 2, true)
	if got := chose(t, in, decide(t, freeSpecials(), in)); got != "Foretell {2} Lifestream's Blessing" {
		t.Fatalf("with HoldUpChargesSpecials off chose %q; the test no longer shows the difference", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" {
		t.Errorf("chose %q (%q), want to keep the held removal's mana", got, d.Reason)
	}
}

// With mana for both, or nothing held, it foretells.
func TestForetellWithManaToSpare(t *testing.T) {
	for name, in := range map[string]aiseat.Input{
		"mana for both": foretellTable(t, 4, true),
		"nothing held":  foretellTable(t, 2, false),
	} {
		d := decide(t, heuristic.New(), in)
		if got := chose(t, in, d); got != "Foretell {2} Lifestream's Blessing" {
			t.Errorf("%s: chose %q (%q), want the foretell", name, got, d.Reason)
		}
	}
}
