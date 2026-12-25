package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mv_animate_tapped_test.go is data78's Config.ManaValueAnimateTappedOwn
// (#8037): Karn, the Great Creator's +1 at the bot's own tapped Sol Ring
// makes a 1/1 that can neither attack nor block.

func ownSolRing(id string, tapped bool) protocol.CardView {
	c := artifactCard(id, "Sol Ring", "{1}")
	c.Tapped = tapped
	return c
}

// Seed 7878300, seat 2, round 4: the +1 went at the bot's own tapped
// Sol Ring over the +1 with no target.
func TestKarnPlusOneSkipsTheBotsOwnTappedSolRing(t *testing.T) {
	in := karnInput(t, ownSolRing(cardID(2), true))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Karn, the Great Creator: "+karnPlusOne {
		t.Errorf("the heuristic chose %q, want the +1 with no target", got)
	}
	c := heuristic.DefaultConfig()
	c.ManaValueAnimateTappedOwn = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(c), in)); got != "Karn, the Great Creator: "+karnPlusOne+" targeting Sol Ring" {
		t.Errorf("with the switch off the heuristic chose %q, want the old pick, the Sol Ring", got)
	}
}

// The guard: an untapped own Sol Ring keeps the ordinary price, a body
// that can attack or block.
func TestKarnPlusOneStillAnimatesTheBotsUntappedSolRing(t *testing.T) {
	in := karnInput(t, ownSolRing(cardID(2), false))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Karn, the Great Creator: "+karnPlusOne+" targeting Sol Ring" {
		t.Errorf("the heuristic chose %q, want the +1 at the untapped Sol Ring", got)
	}
}
