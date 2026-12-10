package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Georgia Technical Institute — Plane — Atlanta (Unknown Event playtest, GAP7
// seam S7-02 and S7-10; S82 GAP7 batch f195, #6479):
//
//	"Spells with the letter T in their names cost {1} less to cast.
//	 Creatures with the letter T in their names have trample.
//	 Whenever chaos ensues, this plane deals X damage to up to one target
//	 creature and you gain X life, where X is the number of Ts among names of
//	 permanents you control."
//
// A plane (ADR 0216 slice 4); "you" is the planar controller. The first static
// is a cost reduction for every player's spells (CR 601.2f): the spell's name
// is the name of the card being cast, case-insensitive (CR 123.6d's reading of a
// letter), and a plane's cost modifiers are read from the command zone
// (CR 901.7). The second is a layer-6 grant of trample over every creature whose
// name, as the layers give it, has a T. X is counted as the chaos ability
// resolves: each T in the name of each permanent the controller controls. The
// plane is the damage's source; the life is gained whether or not there is a
// target.
//
// No simplification.
func init() {
	cheaper := effects.CostsLess(1, "Spells with the letter T in their names cost {1} less to cast.",
		func(q game.CostQuery) bool { return effects.NameHasLetter(q.Card.Name, "T") })
	chaos := effects.Targeting(
		effects.WheneverChaosEnsues("Georgia Technical Institute — this plane deals X damage to up to one target creature and you gain X life, where X is the number of Ts among names of permanents you control",
			func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				x := effects.LettersInNamesOfPermanentsYouControl(g, item.Controller, 't')
				if id := effects.FirstLegalBattlefieldTarget(ctx); id != uuid.Nil && x > 0 {
					if err := (effects.DealDamage{Source: item.SourceCardID, Target: id, Amount: x}).Apply(ctx); err != nil {
						return err
					}
				}
				return effects.GainLife{Player: item.Controller, Amount: x}.Apply(ctx)
			}),
		effects.TargetCreature("up to one target creature").WithCount(0, 1))
	effects.Register(effects.Spec{
		OracleID:      "470c07fa-ea5a-4385-b78a-8bbc12ab2923",
		Name:          "Georgia Technical Institute",
		Completeness:  effects.CompletenessFull,
		CostModifiers: []game.CostModifier{cheaper},
		Static: []game.StaticAbility{{
			Label: "Creatures with the letter T in their names have trample.",
			Layer: game.Layer6Ability,
			AppliesTo: func(target *game.Card, _ *game.Game, _ *game.Card) bool {
				return target.IsCreature() && effects.NameHasLetter(target.Effective().Name, "T")
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.Abilities = game.AppendKeywordAbility(c.Abilities, "trample")
			},
		}},
		Triggered: []game.TriggeredAbility{chaos},
	})
}
