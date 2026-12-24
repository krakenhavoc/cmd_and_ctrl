package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #7579, bot40 seed 7750109 turn 8 (aud-muldrotha): Phyrexian Reclamation
// paid {1}{B} and 2 life for creatures Muldrotha let the bot cast from the
// graveyard.
func TestReclamationIsNotPaidForACardCastableFromTheGraveyard(t *testing.T) {
	table := func(castable bool, also *protocol.PurposeView) aiseat.Input {
		rec := spell(cardID(1), 0, "Phyrexian Reclamation", "{B}")
		rec.TypeLine = "Enchantment"
		pu := &protocol.PurposeView{}
		if also != nil {
			pu = also
		}
		pu.Targets = &[]protocol.TargetPurposeView{{ToHand: true}}
		rec.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0,
			Label: "{1}{B}, Pay 2 life: Return target creature card from your graveyard to your hand.", Purpose: pu}}
		titan := creature(cardID(2), 0, "Grave Titan", 6, 6)
		titan.ManaCost, titan.CastableHere = "{4}{B}{B}", castable
		v := newView([]protocol.PlayerView{newSeat(0, withLife(30), withGraveyardCards(titan)), newSeat(1)},
			withBattlefield(append([]protocol.CardView{rec}, manaLands(8, 0, 100)...)...), withTurn(8, 0, "precombat_main"))
		return input(0, v, passMove(0),
			activateMove(t, 0, rec.InstanceID, "Reclaim", &legal.MoveCost{Life: 2}, cardTarget(titan.InstanceID)))
	}
	off := withConfig(func(c *heuristic.Config) { c.ReturnRowSkipsCastable = false })
	in := table(true, nil)
	if got := chose(t, in, decide(t, off, in)); got != "Reclaim" {
		t.Fatalf("off, chose %q; the test no longer shows the miss", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Reclaim" {
		t.Error("paid to return a Grave Titan it can cast from the graveyard")
	}
	in = table(false, nil)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Reclaim" {
		t.Errorf("chose %q for a Grave Titan it cannot reach otherwise, want Reclaim", got)
	}
	// A row that draws as well is worth its draw.
	in = table(true, &protocol.PurposeView{Draws: 1})
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Reclaim" {
		t.Errorf("chose %q for a return that also draws, want Reclaim", got)
	}
}
