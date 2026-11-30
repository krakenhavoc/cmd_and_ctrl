package testsbr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Caller of the Hunt (#5458, seam cast-time-type-choice).

const callerOfTheHuntOracle = "2ad60059-7a29-40a8-b595-3932f1222d33"

func TestCallerOfTheHuntIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(callerOfTheHuntOracle)
	if !ok || spec.Name != "Caller of the Hunt" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Caller of the Hunt: %q %v", spec.Name, ok)
	}
}

// callerSetup pushes two Elves (one an opponent's) and a Human of mine, and
// puts Caller in hand with {2}{G} floating; returns Caller's id.
func callerSetup(t *testing.T, g *game.Game, me *game.Player) uuid.UUID {
	t.Helper()
	opp := g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Creature(g, me.ID, "Elf A", "Creature — Elf Warrior", 1, 1)
	effectstest.B12Creature(g, opp.ID, "Elf B", "Creature — Elf", 1, 1)
	effectstest.B12Creature(g, me.ID, "Villager", "Creature — Human", 1, 1)
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Caller of the Hunt", TypeLine: "Creature — Human",
			ManaCost: "{2}{G}", OracleID: callerOfTheHuntOracle, Owner: me.ID, Controller: me.ID})
	})
	effectstest.FloatForTest(g, me, "CCG")
	return id
}

// TestCallerOfTheHuntIsTheNumberOfCreaturesOfTheTypeChosenAsItWasCast —
// CR 601.2b: the type is chosen as it is cast, and the permanent keeps it
// (CR 400.7d); its size is a CDA (CR 604.3) counting every controller's
// creatures of that type.
func TestCallerOfTheHuntIsTheNumberOfCreaturesOfTheTypeChosenAsItWasCast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := callerSetup(t, g, me)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, ChosenCreatureType: "elf"}); err != nil {
		t.Fatalf("cast naming Elf: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, id)
	if !ok {
		t.Fatal("Caller is not on the battlefield")
	}
	if c.NamedTribe != "Elf" {
		t.Errorf("the permanent's chosen type is %q, want Elf", c.NamedTribe)
	}
	if p, tough := effectstest.PtOf(t, g, id); p != 2 || tough != 2 {
		t.Errorf("Caller is %d/%d, want 2/2 (two Elves)", p, tough)
	}
	// Another Elf arrives: the CDA counts it.
	effectstest.B12Creature(g, g.Seats[2].ID, "Elf C", "Creature — Elf Druid", 1, 1)
	if p, _ := effectstest.PtOf(t, g, id); p != 3 {
		t.Errorf("Caller is %d power with three Elves, want 3", p)
	}
}

// TestCallerOfTheHuntNamingItsOwnTypeCountsItself — a Human Caller naming
// Human counts itself and the Villager.
func TestCallerOfTheHuntNamingItsOwnTypeCountsItself(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := callerSetup(t, g, me)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, ChosenCreatureType: "Human"}); err != nil {
		t.Fatalf("cast naming Human: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, id); p != 2 || tough != 2 {
		t.Errorf("Caller is %d/%d, want 2/2 (itself and the Villager)", p, tough)
	}
}

// TestCallerOfTheHuntCantBeCastWithoutAType — the additional cost is not
// optional, and the type must be a creature type (CR 205.3m).
func TestCallerOfTheHuntCantBeCastWithoutAType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := callerSetup(t, g, me)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("cast with no creature type chosen")
	}
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, ChosenCreatureType: "Forest"}); err == nil {
		t.Fatal("cast naming a land type")
	}
	if !effectstest.InHandOf(me, id) {
		t.Error("a refused cast moved the card")
	}
}

// TestCallerOfTheHuntPutOntoTheBattlefieldHasNoChosenType — not cast, no
// type: a 0/0 that dies (CR 704.5f). And a bounced Caller forgets its type
// (CR 400.7).
func TestCallerOfTheHuntPutOntoTheBattlefieldHasNoChosenType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := callerSetup(t, g, me)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, ChosenCreatureType: "Elf"}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if _, err := game.MoveCard(g.Battlefield, me.Hand, id); err != nil {
		t.Fatalf("bounce: %v", err)
	}
	for _, c := range me.Hand.Cards {
		if c.InstanceID == id && c.NamedTribe != "" {
			t.Fatalf("the card in hand kept the chosen type %q", c.NamedTribe)
		}
	}
	g.WithWriteLock(func() {
		if _, err := g.PutFromHandOntoBattlefieldForEffect(id, game.HandEntryOptions{}); err != nil {
			t.Fatalf("put: %v", err)
		}
	})
	g.RunStateChecksForTest()
	if _, ok := effectstest.BattlefieldCard(g, id); ok {
		t.Error("a Caller with no chosen type survived as a 0/0")
	}
}
