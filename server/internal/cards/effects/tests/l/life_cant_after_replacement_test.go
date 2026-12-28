package testsl

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// life_cant_after_replacement_test.go: a gain Tainted Remedy turns into a
// loss, for a player who can't lose life (#9711, CR 614.17).

const lcTaintedRemedy = "51b114cd-c174-4d74-a854-07c68b41fc9d"

func lcLifeEvents(g *game.Game, p *game.Player) int {
	n := 0
	for _, ev := range g.Events {
		if ev.Kind == game.EventChangeLife && ev.Target == p.ID {
			n++
		}
	}
	return n
}

// Lightning Helix after Everybody Lives!: the damage is dealt and no life
// is lost. Without Everybody Lives! the 3 life is lost.
func TestTaintedRemedyCantMakeYouLoseLifeAfterEverybodyLives(t *testing.T) {
	for _, saved := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		effectstest.PushCatalogPermanent(g, opp.ID, "Tainted Remedy", "Enchantment", lcTaintedRemedy, false)
		if saved {
			effectstest.P1g2Cast(t, g, "Everybody Lives!", "Instant", "39213de3-6a4a-4879-a7f9-70f45013765e", "", game.CastSpellParams{})
			effectstest.PassPriorityAroundTable(t, g)
		}
		mine := effectstest.P1Creature(g, me.ID, 2, 9)
		life := me.Life
		effectstest.P1g2Cast(t, g, "Lightning Helix", "Instant", "800c258a-cfc4-4a54-a667-065ea8dea69e", "",
			game.CastSpellParams{Targets: effectstest.Pr6Card(mine)})
		effectstest.PassPriorityAroundTable(t, g)
		want, events := life-3, 1
		if saved {
			want, events = life, 0
		}
		if me.Life != want || lcLifeEvents(g, me) != events {
			t.Errorf("saved=%v: life %d with %d life events, want %d with %d", saved, me.Life, lcLifeEvents(g, me), want, events)
		}
		if n := effectstest.Pr6Marked(g, mine); n != 3 {
			t.Errorf("saved=%v: %d damage marked, want 3", saved, n)
		}
	}
}

// Lifelink, "each player gains 4 life" and "life total becomes 10".
func TestTaintedRemedyCantMakeYouLoseLifeByOtherGains(t *testing.T) {
	t.Run("lifelink", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.PushCatalogPermanent(g, opp.ID, "Tainted Remedy", "Enchantment", lcTaintedRemedy, false)
		xrCantLose(t, g, me.ID)
		src := effectstest.Pr7bCreature(g, me.ID, "Linker", 2, "{W}", []string{"W"}, "lifelink")
		tgt := effectstest.P1Creature(g, opp.ID, 2, 9)
		life := me.Life
		effectstest.Pr6Damage(t, g, src, tgt, 2)
		if me.Life != life || lcLifeEvents(g, me) != 0 {
			t.Errorf("life %d with %d life events, want %d with none", me.Life, lcLifeEvents(g, me), life)
		}
	})
	t.Run("each player gains", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		opp := g.Seats[1]
		effectstest.PushCatalogPermanent(g, opp.ID, "Tainted Remedy", "Enchantment", lcTaintedRemedy, false)
		xrCantLose(t, g, opp.ID)
		var want []int
		for _, p := range g.Seats {
			want = append(want, p.Life)
		}
		want[1] += 4 // Tainted Remedy names its controller's opponents
		effectstest.P1g2Cast(t, g, "Centaur Peacemaker", "Creature — Centaur Cleric", "495d95cf-dcce-4a15-a544-79aced7ef98d", "", game.CastSpellParams{})
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		for i, p := range g.Seats {
			if p.Life != want[i] {
				t.Errorf("seat %d: life %d, want %d", i, p.Life, want[i])
			}
		}
	})
	t.Run("life total becomes", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		effectstest.PushCatalogPermanent(g, me.ID, "Tainted Remedy", "Enchantment", lcTaintedRemedy, false)
		xrCantLose(t, g, opp.ID)
		opp.Life = 6
		sorin := effectstest.PushCatalogPermanent(g, me.ID, "Sorin Markov", "Legendary Planeswalker — Sorin", "c151e8b7-4b28-4f03-8a81-9bf623f893d7", false)
		g.WithWriteLock(func() { _ = g.AddCounterForEffect(sorin, "loyalty", 4) })
		if err := g.ActivateCatalogAbility(me.ID, sorin, 1, game.ActivateAbilityParams{Targets: effectstest.Pr6Player(opp.ID)}); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if opp.Life != 6 {
			t.Errorf("life %d, want 6", opp.Life)
		}
	})
}

// Damage to a player who can't lose life leaves nothing for Enduring Angel
// to replace (CR 614.17c). This Angel is single-faced, so replacing the loss
// would also lose the game.
func TestEnduringAngelHasNothingToReplaceWhenYouCantLoseLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Enduring Angel", "Creature — Angel", effects.EnduringAngelOracleID, 3, 3)
	xrCantLose(t, g, me.ID)
	me.Life = 2
	src := effectstest.P1Creature(g, opp.ID, 5, 5)
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(src, me.ID, 5); err != nil {
			t.Fatal(err)
		}
	})
	if me.Life != 2 || me.Eliminated {
		t.Errorf("life %d, eliminated %v; want 2 and in the game", me.Life, me.Eliminated)
	}
}
