package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Drooling Ogre — Creature — Ogre {1}{R}, 3/3 (Darksteel, S82 OLD, #5605):
//
//	"Whenever a player casts an artifact spell, that player gains control of this
//	 creature. (This effect lasts indefinitely.)"
//
// Golem's Heart's trigger on an artifact spell cast by any player, the Ogre's own
// controller included (it goes nowhere then). The caster is the spell's controller;
// the control change is indefinite (CR 611.2a) and applies only while the Ogre is
// still the permanent that triggered (CR 400.7). The new controller gets it with
// summoning sickness (CR 302.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "97b37822-b030-4792-bcd7-c84499f51b18",
		Name:         "Drooling Ogre",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.TmcB8APlayerCast(effects.Artifact()),
				"Drooling Ogre — that player gains control of this creature",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil || effects.SourceIsNewObject(g, item) || !effects.OnBattlefield(g, item.SourceCardID) {
						return nil
					}
					caster := item.Trigger.Event.Actor
					if p := g.PlayerByIDForEffect(caster); p == nil || p.Eliminated {
						return nil
					}
					g.GainControlForEffect(item.SourceCardID, item.SourceCardID, caster, game.IndefiniteDuration(),
						"Drooling Ogre — the player who cast an artifact spell gains control of this creature")
					return nil
				}),
		},
	})
}
