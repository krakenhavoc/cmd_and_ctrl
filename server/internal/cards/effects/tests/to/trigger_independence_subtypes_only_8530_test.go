package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_subtypes_only_8530_test.go — #8530. Every layer-4
// static on the board read as one that could give an entering token a
// card type, so beside Dryad of the Ilysian Grove ("lands you control are
// every basic land type") Tireless Tracker's Clue might have been a land,
// and its landfall batch with Tatyova asked "Tireless Tracker watches
// permanents entering the battlefield" (7 prompts in data115's seed
// 11510904). The Dryad declares StaticAbility.SubtypesOnly: it can give
// the Clue no card type.

// landfallBatchBeside is the active seat in its main phase with Tireless
// Tracker and Tatyova and the named permanent out, then a Forest played.
// It returns the order prompt the batch asked, if any.
func landfallBatchBeside(t *testing.T, name, typeLine string) (*game.Game, *game.Player, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	pushLandfallCard(t, g, me, "Tireless Tracker", "Creature — Human Scout")
	pushLandfallCard(t, g, me, "Tatyova, Benthic Druid", "Legendary Creature — Merfolk Druid")
	if name != "" {
		pushLandfallCard(t, g, me, name, typeLine)
	}
	effectstest.AangAdvanceToMain(t, g, g.Turn.ActiveSeat)
	effectstest.SettleWithoutPrompts(t, g)
	playAForest(t, g)
	return g, me, effectstest.SettleUntilOrderPrompt(t, g)
}

func TestDryadDeclaresSubtypesOnly(t *testing.T) {
	parallelUnlessRace(t)
	for _, name := range []string{"Dryad of the Ilysian Grove", "Prismatic Omen", "Urborg, Tomb of Yawgmoth", "Yavimaya, Cradle of Growth", "Stormtide Leviathan"} {
		spec := effectstest.SpecByName(t, name)
		found := false
		for _, st := range spec.Static {
			found = found || (st.Layer == game.Layer4Type && st.SubtypesOnly)
		}
		if !found {
			t.Errorf("%s: no layer-4 static declares SubtypesOnly", name)
		}
	}
}

// The control: on a plain board the batch is ordered for the seat.
func TestTrackerAndTatyovaLandfallDoesNotAsk(t *testing.T) {
	if _, _, ch := landfallBatchBeside(t, "", ""); ch != nil {
		t.Fatalf("asked on a plain board: %q", ch.TriggerOrderWhy)
	}
}

// The data115 board: a Dryad out. On the base it asked "Tireless Tracker
// watches permanents entering the battlefield."
func TestTrackerAndTatyovaLandfallBesideDryadDoesNotAsk(t *testing.T) {
	g, me, ch := landfallBatchBeside(t, "Dryad of the Ilysian Grove", "Enchantment Creature — Nymph Dryad")
	if ch != nil {
		t.Fatalf("asked beside a Dryad: %q", ch.TriggerOrderWhy)
	}
	if orders, _ := settleSayingYes(t, g); orders != 0 {
		t.Errorf("%d order prompts while the batch resolved, want 0", orders)
	}
	if n := countTokensNamed(g, me.ID, "Clue"); n != 1 {
		t.Errorf("%d Clues, want 1", n)
	}
}

// Life and Limb makes every Saproling a Forest land: a real card-type
// change, so the check still can't read the entering token and asks.
func TestTrackerAndTatyovaLandfallBesideLifeAndLimbStillAsks(t *testing.T) {
	if _, _, ch := landfallBatchBeside(t, "Life and Limb", "Enchantment"); ch == nil {
		t.Fatal("no prompt beside Life and Limb, want one: its type change can make an entering token a land")
	}
}

// #10321 (trig199, seed 199101 turn 9): beside Omo, Queen of Vesuva,
// Tireless Tracker's landfall batch asked "Tireless Tracker watches
// permanents entering the battlefield." Omo's everything-counter statics
// are layer-4 type changes, but each reaches only a permanent with an
// everything counter on it (StaticAbility.OnlyWithCounter). The Clue
// enters with none, so it is still a nonland artifact.
func TestTrackerAndTatyovaLandfallBesideOmoDoesNotAsk(t *testing.T) {
	g, me, ch := landfallBatchBeside(t, "Omo, Queen of Vesuva", "Legendary Creature — Shapeshifter Noble")
	if ch != nil {
		t.Fatalf("asked beside Omo: %q", ch.TriggerOrderWhy)
	}
	if orders, _ := settleSayingYes(t, g); orders != 0 {
		t.Errorf("%d order prompts while the batch resolved, want 0", orders)
	}
	if n := countTokensNamed(g, me.ID, "Clue"); n != 1 {
		t.Errorf("%d Clues, want 1", n)
	}
}
