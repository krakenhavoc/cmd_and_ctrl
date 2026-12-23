package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// data35: a filter land beside a land that pays it is a land drop's mana
// (Config.KeepCountsFilterLands, filter_lands.go).

func basicLand(id, name, sub, produced string) protocol.CardView {
	return land(id, 0, func(c *protocol.CardView) {
		c.Name, c.TypeLine = name, "Basic Land — "+sub
		c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: produced}}
	})
}

func filterLand(id, name, produced string) protocol.CardView {
	return land(id, 0, func(c *protocol.CardView) {
		c.Name, c.TypeLine = name, "Land"
		c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, ManaCost: "{1}", Produced: produced}}
	})
}

// sungrassHand is data35's 835104 seven for ta11c-15-wbg (both seatings,
// seat 1): Plains, Forest and Sungrass Prairie with Love Song of Night
// and Day castable on turn three.
func sungrassHand() []protocol.CardView {
	return []protocol.CardView{
		creature(cardID(1), 0, "Scourge of the Undercity", 2, 1, withCost("{1}{B}")),
		creature(cardID(2), 0, "Gustcloak Cavalier", 2, 2, withCost("{3}{W}{W}")),
		spell(cardID(3), 0, "Social Snub", "{1}{W}{B}"),
		basicLand(cardID(4), "Plains", "Plains", "{W}"),
		filterLand(cardID(5), "Sungrass Prairie", "{G}{W}"),
		spell(cardID(6), 0, "Love Song of Night and Day", "{2}{W}"),
		basicLand(cardID(7), "Forest", "Forest", "{G}"),
	}
}

func TestMulliganCountsAFilterLandBesideALandThatPaysIt(t *testing.T) {
	seat := newSeat(0, withHand(sungrassHand()...))
	if got := decideMulligan(t, heuristic.New(), seat, 7); got != "Keep hand" {
		t.Fatalf("chose %q on Plains, Forest and Sungrass Prairie: three lands' mana, Love Song castable on turn three", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.KeepCountsFilterLands = false
	if got := decideMulligan(t, heuristic.NewWithConfig(cfg), seat, 7); got != "Mulligan" {
		t.Fatalf("with KeepCountsFilterLands off chose %q; the filter land counted as no land, as before", got)
	}
}

func TestMulliganStillShipsFilterLandsWithNothingToPayThem(t *testing.T) {
	hand := sungrassHand()
	hand[3] = filterLand(cardID(4), "Wooded Bastion", "{G}{W}")
	hand[6] = spell(cardID(7), 0, "Kodama's Reach", "{2}{G}")
	if got := decideMulligan(t, heuristic.New(), newSeat(0, withHand(hand...)), 7); got != "Mulligan" {
		t.Fatalf("chose %q on two filter lands and no land to pay either", got)
	}
}

func TestMulliganStillDoesNotCountCabalCoffersBesideALand(t *testing.T) {
	// Coffers takes {2} for one {B} per Swamp: no net mana, so a Plains
	// beside it does not make it a land drop's mana.
	hand := sungrassHand()
	hand[4] = cabalCoffers(cardID(5))
	if got := decideMulligan(t, heuristic.New(), newSeat(0, withHand(hand...)), 7); got != "Mulligan" {
		t.Fatalf("chose %q on Plains, Forest and Cabal Coffers", got)
	}
}
