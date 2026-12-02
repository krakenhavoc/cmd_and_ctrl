package testscr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const declarationOfNaughtOracle = "55c71732-6ba1-401d-8759-4d64dae22133"

func TestDeclarationOfNaughtIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(declarationOfNaughtOracle)
	if !ok || spec.Name != "Declaration of Naught" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Declaration of Naught: ok %v, spec %+v", ok, spec)
	}
}

// naughtTable casts Declaration of Naught for seat 0 and names `name` as it
// enters (no name when name is ""), then has seat 1 cast a creature spell,
// "Shock Trooper", and an instant, "Opt". It returns the game, the enchantment
// and the two spells.
func naughtTable(t *testing.T, name string) (g *game.Game, decl, shock, opt uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ToMainForCost(t, g)
	decl = effectstest.HandCardFull(me, "Declaration of Naught", "Enchantment", "{U}{U}", declarationOfNaughtOracle, []string{"U"})
	me.ManaPool.AddMana(game.ManaToken{Color: "U"})
	me.ManaPool.AddMana(game.ManaToken{Color: "U"})
	if err := g.CastSpell(me.ID, decl, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast Declaration of Naught: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	var prompt *game.PendingChoice
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceCardName && c.Chooser == me.ID {
			prompt = c
		}
	}
	if prompt == nil {
		t.Fatal("no card-name prompt as Declaration of Naught entered")
	}
	if name != "" {
		if err := g.ResolveCardNameChoice(prompt.ID, me.ID, name); err != nil {
			t.Fatalf("ResolveCardNameChoice: %v", err)
		}
	}
	shock = effectstest.HandCardFull(opp, "Shock Trooper", "Creature — Human Soldier", "", "", []string{"R"})
	opt = effectstest.HandCardFull(opp, "Opt", "Instant", "", "", []string{"U"})
	g.WithWriteLock(func() { g.Turn.ActiveSeat = 1 })
	for _, id := range []uuid.UUID{shock, opt} {
		if err := g.CastSpell(opp.ID, id, game.CastSpellParams{}); err != nil {
			t.Fatalf("cast: %v", err)
		}
	}
	return g, decl, shock, opt
}

func naughtActivate(g *game.Game, me, decl, target uuid.UUID) error {
	p := g.PlayerByIDForEffect(me)
	p.ManaPool.AddMana(game.ManaToken{Color: "U"})
	return g.ActivateCatalogAbility(me, decl, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: target}}})
}

func TestDeclarationOfNaughtCountersOnlyTheChosenName(t *testing.T) {
	g, decl, shock, opt := naughtTable(t, "Shock Trooper")
	me := g.Seats[0].ID
	if err := naughtActivate(g, me, decl, opt); err == nil {
		t.Fatal("targeted a spell without the chosen name")
	}
	if err := naughtActivate(g, me, decl, shock); err != nil {
		t.Fatalf("activate against the named spell: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Stack.Contains(shock) || g.Battlefield.Contains(shock) {
		t.Error("the named spell was not countered")
	}
}

func TestDeclarationOfNaughtWithNoNameTargetsNothing(t *testing.T) {
	g, decl, shock, _ := naughtTable(t, "")
	if err := naughtActivate(g, g.Seats[0].ID, decl, shock); err == nil {
		t.Error("targeted a spell before any name was chosen")
	}
}

// CR 608.2h: the name is read off the enchantment as it last existed when
// the ability resolves after it has left the battlefield.
func TestDeclarationOfNaughtRemembersTheNameAfterItLeaves(t *testing.T) {
	g, decl, shock, _ := naughtTable(t, "Shock Trooper")
	me := g.Seats[0].ID
	if err := naughtActivate(g, me, decl, shock); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me}, decl); err != nil {
		t.Fatalf("move Declaration of Naught away: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Stack.Contains(shock) || g.Battlefield.Contains(shock) {
		t.Error("the named spell was not countered after the enchantment left")
	}
}
