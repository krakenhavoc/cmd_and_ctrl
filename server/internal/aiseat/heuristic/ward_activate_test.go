package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ward_activate_test.go is #7829 (data68): Config.ActivateReadsWard, an
// activated ability at a ward the bot cannot pay, and
// Config.WardReadsAttached, a ward an Equipment grants, read from the
// Equipment's own "Ward {4}" row as the game view carries it.

// wingedBoots is Winged Boots as the view shows it on seat 1's host:
// the ward is the Equipment's triggered row, and the host's own
// Abilities say only "flying" (seed 680100's replayed view).
func wingedBoots(id string, controller int, host string) protocol.CardView {
	c := protocol.CardView{
		InstanceID: id, Name: "Winged Boots",
		Owner: seatID(controller).String(), Controller: seatID(controller).String(),
		TypeLine: "Artifact — Equipment", ManaCost: "{1}{U}", KnownByYou: true,
		AttachedTo: &protocol.TargetRefView{Kind: "card", ID: host},
		AbilityRows: []protocol.AbilityRowView{
			{Kind: "triggered", Label: "Ward {4}"},
			{Kind: "static", Label: "Attached creature has flying."},
		},
	}
	return c
}

// ballistaAtPteramander is data68's seed 680100, round 9, cut down: seat
// 0's 4/4 Walking Ballista with its three Swamps tapped, in its own main
// phase, and seat 1's Pteramander (1/1 flier), in Winged Boots when
// booted. The moves are pass and a ping at Pteramander.
func ballistaAtPteramander(t *testing.T, booted bool) aiseat.Input {
	t.Helper()
	b := ballista(cardID(1), 4)
	ptera := creature(cardID(5), 1, "Pteramander", 1, 1, keywords("flying"))
	ptera.ManaCost = "{U}"
	bf := []protocol.CardView{b, ptera}
	for _, l := range swamps(3, 40) {
		l.Tapped = true
		bf = append(bf, l)
	}
	if booted {
		bf = append(bf, wingedBoots(cardID(6), 1, ptera.InstanceID))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(38)), newSeat(1, withLife(10)), newSeat(2, withLife(30)), newSeat(3, withLife(30))},
		withBattlefield(bf...), withTurn(9, 0, "precombat_main"))
	ping := activateMove(t, 0, cardID(1), "Walking Ballista: Remove a +1/+1 counter from this creature: It deals 1 damage to any target. targeting Pteramander",
		counterCost(cardID(1), "+1/+1", 1), cardTarget(ptera.InstanceID))
	return input(0, v, passMove(0), ping)
}

// Unbooted, the ping kills the 1/1 flier and the bot takes it: the
// board is one where the ping is wanted.
func TestABallistaPingsAnUnwardedFlier(t *testing.T) {
	in := ballistaAtPteramander(t, false)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Pass priority" {
		t.Fatalf("the heuristic passed on the unwarded Pteramander; the board shows nothing")
	}
}

// In Winged Boots the ward {4} counters the ping with no mana open, so
// the bot keeps its counter. With either switch off it pings, as it did
// three times in seed 680100.
func TestABallistaKeepsItsCounterFromAWardItCannotPay(t *testing.T) {
	in := ballistaAtPteramander(t, true)
	if d := decide(t, heuristic.New(), in); in.Moves[d.Index].Label != "Pass priority" {
		t.Errorf("the heuristic chose %q (%s), want to keep the counter from Winged Boots' ward {4}", in.Moves[d.Index].Label, d.Reason)
	}
	for _, off := range []func(*heuristic.Config){
		func(c *heuristic.Config) { c.ActivateReadsWard = false },
		func(c *heuristic.Config) { c.WardReadsAttached = false },
	} {
		cfg := heuristic.DefaultConfig()
		off(&cfg)
		if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got == "Pass priority" {
			t.Errorf("with a switch off the heuristic passed too; the test shows nothing")
		}
	}
}

// pongifyAtBooted is ward_cast_test.go's Pongify with `lands` Islands,
// at an attacking 5/3 that wears Winged Boots and has no ward of its own.
func pongifyAtBooted(t *testing.T, lands int) aiseat.Input {
	t.Helper()
	pongify := spell(cardID(1), 0, "Pongify", "{U}")
	pongify.TypeLine = "Instant"
	pongify.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
	raptor := creature(cardID(2), 1, "Hulking Raptor", 5, 3, func(c *protocol.CardView) {
		c.ManaCost = "{2}{G}{G}"
		c.Abilities = []string{"flying"}
	}, attacking(0))
	bf := []protocol.CardView{raptor, wingedBoots(cardID(3), 1, raptor.InstanceID)}
	for i := 0; i < lands; i++ {
		bf = append(bf, land(cardID(20+i), 0))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(pongify)), newSeat(1)},
		withBattlefield(bf...),
		withTurn(7, 1, "declare_attackers"))
	return input(0, v, passMove(0), castMove(t, 0, pongify.InstanceID, "Cast Pongify targeting Hulking Raptor", cardTarget(raptor.InstanceID)))
}

// A cast reads the granted ward too: with four lands {U} leaves three,
// short of {4}, so Pongify waits; with five it is cast.
func TestACastReadsAnEquipmentsWard(t *testing.T) {
	in := pongifyAtBooted(t, 4)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("four lands: the heuristic chose %q, want to keep Pongify from the granted ward {4}", got)
	}
	off := heuristic.DefaultConfig()
	off.WardReadsAttached = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got == "Pass priority" {
		t.Errorf("with WardReadsAttached off the heuristic passed too; the test shows nothing")
	}
	in = pongifyAtBooted(t, 5)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Pongify targeting Hulking Raptor" {
		t.Errorf("five lands: the heuristic chose %q, want Pongify with the ward's {4} to spare", got)
	}
}
