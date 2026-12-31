package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

const castTP = "Cast Teferi's Protection"

// tpDrainLoopWindow is look51's seed 510001401, round 10, seq 1870 (#10408):
// wubrg-dragons on 6 life, in orzhov-aristocrats' precombat main, with
// Woe Strider's sacrifice and the Mirkwood Bats and Cruel Celebrant
// triggers it set off on the stack, six other orzhov creatures left to
// sacrifice, three Treasures, Anguished Unmaking and Teferi's Protection.
func tpDrainLoopWindow(t *testing.T) aiseat.Input {
	t.Helper()
	in := loadWindow(t, "look51-tp-drain-loop")
	if len(in.View.StackItems) != 3 {
		t.Fatalf("stack: %+v", in.View.StackItems)
	}
	return in
}

// On develop the bot paid Anguished Unmaking's 3 life at Woe Strider,
// went to 1 after the stack and died to orzhov's next outlet that turn.
// Teferi's Protection stops the whole loop.
func TestALockedLifeShieldReadsTheDrainLoopFiringNow(t *testing.T) {
	if got := decideLabel(t, DefaultConfig(), tpDrainLoopWindow(t)); got != castTP {
		t.Errorf("chose %q, want %q", got, castTP)
	}
	for _, sw := range []func(*Config){
		func(c *Config) { c.DrainReleasesHold = false },
		func(c *Config) { c.ShieldReadsStackDamage = false },
	} {
		cfg := DefaultConfig()
		sw(&cfg)
		if got := decideLabel(t, cfg, tpDrainLoopWindow(t)); got == castTP {
			t.Errorf("switch off: chose %q, want the shield kept as before", got)
		}
	}
}

// With one creature left to sacrifice the loop no longer kills the bot
// on 6, and the shield is kept for a lethal turn.
func TestALockedLifeShieldWaitsWhenTheLoopFallsShort(t *testing.T) {
	in := tpDrainLoopWindow(t)
	orzhov := ""
	for _, c := range in.View.Battlefield.Cards {
		if c.Name == "Woe Strider" {
			orzhov = c.Controller
		}
	}
	keep := map[string]bool{"Woe Strider": true, "Cruel Celebrant": true, "Mirkwood Bats": true}
	cards := in.View.Battlefield.Cards[:0]
	for _, c := range in.View.Battlefield.Cards {
		if c.Controller == orzhov && isCreature(&c) && !keep[c.Name] {
			continue
		}
		cards = append(cards, c)
	}
	in.View.Battlefield.Cards = cards
	if got := decideLabel(t, DefaultConfig(), in); got == castTP {
		t.Errorf("chose %q with 2 creatures to sacrifice at 6 life, want it kept", got)
	}
}
