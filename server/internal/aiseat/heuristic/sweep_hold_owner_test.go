package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_hold_owner_test.go is the owner's 12-30 decision on #9818 (ADR
// 0136's amendment of that day), on riftHoldTable: the bot holds an
// overloaded Cyclonic Rift for the end step before its turn, and casts it
// earlier (a) while every seat that could counter it is tapped out and
// the next seat to take a turn is one of them, or (b) when an attack it
// stops is significant.

func ownerSweepPolicy(edit func(*heuristic.Config)) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	if edit != nil {
		edit(&c)
	}
	return heuristic.NewWithConfig(c)
}

func wantSweepChoice(t *testing.T, pol *heuristic.Policy, in aiseat.Input, want string) {
	t.Helper()
	d := decide(t, pol, in)
	if got := chose(t, in, d); got != want {
		t.Errorf("chose %q (%q), want %q", got, d.Reason, want)
	}
}

// blueLands are n untapped Islands for seat.
func blueLands(n, seat, from int) []protocol.CardView {
	out := manaLands(n, seat, from)
	for i := range out {
		out[i].Name, out[i].TypeLine = "Island", "Basic Land — Island"
		out[i].ManaAbilities[0].Produced = "{U}"
	}
	return out
}

// attackingWith is riftHoldTable in seat 1's declare attackers step with
// the first n of seat 1's 4/4s attacking the bot.
func attackingWith(t *testing.T, n, myLife int) aiseat.Input {
	t.Helper()
	in := riftHoldTable(t, 1, "declare_attackers", 40, nil)
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if c.Controller == seatID(1).String() && isCreatureCard(c) && n > 0 {
			c.AttackingTarget = seatID(0).String()
			n--
		}
	}
	for i := range in.View.Seats {
		if in.View.Seats[i].ID == seatID(0).String() {
			in.View.Seats[i].Life = myLife
		}
	}
	return in
}

func isCreatureCard(c *protocol.CardView) bool {
	return strings.Contains(c.TypeLine, "Creature")
}

// (b): one 4/4 at a bot on 40 is no reason to spend the Rift a turn
// early; three (12, over a quarter of 40) are, and so is one 4/4 at a
// bot on 4.
func TestAHeldSweepWaitsThroughAMinorAttack(t *testing.T) {
	pass := "Pass priority"
	wantSweepChoice(t, heuristic.New(), attackingWith(t, 1, 40), pass)
	wantSweepChoice(t, ownerSweepPolicy(func(c *heuristic.Config) { c.SweepHoldsMinorAttacks = false }), attackingWith(t, 1, 40), riftOverloadLabel)
	wantSweepChoice(t, heuristic.New(), attackingWith(t, 3, 40), riftOverloadLabel)
	wantSweepChoice(t, heuristic.New(), attackingWith(t, 1, 4), riftOverloadLabel)
	if heuristic.BaselineConfig().SweepHoldsMinorAttacks || heuristic.BaselineConfig().SweepReleasesWhileCountersTapped {
		t.Fatal("baseline must keep the switches off")
	}
}

// (b), a planeswalker: one 4/4 at the bot's walker on 3 loyalty takes it.
func TestAHeldSweepGoesForAnAttackThatTakesMyWalker(t *testing.T) {
	in := attackingWith(t, 1, 40)
	walker := protocol.CardView{
		InstanceID: cardID(500), Name: "Teferi", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Legendary Planeswalker — Teferi", KnownByYou: true, Counters: map[string]int{"loyalty": 3},
	}
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, walker)
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.AttackingTarget == seatID(0).String() {
			c.AttackingTarget = walker.InstanceID
		}
	}
	wantSweepChoice(t, heuristic.New(), in, riftOverloadLabel)
	in.View.Battlefield.Cards[len(in.View.Battlefield.Cards)-1].Counters["loyalty"] = 9
	wantSweepChoice(t, heuristic.New(), in, "Pass priority")
}

// (a): seat 1's end step, seat 2 next. With every opponent tapped out
// (no seat has a land) and seat 2 able to cast blue, this is the last
// window before seat 2 untaps: the Rift goes. With blue open at seat 3 it
// waits; with seat 2's blue open it waits; with the switch off it waits.
func TestAHeldSweepGoesWhileTheCountersAreTappedOut(t *testing.T) {
	pass := "Pass priority"
	in := riftHoldTable(t, 1, "end", 40, nil)
	wantSweepChoice(t, heuristic.New(), in, riftOverloadLabel)
	wantSweepChoice(t, ownerSweepPolicy(func(c *heuristic.Config) { c.SweepReleasesWhileCountersTapped = false }), in, pass)

	open3 := riftHoldTable(t, 1, "end", 40, nil)
	open3.View.Battlefield.Cards = append(open3.View.Battlefield.Cards, blueLands(2, 3, 600)...)
	wantSweepChoice(t, heuristic.New(), open3, pass)

	open2 := riftHoldTable(t, 1, "end", 40, nil)
	open2.View.Battlefield.Cards = append(open2.View.Battlefield.Cards, blueLands(2, 2, 600)...)
	wantSweepChoice(t, heuristic.New(), open2, pass)

	// Not an end step: it waits for the last window before seat 2 untaps.
	wantSweepChoice(t, heuristic.New(), riftHoldTable(t, 1, "postcombat_main", 40, nil), pass)
}

// (a) needs a seat that could counter: with every opponent's commander in
// view and none of them blue, nothing is gained by going early.
func TestAHeldSweepWaitsWhenNoSeatCanCounter(t *testing.T) {
	in := riftHoldTable(t, 1, "end", 40, nil)
	for i := range in.View.Seats {
		s := &in.View.Seats[i]
		if s.ID == seatID(0).String() {
			continue
		}
		cmd := protocol.CardView{
			InstanceID: "cmd-" + s.ID, Name: "Krenko", Owner: s.ID, Controller: s.ID,
			TypeLine: "Legendary Creature — Goblin", ManaCost: "{2}{R}{R}", Colors: []string{"R"}, IsCommander: true, KnownByYou: true,
		}
		withCommand(cmd)(s)
	}
	wantSweepChoice(t, heuristic.New(), in, "Pass priority")
}
