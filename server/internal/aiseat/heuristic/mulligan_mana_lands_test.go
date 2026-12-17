package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #6702: round 9's judged keeps. A zero-land hand after one mulligan
// was kept at the stop at six, and Cabal Coffers counted as a land
// drop's mana though it makes nothing without Swamps.

func cabalCoffers(id string) protocol.CardView {
	return land(id, 0, func(c *protocol.CardView) {
		c.Name, c.TypeLine = "Cabal Coffers", "Land"
		c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, ManaCost: "{2}"}}
	})
}

func myriadLandscape(id string) protocol.CardView {
	return land(id, 0, func(c *protocol.CardView) {
		c.Name, c.TypeLine = "Myriad Landscape", "Land"
		c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{C}"}}
	})
}

func handRock(id, name, cost string) protocol.CardView {
	c := spell(id, 0, name, cost)
	c.TypeLine = "Artifact"
	c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{C}"}}
	return c
}

// coffersHand is judged-d76071dc-6-s0's hand.
func coffersHand() []protocol.CardView {
	return []protocol.CardView{
		handRock(cardID(1), "Mind Stone", "{2}"),
		spell(cardID(2), 0, "Diabolic Tutor", "{2}{B}{B}"),
		creature(cardID(3), 0, "Plaguecrafter", 3, 2, withCost("{2}{B}")),
		creature(cardID(4), 0, "Sheoldred, the Apocalypse", 4, 5, withCost("{2}{B}{B}")),
		myriadLandscape(cardID(5)),
		cabalCoffers(cardID(6)),
		handRock(cardID(7), "Thought Vessel", "{2}"),
	}
}

func TestMulliganDoesNotCountCabalCoffersAsALandDrop(t *testing.T) {
	seat := newSeat(0, withHand(coffersHand()...))
	seat.MulligansTaken = 1
	if got := decideMulligan(t, heuristic.New(), seat, 6); got != "Mulligan" {
		t.Fatalf("chose %q; Coffers makes nothing alone, so the hand has one source and casts nothing on turn 2", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.KeepCountsManaLands = false
	if got := decideMulligan(t, heuristic.NewWithConfig(cfg), seat, 6); got != "Keep hand" {
		t.Fatalf("with KeepCountsManaLands off chose %q; every land counted, as before", got)
	}
}

func TestMulliganKeepsCoffersBesideTwoLandsThatMakeMana(t *testing.T) {
	hand := coffersHand()
	hand[1] = land(cardID(2), 0, func(c *protocol.CardView) {
		c.Name, c.TypeLine = "Swamp", "Basic Land — Swamp"
		c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{B}"}}
	})
	seat := newSeat(0, withHand(hand...))
	seat.MulligansTaken = 1
	if got := decideMulligan(t, heuristic.New(), seat, 6); got != "Keep hand" {
		t.Fatalf("chose %q on Swamp, Landscape, Coffers and two rocks", got)
	}
}

func TestMulliganCountsAFetchLandWithNoManaRow(t *testing.T) {
	// A fetch land shows no mana ability; it still finds a land drop.
	hand := game2Hand()
	hand[1] = land(cardID(2), 0, func(c *protocol.CardView) {
		c.Name, c.TypeLine = "Prismatic Vista", "Land"
		c.ManaAbilities = nil
	})
	hand[6] = spell(cardID(7), 0, "Arcane Signet", "{2}")
	if got := decideMulligan(t, heuristic.New(), newSeat(0, withHand(hand...)), 7); got != "Keep hand" {
		t.Fatalf("chose %q on Mountain, Prismatic Vista and a Signet", got)
	}
}

// noLandHand is judged-a8d07aa9-7-s3's hand: seven spells, no land.
func noLandHand() []protocol.CardView {
	return []protocol.CardView{
		spell(cardID(1), 0, "Call the Coppercoats", "{2}{W}"),
		spell(cardID(2), 0, "Spear of Heliod", "{1}{W}{W}"),
		spell(cardID(3), 0, "Sword of Fire and Ice", "{3}"),
		creature(cardID(4), 0, "Lyra Dawnbringer", 5, 5, withCost("{3}{W}{W}")),
		spell(cardID(5), 0, "Lightning Greaves", "{2}"),
		spell(cardID(6), 0, "Teferi's Protection", "{2}{W}"),
		spell(cardID(7), 0, "Anointed Procession", "{3}{W}"),
	}
}

func TestMulliganShipsANoLandHandPastTheStops(t *testing.T) {
	// Two mulligans taken (the first free): out of mulligans, and the
	// next hand is five. A no-land six casts nothing; a five might.
	seat := newSeat(0, withHand(noLandHand()...))
	seat.MulligansTaken = 2
	seat.MulliganBottom = 1
	if got := decideMulligan(t, heuristic.New(), seat, 5); got != "Mulligan" {
		t.Fatalf("chose %q on seven spells and no land", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.MulliganNoLandTo = 0
	if got := decideMulligan(t, heuristic.NewWithConfig(cfg), seat, 5); got != "Keep hand" {
		t.Fatalf("with MulliganNoLandTo 0 chose %q; the stops kept it, as before", got)
	}
}

func TestMulliganKeepsANoLandHandRatherThanGoToFour(t *testing.T) {
	seat := newSeat(0, withHand(noLandHand()...))
	seat.MulligansTaken = 3
	seat.MulliganBottom = 2
	if got := decideMulligan(t, heuristic.New(), seat, 4); got != "Keep hand" {
		t.Fatalf("chose %q; MulliganNoLandTo 5 stops at five", got)
	}
}

func TestMulliganShipsCoffersAloneAsANoLandHand(t *testing.T) {
	hand := noLandHand()
	hand[6] = cabalCoffers(cardID(7))
	seat := newSeat(0, withHand(hand...))
	seat.MulligansTaken = 2
	seat.MulliganBottom = 1
	if got := decideMulligan(t, heuristic.New(), seat, 5); got != "Mulligan" {
		t.Fatalf("chose %q on Cabal Coffers and six spells", got)
	}
}

// reanimatorHand is judged-eac0a6d6-4-s1's hand: two lands, no ramp.
func reanimatorHand() []protocol.CardView {
	swamp := land(cardID(4), 0, func(c *protocol.CardView) {
		c.Name, c.TypeLine = "Swamp", "Basic Land — Swamp"
		c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{B}"}}
	})
	path := land(cardID(5), 0, func(c *protocol.CardView) {
		c.Name, c.TypeLine = "Path of Ancestry", "Land"
		c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{W|U|B|R|G}"}}
	})
	return []protocol.CardView{
		spell(cardID(1), 0, "Lightning Greaves", "{2}"),
		creature(cardID(2), 0, "Sheoldred, Whispering One", 6, 6, withCost("{5}{B}{B}")),
		creature(cardID(3), 0, "Warren Soultrader", 3, 3, withCost("{2}{B}")),
		swamp,
		path,
		spell(cardID(6), 0, "Ripples of Undeath", "{1}{B}"),
		creature(cardID(7), 0, "Beast Whisperer", 4, 5, withCost("{2}{G}{G}")),
	}
}

func TestMulliganShipsATwoLanderWithNoRampWhenAsked(t *testing.T) {
	seat := newSeat(0, withHand(reanimatorHand()...))
	if got := decideMulligan(t, heuristic.New(), seat, 7); got != "Keep hand" {
		t.Fatalf("default chose %q; KeepTwoLandsNeedRamp ships off", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.KeepTwoLandsNeedRamp = true
	p := heuristic.NewWithConfig(cfg)
	if got := decideMulligan(t, p, seat, 7); got != "Mulligan" {
		t.Fatalf("with KeepTwoLandsNeedRamp chose %q on two lands and no ramp, free", got)
	}
	// Not when the mulligan costs a card.
	seat.MulligansTaken = 1
	if got := decideMulligan(t, p, seat, 6); got != "Keep hand" {
		t.Fatalf("chose %q with the mulligan costing a card", got)
	}
	// And a castable rock is ramp.
	hand := reanimatorHand()
	hand[0] = handRock(cardID(1), "Arcane Signet", "{2}")
	if got := decideMulligan(t, p, newSeat(0, withHand(hand...)), 7); got != "Keep hand" {
		t.Fatalf("chose %q with Arcane Signet castable", got)
	}
}
