package testsg

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const hishOracle = "0f15dd1b-3d32-4d58-ba46-957f108ae677"

func TestHishOfTheSnakeCultIsRegisteredAndWhole(t *testing.T) {
	spec, ok := effects.Lookup(hishOracle)
	if !ok {
		t.Fatal("Hish of the Snake Cult is not registered")
	}
	if spec.Name != "Hish of the Snake Cult" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

func hishTable(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Hish of the Snake Cult", "Legendary Creature — Snake", hishOracle, 2, 5)
	return g, me, opp
}

func hishHasType(t *testing.T, g *game.Game, id uuid.UUID, sub string) bool {
	t.Helper()
	for _, s := range effectstest.EffectiveOf(t, g, id).Subtypes {
		if s == sub {
			return true
		}
	}
	return false
}

// Your Nagas and Serpents become Snakes and so get the Snake grants;
// an opponent's Serpent does not.
func TestHishMakesYourNagasAndSerpentsSnakesWithDeathtouch(t *testing.T) {
	g, me, opp := hishTable(t)
	serpent := effectstest.B12Creature(g, me.ID, "Sea Serpent", "Creature — Serpent", 5, 5)
	naga := effectstest.B12Creature(g, me.ID, "Naga Oracle", "Creature — Naga Cleric", 1, 3)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Serpent", "Creature — Serpent", 5, 5)
	for _, id := range []uuid.UUID{serpent, naga} {
		if !hishHasType(t, g, id, "Snake") {
			t.Errorf("%v is not a Snake", effectstest.EffectiveOf(t, g, id).Subtypes)
		}
		if !effectstest.EffectiveAbilitiesContain(t, g, id, "deathtouch") {
			t.Errorf("a Snake you control has no deathtouch")
		}
	}
	if hishHasType(t, g, bear, "Snake") || effectstest.EffectiveAbilitiesContain(t, g, bear, "deathtouch") {
		t.Error("a Bear became a Snake or got deathtouch")
	}
	if hishHasType(t, g, theirs, "Snake") || effectstest.EffectiveAbilitiesContain(t, g, theirs, "deathtouch") {
		t.Error("an opponent's Serpent became your Snake")
	}
}

// Daunt: a creature with power 2 or less can't block a Snake you
// control; one with power 3 can.
func TestHishSnakesHaveDaunt(t *testing.T) {
	g, me, opp := hishTable(t)
	snake := effectstest.B12Creature(g, me.ID, "Snake", "Creature — Snake", 1, 1)
	small := effectstest.B12Creature(g, opp.ID, "Small", "Creature — Bear", 2, 2)
	big := effectstest.B12Creature(g, opp.ID, "Big", "Creature — Bear", 3, 3)
	effectstest.Pr7bAttack(t, g, opp.ID, snake)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	err := g.DeclareBlocker(small, snake)
	var br *game.BlockRefusedError
	if !errors.As(err, &br) || br.Reason != game.BlockReasonCantBeBlockedBy {
		t.Fatalf("a power-2 creature blocking a Snake: err = %v, want a can't-be-blocked-by refusal", err)
	}
	if err := g.DeclareBlocker(big, snake); err != nil {
		t.Fatalf("a power-3 creature can block a Snake: %v", err)
	}
}

// A Snake that loses all its abilities loses the granted daunt too.
func TestHishDauntEndsWhenTheSnakeLosesItsAbilities(t *testing.T) {
	g, me, opp := hishTable(t)
	snake := effectstest.B12Creature(g, me.ID, "Snake", "Creature — Snake", 1, 1)
	small := effectstest.B12Creature(g, opp.ID, "Small", "Creature — Bear", 2, 2)
	effectstest.Gl6LoseAllAbilities(g, snake)
	effectstest.Pr7bAttack(t, g, opp.ID, snake)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(small, snake); err != nil {
		t.Fatalf("a Snake with no abilities has no daunt: %v", err)
	}
}

// Poisonous 2: a Snake that deals combat damage to a player gives them
// two poison counters, once per Snake.
func TestHishSnakesHavePoisonousTwo(t *testing.T) {
	g, me, opp := hishTable(t)
	serpent := effectstest.B12Creature(g, me.ID, "Serpent", "Creature — Serpent", 3, 3)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.Pr7bAttack(t, g, opp.ID, serpent, bear)
	effectstest.Pr7bDamageStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.PlayerCounterFor(g, opp.ID, game.CounterPoison); n != 2 {
		t.Errorf("the defender has %d poison counters, want 2 (the Serpent is a Snake; the Bear is not)", n)
	}
}
