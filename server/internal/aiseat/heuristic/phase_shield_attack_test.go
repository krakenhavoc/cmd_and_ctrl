package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// phase_shield_attack_test.go is Config.PhaseShieldKeepsKill
// (phase_shield_attack.go, #8672).

// phasingShield is Teferi's Protection with its phasing declared.
func phasingShield(id string) protocol.CardView {
	tp := shield(id)
	tp.Purpose.SurvivePhasesOut = true
	return tp
}

// attackUnderWarp is seed 10550302 round 7 cut down: the bot's own
// declare attackers step, Adeline (11/4) and `small` 2/2s attacking seat
// 1 on 13 life with one untapped 4/4, and seat 1's Chaos Warp at Adeline
// on the stack. Teferi's Protection is in hand with three lands open.
func attackUnderWarp(t *testing.T, small int) aiseat.Input {
	t.Helper()
	adeline := creature(cardID(1), 0, "Adeline, Resplendent Cathar", 11, 4, attacking(1))
	board := []protocol.CardView{adeline, creature(cardID(2), 1, "Bristly Bill, Spine Sower", 4, 4)}
	for i := 0; i < small; i++ {
		board = append(board, creature(cardID(10+i), 0, "Human", 2, 2, attacking(1)))
	}
	warp, item := removal(1, cardID(30), cardID(1))
	warp.Name = "Chaos Warp"
	warp.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, RemovesByExile: true}
	tp := phasingShield(cardID(20))
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(tp)), newSeat(1, withLife(13)), newSeat(2)},
		withBattlefield(append(board, manaLands(3, 0, 100)...)...),
		withStack(warp), withStackItems(item),
		withTurn(25, 0, "declare_attackers"),
	)
	return input(0, v, passMove(0), castMove(t, 0, tp.InstanceID, "Cast Teferi's Protection"))
}

// Seven 2/2s past one blocker are 12, short of 13: Adeline's removal
// breaks the kill, so Teferi's Protection still saves her. Eight are 14:
// the kill stands without her, and phasing would throw it away.
func TestPhasingShieldKeepsTheKill8672(t *testing.T) {
	const cast = "Cast Teferi's Protection"
	off := withConfig(func(c *heuristic.Config) { c.PhaseShieldKeepsKill = false })
	in := attackUnderWarp(t, 8)
	if got := chose(t, in, decide(t, off, in)); got != cast {
		t.Fatalf("with PhaseShieldKeepsKill off chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("with the kill standing without Adeline chose %q, want the attack kept", got)
	}
	in = attackUnderWarp(t, 7)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != cast {
		t.Errorf("with the kill broken by the Warp chose %q, want Teferi's Protection", got)
	}
}

// Once blocks are declared the unblocked attackers are counted: seven
// unblocked 2/2s (14) kill seat 1 on 13 whatever happens to Adeline.
func TestPhasingShieldKeepsTheKillAfterBlocks8672(t *testing.T) {
	in := attackUnderWarp(t, 7)
	in.View.Turn.Step = "declare_blockers"
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.InstanceID == cardID(2) {
			c.BlockingTarget = cardID(1)
		}
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("with 14 unblocked at 13 life chose %q, want the attack kept", got)
	}
}

// Adeline's own trigger, still on the stack, makes a 1/1 Human attacking
// seat 1 whatever Chaos Warp does to her: seven 2/2s past one blocker and
// the Human are 13, the kill (seed 10550302 round 7 was exactly this).
func TestPhasingShieldCountsTheStackedAttackToken8672(t *testing.T) {
	in := attackUnderWarp(t, 7)
	label := "Adeline — a tapped and attacking Human for each opponent"
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.InstanceID == cardID(1) {
			c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: label,
				Purpose: &protocol.PurposeView{Tokens: 1, CreatureTokens: 1, Fires: "you_attack", PerOpponent: true}}}
		}
	}
	trig := protocol.StackItemView{ID: "item-adeline", Kind: "triggered", Controller: seatID(0).String(), SourceCardID: cardID(1), Label: label}
	in.View.StackItems = append([]protocol.StackItemView{trig}, in.View.StackItems...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("with Adeline's Human on the stack chose %q, want the attack kept", got)
	}
}

func TestPhaseShieldKeepsKillIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().PhaseShieldKeepsKill || !heuristic.DefaultConfig().PhaseShieldKeepsKill {
		t.Error("PhaseShieldKeepsKill: want on in DefaultConfig and off in BaselineConfig")
	}
}
