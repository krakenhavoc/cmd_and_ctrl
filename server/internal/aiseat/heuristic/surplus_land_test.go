package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// surplus_land_test.go is #6768's Config.LandFloorCountsHand. Lost game B
// 11038 (#3615 round 11, seq 585): at five lands, with four more lands in
// hand, the bot discarded Doom Blade to hand size.

// surplusLandWindow is the bot at five Swamps with Doom Blade, Night's
// Whisper and `lands` Swamps in hand.
func surplusLandWindow(lands int) (protocol.GameView, []protocol.CardView) {
	doom := spell(cardID(1), 0, "Doom Blade", "{1}{B}")
	doom.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	hand := []protocol.CardView{doom, spell(cardID(2), 0, "Night's Whisper", "{1}{B}")}
	for i := 0; i < lands; i++ {
		hand = append(hand, manaLand(cardID(3+i), 0, "Swamp", "Basic Land — Swamp", "{B}"))
	}
	var bf []protocol.CardView
	for i := 0; i < 5; i++ {
		bf = append(bf, manaLand(cardID(20+i), 0, "Swamp", "Basic Land — Swamp", "{B}"))
	}
	bf = append(bf, creature(cardID(40), 1, "Ogre", 3, 3))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)},
		withBattlefield(bf...), withTurn(14, 0, "cleanup"))
	return v, hand
}

func cheapestToKeep(t *testing.T, p *heuristic.Policy, v protocol.GameView, hand []protocol.CardView) string {
	t.Helper()
	order := p.DiscardPrice(input(0, v))
	if order == nil {
		t.Fatal("DiscardPrice is nil")
	}
	best, bestV := "", 0.0
	for i := range hand {
		pv := order(legal.TargetCandidate{ID: uuid.MustParse(hand[i].InstanceID)})
		if best == "" || pv < bestV {
			best, bestV = hand[i].Name, pv
		}
	}
	return best
}

func landFloorAll() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.LandFloorCountsHand = false
	return heuristic.NewWithConfig(c)
}

func TestASurplusLandGoesBeforeRemoval(t *testing.T) {
	v, hand := surplusLandWindow(6)
	// DiscardKeepsAnswers (#7242) keeps Doom Blade over Night's Whisper by
	// itself, so the control is without it too.
	c := heuristic.DefaultConfig()
	c.LandFloorCountsHand, c.DiscardKeepsAnswers = false, false
	if got := cheapestToKeep(t, heuristic.NewWithConfig(c), v, hand); got != "Doom Blade" {
		t.Fatalf("with every land at the floor the cheapest card to keep is %s, want Doom Blade: the test shows nothing", got)
	}
	if got := cheapestToKeep(t, heuristic.New(), v, hand); got != "Swamp" {
		t.Errorf("cheapest to keep is %s, want a surplus Swamp: five in play and six in hand", got)
	}
}

// The land the deck still needs keeps its floor: five in play and one in
// hand is six sources, short of seven.
func TestTheLandStillNeededKeepsItsFloor(t *testing.T) {
	v, hand := surplusLandWindow(1)
	on, off := cheapestToKeep(t, heuristic.New(), v, hand), cheapestToKeep(t, landFloorAll(), v, hand)
	if on != off {
		t.Errorf("one land in hand at five sources: cheapest to keep is %s, %s with every land at the floor", on, off)
	}
}

func TestBaselineGivesEveryLandTheFloor(t *testing.T) {
	if heuristic.BaselineConfig().LandFloorCountsHand {
		t.Error("BaselineConfig counts the hand for the land floor; it is the pre-S66 heuristic")
	}
	if !heuristic.DefaultConfig().LandFloorCountsHand {
		t.Error("DefaultConfig gives a surplus land the floor (#6768)")
	}
}
