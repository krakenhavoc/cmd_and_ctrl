package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// rock_covers_land_test.go is #6768's Config.RockCoversLand
// (judged-2bbd079a-1393-s0): at six lands, Frantic Search's discard kept a
// Mountain over Talisman of Creativity and Thermo-Alchemist, both
// castable now.

// rockCoversLandWindow is the bot at `lands` Mountains in its main phase
// with Talisman of Creativity, Thermo-Alchemist and a Mountain in hand.
func rockCoversLandWindow(lands int) (protocol.GameView, []protocol.CardView) {
	talisman := spell(cardID(1), 0, "Talisman of Creativity", "{2}")
	talisman.TypeLine = "Artifact"
	talisman.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, Ref: "own:0", Label: "Add {C}", TapCost: true}}
	alchemist := creature(cardID(2), 0, "Thermo-Alchemist", 0, 3)
	alchemist.ManaCost = "{1}{R}"
	hand := []protocol.CardView{talisman, alchemist, manaLand(cardID(3), 0, "Mountain", "Basic Land — Mountain", "{R}")}
	var bf []protocol.CardView
	for i := 0; i < lands; i++ {
		bf = append(bf, manaLand(cardID(20+i), 0, "Mountain", "Basic Land — Mountain", "{R}"))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)},
		withBattlefield(bf...), withTurn(30, 0, "precombat_main"))
	return v, hand
}

func rocksNoLand() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.RockCoversLand = false
	return heuristic.NewWithConfig(c)
}

// Six lands and a castable Talisman are the seventh source: the Mountain
// is the surplus card, not one of the spells.
func TestACastableRockMakesTheLandSurplus(t *testing.T) {
	v, hand := rockCoversLandWindow(6)
	if got := cheapestToKeep(t, rocksNoLand(), v, hand); got == "Mountain" {
		t.Fatal("without the switch the Mountain is already the cheapest to keep: the test shows nothing")
	}
	if got := cheapestToKeep(t, heuristic.New(), v, hand); got != "Mountain" {
		t.Errorf("cheapest to keep is %s, want the Mountain: six lands and a castable Talisman", got)
	}
}

// At four lands the rock and the land are both still wanted: the land
// keeps its floor as before.
func TestTheLandBelowTheCapKeepsItsFloorBesideARock(t *testing.T) {
	v, hand := rockCoversLandWindow(4)
	on, off := cheapestToKeep(t, heuristic.New(), v, hand), cheapestToKeep(t, rocksNoLand(), v, hand)
	if on != off || on == "Mountain" {
		t.Errorf("at four lands cheapest to keep is %s, %s without the switch; want the same, not the Mountain", on, off)
	}
}

func TestRockCoversLandIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().RockCoversLand || !heuristic.DefaultConfig().RockCoversLand {
		t.Error("RockCoversLand: want on in DefaultConfig and off in BaselineConfig")
	}
}
