package heuristic_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// special_hold_test.go is #7115's Config.HoldUpSpecialActions
// (special_hold.go).

func specialSpendsHeld() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.HoldUpSpecialActions = false })
}

// foretellCard is Lifestream's Blessing in hand, with its "Foretell {2}"
// row as the view sends it.
func foretellCard(id string) protocol.CardView {
	c := spell(id, 0, "Lifestream's Blessing", "{4}{G}")
	c.SpecialActions = []protocol.SpecialActionView{{Kind: "foretell", Label: "Foretell {2}", Cost: "{2}", Available: true}}
	return c
}

func foretellMove(t *testing.T, id string) legal.Move {
	return legal.Move{
		Type: legal.TypeSpecialAction, Player: seatID(0), Kind: legal.KindSpecialAction,
		Label: "Foretell {2} Lifestream's Blessing", Source: uuid.MustParse(id),
		Params: mustJSON(t, map[string]any{"card_id": id, "kind": "foretell", "strict": true, "auto_tap": true}),
	}
}

// pongify is a one-mana instant that removes a creature, as Pongify does.
func pongify(id string) protocol.CardView {
	c := spell(id, 0, "Pongify", "{R}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	return c
}

// foretellTable is 54402 B T8 cut down: the bot's own turn at step, two
// Mountains open, Pongify in hand (unless noPongify) and Lifestream's
// Blessing to foretell, and an opposing 6/6 Demon the hold prices.
func foretellTable(t *testing.T, step string, noPongify bool) aiseat.Input {
	t.Helper()
	demon := creature(cardID(1), 1, "Demon of Fate's Design", 6, 6, func(c *protocol.CardView) { c.Abilities = []string{"flying"} })
	hand := []protocol.CardView{foretellCard(cardID(21))}
	if !noPongify {
		hand = append(hand, pongify(cardID(20)))
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(hand...), withLife(24)), newSeat(1, withHandCount(3)), newSeat(2, withHandCount(3))},
		withBattlefield(append([]protocol.CardView{demon}, manaLands(2, 0, 100)...)...),
		withTurn(8, 0, step),
	)
	v.Turn.PriorityHolder = 0
	moves := []legal.Move{passMove(0), foretellMove(t, cardID(21))}
	if !noPongify {
		moves = append(moves, castMove(t, 0, cardID(20), "Pongify the Demon", cardTarget(cardID(1))))
	}
	return input(0, v, moves...)
}

// 54402 B T8: the seat held Pongify for the Demon, then foretold with the
// same two lands. With the switch on, the foretell waits.
func TestForetellKeepsAHeldRemovalsMana(t *testing.T) {
	const fore = "Foretell {2} Lifestream's Blessing"
	for _, step := range []string{"precombat_main", "postcombat_main"} {
		t.Run(step, func(t *testing.T) {
			in := foretellTable(t, step, false)
			if got := chose(t, in, decide(t, specialSpendsHeld(), in)); got != fore {
				t.Fatalf("with HoldUpSpecialActions off chose %q; the test no longer shows the difference", got)
			}
			d := decide(t, heuristic.New(), in)
			if got := chose(t, in, d); got != "Pass priority" || !strings.Contains(d.Reason, "Pongify") {
				t.Errorf("chose %q (%q), want a pass that keeps Pongify's mana", got, d.Reason)
			}
		})
	}
}

// Without the held instant, the bot foretells.
func TestForetellWithNothingHeld(t *testing.T) {
	in := foretellTable(t, "precombat_main", true)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Foretell {2} Lifestream's Blessing" {
		t.Errorf("chose %q (%q), want the foretell", got, d.Reason)
	}
}

// With three lands the foretell leaves Pongify's one, so both happen.
func TestForetellThatLeavesTheHeldManaIsTaken(t *testing.T) {
	in := foretellTable(t, "precombat_main", false)
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, land(cardID(110), 0))
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Foretell {2} Lifestream's Blessing" {
		t.Errorf("chose %q (%q), want the foretell: a land stays open for Pongify", got, d.Reason)
	}
}

func TestBaselineLetsSpecialActionsSpendHeldMana(t *testing.T) {
	if heuristic.BaselineConfig().HoldUpSpecialActions {
		t.Error("BaselineConfig weighs special actions against the hold; it is the pre-S66 heuristic")
	}
	if !heuristic.DefaultConfig().HoldUpSpecialActions {
		t.Error("DefaultConfig does not weigh special actions against the hold (#7115)")
	}
}
