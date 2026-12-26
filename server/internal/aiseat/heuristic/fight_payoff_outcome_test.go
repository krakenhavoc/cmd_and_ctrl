package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fight_payoff_outcome_test.go is #8429's Config.FightPayoffReadsOutcome
// (own_fight_row.go): an activated fight at an opponent's creature is
// priced by what it does even while an enrage payoff is on the board.

// strongBoard is data105's seed 10520403, round 11, cut down: Wayta and
// Strong, the Brutish Thespian (13/13, an enrage row) against an
// opponent's 22/22 Havoc Eater, or a 5/5 when victim is small.
func strongBoard(t *testing.T, small bool) (on, off func() (string, string)) {
	t.Helper()
	w, _, cards := waytaBoard()
	strong := creature(cardID(3), 0, "Strong, the Brutish Thespian", 13, 13)
	strong.AbilityRows = []protocol.AbilityRowView{{
		Kind: "triggered", Label: "Enrage: you get three rad counters and put three +1/+1 counters on Strong", DamagedPayoff: true,
	}}
	eater := creature(cardID(4), 1, "Havoc Eater", 22, 22)
	if small {
		eater = creature(cardID(4), 1, "Havoc Eater", 5, 5)
	}
	cards = append(cards, strong, eater)
	in := input(0, newView([]protocol.PlayerView{newSeat(0, withLife(10)), newSeat(1)},
		withBattlefield(cards...), withTurn(11, 0, "precombat_main")),
		passMove(0),
		waytaFight(t, w.InstanceID, strong.InstanceID, strong.Name, eater.InstanceID, eater.Name),
		waytaFight(t, w.InstanceID, w.InstanceID, w.Name, eater.InstanceID, eater.Name),
	)
	run := func(p *heuristic.Policy) (string, string) {
		d := decide(t, p, in)
		return chose(t, in, d), d.Reason
	}
	on = func() (string, string) { return run(heuristic.New()) }
	off = func() (string, string) {
		return run(withConfig(func(c *heuristic.Config) { c.FightPayoffReadsOutcome = false }))
	}
	return on, off
}

// Neither fighter can kill the 22/22 and both die to it: the bot passes.
// Off, the enrage row on the board prices the Eater as removed.
func TestFightIntoABiggerCreatureIsNotRemovalUnderAPayoff(t *testing.T) {
	on, off := strongBoard(t, false)
	if got, why := off(); !strings.Contains(got, "fights") {
		t.Fatalf("with FightPayoffReadsOutcome off chose %q (%q); the test no longer shows the miss", got, why)
	}
	if got, why := on(); got != "Pass priority" {
		t.Errorf("chose %q (%q), want to pass: the fight kills nothing and loses the fighter", got, why)
	}
}

// A fight Strong wins (a 5/5) is still taken, by Strong.
func TestFightThatKillsIsStillTakenUnderAPayoff(t *testing.T) {
	on, _ := strongBoard(t, true)
	if got, why := on(); !strings.Contains(got, "targeting Strong") {
		t.Errorf("chose %q (%q), want Strong to fight the 5/5", got, why)
	}
}
