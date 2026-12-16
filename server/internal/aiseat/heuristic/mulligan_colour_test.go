package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #6653: a hand whose lands cast none of its spells was kept whenever
// the mulligan cost a card. Round 7's window 82bca27a-5-s3 (Teysa
// Karlov, one mulligan taken) kept two Plains and five black spells.

func plains(id string) protocol.CardView {
	return land(id, 0, func(c *protocol.CardView) {
		c.Name, c.TypeLine = "Plains", "Basic Land — Plains"
		c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{W}"}}
	})
}

// teysaHand is 82bca27a-5-s3's hand.
func teysaHand() []protocol.CardView {
	return []protocol.CardView{
		spell(cardID(1), 0, "Grave Pact", "{1}{B}{B}{B}"),
		creature(cardID(2), 0, "Sifter of Skulls", 4, 3, withCost("{3}{B}")),
		creature(cardID(3), 0, "Vindictive Vampire", 4, 4, withCost("{3}{B}")),
		spell(cardID(4), 0, "Deadly Dispute", "{1}{B}"),
		plains(cardID(5)),
		plains(cardID(6)),
		spell(cardID(7), 0, "Despark", "{W}{B}"),
	}
}

func TestMulliganShipsAHandItsLandsCannotCastWhenTheMulliganCostsACard(t *testing.T) {
	seat := newSeat(0, withHand(teysaHand()...))
	seat.MulligansTaken = 1
	if got := decideMulligan(t, heuristic.New(), seat, 6); got != "Mulligan" {
		t.Fatalf("chose %q on two Plains and five black spells; a six is better than waiting on a black source", got)
	}
	cfg := heuristic.DefaultConfig()
	cfg.KeepNeedsColour = false
	if got := decideMulligan(t, heuristic.NewWithConfig(cfg), seat, 6); got != "Keep hand" {
		t.Fatalf("with KeepNeedsColour off chose %q; the hand was kept on its land count", got)
	}
}

func TestMulliganKeepsTheScrewedHandRatherThanGoToFive(t *testing.T) {
	seat := newSeat(0, withHand(teysaHand()...))
	seat.MulligansTaken = 2
	seat.MulliganBottom = 1
	if got := decideMulligan(t, heuristic.New(), seat, 5); got != "Keep hand" {
		t.Fatalf("chose %q; the bot does not dig past six", got)
	}
}

func TestMulliganShipsAScrewedHandAboveTheLandFloor(t *testing.T) {
	// Three Plains: past KeepNeedsCast's floor, still nothing castable.
	hand := teysaHand()
	hand[3] = plains(cardID(4))
	if got := decideMulligan(t, heuristic.New(), newSeat(0, withHand(hand...)), 7); got != "Mulligan" {
		t.Fatalf("chose %q on three Plains and black spells with the free mulligan", got)
	}
}

func TestMulliganKeepsAScrewedHandWithAColourlessSpell(t *testing.T) {
	// A Signet is castable off any two lands, and finds the colour.
	hand := teysaHand()
	hand[3] = spell(cardID(4), 0, "Arcane Signet", "{2}")
	seat := newSeat(0, withHand(hand...))
	seat.MulligansTaken = 1
	if got := decideMulligan(t, heuristic.New(), seat, 6); got != "Keep hand" {
		t.Fatalf("chose %q with Arcane Signet castable", got)
	}
}
