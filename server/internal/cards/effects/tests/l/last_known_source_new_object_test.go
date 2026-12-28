package testsl

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// last_known_source_new_object_test.go: a card that left the battlefield and came
// back is a new object (CR 400.7), so an ability of the first one reads the
// first one's last-known power or toughness (CR 608.2h), not the new one's.

const (
	sizeLoki      = "9c78778a-6335-4949-8ade-11d0f085cb2b"
	sizeSpikeshot = "3cbd4c8e-fe3f-4a7c-90a5-7bc656d7bb10"
	sizeCaptain   = "942ac2ac-7528-4768-8398-8520a8ee15e5"
)

// Loki's delayed trigger compares a later spell with Loki's power. Counters
// put on him after the ability resolved count even once he has left, and a
// Loki who came back is another Loki.
func TestLokisNextCastReadsTheLokiThatMadeIt(t *testing.T) {
	for _, tc := range []struct {
		name                      string
		before, after, onReturned int
		returns                   bool
		cost                      string
		mana                      string
		copied                    bool
	}{
		{"left with 4 power", 0, 2, 0, false, "{3}{R}", "{C}{C}{C}{R}", true},
		{"the first Loki had 4 power, the new one has 2", 2, 0, 0, true, "{3}{R}", "{C}{C}{C}{R}", true},
		{"the first Loki had 2 power, the new one has 5", 0, 0, 3, true, "{3}{R}", "{C}{C}{C}{R}", false},
	} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.PowerUpMain(t, g)
		loki := effectstest.B12Push(g, me.ID, "Loki Laufeyson", "Legendary Creature — God Sorcerer Villain", sizeLoki, 2, 1)
		if tc.before > 0 {
			effectstest.AddCounters(t, g, loki, game.CounterPlusOne, tc.before)
		}
		if err := effectstest.HobB4Activate(t, g, me.ID, loki, 0, "{C}", nil); err != nil {
			t.Fatalf("activate: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if tc.after > 0 {
			effectstest.AddCounters(t, g, loki, game.CounterPlusOne, tc.after)
		}
		if tc.returns {
			effectstest.BounceAndReturnForTest(t, g, loki, me.ID)
			if tc.onReturned > 0 {
				effectstest.AddCounters(t, g, loki, game.CounterPlusOne, tc.onReturned)
			}
		} else {
			effectstest.Destroy(t, g, loki)
		}
		effectstest.FloatMana(t, g, me, tc.mana)
		effectstest.CastFromHandForTest(t, g, me, "Lightning Bolt", "Instant", tc.cost, effectstest.LightningBoltOracle,
			game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}})
		if fired := len(g.DelayedTriggers) == 0; fired != tc.copied {
			t.Errorf("%s: a mana value 4 spell copied: %v, want %v", tc.name, fired, tc.copied)
		}
	}
}

// The same rule for abilities that resolve after their source has left and
// come back: the power is the first object's.
func TestAReturnedSourcesPowerIsNotRead(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	goblin := effectstest.B12Push(g, me.ID, "Spikeshot Goblin", "Creature — Goblin Shaman", sizeSpikeshot, 1, 2)
	effectstest.AddCounters(t, g, goblin, game.CounterPlusOne, 3)
	effectstest.FloatMana(t, g, me, "{R}")
	life := opp.Life
	if err := g.ActivateCatalogAbility(me.ID, goblin, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}); err != nil {
		t.Fatalf("activate Spikeshot Goblin: %v", err)
	}
	effectstest.BounceAndReturnForTest(t, g, goblin, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := life - opp.Life; got != 4 {
		t.Errorf("Spikeshot Goblin dealt %d, want 4", got)
	}

	g = effectstest.NewCatalogGame(t)
	me, opp = g.Seats[0], g.Seats[1]
	cap := effectstest.B12Push(g, me.ID, "Captain America, Wings of Freedom", "Legendary Creature — Human Hero", sizeCaptain, 2, 4)
	hero := effectstest.B12Creature(g, me.ID, "Sidekick", "Creature — Human Hero", 1, 1)
	effectstest.AddCounters(t, g, cap, game.CounterPlusOne, 3)
	effectstest.AdvanceToDeclareAttackersOf(t, g, 0)
	effectstest.DeclareAttack(t, g, opp.ID, cap)
	effectstest.LockInAttacks(t, g)
	effectstest.BounceAndReturnForTest(t, g, cap, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, hero); p != 8 || tough != 8 {
		t.Errorf("Captain America's Hero is %d/%d, want 8/8", p, tough)
	}
}
