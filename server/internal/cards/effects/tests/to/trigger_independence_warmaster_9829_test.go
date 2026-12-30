package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// trigger_independence_warmaster_9829_test.go — #9829 (trig130's audit of
// tribal entry watchers). Elvish Warmaster declares that it watches Elves
// entering under its controller (trig172-2), and #9791 reads Soul Warden's
// fixed gain for each new token as more items of the batch. So Siege-Gang
// Commander's Goblins beside the two ask nothing: the Warmaster sees no
// Elf, and the Warden's gains commute (CR 603.3b). An Elf token maker
// still asks, because the Warmaster's own Elf Warrior token is a
// permanent put onto the battlefield, and that is never read as a
// commuting item.

var (
	t9829Warmaster = t9791Card{"Elvish Warmaster", "Creature — Elf Warrior", 2, 2}
	t9829Mentor    = t9791Card{"Elderleaf Mentor", "Creature — Elf Warrior", 3, 2}
)

func TestSiegeGangBesideElvishWarmasterAndSoulWardenDoesNotAsk9829(t *testing.T) {
	g, me := t9791Board(t, []t9791Card{t9829Warmaster, t9791Warden}, t9791SiegeGang)
	if ch := t8616Settle(t, g); ch != nil {
		t.Fatalf("asked: %q", ch.TriggerOrderWhy)
	}
	if n := t9791Count(g, "Goblin"); n != 3 {
		t.Errorf("%d Goblins, want 3", n)
	}
	if n := t9791Count(g, "Elf Warrior"); n != 0 {
		t.Errorf("%d Elf Warriors, want none: no Elf entered", n)
	}
	// Soul Warden: 1 for Siege-Gang and 1 for each Goblin.
	t9791Lives(t, g, me, 44, 40)
}

func TestAnElfTokenMakerBesideElvishWarmasterStillAsks9829(t *testing.T) {
	g, _ := t9791Board(t, []t9791Card{t9829Warmaster, t9791Warden}, t9829Mentor)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("Elderleaf Mentor beside Elvish Warmaster and Soul Warden did not ask")
	}
}
