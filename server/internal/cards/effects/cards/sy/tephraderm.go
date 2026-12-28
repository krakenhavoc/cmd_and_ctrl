package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tephraderm — Creature — Beast {4}{R}, 4/5 (Onslaught, S82, #5610):
//
//	"Whenever a creature deals damage to this creature, this creature deals
//	 that much damage to that creature.
//	 Whenever a spell deals damage to this creature, this creature deals that
//	 much damage to that spell's controller."
//
// Two registered triggers, one per printed ability, each once per damage event
// (so two creatures blocking or blocked together are two triggers, each
// returning only its own damage). The first fires when the source of the damage
// is a creature on the battlefield and hits that creature if it is still there;
// the second fires when the source is a spell on the stack, and the spell's
// controller is read as the trigger goes on the stack, while the spell is still
// there. The damage comes from the Tephraderm (last-known information if it has
// died to it).
//
// No simplification.
func init() {
	const spellLabel = "Tephraderm — it deals that much damage to that spell's controller"
	effects.Register(effects.Spec{
		OracleID:     "57d411c6-68d8-441d-885f-17412f6503c2",
		Name:         "Tephraderm",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AboutEventSource(effects.On(game.EventDealDamage, effects.ThisIsDealtDamageByACreature,
				"Tephraderm — it deals that much damage to that creature",
				effects.DamageBackToTheCreatureThatDealtIt)),
			{
				Watches:   []game.EventKind{game.EventDealDamage},
				AppliesTo: effects.ThisIsDealtDamageByASpell,
				Key:       spellLabel,
				Build:     effects.StampTheDamagingSpellsController(spellLabel),
				Effect:    effects.DamageBackToTheSpellsController,
			},
		},
	})
}
