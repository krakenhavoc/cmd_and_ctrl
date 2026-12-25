package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrifice_gain_blocks_test.go pins #8233's Config.SacrificeGainBlocks
// (sacrifice_gain_blocks.go): a seat with a free sacrifice outlet and a
// life-gain death payoff gains life in the middle of the swing, so a
// swing that only matches its life does not kill it.

func sacGainPolicy(on bool) *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.SacrificeGainBlocks = on
	return heuristic.NewWithConfig(cfg)
}

// sacPit is a free outlet that is not a creature: "Sacrifice a
// creature: Put a charge counter on this artifact."
func sacPit(id string, controller int) protocol.CardView {
	c := protocol.CardView{InstanceID: id, Name: "Spawning Pit", TypeLine: "Artifact",
		Owner: seatID(controller).String(), Controller: seatID(controller).String(), KnownByYou: true}
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: "Sacrifice a creature: Put a charge counter on this artifact.",
		SacrificeOutlet: true}}
	return c
}

// celebrant is Cruel Celebrant, 1/2: whenever it or another creature its
// controller controls dies, each opponent loses 1 and it gains 1.
func celebrant(id string, controller int, opts ...cardOpt) protocol.CardView {
	c := creature(id, controller, "Cruel Celebrant", 1, 2, opts...)
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Each opponent loses 1 life, you gain 1 life",
		Purpose: &protocol.PurposeView{DeathPayoff: true, LoseLifeEachOpponent: 1, LifeGain: 1}}}
	return c
}

// TestSacrificeGainKeepsTheTrimSending is audit bot123's seed 12300203,
// round 7, at a readable size. Three 3/3s already attack seat 1, on 3,
// whose blockers are Teysa Karlov and Cruel Celebrant beside Spawning
// Pit. One 3/3 gets past the two blocks, which reads as a kill, so the
// trim stopped and the bot passed with more 3/3s at home. But seat 1
// sacrifices the Celebrant to the Pit and gains 2 (Teysa doubles the
// trigger). With the gain counted, the next 3/3 goes at seat 1 too.
func TestSacrificeGainKeepsTheTrimSending(t *testing.T) {
	teysaK := creature(cardID(20), 1, "Teysa Karlov", 2, 4)
	teysaK.Purpose = &protocol.PurposeView{DeathExtraTriggers: 1}
	cards := []protocol.CardView{
		creature(cardID(10), 0, "Centaur", 3, 3, attacking(1), tapped()),
		creature(cardID(11), 0, "Centaur", 3, 3, attacking(1), tapped()),
		creature(cardID(12), 0, "Centaur", 3, 3, attacking(1), tapped()),
		teysaK,
		celebrant(cardID(21), 1),
		sacPit(cardID(22), 1),
	}
	for i := 13; i < 17; i++ {
		cards = append(cards, creature(cardID(i), 0, "Centaur", 3, 3))
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(40)), newSeat(1, withLife(3)), newSeat(2, withLife(30)), newSeat(3, withLife(30))},
		withBattlefield(cards...),
		withTurn(20, 0, "declare_attackers"),
	)
	ms := []legal.Move{passMove(0)}
	for i := 13; i < 17; i++ {
		ms = append(ms, attackMove(t, 0, cardID(i), 1))
	}
	in := input(0, v, ms...)
	if got := chose(t, in, decide(t, sacGainPolicy(false), in)); got != "Pass priority" {
		t.Fatalf("knob off: chose %q; want the old pass, the trim reading one 3/3 past two blockers as the kill", got)
	}
	on := decide(t, sacGainPolicy(true), in)
	if got := chose(t, in, on); !strings.HasPrefix(got, "Attack Seat1 ") || !strings.Contains(on.Reason, "all-in for the kill") {
		t.Fatalf("knob on: chose %q (%s); want another 3/3 all-in at seat 1, past the Celebrant's doubled gain", got, on.Reason)
	}
}

// TestSacrificeGainIsNoKill: seat 1 is on 4 with Cruel Celebrant and
// Spawning Pit, and the bot's three 2/2s get 4 past the Celebrant's
// block. That reads as a kill, but the Celebrant goes to the Pit for 1
// life and the seat ends on 1: with the gain counted, it is no all-in.
func TestSacrificeGainIsNoKill(t *testing.T) {
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(40)), newSeat(1, withLife(4)), newSeat(2, withLife(30)), newSeat(3, withLife(30))},
		withBattlefield(
			creature(cardID(10), 0, "Bear", 2, 2),
			creature(cardID(11), 0, "Bear", 2, 2),
			creature(cardID(12), 0, "Bear", 2, 2),
			celebrant(cardID(20), 1),
			sacPit(cardID(21), 1),
		),
		withTurn(20, 0, "declare_attackers"),
	)
	in := input(0, v, passMove(0),
		attackMove(t, 0, cardID(10), 1), attackMove(t, 0, cardID(11), 1), attackMove(t, 0, cardID(12), 1),
	)
	if off := decide(t, sacGainPolicy(false), in); !strings.Contains(off.Reason, "all-in for the kill") {
		t.Fatalf("knob off: %q (%s); want the old all-in", chose(t, in, off), off.Reason)
	}
	if on := decide(t, sacGainPolicy(true), in); strings.Contains(on.Reason, "all-in for the kill") {
		t.Fatalf("knob on: %q (%s); the Celebrant's sacrifice keeps seat 1 alive, so no all-in", chose(t, in, on), on.Reason)
	}
}

// TestSacrificeGainNeedsAnOutlet: the same board without Spawning Pit.
// The Celebrant gains nothing unless it dies, and the seat has no free
// way to kill it before damage, so the swing is still the kill.
func TestSacrificeGainNeedsAnOutlet(t *testing.T) {
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(40)), newSeat(1, withLife(4)), newSeat(2, withLife(30)), newSeat(3, withLife(30))},
		withBattlefield(
			creature(cardID(10), 0, "Bear", 2, 2),
			creature(cardID(11), 0, "Bear", 2, 2),
			creature(cardID(12), 0, "Bear", 2, 2),
			celebrant(cardID(20), 1),
		),
		withTurn(20, 0, "declare_attackers"),
	)
	in := input(0, v, passMove(0),
		attackMove(t, 0, cardID(10), 1), attackMove(t, 0, cardID(11), 1), attackMove(t, 0, cardID(12), 1),
	)
	if on := decide(t, sacGainPolicy(true), in); !strings.Contains(on.Reason, "all-in for the kill") {
		t.Fatalf("knob on, no outlet: %q (%s); want the all-in", chose(t, in, on), on.Reason)
	}
}
