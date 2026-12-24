package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cost_land_colors_test.go is bot52's Config.CostSacrificeLandColors
// (cost_land_colors.go): the land a cast's cost sacrifices is priced by
// the colours it makes.

// harrowSacTable is seed 52004 turn 6 cut down (m3c-tricky-terrain):
// Command Tower (green or blue), Island, two Forests and Urza's Power
// Plant (one Forest fewer than the game's, to keep Harrow's ramp price);
// in hand Harrow, a green and blue six-drop, and Urza's Mine and Tower
// (in the game the Mine was out). One Harrow move per land, Command
// Tower's first and the Power Plant's before the Forests, so a tie goes
// to either.
func harrowSacTable(t *testing.T) aiseat.Input {
	t.Helper()
	tower := land(cardID(1), 0)
	tower.Name, tower.TypeLine = "Command Tower", "Land"
	tower.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{G|U}"}}
	plant := land(cardID(6), 0)
	plant.Name, plant.TypeLine = "Urza's Power Plant", "Land — Urza's Power-Plant"
	plant.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{C}", Label: "Add {C}, or {C}{C} with an Urza's Mine and an Urza's Tower"}}
	urza := func(id int, name, sub string) protocol.CardView {
		c := land(cardID(id), 0)
		c.Name, c.TypeLine = name, "Land — Urza's "+sub
		return c
	}
	bf := []protocol.CardView{tower, plant,
		basicOf(cardID(2), "Island", "{U}"),
		basicOf(cardID(3), "Forest", "{G}"), basicOf(cardID(4), "Forest", "{G}")}
	h := harrow(cardID(20), 0)
	big := spell(cardID(21), 0, "Hydra", "{3}{G}{G}{U}")
	big.TypeLine = "Creature — Hydra"
	v := newView([]protocol.PlayerView{newSeat(0, withHand(h, big, urza(22, "Urza's Mine", "Mine"), urza(23, "Urza's Tower", "Tower")), landPlayed(1)), newSeat(1, withHandCount(5)), newSeat(2, withHandCount(5)), newSeat(3, withHandCount(5))},
		withBattlefield(bf...), withTurn(6, 0, "precombat_main"))
	v.Turn.PriorityHolder = 0
	moves := []legal.Move{passMove(0)}
	for _, c := range bf {
		m := sacrificeCast(t, 0, h, c.InstanceID)
		m.Label = "Cast Harrow (sacrificing " + c.Name + ")"
		moves = append(moves, m)
	}
	return input(0, v, moves...)
}

func TestHarrowSacrificesAForestNotCommandTower(t *testing.T) {
	in := harrowSacTable(t)
	off := withConfig(func(c *heuristic.Config) { c.CostSacrificeLandColors = false })
	if got := chose(t, in, decide(t, off, in)); got != "Cast Harrow (sacrificing Command Tower)" {
		t.Fatalf("switch off: chose %q; want the first offered, or the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Cast Harrow (sacrificing Forest)" {
		t.Errorf("chose %q (%s); want a Forest given up, not Command Tower, the only Island or the Tron piece", got, d.Reason)
	}
}

func TestCostSacrificeLandColorsSwitch(t *testing.T) {
	if heuristic.BaselineConfig().CostSacrificeLandColors || !heuristic.DefaultConfig().CostSacrificeLandColors {
		t.Error("want CostSacrificeLandColors on in DefaultConfig and off in BaselineConfig")
	}
}
