package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_token_adder_8382_test.go — #8382: a replacement
// that adds a token to each creation it applies to (Stridehangar
// Automaton's "those tokens plus an additional 1/1 Thopter") was read as
// a reactor, so every token batch under it asked "Stridehangar Automaton
// watches tokens being created". It decides from each creation alone and
// adds the same Thopter whichever item makes the artifact token.

const (
	t65StridehangarOracle = "9070c98b-fd01-4eeb-a4ec-fc464946c7c0"
	t65MysticOracle       = "dcd4da46-5438-4454-8b1b-43ca51bda1f9"
	t65IconoclastOracle   = "f7156897-2b02-4ecd-868d-d4d59244e9ed"
	t65FireweaverOracle   = "180e1a7e-890d-477c-80a5-da8a5f2857b3"
)

func t65Count(g *game.Game, controller game.Card, subtype string) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == controller.Controller && c.IsToken() && c.HasSubtypeWord(subtype) {
			n++
		}
	}
	return n
}

func t65Board(t *testing.T) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Stridehangar Automaton", "Artifact Creature — Construct", t65StridehangarOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Murmuring Mystic", "Creature — Human Wizard", t65MysticOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Third Path Iconoclast", "Creature — Human Monk", t65IconoclastOracle, false)
	effectstest.ToMain(t, g)
	return g, me
}

// The issue's board: an instant under Stridehangar Automaton, Murmuring
// Mystic and Third Path Iconoclast makes a Bird, a Soldier and the extra
// Thopter in either order, with no prompt.
func TestATokenAdderBesideTwoTokenMakersDoesNotAsk(t *testing.T) {
	g, me := t65Board(t)
	effectstest.CastCatalogSpell(t, g, "Sandbox Instant", "Instant", "", nil)
	if ch := t61Settle(t, g); ch != nil {
		t.Fatalf("Murmuring Mystic and Third Path Iconoclast under Stridehangar Automaton asked: %q", ch.TriggerOrderWhy)
	}
	mine := game.Card{Controller: me.ID}
	for sub, want := range map[string]int{"Bird": 1, "Soldier": 1, "Thopter": 1} {
		if n := t65Count(g, mine, sub); n != want {
			t.Errorf("%d %s tokens, want %d", n, sub, want)
		}
	}
}

// What can see the extra token keeps the prompt.
func TestATokenAdderStillAsksWhereItsTokenIsSeen(t *testing.T) {
	t.Run("Reckless Fireweaver watches artifacts entering", func(t *testing.T) {
		g, me := t65Board(t)
		effectstest.PushCatalogPermanent(g, me.ID, "Reckless Fireweaver", "Creature — Human Artificer", t65FireweaverOracle, false)
		effectstest.CastCatalogSpell(t, g, "Sandbox Instant", "Instant", "", nil)
		if ch := t61Settle(t, g); ch == nil {
			t.Fatal("Reckless Fireweaver beside the batch did not ask")
		}
	})
	t.Run("the Thopter is a creature Soul Warden sees beside a Treasure", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.PushCatalogPermanent(g, me.ID, "Stridehangar Automaton", "Artifact Creature — Construct", t65StridehangarOracle, false)
		t61WardenAndTremors(g, me)
		effectstest.ToMain(t, g)
		t61CastCreature(t, g, "Prosperous Innkeeper", "Creature — Halfling Citizen", effectstest.B13ProsperousInnkeeperOracle)
		if ch := t61Settle(t, g); ch == nil {
			t.Fatal("the Treasure's extra Thopter is a creature, and the batch did not ask")
		}
	})
}
