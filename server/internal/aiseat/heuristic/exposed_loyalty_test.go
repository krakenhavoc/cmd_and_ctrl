package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// exposed_loyalty_test.go pins Config.PriceExposedLoyalty (#7720,
// exposed_loyalty.go): a minus ability that leaves the planeswalker within
// one opposing attacker's reach is charged for the walker.

const exposedMinus = "−3: Destroy target permanent."

// exposedWindow is seat 0's main phase with a walker on loyalty and the
// opposing creatures in theirs, offered a −3 at target.
func exposedWindow(t *testing.T, loyalty int, target string, theirs ...protocol.CardView) aiseat.Input {
	t.Helper()
	w := walkerView(cardID(1), 0, loyalty)
	w.ActivatedAbilities = []protocol.ActivatedAbilityView{
		{Index: 0, Ref: "own:0", Label: exposedMinus, SorcerySpeed: true, LoyaltyCost: loyaltyp(-3)},
	}
	rock := protocol.CardView{InstanceID: cardID(30), Name: "Rock", TypeLine: "Artifact",
		Owner: seatID(1).String(), Controller: seatID(1).String(), KnownByYou: true}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(append([]protocol.CardView{w, rock}, theirs...)...), withTurn(9, 0, "precombat_main"))
	row := walkerRow(t, w, 0, -3, exposedMinus, map[string]string{"kind": "card", "id": target})
	return input(0, v, passMove(0), row)
}

func exposedOff() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceExposedLoyalty = false
	return heuristic.NewWithConfig(cfg)
}

// From 4 to 1 with a 2/2 across the table, the −3 at the artifact costs
// the walker's chance of surviving the 2/2.
func TestExposedLoyaltyIsCharged(t *testing.T) {
	in := exposedWindow(t, 4, cardID(30), creature(cardID(20), 1, "Bear", 2, 2))
	on, off := rankValue(t, heuristic.New(), in, exposedMinus), rankValue(t, exposedOff(), in, exposedMinus)
	if on >= off-0.5 {
		t.Errorf("the −3 that leaves the walker on 1 next to a 2/2 is %.2f, with the switch off %.2f: want a charge", on, off)
	}
}

// No charge where the ability changes nothing about the walker's reach.
func TestExposedLoyaltyLeavesTheRestAlone(t *testing.T) {
	cases := map[string]aiseat.Input{
		// It kills the one creature that could hit the walker.
		"the target is the only attacker": exposedWindow(t, 4, cardID(20), creature(cardID(20), 1, "Bear", 2, 2)),
		// 4 loyalty is still more than the 2/2 can take.
		"loyalty to spare": exposedWindow(t, 7, cardID(30), creature(cardID(20), 1, "Bear", 2, 2)),
		// The 5/5 finishes the walker on 4 already.
		"already in reach": exposedWindow(t, 4, cardID(30), creature(cardID(20), 1, "Giant", 5, 5)),
		// A wall cannot attack it.
		"a defender": exposedWindow(t, 4, cardID(30), creature(cardID(20), 1, "Wall", 0, 4, keywords("defender"))),
	}
	for name, in := range cases {
		if on, off := rankValue(t, heuristic.New(), in, exposedMinus), rankValue(t, exposedOff(), in, exposedMinus); !nearly(on, off) {
			t.Errorf("%s: the −3 is %.2f, want %.2f as with the switch off", name, on, off)
		}
	}
}

// #10150: Kaito, Bane of Nightmares is a 3/4 Ninja creature on its
// controller's turn, not a planeswalker (CR 205.1b), and its −2 from 4
// still leaves it on 2 for the opponents' turns, when it is one again.
// Seed 13310102 turn 6 in small: a 2/2 across the table takes it.
func TestExposedLoyaltyReadsACreatureWalker10150(t *testing.T) {
	const kaitoMinus = "−2: Tap target creature. Put two stun counters on it."
	kaito := func(theirs ...protocol.CardView) aiseat.Input {
		k := walkerView(cardID(1), 0, 4)
		k.Name, k.TypeLine, k.Power, k.Toughness = "Kaito, Bane of Nightmares", "Legendary Creature — Ninja", 3, 4
		k.Abilities = []string{"hexproof"}
		k.ActivatedAbilities = []protocol.ActivatedAbilityView{
			{Index: 0, Ref: "own:0", Label: kaitoMinus, SorcerySpeed: true, LoyaltyCost: loyaltyp(-2)},
		}
		target := creature(cardID(30), 1, "Elder", 1, 1)
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
			withBattlefield(append([]protocol.CardView{k, target}, theirs...)...), withTurn(9, 0, "precombat_main"))
		row := walkerRow(t, k, 0, -2, kaitoMinus, map[string]string{"kind": "card", "id": target.InstanceID})
		return input(0, v, passMove(0), row)
	}
	in := kaito(creature(cardID(20), 1, "Bear", 2, 2))
	if on, off := rankValue(t, heuristic.New(), in, kaitoMinus), rankValue(t, exposedOff(), in, kaitoMinus); on >= off-0.5 {
		t.Errorf("Kaito's −2 to 2 next to a 2/2 is %.2f, with the switch off %.2f: want a charge", on, off)
	}
	in = kaito(creature(cardID(20), 1, "Squirrel", 1, 1))
	if on, off := rankValue(t, heuristic.New(), in, kaitoMinus), rankValue(t, exposedOff(), in, kaitoMinus); !nearly(on, off) {
		t.Errorf("Kaito's −2 to 2 next to a 1/1 is %.2f, want %.2f as with the switch off", on, off)
	}
}
