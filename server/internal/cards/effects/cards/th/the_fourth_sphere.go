package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Fourth Sphere — Plane — Phyrexia (Planechase Anthology):
//
//	"At the beginning of your upkeep, sacrifice a nonblack creature.
//	 Whenever chaos ensues, create a 2/2 black Zombie creature token."
//
// "Your upkeep" is the planar controller's (the active player, CR 901.6).
// The sacrifice is mandatory: a player with no nonblack creature does
// nothing (CR 701.21a).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "13e801cd-e537-4ea6-8c3d-21b142bdc026",
		Name:         "The Fourth Sphere",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			// #8155: an edict on the upkeep's player, the planar controller.
			effects.TriggerEdictOf(game.EdictEventActor, effects.AtYourUpkeep("The Fourth Sphere — sacrifice a nonblack creature",
				func(g *game.Game, item *game.StackItem) error {
					var ids []uuid.UUID
					for _, c := range g.BattlefieldCardsForEffect() {
						if c.Controller == item.Controller && c.IsCreature() && !c.HasColorWord("B") {
							ids = append(ids, c.InstanceID)
						}
					}
					return effects.SacrificeChoice{
						Player:     item.Controller,
						Candidates: ids,
						Question:   "The Fourth Sphere — sacrifice a nonblack creature",
					}.Apply(effects.NewContext(g, item))
				})),
			effects.WheneverChaosEnsues("The Fourth Sphere — create a 2/2 black Zombie creature token",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("2/2 black Zombie"), N: 1})),
		},
	})
}
