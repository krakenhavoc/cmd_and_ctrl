package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// #9608: a creature that lost its abilities after the Equipment granted it
// ward has none, so the bot doesn't need the ward's mana to answer it. The
// view marks the Equipment (host_lost_grants); one attached after the loss
// is unmarked, and its ward still counts.
func TestACastIgnoresAGrantedWardTheCreatureHasLost(t *testing.T) {
	const cast = "Cast Pongify targeting Hulking Raptor"
	off := heuristic.DefaultConfig()
	off.WardReadsLostGrant = false
	in := pongifyAtBooted(t, 4)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == cast {
		t.Fatalf("the ward {4} still there: chose %q with three lands left", got)
	}
	in.View.Battlefield.Cards[0].Abilities = nil
	in.View.Battlefield.Cards[1].HostLostGrants = true
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != cast {
		t.Errorf("the ward lost: chose %q, want Pongify", got)
	}
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got == cast {
		t.Errorf("with the switch off chose %q too; the test shows no difference", got)
	}
}
