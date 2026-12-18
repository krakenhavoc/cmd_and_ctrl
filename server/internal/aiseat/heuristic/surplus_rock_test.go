package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// surplus_rock_test.go is #6764's Config.SurplusRocks
// (judged-f83a81fc-1998-s1): at nine sources the cleanup discard threw
// away Exotic Orchard and kept Fellwar Stone.

// surplusRockWindow is the bot at `lands` Forests with Fellwar Stone, a
// Forest and Doubling Season in hand.
func surplusRockWindow(lands int) (protocol.GameView, []protocol.CardView) {
	stone := spell(cardID(1), 0, "Fellwar Stone", "{2}")
	stone.TypeLine = "Artifact"
	stone.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, Ref: "own:0", Label: "Add one mana", TapCost: true}}
	season := spell(cardID(2), 0, "Doubling Season", "{4}{G}")
	season.TypeLine = "Enchantment"
	hand := []protocol.CardView{stone, season, manaLand(cardID(3), 0, "Forest", "Basic Land — Forest", "{G}")}
	var bf []protocol.CardView
	for i := 0; i < lands; i++ {
		bf = append(bf, manaLand(cardID(20+i), 0, "Forest", "Basic Land — Forest", "{G}"))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)},
		withBattlefield(bf...), withTurn(30, 0, "cleanup"))
	return v, hand
}

func noSurplusRocks() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.SurplusRocks = false
	return heuristic.NewWithConfig(c)
}

func TestASurplusRockGoesBeforeASurplusLand(t *testing.T) {
	v, hand := surplusRockWindow(9)
	if got := cheapestToKeep(t, noSurplusRocks(), v, hand); got != "Forest" {
		t.Fatalf("with SurplusRocks off the cheapest card to keep is %s, want the Forest: the test shows nothing", got)
	}
	if got := cheapestToKeep(t, heuristic.New(), v, hand); got != "Fellwar Stone" {
		t.Errorf("cheapest to keep at nine sources is %s, want Fellwar Stone: the land is free to play", got)
	}
}

// Short of seven sources the rock is ramp and keeps its price.
func TestARockShortOfTheManaWantedKeepsItsPrice(t *testing.T) {
	v, hand := surplusRockWindow(4)
	if on, off := cheapestToKeep(t, heuristic.New(), v, hand), cheapestToKeep(t, noSurplusRocks(), v, hand); on != off {
		t.Errorf("at four sources the cheapest card to keep is %s, %s with SurplusRocks off", on, off)
	}
}
