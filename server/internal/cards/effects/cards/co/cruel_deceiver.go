package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cruel Deceiver — Creature — Spirit {1}{B}, 2/1 (Champions of Kamigawa, S82
// #5603):
//
//	"{1}: Look at the top card of your library.
//	 {2}: Reveal the top card of your library. If it's a land card, this
//	 creature gains "Whenever this creature deals damage to a creature,
//	 destroy that creature" until end of turn. Activate only once each turn."
//
// The Deceiver cycle's two rows (s82_old_d107_helpers.go). The boon is a
// layer-6 grant of a triggered ability for the turn (ADR 0093): the grant
// bundle's trigger fires on any damage (combat or not) the creature deals to
// a creature, records the damaged object as the trigger goes on the stack
// and destroys it as the trigger resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e0256da6-21f3-4019-9da0-75962b7f295c",
		Name:         "Cruel Deceiver",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: cruelDeceiverGrant,
			Triggered: []game.TriggeredAbility{
				effects.WheneverThisDealsDamageToACreatureDestroyIt("Cruel Deceiver — destroy that creature"),
			},
			Text: "Whenever this creature deals damage to a creature, destroy that creature.",
		}},
		Activated: []effects.ActivatedAbility{
			effects.DeceiverLookAbility(),
			effects.DeceiverRevealAbility("Cruel Deceiver", "this creature gains \"Whenever this creature deals damage to a creature, destroy that creature\"",
				nil,
				func(ctx *effects.Context) error {
					return effects.GrantAbilitiesFor{
						Target: ctx.Source(),
						Keys:   []string{cruelDeceiverGrant},
						Label:  "Cruel Deceiver — destroy a creature it damages",
					}.Apply(ctx)
				}),
		},
	})
}

// cruelDeceiverGrant is the grant bundle's on-disk key: never renamed.
const cruelDeceiverGrant = "cruel-deceiver/destroy-damaged-creature"
