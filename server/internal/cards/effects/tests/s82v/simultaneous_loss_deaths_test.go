package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A player who loses and the creatures that die are one event when the same
// state-based check finds both (CR 704.3), so a survivor's "whenever a
// creature dies" sees the loser's creatures die.

const (
	lossDeathsSengir     = "f49f84f9-616e-495b-8d87-4de7941f230e"
	lossDeathsEarthquake = "9a40614b-50a3-422c-849e-53c8b7d3d204"
	lossDeathsTyrant     = "ac74bd52-a450-486f-8161-816fd8d966d0"
)

func lossDeathsCounters(t *testing.T, g *game.Game, id uuid.UUID) int {
	t.Helper()
	c, ok := g.LookupCardForEffect(id)
	if !ok {
		t.Fatal("the creature is not on the battlefield")
	}
	return c.Counters[game.CounterPlusOne]
}

func lossDeathsEarthquakeFor(t *testing.T, g *game.Game, x int) {
	t.Helper()
	effectstest.CastFor(t, g, g.Seats[0], "Earthquake", "Sorcery", lossDeathsEarthquake, game.CastSpellParams{XValue: x})
	settleLossDeaths(t, g)
}

// settleLossDeaths passes priority until the stack is empty, taking any
// trigger order as offered.
func settleLossDeaths(t *testing.T, g *game.Game) {
	t.Helper()
	for range 8 {
		effectstest.PassPriorityAroundTable(t, g)
		if len(g.PendingChoices) == 0 {
			return
		}
		effectstest.AnswerTriggerOrderInOfferedOrder(t, g)
	}
	t.Fatal("the prompts never ran out")
}

func TestEarthquakeThatKillsAPlayerStillKillsTheirCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, loser := g.Seats[0], g.Seats[1]
	sengir := effectstest.B27Push(g, me.ID, "Sengir, the Dark Baron", "Legendary Creature — Vampire Noble", lossDeathsSengir, "{4}{B}{B}", 4, 4, "B")
	effectstest.PushVanillaCreature(g, loser.ID, "Bear", 2, 2)
	effectstest.PushVanillaCreature(g, loser.ID, "Bear", 2, 2)
	effectstest.PushVanillaCreature(g, g.Seats[2].ID, "Bear", 2, 2)
	g.WithWriteLock(func() { loser.Life = 5 })
	lossDeathsEarthquakeFor(t, g, 5)
	if !loser.Eliminated {
		t.Fatal("the player at 5 did not lose to Earthquake for 5")
	}
	if got := lossDeathsCounters(t, g, sengir); got != 6 {
		t.Errorf("Sengir has %d +1/+1 counters, want 6: three other creatures died", got)
	}
}

func TestCombatThatKillsAPlayerStillKillsTheirBlocker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, loser := g.Seats[0], g.Seats[1]
	sengir := effectstest.B27Push(g, me.ID, "Sengir, the Dark Baron", "Legendary Creature — Vampire Noble", lossDeathsSengir, "{4}{B}{B}", 4, 4, "B")
	open := effectstest.PushVanillaCreature(g, me.ID, "Attacker", 5, 5)
	blocked := effectstest.PushVanillaCreature(g, me.ID, "Attacker", 5, 5)
	blocker := effectstest.PushVanillaCreature(g, loser.ID, "Blocker", 2, 2)
	g.WithWriteLock(func() { loser.Life = 5 })
	effectstest.AttackIntoBlocks(t, g, loser.ID, open, blocked)
	if err := g.DeclareBlocker(blocker, blocked); err != nil {
		t.Fatal(err)
	}
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	settleLossDeaths(t, g)
	if !loser.Eliminated {
		t.Fatal("the player at 5 did not lose to 5 combat damage")
	}
	if got := lossDeathsCounters(t, g, sengir); got != 2 {
		t.Errorf("Sengir has %d +1/+1 counters, want 2: the blocker died", got)
	}
}

// The loser's own creatures' controller has left, so their abilities do
// nothing, and nothing of theirs is left behind.
func TestALosersDyingCreaturesLeaveNothingBehind(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	loser := g.Seats[1]
	effectstest.B27Push(g, loser.ID, "Blood Artist", "Creature — Vampire", "310f141c-7f37-4729-aed6-dd9c09db448d", "{1}{B}", 0, 1, "B")
	effectstest.PushVanillaCreature(g, loser.ID, "Bear", 2, 2)
	g.WithWriteLock(func() { loser.Life = 5 })
	lossDeathsEarthquakeFor(t, g, 5)
	g.ReadSnapshot(func() {
		for _, i := range []int{0, 2, 3} {
			if got := g.Seats[i].Life; got != 35 {
				t.Errorf("seat %d is at %d life, want 35", i, got)
			}
		}
		if n := len(loser.Graveyard.Cards) + len(g.PendingTriggers); n != 0 {
			t.Errorf("%d cards or triggers of the loser's are left", n)
		}
	})
}

// A watcher that dies in the check that makes a player lose sees the loss:
// Sengir gains its controller the loser's life as the turn began.
func TestAWatcherThatDiesWithTheLoserStillSeesTheLoss(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, loser, other := g.Seats[0], g.Seats[1], g.Seats[2]
	sengir := effectstest.B27Push(g, me.ID, "Sengir, the Dark Baron", "Legendary Creature — Vampire Noble", lossDeathsSengir, "{4}{B}{B}", 4, 4, "B")
	tyrant := effectstest.B27Push(g, other.ID, "Blood Tyrant", "Creature — Vampire", lossDeathsTyrant, "{4}{U}{B}{R}", 5, 5, "B")
	g.WithWriteLock(func() {
		loser.Life = 0
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == sengir {
				g.Battlefield.Cards[i].DamageMarked = 4
			}
		}
	})
	before := effectstest.LifeOf(g, me.ID)
	g.RunStateChecksForTest()
	settleLossDeaths(t, g)
	if got := effectstest.LifeOf(g, me.ID) - before; got != 40 {
		t.Errorf("Sengir's controller gained %d life, want 40", got)
	}
	if got := lossDeathsCounters(t, g, tyrant); got != 5 {
		t.Errorf("Blood Tyrant has %d +1/+1 counters, want 5", got)
	}
}
