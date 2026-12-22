package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ward_cast_test.go is Config.CastReadsWard (#7275, #3615 judged27): no
// cast at a ward the bot cannot pay once the spell is paid for.

// pongifyAtRaptor is judged27's `judged-6ecc1b17-1291-s0` cut down: the
// bot holds Pongify ({U}) with `lands` untapped Islands, and an opponent
// controls Hulking Raptor (5/3, ward {2}), attacking the bot in its
// declare attackers step.
func pongifyAtRaptor(t *testing.T, lands int) aiseat.Input {
	t.Helper()
	pongify := spell(cardID(1), 0, "Pongify", "{U}")
	pongify.TypeLine = "Instant"
	pongify.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	raptor := creature(cardID(2), 1, "Hulking Raptor", 5, 3, func(c *protocol.CardView) {
		c.ManaCost = "{2}{G}{G}"
		c.Abilities = []string{"ward {2}"}
	}, attacking(0))
	bf := []protocol.CardView{raptor}
	for i := 0; i < lands; i++ {
		bf = append(bf, land(cardID(20+i), 0))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(pongify)), newSeat(1)},
		withBattlefield(bf...),
		withTurn(7, 1, "declare_attackers"))
	return input(0, v, passMove(0), castMove(t, 0, pongify.InstanceID, "Cast Pongify targeting Hulking Raptor", cardTarget(raptor.InstanceID)))
}

// With two lands, {U} leaves one: the ward counters Pongify, so the bot
// passes. Off, it casts.
func TestACastSkipsAWardItCannotPayAfterTheSpell(t *testing.T) {
	in := pongifyAtRaptor(t, 2)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to keep Pongify", got)
	}
	off := heuristic.DefaultConfig()
	off.CastReadsWard = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got == "Pass priority" {
		t.Errorf("with CastReadsWard off the heuristic passed too; the test shows nothing")
	}
}

// With three lands the ward is paid after the {U}: Pongify is cast.
func TestACastPaysAWardItCanAfford(t *testing.T) {
	in := pongifyAtRaptor(t, 3)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Pongify targeting Hulking Raptor" {
		t.Errorf("the heuristic chose %q, want Pongify with the ward's {2} to spare", got)
	}
}
