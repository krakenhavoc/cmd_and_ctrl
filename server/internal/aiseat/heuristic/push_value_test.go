package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// push_value_test.go pins #6726's Config.PushByKill (push_value.go)
// and #6728's Config.KillTracksNow (kill_tracks.go).

func pushPolicy(tweak func(*heuristic.Config)) *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	tweak(&cfg)
	return heuristic.NewWithConfig(cfg)
}

// TestPushAttacksASeatOnTwo is B seed 7120, round 11, at a readable
// size: seat 1 is on 2 with a 9/9 flier and a 5/5 untapped, and the bot
// has five 6/6s. Three of them get past the blockers, so lethalPush says
// yes, but each attack was priced at what the block saves a seat on 2
// (about −52) plus LethalBonus, and the bot passed.
func TestPushAttacksASeatOnTwo(t *testing.T) {
	cards := []protocol.CardView{
		creature(cardID(20), 1, "Aurelia", 9, 9, keywords("flying")),
		creature(cardID(21), 1, "Germ", 5, 5),
	}
	moves := []legal.Move{passMove(0)}
	for i := 10; i < 15; i++ {
		cards = append(cards, creature(cardID(i), 0, "Cat", 6, 6))
		moves = append(moves, attackMove(t, 0, cardID(i), 1))
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(46)), newSeat(1, withLife(2)), newSeat(2, withLife(0), withEliminated()), newSeat(3, withLife(0), withEliminated())},
		withBattlefield(cards...),
		withTurn(20, 0, "declare_attackers"),
	)
	in := input(0, v, moves...)
	if got := chose(t, in, decide(t, pushPolicy(func(c *heuristic.Config) { c.PushByKill = false }), in)); got != "Pass priority" {
		t.Fatalf("knob off: chose %q; want the old pass", got)
	}
	on := decide(t, pushPolicy(func(*heuristic.Config) {}), in)
	if got := chose(t, in, on); !strings.HasPrefix(got, "Attack Seat1 ") || !strings.Contains(on.Reason, "all-in for the kill") {
		t.Fatalf("knob on: chose %q (%s); want a 6/6 all-in at seat 1", got, on.Reason)
	}
}

// TestPushPaysForTheTrampler is E seed 7429, round 13, at a readable
// size: an attack tax of {2} an attacker, seat 1 on 7 with three 1/1
// chump blockers. The 20/20 trampler alone kills it through a chump;
// the old price paid for the 1/1 first, because its blocked damage was
// worth least to a seat on 7.
func TestPushPaysForTheTrampler(t *testing.T) {
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(40)), newSeat(1, withLife(7)), newSeat(2, withLife(0), withEliminated()), newSeat(3, withLife(0), withEliminated())},
		withBattlefield(
			creature(cardID(10), 0, "Rootbound Crag", 20, 20, keywords("trample")),
			creature(cardID(11), 0, "Rabbit", 1, 1),
			creature(cardID(20), 1, "Elf", 1, 1),
			creature(cardID(21), 1, "Rabbit", 1, 1),
			creature(cardID(22), 1, "Frog", 1, 1),
		),
		withTurn(20, 0, "declare_attackers"),
	)
	taxed := func(m legal.Move) legal.Move {
		m.Cost = &legal.MoveCost{Mana: "{2}"}
		return m
	}
	in := input(0, v, passMove(0), taxed(attackMove(t, 0, cardID(11), 1)), taxed(attackMove(t, 0, cardID(10), 1)))
	on := decide(t, pushPolicy(func(*heuristic.Config) {}), in)
	if got := chose(t, in, on); !strings.Contains(got, cardID(10)) && !strings.Contains(got, "Rootbound") {
		t.Fatalf("knob on: chose %q (%s); want the trampler paid for first", got, on.Reason)
	}
	off := decide(t, pushPolicy(func(c *heuristic.Config) { c.PushByKill = false }), in)
	if got := chose(t, in, off); strings.Contains(got, cardID(10)) {
		t.Fatalf("knob off: chose %q (%s); want the old order, the 1/1 first", got, off.Reason)
	}
}

// TestCommanderDamageKillThisTurn is B seed 7131, round 7: seat 1 is
// on 29 with 11 commander damage from the bot's Aurelia, a 14-power
// flier, and only ground blockers. Seat 2 has a 10/10 flier. Aurelia at
// seat 1 is 25 commander damage, a kill; the bot sent her at seat 2.
func TestCommanderDamageKillThisTurn(t *testing.T) {
	aurelia := creature(cardID(10), 0, "Aurelia", 14, 9, keywords("flying", "trample"), commander())
	s1 := newSeat(1, withLife(29))
	s1.CommanderDamage = map[string]int{aurelia.InstanceID: 11}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(23)), s1, newSeat(2, withLife(37)), newSeat(3, withLife(0), withEliminated())},
		withBattlefield(
			aurelia,
			creature(cardID(20), 1, "Courser", 2, 4),
			creature(cardID(21), 1, "Witness", 2, 1),
			creature(cardID(30), 2, "Ur-Dragon", 10, 10, keywords("flying")),
		),
		withTurn(20, 0, "declare_attackers"),
	)
	in := input(0, v, passMove(0), attackMove(t, 0, cardID(10), 2), attackMove(t, 0, cardID(10), 1))
	on := decide(t, pushPolicy(func(*heuristic.Config) {}), in)
	if got := chose(t, in, on); !strings.HasPrefix(got, "Attack Seat1 ") || !strings.Contains(on.Reason, "all-in for the kill") {
		t.Fatalf("knob on: chose %q (%s); want Aurelia all-in at seat 1", got, on.Reason)
	}
	off := decide(t, pushPolicy(func(c *heuristic.Config) { c.KillTracksNow = false }), in)
	if strings.Contains(off.Reason, "all-in for the kill") {
		t.Fatalf("knob off: chose %q (%s); the old push read life only", chose(t, in, off), off.Reason)
	}
}

// TestPoisonKillThisTurn: seat 1 has 7 poison counters and no blockers;
// the bot's 3/3 infect creature is a kill by poison, not by life.
func TestPoisonKillThisTurn(t *testing.T) {
	s1 := newSeat(1, withLife(40))
	s1.Poison = 7
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(40)), s1, newSeat(2, withLife(0), withEliminated()), newSeat(3, withLife(0), withEliminated())},
		withBattlefield(creature(cardID(10), 0, "Phyrexian Hydra", 3, 3, keywords("infect"))),
		withTurn(20, 0, "declare_attackers"),
	)
	in := input(0, v, passMove(0), attackMove(t, 0, cardID(10), 1))
	on := decide(t, pushPolicy(func(*heuristic.Config) {}), in)
	if !strings.Contains(on.Reason, "all-in for the kill") {
		t.Fatalf("knob on: chose %q (%s); want the infect attack as the kill", chose(t, in, on), on.Reason)
	}
}
