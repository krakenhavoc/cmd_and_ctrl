package testsp

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// panglacial_shinobi_test.go — S10-17 (#6479): library ninjutsu, an
// ability activated from the library only while its owner searches it.

const (
	panglacialShinobiOracleForTest = "0b60ea9f-a9d5-45cd-ac10-dfc443944ffe"
	shinobiMistyRainforestOracle   = "09dd85aa-47bc-4713-a9b9-8b52ff2285ed"
)

type shinobiTable struct {
	g        *game.Game
	me, opp  *game.Player
	shinobi  uuid.UUID
	attacker uuid.UUID
	fetch    uuid.UUID
	island   uuid.UUID
}

// shinobiSetup: the Shinobi and an Island in the active player's library,
// a 2/2 attacking the next seat unblocked, a Misty Rainforest to search
// with, and {1}{U} floating.
func shinobiSetup(t *testing.T) *shinobiTable {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	s := &shinobiTable{g: g, me: g.Seats[0], opp: g.Seats[1]}
	s.shinobi, s.island = uuid.New(), uuid.New()
	s.me.Library.PushTop(game.Card{InstanceID: s.island, Name: "Island", TypeLine: "Basic Land — Island", Owner: s.me.ID, Controller: s.me.ID})
	s.me.Library.PushTop(game.Card{InstanceID: s.shinobi, Name: "Panglacial Shinobi", TypeLine: "Creature — Wurm Ninja", ManaCost: "{2}{U}",
		OracleID: panglacialShinobiOracleForTest, Power: 1, Toughness: 3, Owner: s.me.ID, Controller: s.me.ID})
	s.attacker = effectstest.B12Creature(g, s.me.ID, "Sneaky Rat", "Creature — Rat", 2, 2)
	s.fetch = effectstest.B12Permanent(g, s.me.ID, "Misty Rainforest", "Land")
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == s.fetch {
				g.Battlefield.Cards[i].OracleID = shinobiMistyRainforestOracle
			}
		}
	})
	effectstest.DeclareAttack(t, g, s.opp.ID, s.attacker)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.FinishBlocks(s.opp.ID); err != nil {
		t.Fatalf("FinishBlocks: %v", err)
	}
	effectstest.AddPool(t, g, s.me.ID, "{C}{U}")
	return s
}

// search cracks the fetchland and lets it resolve into its search prompt.
func (s *shinobiTable) search(t *testing.T) *game.PendingChoice {
	t.Helper()
	if err := s.g.ActivateCatalogAbility(s.me.ID, s.fetch, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("crack the fetchland: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, s.g)
	prompt := effectstest.SearchPromptFor(s.g, s.me.ID)
	if prompt == nil {
		t.Fatal("the fetchland opened no search")
	}
	return prompt
}

// Outside a search the ability can't be activated, even with an unblocked
// attacker and the mana.
func TestPanglacialShinobiOnlyWhileSearching(t *testing.T) {
	s := shinobiSetup(t)
	err := s.g.ActivateCatalogAbility(s.me.ID, s.shinobi, 0, game.ActivateAbilityParams{ReturnIDs: []uuid.UUID{s.attacker}})
	if !errors.Is(err, game.ErrNotSearchingLibrary) {
		t.Fatalf("library ninjutsu with no search open: %v, want ErrNotSearchingLibrary", err)
	}
	if !s.g.Battlefield.Contains(s.attacker) || !s.me.Library.Contains(s.shinobi) {
		t.Fatal("the refused activation moved something")
	}
}

// While searching: the attacker is shuffled into its owner's library, the
// search goes on, and the Shinobi enters tapped and attacking what the
// attacker attacked; its combat damage draws a card.
func TestPanglacialShinobiLibraryNinjutsuWhileSearching(t *testing.T) {
	s := shinobiSetup(t)
	g := s.g
	prompt := s.search(t)
	acts := effectstest.SearchActivatableFor(g, s.me.ID)
	if len(acts) != 1 || acts[0].CardID != s.shinobi {
		t.Fatalf("search activations %+v, want the Shinobi's", acts)
	}
	if err := g.ActivateWhileSearching(s.me.ID, prompt.ID, s.shinobi, acts[0].Index, game.ActivateAbilityParams{ReturnIDs: []uuid.UUID{s.attacker}}); err != nil {
		t.Fatalf("library ninjutsu mid-search: %v", err)
	}
	if g.Battlefield.Contains(s.attacker) || !s.me.Library.Contains(s.attacker) {
		t.Fatal("the attacker was not shuffled into its owner's library")
	}
	after := effectstest.SearchPromptFor(g, s.me.ID)
	if after == nil {
		t.Fatal("the search ended with the activation; it goes on")
	}
	for _, id := range after.SearchCards {
		if id == s.attacker {
			t.Fatal("a Rat joined a search for a Forest or Island card")
		}
	}
	if err := g.ResolveSearchLibrary(after.ID, s.me.ID, []uuid.UUID{s.island}); err != nil {
		t.Fatalf("finishing the search: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	sh := effectstest.FindBattlefieldCardForTest(g, s.shinobi)
	if sh == nil {
		t.Fatal("the Shinobi is not on the battlefield")
	}
	if !sh.Tapped || sh.AttackingTarget != s.opp.ID {
		t.Fatalf("the Shinobi is tapped=%v attacking %v, want tapped and attacking %s", sh.Tapped, sh.AttackingTarget, s.opp.Name)
	}
	hand := s.me.Hand.Size()
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	if s.me.Hand.Size() != hand+1 {
		t.Errorf("hand %d, want %d: the Shinobi's combat damage draws a card", s.me.Hand.Size(), hand+1)
	}
}

// A card shuffled into the library being searched is found by it when the
// search's criteria admit it: here the attacker is an Island creature.
func TestPanglacialShinobiShuffledCardJoinsTheSearch(t *testing.T) {
	s := shinobiSetup(t)
	g := s.g
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == s.attacker {
				g.Battlefield.Cards[i].TypeLine = "Land Creature — Island Rat"
			}
		}
	})
	prompt := s.search(t)
	acts := effectstest.SearchActivatableFor(g, s.me.ID)
	if len(acts) != 1 {
		t.Fatalf("search activations %+v", acts)
	}
	if err := g.ActivateWhileSearching(s.me.ID, prompt.ID, s.shinobi, acts[0].Index, game.ActivateAbilityParams{ReturnIDs: []uuid.UUID{s.attacker}}); err != nil {
		t.Fatalf("library ninjutsu mid-search: %v", err)
	}
	after := effectstest.SearchPromptFor(g, s.me.ID)
	found := false
	for _, id := range after.SearchCards {
		found = found || id == s.attacker
	}
	if !found {
		t.Fatal("the Island Rat shuffled into the library is not among the search's candidates")
	}
}
