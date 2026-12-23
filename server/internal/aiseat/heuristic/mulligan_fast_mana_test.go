package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mulligan_fast_mana_test.go is Config.KeepCountsFastMana (#3615 bot28).

// deepClueHand is seed 7557000's second seven (mkc-deep-clue-sea, one
// mulligan taken): Forest, Sol Ring, Arcane Signet and four spells.
func deepClueHand() []protocol.CardView {
	return []protocol.CardView{
		basic(cardID(1), "Forest", "{G}"),
		creature(cardID(2), 0, "Ainok Survivalist", 2, 1, withCost("{1}{G}")),
		solRing(cardID(3), 0),
		creature(cardID(4), 0, "Esix, Fractal Bloom", 4, 4, withCost("{4}{G}{U}")),
		spell(cardID(5), 0, "Mission Briefing", "{U}{U}"),
		arcaneSignet(cardID(6), 0),
		creature(cardID(7), 0, "Thought Monitor", 2, 2, withCost("{6}{U}")),
	}
}

// trickyTerrainHand is seed 7560000's second seven (m3c-tricky-terrain):
// Forest, Sol Ring, Thought Vessel, Magus of the Candelabra and three
// spells.
func trickyTerrainHand() []protocol.CardView {
	return []protocol.CardView{
		spell(cardID(1), 0, "Arcane Denial", "{1}{U}"),
		spell(cardID(2), 0, "Evacuation", "{3}{U}{U}"),
		rock(cardID(3), 0, "Thought Vessel", "{2}", protocol.ManaAbilityView{TapCost: true, Produced: "{C}"}),
		basic(cardID(4), "Forest", "{G}"),
		creature(cardID(5), 0, "Magus of the Candelabra", 1, 2, withCost("{G}")),
		solRing(cardID(6), 0),
		creature(cardID(7), 0, "Walking Ballista", 0, 0, withCost("{X}{X}")),
	}
}

// velociHand is seed 7556009's second seven (lcc-veloci-ramp-tor):
// Rootbound Crag, Sol Ring, Arcane Signet and four spells.
func velociHand() []protocol.CardView {
	crag := land(cardID(6), 0)
	crag.Name, crag.TypeLine = "Rootbound Crag", "Land"
	crag.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "{R|G}"}}
	return []protocol.CardView{
		creature(cardID(1), 0, "Tributary Instructor", 3, 3, withCost("{3}{G}")),
		spell(cardID(2), 0, "Contest of Claws", "{1}{G}"),
		arcaneSignet(cardID(3), 0),
		creature(cardID(4), 0, "Regal Behemoth", 5, 5, withCost("{4}{G}{G}")),
		solRing(cardID(5), 0),
		crag,
		creature(cardID(7), 0, "Wayta, Trainer Prodigy", 2, 3, withCost("{R}{G}{W}")),
	}
}

func fastManaOff() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.KeepCountsFastMana = false
	return heuristic.NewWithConfig(cfg)
}

func TestMulliganKeepsOneLandSolRingAndASecondRockAtSix(t *testing.T) {
	for name, hand := range map[string][]protocol.CardView{
		"7557000 deep-clue-sea":  deepClueHand(),
		"7560000 tricky-terrain": trickyTerrainHand(),
		"7556009 veloci-ramp":    velociHand(),
	} {
		// One mulligan taken (the free one): keeping is seven, and the
		// mulligan leads to six.
		seat := newSeat(0, withHand(hand...))
		seat.MulligansTaken = 1
		if got := decideMulligan(t, heuristic.New(), seat, 6); got != "Keep hand" {
			t.Errorf("%s: on chose %q, want the keep", name, got)
		}
		if got := decideMulligan(t, fastManaOff(), seat, 6); got != "Mulligan" {
			t.Errorf("%s: off chose %q, want the old mulligan", name, got)
		}
		// Two taken, one to the bottom: a six-card keep against five.
		seat.MulligansTaken, seat.MulliganBottom = 2, 1
		if got := decideMulligan(t, heuristic.New(), seat, 5); got != "Keep hand" {
			t.Errorf("%s at six: on chose %q, want the keep", name, got)
		}
	}
}

// The free mulligan is unchanged: a fresh seven is better than one land.
func TestMulliganStillShipsOneLandSolRingOnTheFreeMulligan(t *testing.T) {
	seat := newSeat(0, withHand(deepClueHand()...))
	if got := decideMulligan(t, heuristic.New(), seat, 7); got != "Mulligan" {
		t.Errorf("chose %q on the free mulligan, want it taken", got)
	}
}

// Sol Ring alone is not a second land: it needs a second source.
func TestMulliganSolRingWithoutASecondSourceIsOneLand(t *testing.T) {
	hand := deepClueHand()
	hand[5] = creature(cardID(6), 0, "Bear", 2, 2, withCost("{1}{G}"))
	seat := newSeat(0, withHand(hand...))
	seat.MulligansTaken = 1
	if got := decideMulligan(t, heuristic.New(), seat, 6); got != "Mulligan" {
		t.Errorf("chose %q with Sol Ring and no second source, want the mulligan", got)
	}
}

// An Elf is one mana, not two: judged-d9da91c1-6-s2's Forest and
// Llanowar Elves stays a mulligan at six.
func TestMulliganForestAndElvesStaysOneLand(t *testing.T) {
	seat := newSeat(0, withHand(oneLandHand()...))
	seat.MulligansTaken, seat.MulliganBottom = 2, 1
	if got := decideMulligan(t, heuristic.New(), seat, 5); got != "Mulligan" {
		t.Errorf("chose %q, want the one-land six mulliganed", got)
	}
}
