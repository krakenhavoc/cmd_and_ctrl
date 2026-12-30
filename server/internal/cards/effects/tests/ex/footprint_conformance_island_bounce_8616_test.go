package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_conformance_island_bounce_8616_test.go — a conformance case for
// the step #8616 adds (TestFootprintStepsDoOnlyWhatTheyDeclare runs them):
// Scourge of Fleets' bounce, with two Islands, an opponent's 1/1, 2/2 and
// 5/5, a token and a creature of the controller's own.

func init() {
	bounceBoard := func(g *game.Game, me *game.Player) {
		opp := g.Seats[1]
		for range 2 {
			effectstest.PushCatalogPermanent(g, me.ID, "Island", "Basic Land — Island", effectstest.OracleByName("Island"), false)
		}
		effectstest.PushCatalogPermanent(g, me.ID, "Conformance Forest", "Basic Land — Forest", "", false)
		effectstest.PushVanillaCreature(g, opp.ID, "Conformance Squirrel", 1, 1)
		effectstest.PushVanillaCreature(g, opp.ID, "Conformance Bear", 2, 2)
		effectstest.PushVanillaCreature(g, opp.ID, "Conformance Giant", 5, 5)
		effectstest.PushVanillaCreature(g, me.ID, "Conformance Elk", 1, 1)
		effectstest.PushToken(g, opp.ID, game.Card{Name: "Conformance Saproling", TypeLine: "Token Creature — Saproling", Power: 1, Toughness: 1})
	}
	for name, c := range map[string]conformanceCase{
		"BounceOpponentsCreaturesByIslands": {step: effects.BounceOpponentsCreaturesByIslands{}, board: bounceBoard},
	} {
		if _, taken := footprintConformanceCases[name]; taken {
			panic("two conformance cases named " + name)
		}
		footprintConformanceCases[name] = c
	}
}

// The boards on which the step isn't what its declaration says, so the
// check refuses it and the batch asks.
func TestIslandBounceRefusesWhatItDoesntDescribe(t *testing.T) {
	opp := func(change func(c *game.Card)) func(*game.Game, *game.Player) {
		return func(g *game.Game, me *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Island", "Basic Land — Island", effectstest.OracleByName("Island"), false)
			c := game.Card{InstanceID: uuid.New(), Name: "Conformance Bear", TypeLine: "Creature — Bear", Power: 1, Toughness: 1, Owner: g.Seats[1].ID, Controller: g.Seats[1].ID}
			change(&c)
			g.Battlefield.Cards = append(g.Battlefield.Cards, c)
		}
	}
	for name, c := range map[string]struct {
		board   func(g *game.Game, me *game.Player)
		refuses bool
	}{
		"a plain creature":        {board: opp(func(*game.Card) {})},
		"an opponent's commander": {refuses: true, board: opp(func(c *game.Card) { c.IsCommander = true })},
		"a static that makes lands Islands": {refuses: true, board: func(g *game.Game, me *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Stormtide Leviathan", "Creature — Leviathan", effectstest.OracleByName("Stormtide Leviathan"), false)
		}},
		// Its static sets its own types while a slumber counter is on it.
		"a slumbering Arixmethes": {board: func(g *game.Game, me *game.Player) {
			id := effectstest.PushCatalogPermanent(g, me.ID, "Arixmethes, Slumbering Isle", "Legendary Creature — Kraken", effectstest.OracleByName("Arixmethes, Slumbering Isle"), false)
			g.WithWriteLock(func() {
				if err := g.AddCounterForEffect(id, "slumber", 2); err != nil {
					t.Fatal(err)
				}
			})
		}},
	} {
		t.Run(name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			src := effectstest.PushBattlefieldCreature(g, me.ID)
			c.board(g, me)
			card := effectstest.CardByID(g, src)
			item := game.NewTriggeredItem(&card, "Footprint refusal probe")
			item.ID = uuid.New()
			steps, ok := effects.StepFootprints(effects.BounceOpponentsCreaturesByIslands{})
			if !ok {
				t.Fatal("the step declares no footprint")
			}
			g.ReadSnapshot(func() {})
			g.WithWriteLock(func() { _, ok = footprintDeclarationOfSteps(g, item, steps) })
			if ok == c.refuses {
				t.Errorf("described %v, want %v", ok, !c.refuses)
			}
		})
	}
}
