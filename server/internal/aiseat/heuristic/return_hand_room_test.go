package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #8136, bot102 seed 10200303 rounds 7–10 (mkc-revenant-recon): Phyrexian
// Reclamation paid with the turn's last mana into a full hand, and the
// cleanup discarded a card each time.
func TestReclamationWaitsForRoomInHand(t *testing.T) {
	table := func(handSize, lands int, step string) aiseat.Input {
		rec := spell(cardID(1), 0, "Phyrexian Reclamation", "{B}")
		rec.TypeLine = "Enchantment"
		rec.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, ManaCost: "{1}{B}",
			Label:   "{1}{B}, Pay 2 life: Return target creature card from your graveyard to your hand.",
			Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{ToHand: true}}}}}
		titan := creature(cardID(2), 0, "Grave Titan", 6, 6)
		titan.ManaCost = "{4}{B}{B}"
		var hand []protocol.CardView
		for i := range handSize {
			c := creature(cardID(300+i), 0, fmt.Sprintf("Big %d", i), 7, 7)
			c.ManaCost = "{7}{B}"
			hand = append(hand, c)
		}
		v := newView([]protocol.PlayerView{newSeat(0, withLife(30), withHand(hand...), withGraveyardCards(titan)), newSeat(1)},
			withBattlefield(append([]protocol.CardView{rec}, manaLands(lands, 0, 100)...)...), withTurn(8, 0, step))
		return input(0, v, passMove(0),
			activateMove(t, 0, rec.InstanceID, "Reclaim", &legal.MoveCost{Mana: "{1}{B}", Life: 2}, cardTarget(titan.InstanceID)))
	}
	off := withConfig(func(c *heuristic.Config) { c.ReturnReadsHandRoom = false })
	// Seven cards, the last two mana: the Titan would be discarded.
	in := table(7, 2, "precombat_main")
	if got := chose(t, in, decide(t, off, in)); got != "Reclaim" {
		t.Fatalf("off, chose %q; the test no longer shows the miss", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Reclaim" {
		t.Error("returned a card into a full hand with its last mana")
	}
	// Six cards in the upkeep: the draw step fills the seventh slot.
	in = table(6, 2, "upkeep")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Reclaim" {
		t.Error("returned a card in its upkeep into a hand its draw fills")
	}
	// Room in hand: the return is still made.
	in = table(4, 2, "precombat_main")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Reclaim" {
		t.Errorf("chose %q with room in hand, want Reclaim", got)
	}
	// Seven cards, but mana left after it casts a card from hand: the
	// hand makes room before the cleanup.
	in = table(7, 2, "precombat_main")
	cheap := creature(cardID(400), 0, "Cheap", 1, 1)
	cheap.ManaCost = "{B}"
	in.View.Seats[0].Hand.Cards[0] = cheap
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, manaLands(1, 0, 200)...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Reclaim" {
		t.Errorf("chose %q with a cast left to make room, want Reclaim", got)
	}
}
