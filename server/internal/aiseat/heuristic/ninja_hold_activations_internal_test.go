package heuristic

import (
	"strings"
	"testing"
)

// ninja_hold_activations_internal_test.go pins #8190's
// Config.NinjaHoldKeepsActivations (ninja_hold.go) on data90's seed
// 9090102, round 9: at 10 life, with Gonti in the command zone and
// Diluvian Primordial, Fallen Shinobi and Orochi Soul-Reaver in hand, all
// held for this combat's ninjutsu. With the switch the bot keeps the mana
// they need; off, it animates Cactus Preserve with it, a +0.50 mana sink.
func TestNinjaHoldKeepsTheManaFromActivations(t *testing.T) {
	const sink = "Cactus Preserve: {3}"
	in := loadStrengthPosition(t, "judged-0e7ff5f9-1817-s2")
	if got := spareRockChose(t, in, DefaultConfig()); strings.HasPrefix(got, sink) {
		t.Errorf("chose %q: it spends the mana the held casts and the ninjutsu need", got)
	}
	off := DefaultConfig()
	off.NinjaHoldKeepsActivations = false
	if got := spareRockChose(t, in, off); !strings.HasPrefix(got, sink) {
		t.Errorf("switch off: chose %q, want the old %q", got, sink)
	}
	// Without the hold there is nothing to keep: the bot casts Gonti.
	noHold := DefaultConfig()
	noHold.HoldNinjas = false
	if got := spareRockChose(t, in, noHold); !strings.HasPrefix(got, "Cast Gonti") {
		t.Errorf("HoldNinjas off: chose %q, want Gonti's cast", got)
	}
}
