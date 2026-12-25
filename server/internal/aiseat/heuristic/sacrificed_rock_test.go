package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrificed_rock_test.go is #7149: Commander's Sphere's "Sacrifice this
// artifact: Draw a card" once the Sphere has been tapped for mana. The
// tapped discount is for this turn only, so a sacrificed rock costs its
// untapped value: kept while the hand wants its mana, still cashed in
// when it is spare.

// commandersSphere is Commander's Sphere, tapped, with its draw row as
// the view projects it.
func commandersSphere(id string) protocol.CardView {
	c := rock(id, 0, "Commander's Sphere", "{3}", protocol.ManaAbilityView{Index: 0, TapCost: true, Produced: "{G}"})
	c.Tapped = true
	value := []string{"value"}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: "Sacrifice this artifact: Draw a card.", SacrificeSelf: true,
		Purpose: &protocol.PurposeView{Draws: 1, Answers: &value},
	}}
	return c
}

// sphereBoard is the tapped Sphere and n lands in the bot's main phase,
// with the hand given and the Sphere's draw on offer.
func sphereBoard(t *testing.T, lands int, hand ...protocol.CardView) aiseat.Input {
	t.Helper()
	bf := append(manaLands(lands, 0, 100), commandersSphere(cardID(1)))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)}, withBattlefield(bf...), withTurn(9, 0, "precombat_main"))
	return input(0, v, passMove(0), activate(t, 0, cardID(1), "Commander's Sphere: draw a card", nil))
}

// tappedRockSac is today's heuristic with the switch off, as the arena's
// `heuristic-tappedrocksac` seats it, and with #7872's price for a rock the
// hand wants (WantedRockCostsMana) off too, since it keeps the Sphere alone.
func tappedRockSac() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.SacrificedRockUntaps = false
	cfg.WantedRockCostsMana = false
	return heuristic.NewWithConfig(cfg)
}

// judged-c996218c-1466-s2: six lands and a seven-drop in hand. The
// tapped Sphere is the seventh mana next turn; it is kept. With the
// switch off its tapped value (0.55) let the card (1.20) clear the bar.
// The seven-drop's pips are ones the Mountains and the Sphere pay
// (Config.SpareRockWantsOnColor).
func TestTappedSphereKeptWhileTheHandWantsItsMana(t *testing.T) {
	seven := creature(cardID(50), 0, "Seven Drop", 7, 7)
	seven.ManaCost = "{4}{R}{R}{G}"
	in := sphereBoard(t, 6, seven)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want the Sphere kept for the seventh mana", got)
	}
	if got := chose(t, in, decide(t, tappedRockSac(), in)); got != "Commander's Sphere: draw a card" {
		t.Errorf("with the switch off the heuristic chose %q, want the sacrifice it made before #7149", got)
	}
}

// A spare Sphere (seven lands, nothing in hand to cast) is still cashed
// in, tapped or not.
func TestSpareTappedSphereStillCashedIn(t *testing.T) {
	in := sphereBoard(t, 7)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Commander's Sphere: draw a card" {
		t.Errorf("the heuristic chose %q, want the spare Sphere cashed in for a card", got)
	}
}
