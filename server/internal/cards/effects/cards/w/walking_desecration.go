package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Walking Desecration — Creature — Zombie {2}{B}, 1/1 (Onslaught, #5610):
//
//	"{B}, {T}: Creatures of the creature type of your choice attack this
//	turn if able."
//
// The type is chosen as the ability resolves. The requirement (CR 508.1d)
// binds every player's creatures of that type for the rest of the turn, read
// live (game.AttackThisTurnIfAbleMatchingForEffect): CR 611.2c does not lock
// the set of a requirement, so a creature that enters or becomes that type
// later this turn must attack too. Walking Desecration leaving changes
// nothing.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dab6de91-29c1-4bbc-987f-b0e613999d7f",
		Name:         "Walking Desecration",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{B}, {T}: Creatures of the creature type of your choice attack this turn if able.",
			Purpose: game.Purpose{Answers: game.AnswerCombatGrant},
			Cost:    effects.Plus(effects.ManaCost("{B}"), effects.TapCost()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				effects.ChooseCreatureTypeTail(g, item.Controller, item.SourceCardID, "Walking Desecration — choose a creature type",
					effects.NewContext(g, item).ItemTail(walkingDesecrationTypeChosen))
				return nil
			},
		}},
	})
}

var walkingDesecrationTypeChosen = effects.CreatureTypeChosen("then/s82-seam5-b-walking-desecration-attack", func(ctx *effects.Context, t string, _ game.TailOutcome) error {
	ctx.Game.AttackThisTurnIfAbleMatchingForEffect(ctx.Item.SourceCardID, ctx.Item.Controller,
		[]game.PermanentQuery{{Subtypes: []string{t}}}, "Walking Desecration — creatures of the chosen type attack this turn if able")
	return nil
})
