package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrifice_punisher_tap_source_test.go pins #10248, data179's Emperor seed
// 17930001 turn 7: heuristic0 at 6 poison, its other lands tapped,
// activated Leechridden Swamp ("{B}, {T}: Each opponent loses 1 life")
// under an opponent's Bloodroot Apothecary. The {T} taps the Swamp, so
// the {B} came from a Treasure: 6 → 8 poison, and two proliferates
// later it lost at 18 life. #7023's payment estimate counted the Swamp's
// own {B} as the mana that pays, so the activation was priced as free.

func leechriddenSwamp(id string, controller int) protocol.CardView {
	c := land(id, controller)
	c.Name, c.TypeLine = "Leechridden Swamp", "Land — Swamp"
	c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{B}"}}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0,
		Label:    "{B}, {T}: Each opponent loses 1 life. Activate only if you control two or more black permanents.",
		ManaCost: "{B}", TapCost: true}}
	return c
}

func TestSelfTappingActivationPaysPoisonForItsTreasure(t *testing.T) {
	const label = "Leechridden Swamp: {B}, {T}: Each opponent loses 1 life."
	swamp := leechriddenSwamp(cardID(1), 0)
	moves := []legal.Move{passMove(0), activateMove(t, 0, swamp.InstanceID, label, nil)}
	view := func(poison int, opp protocol.CardView) protocol.GameView {
		board := append(manaLands(3, 0, 90), swamp, treasure(cardID(6), 0), treasure(cardID(7), 0), opp)
		for i := 0; i < 3; i++ {
			board[i].Tapped = true
		}
		return newView([]protocol.PlayerView{newSeat(0, withLife(23), withPoison(poison)), newSeat(1)},
			withBattlefield(board...), withTurn(7, 0, "precombat_main"))
	}
	price := func(pol *heuristic.Policy, poison int, opp protocol.CardView) float64 {
		return rankValue(t, pol, input(0, view(poison, opp), moves...), label)
	}
	apo := bloodrootApothecary(cardID(20), 1)
	bear := creature(cardID(20), 1, "Bear", 3, 3)
	if with, without := price(heuristic.New(), 6, apo), price(heuristic.New(), 6, bear); !(with < without) {
		t.Errorf("the Treasure pays the {B}: under the Apothecary %g, without %g; want it cheaper without", with, without)
	}
	if with := price(heuristic.New(), 8, apo); with > -1000 {
		t.Errorf("at 8 poison the Treasure's two counters are the tenth: %g, want refused", with)
	}
	if i, why := decideOn(t, heuristic.New(), view(6, apo), moves...); i != 0 {
		t.Errorf("at 6 poison the bot cracked a Treasure into the Apothecary for 1 life each (%s)", why)
	}
	if off := price(noSacrificePunishers(), 8, apo); off <= -1000 {
		t.Errorf("back-out: with PriceSacrificePunishers off the activation is refused (%g)", off)
	}
}

// TestSelfTappingActivationWithAnotherLandIsFree: an untapped land
// other than the source pays the {B}, so no Treasure is cracked and the
// Apothecary charges nothing.
func TestSelfTappingActivationWithAnotherLandIsFree(t *testing.T) {
	const label = "Leechridden Swamp: {B}, {T}: Each opponent loses 1 life."
	swamp := leechriddenSwamp(cardID(1), 0)
	moves := []legal.Move{passMove(0), activateMove(t, 0, swamp.InstanceID, label, nil)}
	price := func(opp protocol.CardView) float64 {
		board := append(manaLands(1, 0, 90), swamp, treasure(cardID(6), 0), opp)
		board[0].ManaAbilities[0].Produced = "{B}"
		v := newView([]protocol.PlayerView{newSeat(0, withLife(23), withPoison(8)), newSeat(1)},
			withBattlefield(board...), withTurn(7, 0, "precombat_main"))
		return rankValue(t, heuristic.New(), input(0, v, moves...), label)
	}
	if with, without := price(bloodrootApothecary(cardID(20), 1)), price(creature(cardID(20), 1, "Bear", 3, 3)); with != without {
		t.Errorf("a land pays it: under the Apothecary %g, without %g; want equal", with, without)
	}
}
