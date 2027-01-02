package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_necromancy_finality_10216_test.go — #10216's
// Necromancy batch (176206 T12): the creature Necromancy returned had a
// finality counter, so beside Overseer of the Damned's Zombie the batch
// asked "… has a finality counter, and the game can't rule out that one of
// these triggers puts it into a graveyard". The sacrifice is the one step
// that moves it, and it now says where the creature goes: CR 122.1h's
// replacement sends it to exile instead, so it puts nothing into a
// graveyard and no one sees it die.

// t208NecromancyFinality is t10216Necromancy with a finality counter on the
// returned Gravecrawler (and, with bear, an opponent's Bear destroyed with
// Necromancy for Overseer to see). It returns the game, the Gravecrawler and
// the first order prompt.
func t208NecromancyFinality(t *testing.T, watcher [2]string, commander ...bool) (*game.Game, uuid.UUID, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	zombie := effectstest.AdGraveyardCreature(opp, "Gravecrawler")
	effectstest.NmAdvanceTo(t, g, game.StepPrecombatMain)
	n := t10216CastNecromancy(t, g, zombie)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.AdZone(g, zombie) != game.ZoneBattlefield {
		t.Fatalf("Necromancy didn't return the Gravecrawler: it is in %v", effectstest.AdZone(g, zombie))
	}
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(zombie, game.CounterFinality, 1); err != nil {
			t.Fatal(err)
		}
		if len(commander) > 0 && commander[0] {
			for i := range g.Battlefield.Cards {
				if g.Battlefield.Cards[i].InstanceID == zombie {
					g.Battlefield.Cards[i].IsCommander = true
				}
			}
		}
	})
	effectstest.PushCatalogPermanent(g, me.ID, watcher[0], watcher[1], effectstest.OracleByName(watcher[0]), false)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		if got := g.DestroyPermanentsForEffect([]uuid.UUID{n, bear}); got != 2 {
			t.Fatalf("destroyed %d, want Necromancy and the Bear", got)
		}
	})
	return g, zombie, effectstest.SettleUntilOrderPrompt(t, g)
}

func TestNecromancysSacrificeOfAFinalityCreatureBesideOverseerDoesNotAsk10216(t *testing.T) {
	g, zombie, ch := t208NecromancyFinality(t, t10216Overseer)
	if ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if z := effectstest.AdZone(g, zombie); z != game.ZoneExile {
		t.Errorf("the Gravecrawler is in %v, want exile (its finality counter)", z)
	}
	if n := t10216Count(g, g.Seats[0].ID, "Zombie"); n != 1 {
		t.Errorf("%d Zombies, want 1 for the opponent's Bear", n)
	}
}

// Pitiless Plunderer sees only my creatures dying (LeaveWatch.DiesOnly), and
// the finality creature is exiled instead: it doesn't trigger, and the batch
// opens no prompt. Without the counter it asks for the Plunderer
// (TestNecromancysSacrificeBesidePitilessPlundererAsksForThePlunderer).
func TestNecromancysSacrificeOfAFinalityCreatureBesidePlundererMakesNoTreasure10216(t *testing.T) {
	g, zombie, ch := t208NecromancyFinality(t, t10216Plunderer)
	if ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if z := effectstest.AdZone(g, zombie); z != game.ZoneExile {
		t.Errorf("the Gravecrawler is in %v, want exile", z)
	}
	if n := t10216Count(g, g.Seats[0].ID, "Treasure"); n != 0 {
		t.Errorf("%d Treasures, want none: nothing of mine died", n)
	}
}

// A commander with a finality counter may go to the command zone instead
// (CR 903.9a), its owner's choice: the batch still asks for the counter.
func TestNecromancysSacrificeOfAFinalityCommanderStillAsks10216(t *testing.T) {
	_, _, ch := t208NecromancyFinality(t, t10216Overseer, true)
	if ch == nil {
		t.Fatal("no prompt for a commander with a finality counter")
	}
	if !strings.Contains(ch.TriggerOrderWhy, "finality counter") {
		t.Errorf("asked %q, want the finality counter named", ch.TriggerOrderWhy)
	}
}
