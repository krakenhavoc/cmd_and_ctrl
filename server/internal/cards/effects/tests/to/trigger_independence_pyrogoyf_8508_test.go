package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_pyrogoyf_8508_test.go — #8508 (the data113 audit):
// Pyrogoyf's "that creature deals damage equal to its power to any target"
// was a closure with no footprint, so it asked beside the draw each creature
// gave (Garruk's Uprising, Guardian Project). It now declares the creature
// that entered, its power through the layers, and the target.

// t8508PyrogoyfEnters casts Pyrogoyf beside the named permanents, with four
// card types in my graveyard (so it is a 4/5), and stops with its triggers
// waiting or the first of them on the stack.
func t8508PyrogoyfEnters(t *testing.T, mode game.TriggerOrderMode, setup func(g *game.Game, me *game.Player), others ...string) *game.Game {
	t.Helper()
	g, me := t8508Table(t, mode)
	t8508Graveyard(me, t8508FourTypes...)
	for _, n := range others {
		typeLine := "Enchantment"
		if n == "Pyrogoyf" {
			typeLine = "Creature — Lhurgoyf"
		}
		pushByName(t, g, me, n, typeLine)
	}
	if setup != nil {
		setup(g, me)
	}
	id := uuid.New()
	g.Battlefield.PushTop(game.Card{InstanceID: id, Name: "Pyrogoyf", TypeLine: "Creature — Lhurgoyf",
		OracleID: effectstest.OracleByName("Pyrogoyf"), Owner: me.ID, Controller: me.ID})
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventZoneMove, CardID: id, OldZone: game.ZoneHand, NewZone: game.ZoneBattlefield})
		g.EmitEvent(game.Event{Kind: game.EventETB, CardID: id, Actor: me.ID})
	})
	return g
}

// The issue's batches: the damage beside a draw. The draw changes no
// graveyard, so the power is 4 either way.
func TestPyrogoyfBesideADrawDoesNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	for _, n := range []string{"Garruk's Uprising", "Guardian Project"} {
		t.Run(n, func(t *testing.T) {
			state := t8508SameBothWays(t, func(t *testing.T, mode game.TriggerOrderMode) *game.Game {
				return t8508PyrogoyfEnters(t, mode, nil, n)
			})
			if !strings.Contains(state, "seat 1 life 36") {
				t.Errorf("want 4 damage to seat 1:\n%s", state)
			}
		})
	}
}

// A damaged creature that survives moves nothing: the draw still commutes.
func TestPyrogoyfAtASurvivingCreatureBesideADrawDoesNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	state := t8508SameBothWays(t, func(t *testing.T, mode game.TriggerOrderMode) *game.Game {
		return t8508PyrogoyfEnters(t, mode, func(g *game.Game, _ *game.Player) {
			effectstest.B12Creature(g, g.Seats[1].ID, "Dummy", "Creature — Wall", 0, 9)
		}, "Garruk's Uprising")
	})
	if !strings.Contains(state, "Dummy under 1 0/9 damage 4") {
		t.Errorf("want 4 damage on the creature:\n%s", state)
	}
}

// Two Pyrogoyfs see one enter: the same creature deals its power twice to a
// player, in either order.
func TestTwoPyrogoyfTriggersAtAPlayerDoNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	state := t8508SameBothWays(t, func(t *testing.T, mode game.TriggerOrderMode) *game.Game {
		return t8508PyrogoyfEnters(t, mode, nil, "Pyrogoyf")
	})
	if !strings.Contains(state, "seat 1 life 32") {
		t.Errorf("want 4 damage twice to seat 1:\n%s", state)
	}
}

// Anything that changes the card types in a graveyard changes the power.
func TestPyrogoyfStillAsks(t *testing.T) {
	parallelUnlessRace(t)
	bear := func(tough int) func(g *game.Game, me *game.Player) {
		return func(g *game.Game, _ *game.Player) {
			effectstest.B12Creature(g, g.Seats[1].ID, "Dummy", "Creature — Bear", 2, tough)
		}
	}
	for _, c := range []struct {
		name   string
		setup  func(g *game.Game, me *game.Player)
		others []string
		why    string
	}{
		// The first damage kills the creature: its card joins a graveyard
		// before the second reads the power.
		{"two triggers at one creature", bear(9), []string{"Pyrogoyf"}, "bonus"},
		{"two triggers at a creature the first kills", bear(2), []string{"Pyrogoyf"}, "bonus"},
		// A counter on Pyrogoyf changes the power.
		{"beside Good-Fortune Unicorn", nil, []string{"Good-Fortune Unicorn"}, "Good-Fortune Unicorn"},
		// Manic Scribe enters too: "each opponent mills three cards".
		{"beside a mill", func(g *game.Game, me *game.Player) {
			scribe := pushByName(t, g, me, "Manic Scribe", "Creature — Human Wizard")
			g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventETB, CardID: scribe, Actor: me.ID}) })
		}, nil, "Pyrogoyf's bonus"},
		// A watcher of damage.
		{"with a watcher of damage", func(g *game.Game, me *game.Player) {
			pushByName(t, g, g.Seats[1], "Rite of Passage", "Enchantment")
		}, []string{"Garruk's Uprising"}, "Rite of Passage watches damage"},
		// A replacement of the damage makes the amount another number.
		{"with a damage doubler", func(g *game.Game, me *game.Player) {
			pushByName(t, g, me, "Furnace of Rath", "Enchantment")
		}, []string{"Garruk's Uprising"}, "compare Pyrogoyf's trigger"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t8508Asks(t, c.why, func(t *testing.T, mode game.TriggerOrderMode) *game.Game {
				return t8508PyrogoyfEnters(t, mode, c.setup, c.others...)
			})
		})
	}
}

// Damage that could take the target player out of the game asks beside
// another item aimed at them (CR 704.5a).
func TestPyrogoyfThatCouldKillThePlayerAsks(t *testing.T) {
	t8508Asks(t, "could leave the game", func(t *testing.T, mode game.TriggerOrderMode) *game.Game {
		return t8508PyrogoyfEnters(t, mode, func(g *game.Game, _ *game.Player) { g.Seats[1].Life = 3 }, "Pyrogoyf")
	})
}
