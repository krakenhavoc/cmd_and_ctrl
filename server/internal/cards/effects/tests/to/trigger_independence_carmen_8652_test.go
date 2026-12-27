package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_carmen_8652_test.go — #8652 (the trig93 audit):
// Carmen, Cruel Skymarcher's "whenever a player sacrifices a permanent,
// put a +1/+1 counter on Carmen and you gain 1 life" was a closure with no
// footprint, so it asked beside anything (Common Crook's Treasure in
// 9300102 T14, Sanguinary Priest's ping in 9300100 T10). It is Moonstone
// Eulogist's Do(CounterOnThis, GainLife) now.

// t8652Sacrifice seeds Carmen and the named permanents under me, and a
// Bear of mine that I sacrifice.
func t8652Sacrifice(t *testing.T, others ...[2]string) *game.Game {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	pushByName(t, g, me, "Carmen, Cruel Skymarcher", "Legendary Creature — Vampire Soldier")
	for _, o := range others {
		pushByName(t, g, me, o[0], o[1])
	}
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.ToMain(t, g)
	g.WithWriteLock(func() {
		if err := g.SacrificePermanentForEffect(bear); err != nil {
			t.Fatalf("sacrifice: %v", err)
		}
	})
	g.RunStateChecksForTest()
	return g
}

// The issue's batch: Carmen's counter and life beside Pitiless
// Plunderer's Treasure for the same Bear. Nothing reads either: no
// prompt, one counter, one life and one Treasure.
func TestCarmensSacrificeTriggerBesideATreasureDoesNotAsk(t *testing.T) {
	g := t8652Sacrifice(t, [2]string{"Pitiless Plunderer", "Creature — Human Pirate"})
	me := g.Seats[0]
	life := me.Life
	if ch := t61Settle(t, g); ch != nil {
		t.Fatalf("Carmen beside Pitiless Plunderer asked: %q", ch.TriggerOrderWhy)
	}
	carmen := effectstest.BattlefieldIDsNamed(g, "Carmen, Cruel Skymarcher")[0]
	if got := effectstest.CounterCount(g, carmen, "+1/+1"); got != 1 {
		t.Errorf("Carmen has %d +1/+1 counters, want 1", got)
	}
	if me.Life != life+1 {
		t.Errorf("life %d → %d, want +1", life, me.Life)
	}
	if n := treasuresOf(g, me.ID); n != 1 {
		t.Errorf("%d Treasures, want 1", n)
	}
}

// Cordial Vampire puts a +1/+1 counter on each Vampire I control, Carmen
// among them, so both items write Carmen and the batch still asks.
func TestCarmensSacrificeTriggerBesideCordialVampireStillAsks(t *testing.T) {
	g := t8652Sacrifice(t, [2]string{"Cordial Vampire", "Creature — Vampire"})
	if ch := t61Settle(t, g); ch == nil {
		t.Fatal("Carmen beside Cordial Vampire's counters on Carmen did not ask")
	}
}
