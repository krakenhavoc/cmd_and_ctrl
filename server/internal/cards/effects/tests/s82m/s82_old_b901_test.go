package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b901_test.go — Limited Edition Alpha, creatures with keywords,
// batch 901 (#5642, S82 OLD). Every test plays the real catalog entry.

const (
	o901Phantasmal = "06a158c6-7e36-49f8-a8e0-a7b7df5fd7ed"
	o901WallOfIce  = "1945e165-7636-4727-89ba-3811251ef175"
	o901Dryads     = "998484cc-fefc-4da5-9987-5d6e89599c34"
	o901WallOfWood = "aa5e6894-8c97-46f8-a0fd-07c6db51e9a7"
	o901Cockatrice = "af354337-424c-4c7e-8ca5-6149261368d2"
	o901Shadow     = "c358b9e2-524c-434b-b3fa-74d2aa6d1df7"
)

func TestS82OldB901RegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{
		o901Phantasmal: "Phantasmal Forces", o901WallOfIce: "Wall of Ice", o901Dryads: "Shanodin Dryads",
		o901WallOfWood: "Wall of Wood", o901Cockatrice: "Cockatrice", o901Shadow: "Nether Shadow",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestS82OldB901PrintedKeywords(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine, oracle string
		keywords               []string
	}{
		{"Phantasmal Forces", "Creature — Illusion", o901Phantasmal, []string{"flying"}},
		{"Wall of Ice", "Creature — Wall", o901WallOfIce, []string{"defender"}},
		{"Wall of Wood", "Creature — Wall", o901WallOfWood, []string{"defender"}},
		{"Shanodin Dryads", "Creature — Nymph Dryad", o901Dryads, []string{"forestwalk"}},
		{"Cockatrice", "Creature — Cockatrice", o901Cockatrice, []string{"flying"}},
		{"Nether Shadow", "Creature — Spirit", o901Shadow, []string{"haste"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			id := effectstest.B12Push(g, g.Seats[0].ID, tc.name, tc.typeLine, tc.oracle, 1, 1)
			for _, kw := range tc.keywords {
				if !effectstest.HasKeywordOnBattlefield(t, g, id, kw) {
					t.Errorf("%s lacks %s", tc.name, kw)
				}
			}
		})
	}
}

func TestS82OldB901DefenderWallsCantAttack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	wall := effectstest.B12Push(g, me.ID, "Wall of Wood", "Creature — Wall", o901WallOfWood, 0, 3)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(wall, g.Seats[1].ID); err == nil {
		t.Error("a defender attacked")
	}
}

func TestS82OldB901PhantasmalForcesIsSacrificedUnlessYouPayU(t *testing.T) {
	for _, pay := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		pf := effectstest.B12Push(g, me.ID, "Phantasmal Forces", "Creature — Illusion", o901Phantasmal, 4, 1)
		effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
		effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
		if pay {
			effectstest.B06AddMana(me, "U")
		}
		effectstest.PassPriorityAroundTable(t, g)
		if !effectstest.HasPayUnlessFor(g, me.ID) {
			t.Fatal("no pay prompt for the upkeep trigger")
		}
		effectstest.AnswerPayUnless(t, g, me.ID, pay)
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(pf) != pay {
			t.Errorf("pay=%v: on the battlefield = %v", pay, g.Battlefield.Contains(pf))
		}
	}
}

func s82OldB901Reach(g *game.Game, owner uuid.UUID, name, typeLine string) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: typeLine, Keywords: []string{"reach"},
		Power: 1, Toughness: 9, Owner: owner, Controller: owner,
	})
}

func s82OldB901Fight(t *testing.T, g *game.Game, opp *game.Player, attacker, blocker uuid.UUID) {
	t.Helper()
	effectstest.Pr7bAttack(t, g, opp.ID, attacker)
	effectstest.Pr7bBlock(t, g, map[uuid.UUID]uuid.UUID{blocker: attacker})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.Pr7bDamageStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
}

func TestS82OldB901CockatriceDestroysANonWallAtEndOfCombatOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	c := effectstest.B12Push(g, me.ID, "Cockatrice", "Creature — Cockatrice", o901Cockatrice, 2, 4)
	bear := s82OldB901Reach(g, opp.ID, "Bear", "Creature — Bear")
	s82OldB901Fight(t, g, opp, c, bear)
	if g.Battlefield.Contains(bear) {
		t.Error("the non-Wall blocker survived the end of combat")
	}

	g = effectstest.NewCatalogGame(t)
	me, opp = g.Seats[0], g.Seats[1]
	c = effectstest.B12Push(g, me.ID, "Cockatrice", "Creature — Cockatrice", o901Cockatrice, 2, 4)
	wall := s82OldB901Reach(g, opp.ID, "Wall", "Creature — Wall")
	s82OldB901Fight(t, g, opp, c, wall)
	if !g.Battlefield.Contains(wall) {
		t.Error("a Wall was destroyed")
	}

	g = effectstest.NewCatalogGame(t)
	me, opp = g.Seats[0], g.Seats[1]
	att := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 1, 9)
	c = effectstest.B12Push(g, opp.ID, "Cockatrice", "Creature — Cockatrice", o901Cockatrice, 2, 4)
	s82OldB901Fight(t, g, opp, att, c)
	if g.Battlefield.Contains(att) {
		t.Error("the creature the Cockatrice blocked survived the end of combat")
	}
}

func TestS82OldB901NetherShadowReturnsOnUpkeepWithThreeCreatureCardsAbove(t *testing.T) {
	for _, yes := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		id := effectstest.PushCatalogGraveyardCard(me, "Nether Shadow", "Creature — Spirit", o901Shadow, 1, 1)
		effectstest.PushCatalogGraveyardCard(me, "Dead A", "Creature — Bear", "", 2, 2)
		me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Dead Spell", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
		effectstest.PushCatalogGraveyardCard(me, "Dead B", "Creature — Bear", "", 2, 2)
		effectstest.PushCatalogGraveyardCard(me, "Dead C", "Creature — Bear", "", 2, 2)
		effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
		effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerConfirmFor(t, g, me, yes)
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(id) != yes {
			t.Errorf("yes=%v: Shadow on the battlefield = %v", yes, g.Battlefield.Contains(id))
		}
	}
}

func TestS82OldB901NetherShadowStaysWithTwoCreatureCardsAbove(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := effectstest.PushCatalogGraveyardCard(me, "Nether Shadow", "Creature — Spirit", o901Shadow, 1, 1)
	effectstest.PushCatalogGraveyardCard(me, "Dead A", "Creature — Bear", "", 2, 2)
	me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Dead Spell", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	effectstest.PushCatalogGraveyardCard(me, "Dead B", "Creature — Bear", "", 2, 2)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(id) || !me.Graveyard.Contains(id) {
		t.Error("the Shadow returned with only two creature cards above it")
	}
}
