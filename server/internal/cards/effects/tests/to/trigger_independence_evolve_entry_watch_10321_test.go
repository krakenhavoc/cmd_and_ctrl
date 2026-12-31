package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_evolve_entry_watch_10321_test.go — trig204's
// replay of trig199's audit (seed 199302, turns 8 to 10): Edgar Markov's
// Vampire beside Path of Ancestry's scry asked "Pollywog Prodigy watches
// permanents entering the battlefield", for a Prodigy another player
// controlled. Evolve sees only a creature its controller controls
// entering (CR 702.100a), and its keyword trigger now declares that
// filter (EntryWatch{Creature, YourControl}).

const t10321PollywogOracle = "99a3cea9-f4ab-4da3-a085-c09dc93fc8cb"

// t10321InklingsBeside puts two Combat Calligraphers under me and a
// Pollywog Prodigy under the player given, attacks seat 1, and returns my
// prompt, if any: two different Calligraphers' Inklings, which enter
// under me.
func t10321InklingsBeside(t *testing.T, prodigyOf func(g *game.Game) *game.Player) *game.PendingChoice {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	for range 2 {
		effectstest.B12Push(g, me.ID, "Combat Calligrapher", "Creature — Bird Cleric", t82CalligrapherOracle, 3, 3)
	}
	effectstest.B12Push(g, prodigyOf(g).ID, "Pollywog Prodigy", "Creature — Frog Wizard", t10321PollywogOracle, 1, 3)
	return t82Attack(t, g, me, []uuid.UUID{g.Seats[1].ID})
}

func TestInklingsBesideAnOpponentsEvolveDoNotAsk(t *testing.T) {
	if ch := t10321InklingsBeside(t, func(g *game.Game) *game.Player { return g.Seats[2] }); ch != nil {
		t.Fatalf("two Inklings of mine beside an opponent's Pollywog Prodigy asked: %q", ch.TriggerOrderWhy)
	}
}

// My own Prodigy is a 1/3, and a 2/1 Inkling has the greater power: it
// evolves partway through the batch, and the batch still asks.
func TestInklingsBesideMyEvolveStillAsk(t *testing.T) {
	if ch := t10321InklingsBeside(t, func(g *game.Game) *game.Player { return g.Seats[0] }); ch == nil {
		t.Fatal("two Inklings beside my own Pollywog Prodigy did not ask")
	}
}
