package testsav

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const boltfireOracle = "c17c0a21-ee10-4303-9c7f-24ba3e832a32"

// boltfireExiled puts Boltfire into exile, owned by `owner`, and moves the
// table to the first seat's main phase.
func boltfireExiled(t *testing.T, g *game.Game, owner uuid.UUID) uuid.UUID {
	t.Helper()
	effectstest.AdvanceToMain(t, g)
	id := uuid.New()
	g.Exile.PushTop(game.Card{InstanceID: id, Name: "Boltfire", TypeLine: "Sorcery", ManaCost: "{R}", OracleID: boltfireOracle, Owner: owner, Controller: owner})
	return id
}

func TestBoltfireFlashforwardCastsFromExileThenGoesToTheBottom(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Library Card", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	bolt := boltfireExiled(t, g, me.ID)
	life := opp.Life
	effectstest.B06AddMana(me, "R", "R", "R", "R", "R")
	if err := g.CastSpell(me.ID, bolt, game.CastSpellParams{
		Strict: true, FromZone: "exile", AlternativeCost: "flashforward",
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
	}); err != nil {
		t.Fatalf("flashforward cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-2 {
		t.Errorf("opponent life %d, want %d", opp.Life, life-2)
	}
	if me.Graveyard.Contains(bolt) || g.Exile.Contains(bolt) {
		t.Fatal("Boltfire did not leave the stack for the library")
	}
	cards := me.Library.Cards
	if len(cards) == 0 || cards[0].InstanceID != bolt {
		t.Errorf("Boltfire is not on the bottom of its owner's library")
	}
}

func TestBoltfireFromExileNeedsTheFlashforwardCost(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bolt := boltfireExiled(t, g, me.ID)
	effectstest.B06AddMana(me, "R")
	if err := g.CastSpell(me.ID, bolt, game.CastSpellParams{
		Strict: true, FromZone: "exile",
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
	}); err == nil {
		t.Error("cast from exile for its mana cost")
	}
	if err := g.CastSpell(me.ID, bolt, game.CastSpellParams{
		Strict: true, FromZone: "exile", AlternativeCost: "flashforward",
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
	}); err == nil {
		t.Error("flashforward paid with one red mana")
	}
}

func TestBoltfireFlashforwardIsOnlyItsOwners(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bolt := boltfireExiled(t, g, opp.ID)
	effectstest.B06AddMana(me, "R", "R", "R", "R", "R")
	if err := g.CastSpell(me.ID, bolt, game.CastSpellParams{
		Strict: true, FromZone: "exile", AlternativeCost: "flashforward",
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
	}); err == nil {
		t.Error("cast an opponent's Boltfire from exile")
	}
}

func TestBoltfireFromHandGoesToTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	life := opp.Life
	effectstest.B06AddMana(me, "R")
	bolt := effectstest.CastCatalogSpell(t, g, "Boltfire", "Sorcery", boltfireOracle, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-2 || !me.Graveyard.Contains(bolt) {
		t.Errorf("hand cast: opponent life %d (want %d), in graveyard %v", opp.Life, life-2, me.Graveyard.Contains(bolt))
	}
}
