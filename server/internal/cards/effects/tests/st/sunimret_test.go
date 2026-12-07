package testsst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	sunimretOracle     = "9a3b308f-5d92-45ca-9e91-cc79fcaf7a81"
	sunimretDemonTutor = "82004860-e589-4e38-8d61-8c0210e4ea39"
)

func TestSunimretIsRegisteredFull(t *testing.T) {
	s, ok := effects.Lookup(sunimretOracle)
	if !ok || s.Completeness != effects.CompletenessFull || len(s.Caveats) != 0 || s.ReverseMiracleCost != "{B}" || len(s.AlternativeCosts) != 1 {
		t.Fatalf("registered %v, spec %+v", ok, s)
	}
}

func sunimretCard(owner uuid.UUID) game.Card {
	return game.Card{InstanceID: uuid.New(), Name: "Sunimret", TypeLine: "Sorcery", ManaCost: "{4}{B}{B}", OracleID: sunimretOracle, Owner: owner, Controller: owner}
}

// sunimretSearch puts `sun` at library index `at` (0 is the bottom), casts
// Demonic Tutor and leaves its search prompt open with {B} in the pool.
func sunimretSearch(t *testing.T, at int) (*game.Game, *game.Player, uuid.UUID, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	sun := sunimretCard(me.ID)
	g.WithWriteLock(func() {
		lib := append([]game.Card(nil), me.Library.Cards...)
		lib = append(lib[:at], append([]game.Card{sun}, lib[at:]...)...)
		me.Library.Cards = lib
	})
	me.ManaPool = nil
	effectstest.CastCatalogSpell(t, g, "Demonic Tutor", "Sorcery", sunimretDemonTutor, nil)
	effectstest.B06AddMana(me, "B")
	effectstest.PassPriorityAroundTable(t, g)
	prompt := effectstest.SearchPromptFor(g, me.ID)
	if prompt == nil {
		t.Fatal("Demonic Tutor opened no search")
	}
	return g, me, sun.InstanceID, prompt
}

// On the bottom as the search began: offered in the prompt, cast for {B}
// (its mana cost is unaffordable), and the search goes on; it then exiles
// every creature.
func TestSunimretIsCastForItsReverseMiracleCostFromTheBottom(t *testing.T) {
	g, me, sun, prompt := sunimretSearch(t, 0)
	theirs := effectstest.PushVanillaCreature(g, g.Seats[1].ID, "Their Bear", 2, 2)
	mine := effectstest.PushVanillaCreature(g, me.ID, "My Bear", 2, 2)
	var castable []uuid.UUID
	g.ReadSnapshot(func() { castable = g.SearchCastableLocked(me.ID) })
	if len(castable) != 1 || castable[0] != sun {
		t.Fatalf("search_castable %v, want only Sunimret", castable)
	}
	if err := g.CastWhileSearching(me.ID, prompt.ID, sun, game.CastSpellParams{}); err != nil {
		t.Fatalf("reverse miracle cast: %v", err)
	}
	if !g.Stack.Contains(sun) || me.Library.Contains(sun) {
		t.Fatal("Sunimret is not on the stack")
	}
	after := effectstest.SearchPromptFor(g, me.ID)
	if after == nil {
		t.Fatal("the search ended with the cast; it goes on")
	}
	if err := g.ResolveSearchLibrary(after.ID, me.ID, after.SearchCards[:1]); err != nil {
		t.Fatalf("finishing the search: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(theirs) || g.Battlefield.Contains(mine) || !g.Exile.Contains(theirs) {
		t.Fatal("Sunimret did not exile all creatures")
	}
}

// Not the bottom card as the search began: not offered, and refused.
func TestSunimretAboveTheBottomIsNotCastable(t *testing.T) {
	g, me, sun, prompt := sunimretSearch(t, 1)
	var castable []uuid.UUID
	g.ReadSnapshot(func() { castable = g.SearchCastableLocked(me.ID) })
	if len(castable) != 0 {
		t.Fatalf("search_castable %v, want none", castable)
	}
	if err := g.CastWhileSearching(me.ID, prompt.ID, sun, game.CastSpellParams{}); err == nil {
		t.Fatal("Sunimret was cast from above the bottom")
	}
}

// From the hand, outside a search, the reverse miracle cost is not on
// offer: {B} does not cast it.
func TestSunimretFromHandCostsItsManaCost(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	sun := sunimretCard(me.ID)
	g.WithWriteLock(func() { me.Hand.PushTop(sun) })
	me.ManaPool = nil
	effectstest.B06AddMana(me, "B")
	if err := g.CastSpell(me.ID, sun.InstanceID, game.CastSpellParams{Strict: true, AlternativeCost: game.AltCostKeyReverseMiracle}); err == nil {
		t.Fatal("Sunimret was cast from the hand for its reverse miracle cost")
	}
}
