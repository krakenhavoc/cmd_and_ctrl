package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ghostly Wings — Enchantment — Aura {1}{U} (Shadows over Innistrad, S82 gap
// batch c011, #5543):
//
//	"Enchant creature
//	 Enchanted creature gets +1/+1 and has flying.
//	 Discard a card: Return enchanted creature to its owner's hand."
//
// A layer 7c +1/+1 and a layer 6 flying grant on the enchanted creature, and
// an activated ability of the Aura itself whose cost is a discard. The
// creature returned is the one the Aura is attached to as the ability
// resolves, by the Aura's own link, so the Aura (which goes to the graveyard
// afterwards) is not returned.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b07d8095-c5e2-4bf8-b055-af97ce5df4a4",
		Name:         "Ghostly Wings",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static: []game.StaticAbility{
			effects.PumpAttached(1, 1),
			effects.GrantToAttached("flying"),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Discard a card: Return enchanted creature to its owner's hand.",
			Purpose: game.Purpose{Answers: game.AnswerSurvive},
			Cost:    effects.DiscardACard(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				host := effects.EnchantedCreatureOf(ctx)
				if host == uuid.Nil {
					return nil
				}
				return effects.BounceToHand{Target: host}.Apply(ctx)
			},
		}},
	})
}
