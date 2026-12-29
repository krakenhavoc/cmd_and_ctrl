package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cleanup_danger_answer_test.go — #10021 (Config.CleanupKeepsDangerAnswer).

// look25's seed 2525002, round 7, in small: esper-control discards to
// hand size at its own cleanup, tapped out, with Force of Negation (free
// on an opponent's turn by exiling a blue card), Mystic Confluence (the
// blue card it would exile), and two sorceries. One card goes. At 11
// life facing 24 power it keeps the Force; at 40 the discard is as on
// develop.
func TestTheCleanupKeepsTheAnswerItNeedsBeforeItsTurn(t *testing.T) {
	force := spell(cardID(1), 0, "Force of Negation", "{1}{U}{U}")
	force.TargetMode = "stack_spell"
	force.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	force.AlternativeCosts = []protocol.AlternativeCostView{{Key: "pitch", TargetMode: "stack_spell"}}
	confluence := spell(cardID(2), 0, "Mystic Confluence", "{3}{U}{U}{U}")
	confluence.Colors = []string{"U"}
	farewell := spell(cardID(3), 0, "Farewell", "{4}{W}{W}")
	farewell.TypeLine = "Sorcery"
	exsang := spell(cardID(4), 0, "Exsanguinate", "{X}{B}{B}")
	exsang.TypeLine = "Sorcery"
	ambition := spell(cardID(5), 0, "Ambition's Cost", "{3}{B}")
	ambition.TypeLine = "Sorcery"
	build := func(life int) aiseat.Input {
		me := newSeat(0, withLife(life), withHand(force, confluence, farewell, exsang, ambition))
		me.MaxHandSize = 4
		bf := manaLands(7, 0, 100)
		for i := range bf {
			bf[i].Tapped = true
		}
		for i := range 4 {
			bf = append(bf, creature(cardID(80+i), 1, "Zombie Giant", 6, 6))
		}
		v := newView([]protocol.PlayerView{me, newSeat(1), newSeat(2), newSeat(3)},
			withBattlefield(bf...), withTurn(7, 0, "cleanup"))
		var moves []legal.Move
		// The Confluence is the card the Force exiles; the window's
		// question is the Force against the sorceries.
		for _, c := range []protocol.CardView{force, farewell, exsang, ambition} {
			moves = append(moves, discardMove(t, 0, "discard "+c.Name, c.InstanceID))
		}
		return input(0, v, moves...)
	}
	off := heuristic.DefaultConfig()
	off.CleanupKeepsDangerAnswer = false
	in := build(11)
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "discard Force of Negation" {
		t.Errorf("with the switch off it discards %q; the test no longer shows the difference", got)
	}
	in = build(11)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "discard Force of Negation" {
		t.Errorf("at 11 life facing 24 power it discarded Force of Negation")
	}
	in = build(40)
	on, base := chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, heuristic.NewWithConfig(off), in))
	if on != base {
		t.Errorf("at 40 life the discard changed: on %q, off %q", on, base)
	}
	if heuristic.BaselineConfig().CleanupKeepsDangerAnswer || !heuristic.DefaultConfig().CleanupKeepsDangerAnswer {
		t.Error("want CleanupKeepsDangerAnswer on in DefaultConfig and off in BaselineConfig")
	}
}
