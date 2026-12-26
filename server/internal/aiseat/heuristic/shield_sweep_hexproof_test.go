package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shield_sweep_hexproof_test.go is Config.ShieldSweepSkipsHexproof
// (shield_save.go, #8453).

// hexproofShield is Heroic Intervention, a shield that declares `protect` and `survive`:
// hexproof and indestructible.
func hexproofShield(id string) protocol.CardView {
	c := spell(id, 0, "Heroic Intervention", "{1}{R}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"protect", "survive"}}
	return c
}

// deluge is an opponent's Toxic Deluge for X=6 on the stack.
func deluge(controller int, id string) (protocol.CardView, protocol.StackItemView) {
	c := spell(id, controller, "Toxic Deluge", "{2}{B}")
	c.TypeLine = "Sorcery"
	c.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "minus", AmountIsX: true}, Answers: &[]string{"remove"}}
	return c, protocol.StackItemView{ID: "item-" + id, Kind: "spell", Controller: seatID(controller).String(), SourceCardID: id, XValue: 6}
}

// underSweep is the bot's two creatures under an opponent's sweep, with
// the shield in hand and three lands open.
func underSweep(t *testing.T, sweep protocol.CardView, item protocol.StackItemView, sh protocol.CardView) aiseat.Input {
	t.Helper()
	board := []protocol.CardView{
		creature(cardID(1), 0, "Dragon", 6, 6),
		creature(cardID(2), 0, "Angel", 4, 4),
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(sh)), newSeat(1), newSeat(2)},
		withBattlefield(append(board, manaLands(3, 0, 100)...)...),
		withStack(sweep), withStackItems(item),
		withTurn(9, 1, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), castMove(t, 0, sh.InstanceID, "Cast "+sh.Name))
}

// Hexproof and indestructible save nothing from −X/−X (seed 17300000,
// turn 10: Dawn's Truce under Toxic Deluge), and still answer a Wrath.
func TestHexproofIndestructibleShieldDoesNotAnswerAShrinkSweep(t *testing.T) {
	const cast = "Cast Heroic Intervention"
	d, item := deluge(1, cardID(30))
	in := underSweep(t, d, item, hexproofShield(cardID(20)))
	off := withConfig(func(c *heuristic.Config) { c.ShieldSweepSkipsHexproof = false })
	if got := chose(t, in, decide(t, off, in)); got != cast {
		t.Fatalf("with ShieldSweepSkipsHexproof off chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("under Toxic Deluge chose %q, want the shield kept", got)
	}
	w, witem := wrath(1, cardID(30))
	in = underSweep(t, w, witem, hexproofShield(cardID(20)))
	if dec := decide(t, heuristic.New(), in); chose(t, in, dec) != cast || !strings.Contains(dec.Reason, "shield") {
		t.Errorf("under Wrath of God chose %q (%s), want the shield cast", chose(t, in, dec), dec.Reason)
	}
}

// Teferi's Protection phases out, which −X/−X misses too.
func TestPhasingShieldStillAnswersAShrinkSweep(t *testing.T) {
	tp := shield(cardID(20))
	tp.Purpose.SurvivePhasesOut = true
	d, item := deluge(1, cardID(30))
	in := underSweep(t, d, item, tp)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Teferi's Protection" {
		t.Errorf("under Toxic Deluge chose %q, want Teferi's Protection", got)
	}
}

func TestShieldSweepSkipsHexproofIsOffInBaselineConfig(t *testing.T) {
	if heuristic.BaselineConfig().ShieldSweepSkipsHexproof || !heuristic.DefaultConfig().ShieldSweepSkipsHexproof {
		t.Error("ShieldSweepSkipsHexproof: want on in DefaultConfig and off in BaselineConfig")
	}
}
