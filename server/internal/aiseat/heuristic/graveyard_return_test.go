package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// graveyard_return_test.go — #7009: encore, unearth and Skeleton Crew
// priced by the creature they return.

func flatGraveyard() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceGraveyardReturns = false
	return heuristic.NewWithConfig(cfg)
}

// graveyardCreature is a creature card in seat 0's graveyard with one
// graveyard row that declares how it returns.
func graveyardCreature(id, name string, power, tough int, label, cost, kind string, sorcery bool) protocol.CardView {
	c := creature(id, 0, name, power, tough)
	c.ZoneAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: label, ManaCost: cost, SorcerySpeed: sorcery,
		Purpose: &protocol.PurposeView{ReturnsSource: kind}}}
	return c
}

// graveyardReturnPrice prices the row and passing for seat 0 in `step`
// of seat `active`'s turn, under pol, with three opponents and an empty
// opposing board.
func graveyardReturnPrice(t *testing.T, pol *heuristic.Policy, card protocol.CardView, active int, step string) (act, pass float64) {
	t.Helper()
	v := newView([]protocol.PlayerView{newSeat(0, withGraveyard(card)), newSeat(1, withLife(30)), newSeat(2, withLife(30)), newSeat(3, withLife(30))},
		withBattlefield(swamps(8, 40)...), withTurn(9, active, step))
	moves := []legal.Move{passMove(0), activateMove(t, 0, card.InstanceID, card.Name+": "+card.ZoneAbilities[0].Label, nil)}
	return valueOf(t, pol, v, 1, moves...), valueOf(t, pol, v, 0, moves...)
}

// Skeleton Crew (seed 50104, lcc-blood-rites) was offered in upkeep,
// draw and instant windows at 0.50 and never returned.
func TestSkeletonCrewReturnsForItsBody(t *testing.T) {
	crew := graveyardCreature(cardID(1), "Skeleton Crew", 5, 5,
		"{5}{B}: Return this card from your graveyard to the battlefield tapped.", "{5}{B}", "battlefield", false)
	got, _ := graveyardReturnPrice(t, heuristic.New(), crew, 1, "end")
	flat, _ := graveyardReturnPrice(t, flatGraveyard(), crew, 1, "end")
	if got <= heuristic.DefaultConfig().InstantThreshold || got <= flat {
		t.Errorf("Skeleton Crew's return scored %.2f in an opponent's end step, %.2f flat: want its body, above InstantThreshold", got, flat)
	}
}

// Lamentation's encore on a four-seat table is three hasty 6/6 attacks.
func TestEncoreAttacksEachOpponent(t *testing.T) {
	lam := graveyardCreature(cardID(1), "Lamentation", 6, 6, "Encore {6}{B}{B}", "{6}{B}{B}", "encore", true)
	got, pass := graveyardReturnPrice(t, heuristic.New(), lam, 0, "precombat_main")
	flat, _ := graveyardReturnPrice(t, flatGraveyard(), lam, 0, "precombat_main")
	if got <= flat || got <= pass {
		t.Errorf("encore before combat scored %.2f, %.2f flat, passing %.2f: want three attacks' worth", got, flat, pass)
	}
	// After combat the copies attack nobody and are sacrificed at the end
	// step: nothing to buy.
	if after, pass := graveyardReturnPrice(t, heuristic.New(), lam, 0, "postcombat_main"); after > pass+heuristic.DefaultConfig().PassThreshold {
		t.Errorf("encore after combat scored %.2f, passing %.2f: want no more than passing", after, pass)
	}
}

// Unearth is one hasty attack.
func TestUnearthAttacksThisTurn(t *testing.T) {
	c := graveyardCreature(cardID(1), "Dregscape Zombie", 4, 4, "Unearth {B}", "{B}", "unearth", true)
	got, _ := graveyardReturnPrice(t, heuristic.New(), c, 0, "precombat_main")
	flat, _ := graveyardReturnPrice(t, flatGraveyard(), c, 0, "precombat_main")
	if got <= flat {
		t.Errorf("unearth before combat scored %.2f, %.2f flat: want its attack", got, flat)
	}
}
