package legal_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// divided_lethal_test.go — #6626: a divided damage clause at the
// opponents' creatures is offered the split that kills most, not the
// even one. X = 3 over a 1/1 and a 2/2 is 1 and 2 (both die), where the
// even split's 2 and 1 kills only the 1/1. A pair the even split already
// handles as well keeps it.
func TestShatterskullSmashingSplitsLethalFirst(t *testing.T) {
	g := newTable(t)
	active := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	clearHand(active)
	spell := handCard(active, game.Card{
		Name: "Shatterskull Smashing", TypeLine: "Sorcery",
		OracleID: oracleShatterskullSmashing, ManaCost: "{X}{R}{R}",
	})
	lands(g, active, "Mountain", "Mountain", 5)
	sash := battlefieldCard(g, opp, creature("Sash", "{W}", 1, 1))
	mate := battlefieldCard(g, opp, creature("Pridemate", "{1}{W}", 2, 2))
	big := battlefieldCard(g, opp, creature("Gnawbone", "{5}{G}", 7, 7))
	advanceTo(t, g, game.StepPrecombatMain)

	moves := castMovesFor(legal.EnumerateFor(g, active.ID), spell)
	seen := map[string]bool{}
	for _, m := range moves {
		d := decodeDivided(t, m)
		if d.XValue != 3 || len(d.Targets) != 2 {
			continue
		}
		ids := map[string]bool{}
		for _, tw := range d.Targets {
			ids[tw["id"].(string)] = true
		}
		switch {
		case ids[sash.String()] && ids[mate.String()]:
			seen["pair"] = true
			if d.Distribution[sash.String()] != 1 || d.Distribution[mate.String()] != 2 {
				t.Errorf("%q: %v, want 1 to the 1/1 and 2 to the 2/2", m.Label, d.Distribution)
			}
		case ids[sash.String()] && ids[big.String()]:
			seen["big"] = true
			// Nothing kills the 7/7, so the even split stands.
			checkEvenDivision(t, m.Label, d, 3)
		}
	}
	if !seen["pair"] || !seen["big"] {
		t.Fatalf("two-target casts offered: %v", seen)
	}
	// #544: every offer is one the engine accepts.
	dispatchAll(t, g, active.ID, moves)
}
