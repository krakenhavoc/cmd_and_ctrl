package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// duel_dork_kill_test.go is #8055's Config.DuelOpeningDorkKill: in a duel's
// opening the opponent's mana creature is worth removing for its mana.

func noDuelDorkKill() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.DuelOpeningDorkKill = false })
}

func fanaticalFirebrand(id string, controller int) protocol.CardView {
	c := creature(id, controller, "Fanatical Firebrand", 1, 1)
	c.ManaCost = "{R}"
	c.TypeLine = "Creature — Goblin Pirate"
	c.Abilities = []string{"haste"}
	ping := []protocol.TargetPurposeView{{Slot: 0, Damage: 1}}
	label := "{T}, Sacrifice this creature: It deals 1 damage to any target."
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: label, Purpose: &protocol.PurposeView{Targets: &ping}}}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: label, Ref: "own:0", TapCost: true, SacrificeSelf: true, TargetMode: "any", Purpose: &protocol.PurposeView{Targets: &ping}}}
	return c
}

const (
	burstAtElves = "Burst Lightning at the Elves"
	pingAtElves  = "Fanatical Firebrand: ping the Elves"
)

// duelUpkeep is the opponent's turn-two upkeep in seed 8080002 and
// 8080007: the opponent has a Forest and a Llanowar Elves that has not yet
// tapped, the bot one Mountain. mine is the bot's board beside it, extra
// the opposing board beside it, seats the table's seat count.
func duelUpkeep(t *testing.T, seats int, hand, mine, extra []protocol.CardView, moves ...legal.Move) aiseat.Input {
	t.Helper()
	elves := llanowarElves(cardID(30), 1)
	board := append(append([]protocol.CardView{land(cardID(100), 0), land(cardID(101), 1), elves}, mine...), extra...)
	ps := []protocol.PlayerView{newSeat(0, withLife(20), withHand(hand...)), newSeat(1, withLife(20))}
	for i := 2; i < seats; i++ {
		ps = append(ps, newSeat(i, withLife(20)))
	}
	v := newView(ps, withBattlefield(board...), withTurn(2, 1, "upkeep"))
	v.Turn.PriorityHolder = 0
	return input(0, v, append([]legal.Move{passMove(0)}, moves...)...)
}

func burstInput(t *testing.T, seats int, extra ...protocol.CardView) aiseat.Input {
	t.Helper()
	burst := burstLightning(cardID(20))
	return duelUpkeep(t, seats, []protocol.CardView{burst}, nil, extra,
		castMove(t, 0, burst.InstanceID, burstAtElves, cardTarget(cardID(30))),
		castMove(t, 0, burst.InstanceID, "Burst Lightning at the face", playerTarget(1)))
}

// Seed 8080007: Burst Lightning at the Elves was +0.37, under the instant
// bar, and the bot passed.
func TestDuelBurnsTheOpeningManaCreature(t *testing.T) {
	in := burstInput(t, 2)
	if got := chose(t, in, decide(t, noDuelDorkKill(), in)); got == burstAtElves {
		t.Fatalf("with the switch off chose %q; the test no longer shows the hold", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != burstAtElves {
		t.Errorf("chose %q, want Burst Lightning at the Elves before they first tap", got)
	}
}

// Seed 8080002: Fanatical Firebrand's ping at the Elves was −0.91.
func TestDuelPingsTheOpeningManaCreature(t *testing.T) {
	fb := fanaticalFirebrand(cardID(21), 0)
	in := duelUpkeep(t, 2, nil, []protocol.CardView{fb}, nil,
		activateMove(t, 0, fb.InstanceID, pingAtElves, nil, cardTarget(cardID(30))))
	if got := chose(t, in, decide(t, noDuelDorkKill(), in)); got == pingAtElves {
		t.Fatalf("with the switch off chose %q; the test no longer shows the pass", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != pingAtElves {
		t.Errorf("chose %q, want the ping at the Elves before they first tap", got)
	}
}

// At a four-seat table, and once the opponent has developed its mana, the
// pick is priced as before.
func TestDuelDorkKillIsForADuelsOpening(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   aiseat.Input
	}{
		{"four seats", burstInput(t, 4)},
		{"four mana sources", burstInput(t, 2, land(cardID(102), 1), land(cardID(103), 1))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			on, off := rankValue(t, heuristic.New(), tc.in, burstAtElves), rankValue(t, noDuelDorkKill(), tc.in, burstAtElves)
			if !nearly(on, off) {
				t.Errorf("Burst at the Elves is %.2f with the switch, %.2f without: want it unchanged", on, off)
			}
		})
	}
}
