package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f066_test.go — Unknown Event, S82 gap7 batch f066 (#6479).

const (
	f066Imp         = "c518f551-112c-4504-a905-e6cb42423638"
	f066Cytoshaper  = "aff48a5e-a4ef-434b-90b9-c96a44a94b8d"
	f066Esthetician = "0b685bf3-bf9e-42aa-acde-8dd90421aaaa"
	f066Incubator   = "17f40bb7-e5f3-4fe2-a3a5-485b9938e65f"
	f066Ornithopter = "2950a304-0c2d-4dcd-b8c7-d77a00f9e091"
	f066Persecutor  = "125563c7-3e10-4786-94b5-9ceedddd3cbb"
	f066Potatoes    = "7fc7ceb0-5846-491b-8e6e-8f9f655250f1"
)

func f066Cast(t *testing.T, g *game.Game, p *game.Player, c game.Card, params game.CastSpellParams) uuid.UUID {
	t.Helper()
	c.InstanceID = uuid.New()
	c.Owner, c.Controller = p.ID, p.ID
	g.WithWriteLock(func() { p.Hand.PushTop(c) })
	if err := g.CastSpell(p.ID, c.InstanceID, params); err != nil {
		t.Fatalf("cast %s: %v", c.Name, err)
	}
	return c.InstanceID
}

func TestF066EveryBuiltCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f066Imp: "Phyrexian Chimney Imp", f066Cytoshaper: "Phyrexian Cytoshaper", f066Esthetician: "Phyrexian Esthetician",
		f066Incubator: "Phyrexian Incubator", f066Ornithopter: "Phyrexian Ornithopter", f066Persecutor: "Platinum Persecutor",
		f066Potatoes: "Potatoes",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered=%v name=%q completeness=%s caveats=%v", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestF066OrnithopterHasFlyingAndToxic(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	id := effectstest.B12Push(g, me.ID, "Phyrexian Ornithopter", "Artifact Creature — Thopter", f066Ornithopter, 0, 2)
	abs := effectstest.EffectiveAbilities(t, g, id)
	if !effectstest.HasKeyword(abs, "flying") || !effectstest.HasKeyword(abs, "toxic 1") {
		t.Errorf("abilities = %v, want flying and toxic 1", abs)
	}
}

func TestF066ChimneyImpMakesTheOpponentPutTwoCardsBack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	imp := effectstest.PushCatalogPermanent(g, me.ID, "Phyrexian Chimney Imp", "Creature — Phyrexian Imp", f066Imp, false)
	a := effectstest.HandCardForTest(opp, "Card A", "Sorcery", "")
	b := effectstest.HandCardForTest(opp, "Card B", "Sorcery", "")
	effectstest.HandCardForTest(opp, "Card C", "Sorcery", "")
	hand := effectstest.HandSize(opp)
	effectstest.AdvanceToMain(t, g)
	effectstest.KillCreature(t, g, me.ID, imp)
	effectstest.AnswerTriggerTargets2(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, opp.ID, a, b)
	order := effectstest.PutInLibraryChoiceFor(g, opp.ID)
	if order == nil {
		t.Fatal("no ordering prompt for the two cards")
	}
	if err := g.ResolvePutInLibrary(order.ID, opp.ID, nil, []uuid.UUID{a, b}); err != nil {
		t.Fatalf("ResolvePutInLibrary: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.HandSize(opp); got != hand-2 {
		t.Errorf("opponent's hand %d, want %d", got, hand-2)
	}
	onTop := map[uuid.UUID]bool{}
	for _, c := range opp.Library.Cards[len(opp.Library.Cards)-2:] {
		onTop[c.InstanceID] = true
	}
	if !onTop[a] || !onTop[b] {
		t.Error("the chosen cards are not the top two of the opponent's library")
	}
}

func TestF066PlatinumPersecutorGatesBothWaysAndWinsOnEmptyLibraries(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	star := effectstest.B12Push(g, me.ID, "Platinum Persecutor", "Artifact Creature — Angel Demon", f066Persecutor, 5, 5)
	opp.Life = -5
	g.RunStateChecksForTest()
	if opp.Eliminated {
		t.Fatal("a player at -5 life lost while Platinum Persecutor was out")
	}
	if g.Outcome != nil {
		t.Fatal("the game ended with Platinum Persecutor out and libraries full")
	}
	g.WithWriteLock(func() {
		for _, p := range g.Seats {
			p.Library.Cards = nil
		}
	})
	effectstest.B12ToMyNextUpkeep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(star) {
		t.Error("Platinum Persecutor was not sacrificed")
	}
	if g.Outcome == nil {
		t.Error("the game did not end: its controller should have won")
	}
}

func TestF066PlatinumPersecutorDoesNothingWhileALibraryHasCards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	star := effectstest.B12Push(g, me.ID, "Platinum Persecutor", "Artifact Creature — Angel Demon", f066Persecutor, 5, 5)
	g.WithWriteLock(func() {
		for i, p := range g.Seats {
			if i != 2 {
				p.Library.Cards = nil
			}
		}
	})
	effectstest.B12ToMyNextUpkeep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(star) || g.Outcome != nil {
		t.Error("the Persecutor acted although one library still had cards")
	}
}

func TestF066EstheticianPutsOilCountersEqualToItsPowerFromTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(game.Card{InstanceID: id, Name: "Phyrexian Esthetician", TypeLine: "Artifact Creature — Phyrexian Cleric", OracleID: f066Esthetician,
			Power: 4, Toughness: 3, Owner: me.ID, Controller: me.ID})
	})
	effectstest.B10AddMana(me, "R", "R", "R", "R")
	params := game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}
	if err := g.ActivateCatalogAbility(me.ID, id, 0, params); err != nil {
		t.Fatalf("Oil Scavenge: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.B12Counter(t, g, bear, "oil"); got != 4 {
		t.Errorf("oil counters = %d, want 4", got)
	}
	if me.Graveyard.Contains(id) {
		t.Error("the Esthetician stayed in the graveyard")
	}
}

func TestF066PotatoesModes(t *testing.T) {
	for mode, check := range map[int]func(t *testing.T, g *game.Game, me, opp *game.Player, handBefore int, lifeBefore int){
		1: func(t *testing.T, g *game.Game, me, _ *game.Player, _ int, _ int) {
			n := 0
			for _, c := range g.Battlefield.Cards {
				if c.Controller == me.ID && c.Name == "Food" {
					n++
				}
			}
			if n != 2 {
				t.Errorf("Foods after Mash = %d, want 2", n)
			}
		},
		2: func(t *testing.T, g *game.Game, me, _ *game.Player, hand, life int) {
			if me.Life != life+3 || me.Hand.Size() != hand+1 {
				t.Errorf("after Stew life=%d hand=%d, want %d and %d", me.Life, me.Hand.Size(), life+3, hand+1)
			}
		},
	} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		pot := effectstest.B12Push(g, me.ID, "Potatoes", "Artifact — Food", f066Potatoes, 0, 0)
		effectstest.B10AddMana(me, "R", "R")
		hand, life := me.Hand.Size(), me.Life
		if err := g.ActivateCatalogAbility(me.ID, pot, 0, game.ActivateAbilityParams{Strict: true, Modes: []int{mode}}); err != nil {
			t.Fatalf("mode %d: %v", mode, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(pot) {
			t.Errorf("mode %d: Potatoes was not sacrificed", mode)
		}
		check(t, g, me, opp, hand, life)
	}
}

func TestF066PotatoesBoilDealsOneDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	pot := effectstest.B12Push(g, me.ID, "Potatoes", "Artifact — Food", f066Potatoes, 0, 0)
	victim := effectstest.B12Creature(g, opp.ID, "Rat", "Creature — Rat", 1, 1)
	effectstest.B10AddMana(me, "R", "R")
	if err := g.ActivateCatalogAbility(me.ID, pot, 0, game.ActivateAbilityParams{Strict: true, Modes: []int{0},
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: victim}}}); err != nil {
		t.Fatalf("Boil: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(victim) {
		t.Error("Boil did not kill the 1/1")
	}
}

func f066Incubators(g *game.Game, p uuid.UUID) (ids []uuid.UUID) {
	for _, c := range g.Battlefield.Cards {
		if c.Controller == p && c.Name == "Incubator" {
			ids = append(ids, c.InstanceID)
		}
	}
	return ids
}

func TestF066CytoshaperIncubatesAndGivesArtifactEvolve(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Phyrexian Cytoshaper", "Creature — Phyrexian Mutant Snake", f066Cytoshaper, 3, 3)
	var inc, theirs uuid.UUID
	g.WithWriteLock(func() {
		_ = g.CreateTokenForEffect(me.ID, effects.IncubatorToken(), 1)
		_ = g.CreateTokenForEffect(opp.ID, effects.IncubatorToken(), 1)
	})
	inc, theirs = f066Incubators(g, me.ID)[0], f066Incubators(g, opp.ID)[0]
	// A 1/1 does not exceed zero counters' worth? It does: 1 > 0.
	f066Enter(g, me.ID, "Small", 1, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.B12Counter(t, g, inc, game.CounterPlusOne); got != 1 {
		t.Fatalf("my Incubator has %d counters after a 1/1 entered, want 1", got)
	}
	if got := effectstest.B12Counter(t, g, theirs, game.CounterPlusOne); got != 0 {
		t.Errorf("an opponent's Incubator evolved: %d counters", got)
	}
	// A 1/1 no longer exceeds one counter; a 2/1 does.
	f066Enter(g, me.ID, "Small Again", 1, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.B12Counter(t, g, inc, game.CounterPlusOne); got != 1 {
		t.Errorf("a 1/1 evolved an Incubator with one counter: %d", got)
	}
	f066Enter(g, me.ID, "Bigger", 2, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.B12Counter(t, g, inc, game.CounterPlusOne); got != 2 {
		t.Errorf("a 2/1 did not evolve the Incubator: %d", got)
	}
}

func TestF066CytoshaperEntersWithIncubate(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B10AddMana(me, "G", "G", "G")
	f066Cast(t, g, me, game.Card{Name: "Phyrexian Cytoshaper", TypeLine: "Creature — Phyrexian Mutant Snake", ManaCost: "{2}{G}", OracleID: f066Cytoshaper, Power: 3, Toughness: 3},
		game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	ids := f066Incubators(g, me.ID)
	if len(ids) != 1 {
		t.Fatalf("Incubators = %d, want 1", len(ids))
	}
	if got := effectstest.B12Counter(t, g, ids[0], game.CounterPlusOne); got != 1 {
		t.Errorf("the Incubator has %d counters, want 1", got)
	}
}

func TestF066PhyrexianIncubatorExilesPhyrexiansAndIncubatesTwiceEach(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	inc := effectstest.B12Push(g, me.ID, "Phyrexian Incubator", "Artifact", f066Incubator, 0, 0)
	g.WithWriteLock(func() {
		me.Library.Cards = nil
		for _, c := range []game.Card{
			{Name: "Phyrexian One", TypeLine: "Creature — Phyrexian Horror"},
			{Name: "Phyrexian Two", TypeLine: "Artifact Creature — Phyrexian Thopter"},
			{Name: "Front // Back", TypeLine: "Creature — Human // Creature — Phyrexian Horror", Faces: []game.Face{
				{Name: "Front", TypeLine: "Creature — Human"}, {Name: "Back", TypeLine: "Creature — Phyrexian Horror"}}},
			{Name: "Human", TypeLine: "Creature — Human"},
		} {
			c.InstanceID, c.Owner, c.Controller = uuid.New(), me.ID, me.ID
			me.Library.PushTop(c)
		}
	})
	effectstest.B10AddMana(me, "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, inc, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.SearchChoiceFor(g, me.ID); c == nil {
		t.Fatal("no search prompt")
	} else if effectstest.SearchOptionNamed(g, c, "Human") != uuid.Nil {
		t.Error("the search offered a card that is not Phyrexian")
	}
	effectstest.AnswerSearchNamed(t, g, me.ID, "Phyrexian One", "Phyrexian Two", "Front // Back")
	effectstest.PassPriorityAroundTable(t, g)
	ids := f066Incubators(g, me.ID)
	if len(ids) != 3 {
		t.Fatalf("Incubators = %d, want 3 (two Phyrexian cards and one with a Phyrexian back face)", len(ids))
	}
	for _, id := range ids {
		if got := effectstest.B12Counter(t, g, id, game.CounterPlusOne); got != 2 {
			t.Errorf("an Incubator has %d counters, want 2", got)
		}
	}
	if g.Battlefield.Contains(inc) {
		t.Error("Phyrexian Incubator was not sacrificed")
	}
}

// f066Enter makes a creature token enter under the player's control, firing the
// enters event the way a real entry does.
func f066Enter(g *game.Game, p uuid.UUID, name string, power, toughness int) {
	g.WithWriteLock(func() {
		_ = g.CreateTokenForEffect(p, game.Card{Name: name, TypeLine: "Token Creature — Bear", Power: power, Toughness: toughness}, 1)
	})
}
