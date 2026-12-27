package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_power_damage_8684_test.go — #8684 (the trig95 audit):
// "deals damage equal to its power to each opponent" from a source that
// died (Heartfire Hero, Flaming Tyrannosaurus) and from the trigger's
// subject (Champion of the Path, Pyrotechnic Performer) were closures, so
// every batch beside them asked "The game can't yet compare X's trigger
// with the others".

func t8684Table(t *testing.T, cards ...[2]string) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.ToMain(t, g)
	for _, c := range cards {
		pushUpkeepCard(t, g, me, c[0], c[1])
	}
	t8341Settle(t, g)
	return g, me
}

func t8684Named(g *game.Game, name string) uuid.UUID {
	for _, c := range g.Battlefield.Cards {
		if c.Name == name {
			return c.InstanceID
		}
	}
	return uuid.Nil
}

// opponentsLife sums the life of every seat but me.
func t8684OpponentsLife(g *game.Game, me uuid.UUID) int {
	n := 0
	for _, p := range g.Seats {
		if p.ID != me {
			n += p.Life
		}
	}
	return n
}

// Heartfire Hero, grown to 3, dies beside Pitiless Plunderer's Treasure:
// its power is frozen as it last existed, and the Treasure touches nothing
// the damage reads.
func TestHeartfireHeroDyingBesideATreasureMakerDoesNotAsk(t *testing.T) {
	g, me := t8684Table(t, [2]string{"Heartfire Hero", "Creature — Mouse Soldier"}, [2]string{"Pitiless Plunderer", "Creature — Human Pirate"})
	hero := t8684Named(g, "Heartfire Hero")
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == hero {
			g.Battlefield.Cards[i].Counters = map[string]int{game.CounterPlusOne: 2}
		}
	}
	before := t8684OpponentsLife(g, me.ID)
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(hero); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	if first := t8341Settle(t, g); first != nil {
		t.Fatalf("the batch asked: %q", first.TriggerOrderWhy)
	}
	if got, want := before-t8684OpponentsLife(g, me.ID), 3*(len(g.Seats)-1); got != want {
		t.Errorf("opponents lost %d life, want %d", got, want)
	}
	if got := effectstest.CountOnBattlefield(g, "Treasure", me.ID); got != 1 {
		t.Errorf("%d Treasures, want 1", got)
	}
}

const t8684Elemental = "1/1 blue and red Elemental"

// t8684EnterElemental creates one Elemental token for me and returns the
// first order prompt with the stack settled.
func t8684EnterElemental(t *testing.T, g *game.Game, me *game.Player) *game.PendingChoice {
	t.Helper()
	g.WithWriteLock(func() {
		if _, err := g.CreateTokensForEffect(me.ID, effects.TokenCard(t8684Elemental), 1, game.TokenEntryOptions{}); err != nil {
			t.Fatalf("token: %v", err)
		}
	})
	return t8341Settle(t, g)
}

// Champion of the Path beside Soul Warden: the Elemental deals 1 to each
// opponent and I gain 1, and neither reads what the other changes.
func TestChampionOfThePathBesideSoulWardenDoesNotAsk(t *testing.T) {
	g, me := t8684Table(t, [2]string{"Champion of the Path", "Creature — Elemental Sorcerer"}, [2]string{"Soul Warden", "Creature — Human Cleric"})
	before := t8684OpponentsLife(g, me.ID)
	if first := t8684EnterElemental(t, g, me); first != nil {
		t.Fatalf("the batch asked: %q", first.TriggerOrderWhy)
	}
	if got, want := before-t8684OpponentsLife(g, me.ID), len(g.Seats)-1; got != want {
		t.Errorf("opponents lost %d life, want %d", got, want)
	}
}

// Cathars' Crusade puts a +1/+1 counter on the entering Elemental: its
// power, and so the damage, depends on the order, so the batch asks.
func TestChampionOfThePathStillAsksBesideAPumpOfTheSubject(t *testing.T) {
	g, me := t8684Table(t, [2]string{"Champion of the Path", "Creature — Elemental Sorcerer"}, [2]string{"Cathars' Crusade", "Enchantment"})
	first := t8684EnterElemental(t, g, me)
	if first == nil {
		t.Fatal("no prompt beside Cathars' Crusade, want one")
	}
	if strings.Contains(first.TriggerOrderWhy, "can't yet compare Champion") {
		t.Errorf("asked because Champion is undescribed: %q", first.TriggerOrderWhy)
	}
}
